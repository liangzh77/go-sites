package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Syncer struct {
	store      *Store
	client     *http.Client
	mu         sync.Mutex
	lastManual time.Time
}

func NewSyncer(store *Store) *Syncer {
	return &Syncer{
		store: store,
		client: &http.Client{
			Timeout: 20 * time.Second,
		},
	}
}

type SyncRunReport struct {
	TriggeredAtUnix  int64  `json:"triggeredAtUnix"`
	GuidelinesAdded  int    `json:"guidelinesAdded"`
	PaperGrantsAdded int    `json:"paperGrantsAdded"`
	CooldownSkipped  bool   `json:"cooldownSkipped"`
	Message          string `json:"message"`
}

func (sy *Syncer) StartPeriodic(ctx context.Context, interval time.Duration) {
	go func() {
		// 首次启动延迟 25 秒做一次轻量增量巡检
		select {
		case <-ctx.Done():
			return
		case <-time.After(25 * time.Second):
			rep := sy.RunOnce(ctx, false)
			log.Printf("[nsfc-radar] 启动后增量巡检完成: guidelines+%d paperGrants+%d (%s)", rep.GuidelinesAdded, rep.PaperGrantsAdded, rep.Message)
		}

		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				rep := sy.RunOnce(ctx, false)
				log.Printf("[nsfc-radar] 定时增量同步完成: guidelines+%d paperGrants+%d (%s)", rep.GuidelinesAdded, rep.PaperGrantsAdded, rep.Message)
			}
		}
	}()
}

func (sy *Syncer) RunOnce(ctx context.Context, isManual bool) SyncRunReport {
	sy.mu.Lock()
	if isManual && time.Since(sy.lastManual) < 10*time.Minute {
		remain := int((10*time.Minute - time.Since(sy.lastManual)).Seconds())
		sy.mu.Unlock()
		return SyncRunReport{
			TriggeredAtUnix: time.Now().Unix(),
			CooldownSkipped: true,
			Message:         fmt.Sprintf("距离上次增量巡检不足 10 分钟（剩余 %d 秒），当前已是最新同步状态", remain),
		}
	}
	if isManual {
		sy.lastManual = time.Now()
	}
	sy.mu.Unlock()

	gAdded, gErr := sy.syncNSFCGuidelines(ctx)
	if gErr != nil {
		sy.store.RecordSyncResult(ctx, "nsfc_guidelines", "degraded", gAdded, gErr.Error())
	} else {
		sy.store.RecordSyncResult(ctx, "nsfc_guidelines", "ok", gAdded, "")
	}

	pAdded, pErr := sy.syncOpenAlexPaperGrants(ctx)
	if pErr != nil {
		sy.store.RecordSyncResult(ctx, "openalex_grants", "degraded", pAdded, pErr.Error())
	} else {
		sy.store.RecordSyncResult(ctx, "openalex_grants", "ok", pAdded, "")
	}

	if gAdded > 0 || pAdded > 0 {
		_ = sy.store.ReloadSnapshot(ctx)
	}

	msg := fmt.Sprintf("增量巡检完成：新增官方指南 %d 条、新增论文基金号 %d 条", gAdded, pAdded)
	if gErr != nil || pErr != nil {
		msg += "（部分上游接口受限，已保留本地最新数据）"
	}
	return SyncRunReport{
		TriggeredAtUnix:  time.Now().Unix(),
		GuidelinesAdded:  gAdded,
		PaperGrantsAdded: pAdded,
		Message:          msg,
	}
}

