package main

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	_ "embed"
	"encoding/hex"
	"fmt"
	"html/template"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/liangzh77/go-sites/internal/modelusage"
)

//go:embed usage_admin.html
var adminHTML string
var adminTemplate = template.Must(template.New("usage").Parse(adminHTML))

//go:embed usage_login.html
var loginHTML string
var loginTemplate = template.Must(template.New("login").Parse(loginHTML))

const adminCookieName = "__Secure-ai_demo_admin"
const adminSessionTTL = 8 * time.Hour

func usageLogin(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := loginTemplate.Execute(w, message); err != nil {
		log.Printf("admin login render: %v", err)
	}
}

func recordModelSuccess(db *sql.DB, source string) {
	if err := modelusage.RecordSource(db, time.Now(), source); err != nil {
		log.Printf("model usage record failed: %v", err)
	}
}

type chartPoint struct {
	X, Y     int
	Label    string
	Date     string
	Count    int
	Sources  []modelusage.SourceCount
	HitStyle template.CSS
	DotStyle template.CSS
	PopClass string
}
type adminView struct {
	Tab                      string
	Days                     []modelusage.Day
	Total, Today             int
	From, To, MaxDate        string
	RangeLabel               string
	Points, XLabels, YLabels []chartPoint
	Line                     string
	Visits                   modelusage.VisitSummary
}

var pageTitles = map[string]string{
	"/ai-demo/cases/auto-video-editing/":                 "FDE/智能自动视频剪辑与自建云渲染",
	"/ai-demo/cases/ai-team-transformation/":             "FDE/AI 时代研发团队流程与协作改造",
	"/ai-demo/cases/manufacturing-training/":             "FDE/制造业新人培训与经验沉淀",
	"/ai-demo/cases/dmv-automation/":                     "FDE/车管所网办材料自动化审核",
	"/ai-demo/cases/litigation-workflow/":                "FDE/诉讼办案工作流与长期案件记忆",
	"/ai-demo/cases/influencer-pipeline/":                "FDE/跨境电商达人营销链路管理",
	"/ai-demo/cases/logistics-loading/":                  "FDE/跨境物流智能装车与指导图",
	"/ai-demo/cases/spec-coding/":                        "FDE/基金公司研发团队 Spec Coding 协作转型",
	"/ai-demo/cases/ecommerce-inventory-ads/":            "FDE/跨境电商库存—补货—广告联动",
	"/ai-demo/cases/trade-local-agent/":                  "FDE/外贸企业本地资产整理与能力交付",
	"/ai-demo/cases/industrial-procurement/":             "FDE/工业企业采购浪费治理与语义检索",
	"/ai-demo/cases/procurement-quote-compare/":          "FDE/制造业采购智能比价与到厂成本核算",
	"/ai-demo/cases/order-po-reconciliation/":            "FDE/制造业客户订单识别与料号自动核对",
	"/ai-demo/cases/manufacturing-smart-quoting/":        "FDE/制造业快速报价与历史报价检索助手",
	"/ai-demo/cases/contract-collection-radar/":          "FDE/制造业合同分期回款与质保金雷达",
	"/ai-demo/cases/customer-email/":                     "外贸/客户邮件与跟进",
	"/ai-demo/cases/quotation/":                          "外贸/报价准备与审批",
	"/ai-demo/cases/order-validation/":                   "外贸/订单核对与录入",
	"/ai-demo/cases/vat-reconciliation/":                 "会计/AI 辅助增值税（VAT）对账",
	"/ai-demo/cases/lesson-plan/":                        "学校/生成教案",
	"/ai-demo/cases/essay-review/":                       "学校/批改作文",
	"/ai-demo/cases/math-review/":                        "学校/数学判卷",
	"/ai-demo/cases/citation-check/":                     "高校/论文引用假文献核查",
	"/citation-check/":                                  "高校/论文引用核查工作台",
	"/ai-demo/cases/nsfc-radar/":                         "高校/国自然选题风口与情报雷达",
	"/ai-demo/cases/figure-studio/":                      "制作/Figure Studio 科研插画",
	"/ai-demo/cases/poster-studio/":                      "制作/Poster Studio 学术海报",
	"/ai-demo/cases/motion-studio/":                      "制作/Motion Studio 动态视频",
	"/ai-demo/cases/pop-sticker-studio/":                 "制作/波普贴纸工作室",
	"/ai-demo/cases/ink-story-film/":                     "制作/水墨视频",
	"/ai-demo/cases/ink-story-film/snow-night-visit/":    "制作/水墨视频（雪夜访戴）",
	"/ai-demo/cases/guizang-ppt-skill/":                  "制作/网页 PPT",
	"/ai-demo/cases/chujiao/":                            "网站/触角科技官网",
}

