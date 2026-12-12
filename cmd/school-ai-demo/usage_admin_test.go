package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/liangzh77/go-sites/internal/modelusage"
)

func TestUsageAdmin(t *testing.T) {
	now := time.Now()
	db, err := modelusage.Open(t.TempDir(), now.AddDate(0, 0, -2))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, at := range []struct {
		t      time.Time
		source string
	}{
		{now.AddDate(0, 0, -2), "学校/批改作文"},
		{now, "学校/智能填表"},
		{now, "学校/数学判卷"},
	} {
		if err := modelusage.RecordSource(db, at.t, at.source); err != nil {
			t.Fatal(err)
		}
	}
	h := newUsageAdmin(db, "test-only-password")
	call := func(method, password, origin string, cookie *http.Cookie) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "https://example.test/ai-demo/admin/", strings.NewReader(url.Values{"password": {password}}.Encode()))
		if method == http.MethodPost {
			r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			r.Header.Set("Origin", origin)
		}
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	w := call("GET", "", "", nil)
	if w.Code != 200 || strings.Contains(w.Body.String(), "polyline") || !strings.Contains(w.Body.String(), `type="password"`) || strings.Contains(w.Body.String(), `name="username"`) || w.Header().Get("WWW-Authenticate") != "" {
		t.Fatal("expected password-only form", w.Code)
	}
	if w := call("POST", "test-only-password", "https://other.test", nil); w.Code != 403 {
		t.Fatal("cross-site post", w.Code)
	}
	w = call("POST", "test-only-password", "https://example.test", nil)
	cookies := w.Result().Cookies()
	if w.Code != 303 || w.Header().Get("Location") != "./" || len(cookies) != 1 {
		t.Fatal("login", w.Code)
	}
	c := cookies[0]
	if !c.Secure || !c.HttpOnly || c.SameSite != http.SameSiteStrictMode || c.Path != "/ai-demo/admin/" {
		t.Fatal("unsafe cookie settings")
	}
	tampered := *c
	tampered.Value += "a"
	if w := call("GET", "", "", &tampered); strings.Contains(w.Body.String(), "polyline") {
		t.Fatal("tampered cookie accepted")
	}
	w = call("GET", "", "", c)
	if w.Code != 200 || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal(w.Code)
	}
	body := w.Body.String()
	for _, needle := range []string{`points="48,144 324,184 600,104"`, `今日成功<strong>2</strong>`, `所选区间（3 天）<strong>3</strong>`, `chart-pop`, `学校/智能填表`, `学校/数学判卷`, `学校/批改作文`, `name="from"`, `name="to"`} {
		if !strings.Contains(body, needle) {
			t.Errorf("missing %s", needle)
		}
	}
	if strings.Contains(body, "每日明细") {
		t.Errorf("daily breakdown table should be removed")
	}
	if strings.Contains(body, "ZgotmplZ") {
		t.Errorf("template emitted unsafe CSS marker ZgotmplZ")
	}
	// Verify date range filter narrows the chart and total.
	todayStr := now.In(time.FixedZone("Asia/Shanghai", 8*60*60)).Format(time.DateOnly)
	rangeReq := httptest.NewRequest("GET", "https://example.test/ai-demo/admin/?tab=usage&from="+todayStr+"&to="+todayStr, nil)
	rangeReq.AddCookie(c)
	rw := httptest.NewRecorder()
	h.ServeHTTP(rw, rangeReq)
	if rw.Code != 200 || !strings.Contains(rw.Body.String(), "所选区间（1 天）<strong>2</strong>") {
		t.Fatalf("date range filter failed: code=%d", rw.Code)
	}
	if !strings.Contains(w.Body.String(), `value="logout"`) {
		t.Fatal("logout button missing")
	}
	r := httptest.NewRequest("POST", "https://example.test/ai-demo/admin/", strings.NewReader("action=logout"))
	r.Header.Set("Origin", "https://example.test")
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.AddCookie(c)
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	cleared := w.Result().Cookies()
	if w.Code != 303 || len(cleared) != 1 || cleared[0].MaxAge != -1 || cleared[0].Path != c.Path {
		t.Fatal("logout did not clear cookie", w.Code)
	}
	if w := call("GET", "", "", c); strings.Contains(w.Body.String(), "polyline") {
		t.Fatal("logged-out session still accepted")
	}
	for i := 0; i < 8; i++ {
		if w := call("POST", "wrong", "https://example.test", nil); w.Code != 401 {
			t.Fatalf("wrong attempt %d: %d", i, w.Code)
		}
	}
	if w := call("POST", "wrong", "https://example.test", nil); w.Code != 429 {
		t.Fatal("not throttled", w.Code)
	}
}

func TestUsageAdminVisitsTab(t *testing.T) {
	now := time.Now()
	db, err := modelusage.Open(t.TempDir(), now)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := modelusage.RecordVisit(db, now, "203.0.113.10", "/ai-demo/fde/ai-team-transformation/"); err != nil {
		t.Fatal(err)
	}
	if err := modelusage.RecordVisit(db, now, "203.0.113.10", "/ai-demo/fde/auto-video-editing/"); err != nil {
		t.Fatal(err)
	}
	if err := modelusage.RecordVisit(db, now.AddDate(0, 0, -1), "198.51.100.7", "/ai-demo/trade/quotation/"); err != nil {
		t.Fatal(err)
	}
	h := newUsageAdmin(db, "liverpool")
	login := httptest.NewRequest("POST", "https://example.test/ai-demo/admin/", strings.NewReader("password=liverpool"))
	login.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	login.Header.Set("Origin", "https://example.test")
	lw := httptest.NewRecorder()
	h.ServeHTTP(lw, login)
	if lw.Code != 303 || len(lw.Result().Cookies()) != 1 {
		t.Fatalf("login failed: %d", lw.Code)
	}
	c := lw.Result().Cookies()[0]
	req := httptest.NewRequest("GET", "https://example.test/ai-demo/admin/?tab=visits", nil)
	req.AddCookie(c)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Fatalf("visits tab status: %d", w.Code)
	}
	body := w.Body.String()
	for _, needle := range []string{"页面访问统计", "203.0.113.10", "198.51.100.7", `href="/ai-demo/cases/auto-video-editing/"`, "FDE/智能自动视频剪辑与自建云渲染", "FDE/AI 时代研发团队流程与协作改造", "外贸/报价准备与审批", "page-pop", "今日访问<strong>2</strong>", "近 30 天访问<strong>3</strong>", "近 30 天独立 IP<strong>2</strong>"} {
		if !strings.Contains(body, needle) {
			t.Errorf("missing %q in visits tab", needle)
		}
	}
	if strings.Contains(body, `class="page-trigger" tabindex="0" title=`) {
		t.Errorf("page-trigger should not have native title tooltip")
	}
}

func TestIsIgnoredVisitPath(t *testing.T) {
	for _, p := range []string{"", "/", "/ai-demo", "/ai-demo/", "/ai-demo/index.html", "/ai-demo/#fde", "/ai-demo/#fde-pricing", "/ai-demo/#school", "/ai-demo/#trade", "/ai-demo/#accounting", "/ai-demo/#production", "/ai-demo/#tools", "/ai-demo/?from=1"} {
		if !isIgnoredVisitPath(p) {
			t.Errorf("expected %q to be ignored", p)
		}
	}
	for _, p := range []string{"/ai-demo/fde/auto-video-editing/", "/ai-demo/trade/quotation/", "/ai-demo/school/lesson-plan.html"} {
		if isIgnoredVisitPath(p) {
			t.Errorf("expected %q NOT to be ignored", p)
		}
	}
}