var (
	reGuideLink  = regexp.MustCompile(`(?is)<a[^>]+href=["'](/p1/3381/2824/(\d+)\.html)["'][^>]*>(.*?)</a>`)
	reDetailTit  = regexp.MustCompile(`(?is)<div class="detail-title">(.*?)</div>`)
	reDetailDate = regexp.MustCompile(`日期：<span>(\d{4}-\d{2}-\d{2})</span>`)
	reDetailBody = regexp.MustCompile(`(?is)<div class="detail-p">(.*?)</div>\s*</div>`)
	reHTMLTag    = regexp.MustCompile(`(?is)<[^>]+>`)
	reMultiSpace = regexp.MustCompile(`\s+`)
	reGuideAmt   = regexp.MustCompile(`(?:资助强度|资助经费|直接费用|资助额度)[^。；，]{0,25}?(\d+(?:\.\d+)?(?:\s*[~～\-至]\s*\d+(?:\.\d+)?)?)\s*万元`)
	reNumFloat   = regexp.MustCompile(`\d+(?:\.\d+)?`)
)

func stripTags(s string) string {
	return strings.TrimSpace(reMultiSpace.ReplaceAllString(reHTMLTag.ReplaceAllString(s, " "), " "))
}

func (sy *Syncer) fetchText(ctx context.Context, url string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "NSFC-Radar-Sync/1.0 (https://liangz77.cn/nsfc-radar/)")
	resp, err := sy.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %d from %s", resp.StatusCode, url)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 256*1024))
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func (sy *Syncer) syncNSFCGuidelines(ctx context.Context) (int, error) {
	html, err := sy.fetchText(ctx, "https://www.nsfc.gov.cn/p1/3381/2824/zntg.html")
	if err != nil {
		return 0, err
	}
	matches := reGuideLink.FindAllStringSubmatch(html, 25)
	added := 0
	seen := map[string]bool{}
	for _, m := range matches {
		href, id, rawTitle := m[1], m[2], stripTags(m[3])
		if seen[id] || len([]rune(rawTitle)) < 8 {
			continue
		}
		seen[id] = true

		detailURL := "https://www.nsfc.gov.cn" + href
		dHTML, dErr := sy.fetchText(ctx, detailURL)
		if dErr != nil {
			continue
		}
		fullTitle := rawTitle
		if tm := reDetailTit.FindStringSubmatch(dHTML); tm != nil {
			if t := stripTags(tm[1]); t != "" {
				fullTitle = t
			}
		}
		pubDate := time.Now().Format("2006-01-02")
		if dm := reDetailDate.FindStringSubmatch(dHTML); dm != nil {
			pubDate = dm[1]
		}
		bodyText := ""
		if bm := reDetailBody.FindStringSubmatch(dHTML); bm != nil {
			bodyText = stripTags(bm[1])
		} else {
			bodyText = stripTags(dHTML)
		}
		if len([]rune(bodyText)) > 240 {
			bodyText = string([]rune(bodyText)[:240])
		}

		amtWan := 0.0
		amtLabel := "详见指南正文/系统"
		if am := reGuideAmt.FindStringSubmatch(bodyText); am != nil {
			amtStr := strings.ReplaceAll(am[1], " ", "")
			amtLabel = amtStr + "万元/项（官方指南）"
			nums := reNumFloat.FindAllString(amtStr, -1)
			if len(nums) > 0 {
				var sum float64
				for _, ns := range nums {
					v, _ := strconv.ParseFloat(ns, 64)
					sum += v
				}
				amtWan = sum / float64(len(nums))
			}
		} else {
			switch {
			case strings.Contains(fullTitle, "原创探索"):
				amtWan, amtLabel = 200, "约100~300万元/项（原创探索标准）"
			case strings.Contains(fullTitle, "青年专项"):
				amtWan, amtLabel = 50, "约30~80万元/项（青年专项标准）"
			case strings.Contains(fullTitle, "重大研究计划"):
				amtWan, amtLabel = 200, "培育60-80万 / 重点250-300万"
			case strings.Contains(fullTitle, "联合基金"):
				amtWan, amtLabel = 260, "重点约260万 / 集成约1000万"
			case strings.Contains(fullTitle, "专项项目"):
				amtWan, amtLabel = 200, "约150~300万元/项（专项标准）"
			case strings.Contains(fullTitle, "重点专项"):
				amtWan, amtLabel = 1000, "国家重点研发专项（千万级）"
			}
		}

		progType := "专项项目指南"
		for _, pt := range []string{"原创探索计划", "重大研究计划", "联合基金", "国家重点研发", "重大专项", "国际合作", "年度项目指南"} {
			if strings.Contains(fullTitle, pt) {
				progType = pt
				break
			}
		}
		yr := time.Now().Year()
		if strings.Contains(fullTitle, "2027") {
			yr = 2027
		} else if strings.Contains(fullTitle, "2026") {
			yr = 2026
		}
		dept := InferDepartmentFromText(fullTitle, "", "")

		isNew, uErr := sy.store.UpsertGuideline(ctx, GuidelineItem{
			ID:          id,
			Title:       fullTitle,
			PubDate:     pubDate,
			Year:        yr,
			DeptCode:    dept,
			ProgramType: progType,
			AmountWan:   amtWan,
			AmountLabel: amtLabel,
			Summary:     bodyText,
			URL:         detailURL,
		})
		if uErr == nil && isNew {
			added++
		}
	}
	return added, nil
}