func resolvePage(rawPath string) (href, title string) {
	p := strings.TrimSpace(rawPath)
	if t, ok := pageTitles[p]; ok {
		return p, t
	}
	// Strip query string and hash fragment.
	if q := strings.IndexByte(p, '?'); q >= 0 {
		p = p[:q]
	}
	if h := strings.IndexByte(p, '#'); h >= 0 {
		p = p[:h]
	}
	if t, ok := pageTitles[p]; ok {
		return p, t
	}
	// Normalize legacy paths (/ai-demo/fde-*, /ai-demo/<cat>/<slug>/, /ai-demo/school/*.html, /ai-demo/<slug>/) to /ai-demo/cases/<slug>/.
	rest := strings.TrimPrefix(p, "/ai-demo/")
	if rest != p {
		rest = strings.TrimPrefix(rest, "fde-")
		for _, oldPrefix := range []string{"fde/", "trade/", "accounting/", "production/", "school/", "college/", "cases/"} {
			if strings.HasPrefix(rest, oldPrefix) {
				rest = strings.TrimPrefix(rest, oldPrefix)
				break
			}
		}
		rest = strings.TrimSuffix(rest, ".html")
		if rest != "" {
			if !strings.HasSuffix(rest, "/") {
				rest += "/"
			}
			alt := "/ai-demo/cases/" + rest
			if t, ok := pageTitles[alt]; ok {
				return alt, t
			}
		}
	}
	if !strings.HasPrefix(p, "/") || strings.HasPrefix(p, "//") {
		return "/ai-demo/", p
	}
	return p, p
}

func enrichVisitTitles(vs *modelusage.VisitSummary) {
	for i := range vs.IPs {
		ip := &vs.IPs[i]
		_, ip.LastTitle = resolvePage(ip.LastPath)
		// Merge pages that resolve to the same Chinese title (e.g. old flat URL + new hierarchical URL).
		type merged struct {
			title  string
			path   string
			count  int
			lastAt string
		}
		var order []string
		byTitle := map[string]*merged{}
		for _, pg := range ip.Pages {
			href, title := resolvePage(pg.Path)
			if m, ok := byTitle[title]; ok {
				m.count += pg.Count
				if pg.LastAt > m.lastAt {
					m.lastAt = pg.LastAt
				}
			} else {
				order = append(order, title)
				byTitle[title] = &merged{title: title, path: href, count: pg.Count, lastAt: pg.LastAt}
			}
		}
		out := make([]modelusage.VisitPage, 0, len(order))
		var lines []string
		for _, title := range order {
			m := byTitle[title]
			out = append(out, modelusage.VisitPage{Path: m.path, Title: m.title, Count: m.count, LastAt: m.lastAt})
			lines = append(lines, fmt.Sprintf("%s：%d 次", m.title, m.count))
		}
		ip.Pages = out
		ip.HoverText = strings.Join(lines, "\n")
	}
}

func clientIP(r *http.Request) string {
	if ip := strings.TrimSpace(r.Header.Get("X-Real-IP")); ip != "" {
		if parsed := net.ParseIP(ip); parsed != nil {
			return parsed.String()
		}
	}
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		for _, part := range strings.Split(xff, ",") {
			if parsed := net.ParseIP(strings.TrimSpace(part)); parsed != nil {
				return parsed.String()
			}
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		if parsed := net.ParseIP(host); parsed != nil {
			return parsed.String()
		}
	}
	if parsed := net.ParseIP(strings.TrimSpace(r.RemoteAddr)); parsed != nil {
		return parsed.String()
	}
	return ""
}

func isIgnoredVisitPath(rawPath string) bool {
	p := strings.TrimSpace(rawPath)
	if q := strings.IndexByte(p, '?'); q >= 0 {
		p = p[:q]
	}
	base, _, _ := strings.Cut(p, "#")
	base = strings.TrimSuffix(base, "index.html")
	base = strings.TrimSuffix(base, "/")
	return base == "" || base == "/ai-demo"
}

