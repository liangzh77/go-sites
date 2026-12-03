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

func recordModelSuccess(db *sql.DB) {
	if err := modelusage.Record(db, time.Now()); err != nil {
		log.Printf("model usage record failed: %v", err)
	}
}

type chartPoint struct {
	X, Y  int
	Label string
}
type adminView struct {
	Tab                      string
	Days                     []modelusage.Day
	Total, Today             int
	Points, XLabels, YLabels []chartPoint
	Line                     string
	Visits                   modelusage.VisitSummary
}

var pageTitles = map[string]string{
	"/ai-demo/":                              "AI Demo 首页",
	"/ai-demo/#fde":                          "FDE 首页",
	"/ai-demo/#school":                       "学校分类页",
	"/ai-demo/#trade":                        "外贸分类页",
	"/ai-demo/#accounting":                   "会计分类页",
	"/ai-demo/#production":                   "制作分类页",
	"/ai-demo/#tools":                        "工具分类页",
	"/ai-demo/fde/auto-video-editing/":       "智能自动视频剪辑与自建云渲染",
	"/ai-demo/fde/ai-team-transformation/":   "AI 时代研发团队流程与协作改造",
	"/ai-demo/fde/manufacturing-training/":   "制造业新人培训与经验沉淀",
	"/ai-demo/fde/dmv-automation/":           "车管所网办材料自动化审核",
	"/ai-demo/fde/litigation-workflow/":      "诉讼办案工作流与长期案件记忆",
	"/ai-demo/fde/influencer-pipeline/":      "跨境电商达人营销链路管理",
	"/ai-demo/fde/logistics-loading/":        "跨境物流智能装车与指导图",
	"/ai-demo/fde/spec-coding/":              "基金公司研发团队 Spec Coding 协作转型",
	"/ai-demo/fde/ecommerce-inventory-ads/":  "跨境电商库存—补货—广告联动",
	"/ai-demo/fde/trade-local-agent/":        "外贸企业本地资产整理与能力交付",
	"/ai-demo/fde/industrial-procurement/":   "工业企业采购浪费治理与语义检索",
	"/ai-demo/trade/customer-email/":         "客户邮件与跟进",
	"/ai-demo/trade/quotation/":              "报价准备与审批",
	"/ai-demo/trade/order-validation/":       "订单核对与录入",
	"/ai-demo/accounting/vat-reconciliation/": "AI 辅助增值税（VAT）对账",
	"/ai-demo/school/lesson-plan.html":       "生成教案",
	"/ai-demo/school/essay-review.html":      "批改作文",
	"/ai-demo/school/math-review.html":       "数学判卷",
	"/ai-demo/production/pop-sticker-studio/": "波普贴纸工作室",
	"/ai-demo/production/ink-story-film/":     "水墨视频",
	"/ai-demo/production/guizang-ppt-skill/":  "网页 PPT",
}

func resolvePageTitle(rawPath string) string {
	p := strings.TrimSpace(rawPath)
	if t, ok := pageTitles[p]; ok {
		return t
	}
	// Strip query string and normalize legacy flat paths to hierarchical ones.
	if q := strings.IndexByte(p, '?'); q >= 0 {
		p = p[:q]
	}
	if t, ok := pageTitles[p]; ok {
		return t
	}
	// Legacy flat paths
	if strings.HasPrefix(p, "/ai-demo/fde-") {
		alt := "/ai-demo/fde/" + strings.TrimPrefix(p, "/ai-demo/fde-")
		if !strings.HasSuffix(alt, "/") {
			alt += "/"
		}
		if t, ok := pageTitles[alt]; ok {
			return t
		}
	}
	for _, prefix := range []string{"/ai-demo/trade/", "/ai-demo/accounting/", "/ai-demo/production/", "/ai-demo/school/"} {
		rest := strings.TrimPrefix(p, "/ai-demo/")
		if rest != p {
			if t, ok := pageTitles[prefix+rest]; ok {
				return t
			}
			if !strings.HasSuffix(rest, "/") {
				if t, ok := pageTitles[prefix+rest+"/"]; ok {
					return t
				}
			}
		}
	}
	// Fallback: strip hash if subpage has a tab hash like #workflow
	if h := strings.IndexByte(p, '#'); h >= 0 {
		base := p[:h]
		if t, ok := pageTitles[base]; ok {
			return t
		}
	}
	if p == "" {
		return "AI Demo 首页"
	}
	return p
}

func enrichVisitTitles(vs *modelusage.VisitSummary) {
	for i := range vs.IPs {
		ip := &vs.IPs[i]
		ip.LastTitle = resolvePageTitle(ip.LastPath)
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
			title := resolvePageTitle(pg.Path)
			if m, ok := byTitle[title]; ok {
				m.count += pg.Count
				if pg.LastAt > m.lastAt {
					m.lastAt = pg.LastAt
				}
			} else {
				order = append(order, title)
				byTitle[title] = &merged{title: title, path: pg.Path, count: pg.Count, lastAt: pg.LastAt}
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
	base, hash, hasHash := strings.Cut(p, "#")
	base = strings.TrimSuffix(base, "index.html")
	base = strings.TrimSuffix(base, "/")
	if base == "" || base == "/ai-demo" {
		if !hasHash || hash == "" || hash == "fde" || strings.HasPrefix(hash, "fde-") {
			return true
		}
	}
	return false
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

func usageView(days []modelusage.Day) adminView {
	view := adminView{Days: days}
	peak := 0
	for _, d := range days {
		peak = max(peak, d.Count)
		view.Total += d.Count
	}
	if len(days) != 0 {
		view.Today = days[len(days)-1].Count
	}
	step := max(1, (peak+3)/4)
	for i := 0; i <= 4; i++ {
		view.YLabels = append(view.YLabels, chartPoint{42, 184 - i*40, fmt.Sprint(i * step)})
	}
	var line []string
	for i, d := range days {
		x := 48 + i*552/max(1, len(days)-1)
		if len(days) == 1 {
			x = 324
		}
		y := 184 - d.Count*160/(4*step)
		view.Points = append(view.Points, chartPoint{x, y, fmt.Sprintf("%s：%d 次", d.Date, d.Count)})
		line = append(line, fmt.Sprintf("%d,%d", x, y))
		if i == 0 || i == len(days)-1 || (len(days) >= 6 && i%((len(days)+3)/4) == 0 && len(days)-1-i >= 3) {
			view.XLabels = append(view.XLabels, chartPoint{x, 207, d.Date[5:]})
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
			days, err := modelusage.Days(r.Context(), db, now)
			if err != nil {
				log.Printf("model usage query failed: %v", err)
				http.Error(w, "统计暂时不可用", http.StatusServiceUnavailable)
				return
			}
			view = usageView(days)
			view.Tab = "usage"
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := adminTemplate.Execute(w, view); err != nil {
			log.Printf("model usage render: %v", err)
		}
	})
}