type openAlexWorksResp struct {
	Results []struct {
		DOI             string `json:"doi"`
		Title           string `json:"title"`
		PublicationDate string `json:"publication_date"`
		Awards          []struct {
			FunderID      string `json:"funder_id"`
			FunderAwardID string `json:"funder_award_id"`
		} `json:"awards"`
		Authorships []struct {
			Author struct {
				DisplayName string `json:"display_name"`
			} `json:"author"`
			Institutions []struct {
				DisplayName string `json:"display_name"`
				CountryCode string `json:"country_code"`
			} `json:"institutions"`
		} `json:"authorships"`
	} `json:"results"`
}

func (sy *Syncer) syncOpenAlexPaperGrants(ctx context.Context) (int, error) {
	since := time.Now().AddDate(0, 0, -25).Format("2006-01-02")
	added := 0
	for page := 1; page <= 2; page++ {
		u := fmt.Sprintf("https://api.openalex.org/works?filter=funders.id:F4320321001,from_publication_date:%s&per-page=100&page=%d&select=id,doi,title,publication_date,awards,authorships", since, page)
		body, err := sy.fetchText(ctx, u)
		if err != nil {
			if page == 1 {
				return 0, err
			}
			break
		}
		var parsed openAlexWorksResp
		if err := json.Unmarshal([]byte(body), &parsed); err != nil {
			break
		}
		if len(parsed.Results) == 0 {
			break
		}
		for _, w := range parsed.Results {
			if strings.TrimSpace(w.Title) == "" {
				continue
			}
			var insts, authors []string
			seenInst := map[string]bool{}
			for i, au := range w.Authorships {
				if i < 3 && au.Author.DisplayName != "" {
					authors = append(authors, au.Author.DisplayName)
				}
				for _, ins := range au.Institutions {
					if ins.CountryCode == "CN" && ins.DisplayName != "" && !seenInst[ins.DisplayName] && len(insts) < 2 {
						seenInst[ins.DisplayName] = true
						insts = append(insts, ins.DisplayName)
					}
				}
			}
			for _, aw := range w.Awards {
				if aw.FunderID != "https://openalex.org/F4320321001" {
					continue
				}
				dec := DecodeGrantID(aw.FunderAwardID)
				if !dec.Valid || dec.ApprovalYear < 2026 {
					continue
				}
				isNew, iErr := sy.store.InsertPaperGrantIfNew(ctx, PaperGrant{
					GrantID:      dec.GrantID,
					Year:         dec.ApprovalYear,
					DeptCode:     dec.DeptCode,
					DeptName:     dec.DeptName,
					Category:     dec.Category,
					AmountWan:    dec.EstimatedWan,
					AmountLabel:  dec.FundingBenchmark,
					PaperTitle:   w.Title,
					PaperDOI:     w.DOI,
					PubDate:      w.PublicationDate,
					Institutions: strings.Join(insts, ", "),
					Authors:      strings.Join(authors, ", "),
				})
				if iErr == nil && isNew {
					added++
				}
			}
		}
	}
	return added, nil
}