func (s *service) handleVisit(w http.ResponseWriter, r *http.Request) {
	ip := clientIP(r)
	if ip == "" || s.usageDB == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 512)
	var body []byte
	if r.Body != nil {
		buf := make([]byte, 512)
		n, _ := r.Body.Read(buf)
		body = buf[:n]
	}
	path := strings.TrimSpace(string(body))
	if len(path) > 160 {
		path = path[:160]
	}
	if path == "" || !strings.HasPrefix(path, "/") || isIgnoredVisitPath(path) {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if err := modelusage.RecordVisit(s.usageDB, s.clock(), ip, path); err != nil {
		log.Printf("visit record failed: %v", err)
	}
	w.WriteHeader(http.StatusNoContent)
}

func usageView(days []modelusage.Day, todayCount int, from, to, maxDate string) adminView {
	view := adminView{
		Days:       days,
		Today:      todayCount,
		From:       from,
		To:         to,
		MaxDate:    maxDate,
		RangeLabel: fmt.Sprintf("所选区间（%d 天）", len(days)),
	}
	peak := 0
	for _, d := range days {
		peak = max(peak, d.Count)
		view.Total += d.Count
	}
	step := max(1, (peak+3)/4)
	for i := 0; i <= 4; i++ {
		view.YLabels = append(view.YLabels, chartPoint{X: 42, Y: 184 - i*40, Label: fmt.Sprint(i * step)})
	}
	wPct := 86.25 / float64(max(1, len(days)))
	if wPct < 1.2 {
		wPct = 1.2
	}
	if wPct > 12.0 {
		wPct = 12.0
	}
	var line []string
	for i, d := range days {
		x := 48 + i*552/max(1, len(days)-1)
		if len(days) == 1 {
			x = 324
		}
		y := 184 - d.Count*160/(4*step)
		xPct := float64(x) * 100.0 / 640.0
		yPct := float64(y) * 100.0 / 225.0
		popClass := "chart-pop"
		if xPct > 62 {
			popClass += " right"
		} else if xPct < 28 {
			popClass += " left"
		}
		if yPct <= 46 {
			popClass += " below"
		}
		view.Points = append(view.Points, chartPoint{
			X:        x,
			Y:        y,
			Label:    fmt.Sprintf("%s：%d 次", d.Date, d.Count),
			Date:     d.Date,
			Count:    d.Count,
			Sources:  d.Sources,
			HitStyle: template.CSS(fmt.Sprintf("left:%.3f%%;width:%.3f%%", xPct-wPct/2, wPct)),
			DotStyle: template.CSS(fmt.Sprintf("top:%.3f%%", yPct)),
			PopClass: popClass,
		})
		line = append(line, fmt.Sprintf("%d,%d", x, y))
		if i == 0 || i == len(days)-1 || (len(days) >= 6 && i%((len(days)+3)/4) == 0 && len(days)-1-i >= 3) {
			view.XLabels = append(view.XLabels, chartPoint{X: x, Y: 207, Label: d.Date[5:]})
		}
	}
	view.Line = strings.Join(line, " ")
	return view
}

func newUsageAdmin(db *sql.DB, password string) http.Handler {
	if password == "" {
		return http.NotFoundHandler()
	}
	want := sha256.Sum256([]byte(password))
	var mu sync.Mutex
	sessions := make(map[string]time.Time)
	cookieToken := func(r *http.Request) string {
		if c, err := r.Cookie(adminCookieName); err == nil {
			return c.Value
		}
		return ""
	}
	setSessionCookie := func(w http.ResponseWriter, token string, maxAge int) {
		http.SetCookie(w, &http.Cookie{Name: adminCookieName, Value: token, Path: "/ai-demo/admin/", MaxAge: maxAge, Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode})
	}
	var blockedUntil time.Time
	var failures int
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Robots-Tag", "noindex, nofollow")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
		now := time.Now()
		if r.Method == http.MethodPost {
			if r.Header.Get("Origin") != "https://"+r.Host {
				usageLogin(w, http.StatusForbidden, "请从管理后台页面重新提交。")
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, 4096)
			if err := r.ParseForm(); err != nil {
				usageLogin(w, http.StatusBadRequest, "无法读取密码，请重试。")
				return
			}
			mu.Lock()
			if r.PostForm.Get("action") == "logout" {
				delete(sessions, cookieToken(r))
				mu.Unlock()
				setSessionCookie(w, "", -1)
				w.Header().Set("Location", "./")
				w.WriteHeader(http.StatusSeeOther)
				return
			}
			if !now.Before(blockedUntil) {
				blockedUntil = now.Add(time.Minute)
				failures = 0
			}
			if failures >= 8 {
				mu.Unlock()
				w.Header().Set("Retry-After", "60")
				usageLogin(w, http.StatusTooManyRequests, "尝试次数过多，请稍后再试。")
				return
			}
			got := sha256.Sum256([]byte(r.PostForm.Get("password")))
			allowed := subtle.ConstantTimeCompare(got[:], want[:]) == 1
			if !allowed {
				failures++
				mu.Unlock()
				usageLogin(w, http.StatusUnauthorized, "密码不正确，请重试。")
				return
			}
			var raw [32]byte
			if _, err := rand.Read(raw[:]); err != nil {
				mu.Unlock()
				usageLogin(w, http.StatusServiceUnavailable, "暂时无法登录，请重试。")
				return
			}
			token := hex.EncodeToString(raw[:])
			delete(sessions, cookieToken(r))
			var oldest string
			for id, until := range sessions {
				if !until.After(now) {
					delete(sessions, id)
				} else if oldest == "" || until.Before(sessions[oldest]) {
					oldest = id
				}
			}
			if len(sessions) >= 128 {
				delete(sessions, oldest)
			}
			sessions[token] = now.Add(adminSessionTTL)
			mu.Unlock()
			setSessionCookie(w, token, int(adminSessionTTL.Seconds()))
			w.Header().Set("Location", "./") // Keep the public path across the proxy rewrite.
			w.WriteHeader(http.StatusSeeOther)
			return
		}
		mu.Lock()
		loggedIn := sessions[cookieToken(r)].After(now)
		mu.Unlock()
		if !loggedIn {
			usageLogin(w, http.StatusOK, "")
			return
		}
		tab := r.URL.Query().Get("tab")
		if tab != "visits" {
			tab = "usage"
		}
		var view adminView
		if tab == "visits" {
			vs, err := modelusage.Visits(r.Context(), db, now)
			if err != nil {
				log.Printf("visit stats query failed: %v", err)
				http.Error(w, "统计暂时不可用", http.StatusServiceUnavailable)
				return
			}
			enrichVisitTitles(&vs)
			view = adminView{Tab: "visits", Visits: vs}
		} else {
			shanghaiLoc := time.FixedZone("Asia/Shanghai", 8*60*60)
			today := now.In(shanghaiLoc)
			todayStr := today.Format(time.DateOnly)
			fromParam := strings.TrimSpace(r.URL.Query().Get("from"))
			toParam := strings.TrimSpace(r.URL.Query().Get("to"))

			var fromTime, toTime time.Time
			var err error
			if toParam != "" {
				toTime, err = time.ParseInLocation(time.DateOnly, toParam, shanghaiLoc)
			}
			if toParam == "" || err != nil {
				toTime = today
			}
			if fromParam != "" {
				fromTime, err = time.ParseInLocation(time.DateOnly, fromParam, shanghaiLoc)
			}
			if fromParam == "" || err != nil {
				fromTime = toTime.AddDate(0, 0, -29)
				if start, serr := modelusage.StartDay(r.Context(), db); serr == nil && fromTime.Format(time.DateOnly) < start {
					if st, perr := time.ParseInLocation(time.DateOnly, start, shanghaiLoc); perr == nil && !st.After(toTime) {
						fromTime = st
					}
				}
			}
			if fromTime.After(toTime) {
				fromTime, toTime = toTime, fromTime
			}
			if toTime.Sub(fromTime) > 365*24*time.Hour {
				fromTime = toTime.AddDate(0, 0, -365)
			}

			days, err := modelusage.DaysRange(r.Context(), db, fromTime, toTime)
			if err != nil {
				log.Printf("model usage query failed: %v", err)
				http.Error(w, "统计暂时不可用", http.StatusServiceUnavailable)
				return
			}
			todayCount, err := modelusage.TodayCount(r.Context(), db, now)
			if err != nil {
				log.Printf("model usage today query failed: %v", err)
				todayCount = 0
			}
			view = usageView(days, todayCount, fromTime.Format(time.DateOnly), toTime.Format(time.DateOnly), todayStr)
			view.Tab = "usage"
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := adminTemplate.Execute(w, view); err != nil {
			log.Printf("model usage render: %v", err)
		}
	})
}
