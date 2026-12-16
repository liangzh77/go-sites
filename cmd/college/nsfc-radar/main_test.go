package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/liangzh77/go-sites/internal/collegehub"
	"github.com/liangzh77/go-sites/internal/collegehub/hubtest"
)

func TestDecodeGrantID(t *testing.T) {
	cases := []struct {
		id       string
		deptCode string
		year     int
		estWan   float64
	}{
		{"62601001", "F", 2026, 30},
		{"82660089", "H", 2026, 32},
		{"72673058", "G", 2026, 42},
		{"52675605", "E", 2026, 50},
		{"U26A2031", "T", 2026, 260},
	}
	for _, tc := range cases {
		dec := DecodeGrantID(tc.id)
		if !dec.Valid {
			t.Fatalf("expected %s valid, got err: %s", tc.id, dec.ErrorMessage)
		}
		if dec.DeptCode != tc.deptCode || dec.ApprovalYear != tc.year || dec.EstimatedWan != tc.estWan {
			t.Fatalf("DecodeGrantID(%s) = dept:%s year:%d wan:%.0f, want dept:%s year:%d wan:%.0f",
				tc.id, dec.DeptCode, dec.ApprovalYear, dec.EstimatedWan, tc.deptCode, tc.year, tc.estWan)
		}
		if len(dec.Segments) != 4 {
			t.Fatalf("expected 4 segments for %s, got %d", tc.id, len(dec.Segments))
		}
	}

	invalid := DecodeGrantID("abc")
	if invalid.Valid {
		t.Fatal("expected invalid grant ID to return Valid=false")
	}
}

func TestStoreSeedAndRadarSearch(t *testing.T) {
	dbFile := filepath.Join(t.TempDir(), "test.db")
	st, err := OpenStore(dbFile)
	if err != nil {
		t.Fatalf("OpenStore: %v", err)
	}
	defer st.Close()

	ctx := context.Background()
	if err := st.SeedFromGzipJSON(ctx, embeddedSeedGZ); err != nil {
		t.Fatalf("SeedFromGzipJSON: %v", err)
	}

	ov, err := st.GetOverview(ctx)
	if err != nil {
		t.Fatalf("GetOverview: %v", err)
	}
	if ov.PublicCount < 200 || ov.PaperGrantCount < 600 || ov.GuidelineCount < 80 || ov.BenchmarkCount < 900 {
		t.Fatalf("unexpected seeded counts: %+v", ov)
	}

	// Test pagination (layer + offset + limit)
	page1, err := st.QueryRadar(ctx, RadarQuery{Layer: "l2", Offset: 0, Limit: 5})
	if err != nil {
		t.Fatalf("QueryRadar page1: %v", err)
	}
	page2, err := st.QueryRadar(ctx, RadarQuery{Layer: "l2", Offset: 5, Limit: 5})
	if err != nil {
		t.Fatalf("QueryRadar page2: %v", err)
	}
	if len(page1.PaperGrants) != 5 || len(page2.PaperGrants) != 5 || page1.PaperGrants[0].GrantID == page2.PaperGrants[0].GrantID {
		t.Fatalf("pagination failed: p1[0]=%s p2[0]=%s", page1.PaperGrants[0].GrantID, page2.PaperGrants[0].GrantID)
	}

	// Test bilingual search: Chinese query "大模型" should match BOTH Chinese public_projects/guidelines AND English LLM/LMM paper_grants!
	res, err := st.QueryRadar(ctx, RadarQuery{Q: "大模型"})
	if err != nil {
		t.Fatalf("QueryRadar(大模型): %v", err)
	}
	if res.Analytics.PublicHits == 0 {
		t.Fatal("expected Chinese publicProjects hits for 大模型")
	}
	if res.Analytics.PaperGrantHits == 0 {
		t.Fatal("expected bilingual paperGrants hits (LLM/LMM/Foundation Model) for 大模型")
	}
	if len(res.Analytics.DeptDistribution) == 0 {
		t.Fatal("expected non-empty department distribution")
	}

	// Test HTTP endpoints
	srv, err := NewServer(st, nil, embeddedWebFS)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("/healthz status = %d", rec.Code)
	}

	recDec := httptest.NewRecorder()
	srv.ServeHTTP(recDec, httptest.NewRequest(http.MethodGet, "/api/decode-grant?id=62601001", nil))
	if recDec.Code != http.StatusOK {
		t.Fatalf("/api/decode-grant status = %d", recDec.Code)
	}
	var decPayload struct {
		Decoded     DecodedGrant `json:"decoded"`
		PaperGrants []PaperGrant `json:"paperGrants"`
	}
	if err := json.Unmarshal(recDec.Body.Bytes(), &decPayload); err != nil {
		t.Fatalf("unmarshal decode-grant: %v", err)
	}
	if !decPayload.Decoded.Valid || len(decPayload.PaperGrants) == 0 {
		t.Fatalf("expected 62601001 to match seeded Shanghai Jiao Tong paper grant, got %+v", decPayload)
	}
}

func TestNSFCRadarUnifiedBillingAnd30MinPass(t *testing.T) {
	dbFile := filepath.Join(t.TempDir(), "nsfc_billing.db")
	st, err := OpenStore(dbFile)
	if err != nil {
		t.Fatalf("OpenStore: %v", err)
	}
	defer st.Close()
	if err := st.SeedFromGzipJSON(context.Background(), embeddedSeedGZ); err != nil {
		t.Fatalf("SeedFromGzipJSON: %v", err)
	}

	th := hubtest.New(t)
	uid, _, cookies := th.CreateUserAndSession(t, "nsfc@univ.edu", "ffff6666ffff6666", 0) // 300 credits

	now := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
	srv, err := NewServer(st, nil, embeddedWebFS, th.NewClient(collegehub.AppNSFCRadar))
	if err != nil {
		t.Fatal(err)
	}
	srv.nowFunc = func() time.Time { return now }

	doReq := func(url string, withCookies bool) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, url, nil)
		if withCookies {
			for _, c := range cookies {
				req.AddCookie(c)
			}
		}
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		return rec
	}

	// 1. /api/overview is public without login
	if rec := doReq("/api/overview", false); rec.Code != http.StatusOK {
		t.Fatalf("expected /api/overview 200 anonymously, got %d", rec.Code)
	}

	// 2. New visitors first bind a device via /api/me. Decoding is public.
	if rec := doReq("/api/radar?q=大模型", false); rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "DEVICE_REQUIRED") {
		t.Fatalf("expected device handshake, got %d", rec.Code)
	}
	if rec := doReq("/api/decode-grant?id=62601001", false); rec.Code != http.StatusOK {
		t.Fatalf("expected public decoding, got %d", rec.Code)
	}

	checkPass := func(query string, want int64) {
		t.Helper()
		rec := doReq("/api/radar/pass?"+query, true)
		var body map[string]int64
		if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &body) != nil || body["freeUntil"] != want {
			t.Fatalf("pass lookup %q want %d, got %d %s", query, want, rec.Code, rec.Body)
		}
	}
	checkPass("q=大模型", 0)
	// 3. First search for q=大模型 charges 10 credits (300 -> 290)
	rec1 := doReq("/api/radar?q=%E5%A4%A7%E6%A8%A1%E5%9E%8B&offset=0&limit=10", true)
	if rec1.Code != http.StatusOK {
		t.Fatalf("first radar search status=%d body=%s", rec1.Code, rec1.Body.String())
	}
	expiry := now.Add(30 * time.Minute).Unix()
	var receipt struct {
		Charged        bool  `json:"charged"`
		ChargedCredits int   `json:"chargedCredits"`
		FreeUntil      int64 `json:"freeUntil"`
	}
	if err := json.Unmarshal(rec1.Body.Bytes(), &receipt); err != nil || !receipt.Charged || receipt.ChargedCredits != 10 || receipt.FreeUntil != expiry {
		t.Fatalf("unexpected initial receipt: %+v, %v", receipt, err)
	}
	checkPass("q=大模型", expiry)
	checkPass("q=大模型&min_amount=36", expiry)
	bal, _ := th.Store.GetBalance(context.Background(), uid)
	if bal.Available != 290 {
		t.Fatalf("expected 290 after first radar search, got %+v", bal)
	}

	// 4. Pagination (offset/limit/layer change) and refresh within 30 min -> 0 credits (stays 290!)
	now = now.Add(10 * time.Minute)
	for _, u := range []string{
		"/api/radar?q=大模型&free_only=1",
		"/api/radar?q=大模型&dept=F",
		"/api/radar?q=大模型&dept=C&year=2026&category=youth&min_amount=36&max_amount=80&free_only=1",
		"/api/radar?q=%E5%A4%A7%E6%A8%A1%E5%9E%8B&offset=10&limit=10",
		"/api/radar?q=%E5%A4%A7%E6%A8%A1%E5%9E%8B&layer=l2&offset=20&limit=60",
		"/api/radar?q=%E5%A4%A7%E6%A8%A1%E5%9E%8B&dept=all&year=all",
	} {
		rec := doReq(u, true)
		if rec.Code != http.StatusOK {
			t.Fatalf("pass request %s failed: %d", u, rec.Code)
		}
		var body map[string]any
		_ = json.Unmarshal(rec.Body.Bytes(), &body)
		if body["charged"] != false || body["chargedCredits"] != float64(0) || body["freeUntil"] != float64(expiry) {
			t.Fatalf("expected free repeat without extending the pass: %s", u)
		}
	}
	bal, _ = th.Store.GetBalance(context.Background(), uid)
	if bal.Available != 290 {
		t.Fatalf("expected balance still 290 after pagination/refresh within 30m, got %+v", bal)
	}

	// 5. Different query condition charges 10 credits (290 -> 280)
	if rec := doReq("/api/radar?q=%E8%84%91%E6%9C%BA%E6%8E%A5%E5%8F%A3", true); rec.Code != http.StatusOK {
		t.Fatalf("second distinct query failed: %d", rec.Code)
	}
	bal, _ = th.Store.GetBalance(context.Background(), uid)
	if bal.Available != 280 {
		t.Fatalf("expected 280 after distinct query, got %+v", bal)
	}

	// 6. At expiry a free-only click cannot spend credits. An explicit new search can.
	now = time.Unix(expiry, 0)
	checkPass("q=大模型", 0)
	if rec := doReq("/api/radar?q=大模型&free_only=1", true); rec.Code != http.StatusConflict {
		t.Fatalf("expired free click status=%d", rec.Code)
	}
	bal, _ = th.Store.GetBalance(context.Background(), uid)
	if bal.Available != 280 {
		t.Fatalf("expired free click changed the balance: %+v", bal)
	}
	if rec := doReq("/api/radar?q=%E5%A4%A7%E6%A8%A1%E5%9E%8B", true); rec.Code != http.StatusOK {
		t.Fatalf("post-expiry query failed: %d", rec.Code)
	}
	bal, _ = th.Store.GetBalance(context.Background(), uid)
	if bal.Available != 270 {
		t.Fatalf("expected 270 after 30m pass expiry, got %+v", bal)
	}

	// No grant ID needs a reservation, even on a first lookup or after 30 minutes.
	for _, id := range []string{"bad", "62601001", "82660089", "62601001"} {
		now = now.Add(31 * time.Minute)
		rec := doReq("/api/decode-grant?id="+id, true)
		var body map[string]any
		if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &body) != nil || body["charged"] != false || body["chargedCredits"] != float64(0) {
			t.Fatalf("expected free decoding for %q: %s", id, rec.Body)
		}
	}
	bal, _ = th.Store.GetBalance(context.Background(), uid)
	if bal.Available != 270 || bal.Frozen != 0 {
		t.Fatalf("decoding changed balance: %+v", bal)
	}
	rules, err := th.Store.ListPricingRules(context.Background(), collegehub.AppNSFCRadar)
	if err != nil || len(rules) != 1 || rules[0].ActionType != collegehub.ActionQuery {
		t.Fatalf("only keyword search should be billable: %+v, %v", rules, err)
	}
}

func TestTitleStructuresUseOnlyOriginalWords(t *testing.T) {
	const title = "m7G修饰RNA调控DSB修复的时空编码机制研究"
	stats, n := analyzeTitlePatterns([]titleSample{
		{title, "L1"}, {title, "L4"}, {"甘蔗复杂多倍体基因组学", "L1"},
		{"没有匹配结构的题名", "L4"}, {"[原网页未公开]", "L1"}, {"***的分子机制研究", "L1"}, {"English title", "L4"},
	})
	if n != 3 || len(stats) != 2 {
		t.Fatalf("sample and matched counts: %d, %+v", n, stats)
	}
	for _, stat := range stats {
		raw := stat.Pattern
		for _, part := range stat.Parts {
			raw = strings.Replace(raw, "…", part, 1)
		}
		if raw != stat.Example || stat.Count != 1 || stat.Source != "L1" {
			t.Fatalf("unfaithful example: %+v", stat)
		}
	}
	if strings.Join(stats[0].Parts, "|") != "m7G修饰RNA|DSB修复|时空编码" || stats[1].Pattern != "…基因组学" {
		t.Fatalf("unexpected title structures: %+v", stats)
	}
}

func TestSingleCellAndSpatialOmicsSearch(t *testing.T) {
	groups := ExpandQueryTerms("单细胞与空间多组学")
	for text, want := range map[string]bool{
		"single-cell analysis": true,
		"spatial multiomics":   true,
		"基于空间多组学数据的动态演化模型构建与解析":         true,
		"甘蔗复杂多倍体基因组学":                   false,
		"m7G修饰RNA调控DSB修复的时空编码机制研究":      false,
		"international gene expression": false,
	} {
		if matchLowerTermGroups(strings.ToLower(text), groups) != want {
			t.Errorf("unexpected keyword match for %q", text)
		}
	}
}

func TestRankedSearchAcrossPages(t *testing.T) {
	st, err := OpenStore(filepath.Join(t.TempDir(), "rank.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	ctx := context.Background()
	if err = st.SeedFromGzipJSON(ctx, embeddedSeedGZ); err != nil {
		t.Fatal(err)
	}
	q := RadarQuery{Q: "单细胞与空间多组学", Limit: 200}
	all, err := st.QueryRadar(ctx, q)
	if err != nil {
		t.Fatal(err)
	}
	a := all.Analytics
	if a.PaperDOIs != 107 || a.MultiGrantDOIs != 20 || a.PaperGrantHits != 130 {
		t.Fatalf("expected 130 grants, 107 distinct papers and 20 shared DOIs, got %d, %d and %d", a.PaperGrantHits, a.PaperDOIs, a.MultiGrantDOIs)
	}
	if len(all.PublicProjects) < 2 || all.PublicProjects[0].Relevance.Stars != 5 || all.PublicProjects[1].Relevance.Stars != 3 {
		t.Fatal("expected dual-topic project ahead of spatial-only matches")
	}
	q.Layer = "l2"
	q.Limit = 13
	prev := 5
	var counts [6]int
	for q.Offset = 0; q.Offset < a.PaperGrantHits; q.Offset += q.Limit {
		page, err := st.QueryRadar(ctx, q)
		if err != nil {
			t.Fatal(err)
		}
		if len(page.PaperGrants) != min(q.Limit, a.PaperGrantHits-q.Offset) {
			t.Fatalf("unexpected page length at %d", q.Offset)
		}
		for i, p := range page.PaperGrants {
			if p.GrantID != all.PaperGrants[q.Offset+i].GrantID || p.Relevance == nil || p.Relevance.Stars > prev || p.Relevance.Label == "" {
				t.Fatalf("unstable relevance ordering at %d", q.Offset+i)
			}
			prev = p.Relevance.Stars
			counts[prev]++
		}
	}
	if counts != [6]int{0, 96, 10, 7, 14, 3} {
		t.Fatalf("unexpected rating distribution in audited paper grants: %v", counts)
	}
	none, err := st.QueryRadar(ctx, RadarQuery{Limit: 1})
	if err != nil || none.PaperGrants[0].Relevance != nil {
		t.Fatal("blank search must not inherit stars")
	}
}

func TestTitleRelevance(t *testing.T) {
	for _, tc := range []struct {
		query, title string
		stars        int
	}{
		{"大模型", "大模型推理", 5},
		{"大模型", "Transformer models", 2},
		{"大模型", "仅作者单位匹配", 1},
		{"大模型 智能体", "大模型 agent", 4},
		{"大模型与智能体", "大模型推理", 3},
		{"单细胞与空间多组学", "Single-cell and spatial multi-omics", 5},
		{"单细胞与空间多组学", "Spatial and single-cell multiomics", 5},
		{"单细胞与空间多组学", "Single-cell and spatial transcriptomics", 4},
		{"单细胞与空间多组学", "基于空间多组学数据的研究", 3},
		{"单细胞与空间多组学", "单细胞多组学", 2},
		{"单细胞与空间多组学", "单细胞遗传学", 1},
	} {
		r := newTitleRanker(tc.query, ExpandQueryTerms(tc.query)).rank(tc.title)
		if r.Stars != tc.stars {
			t.Errorf("%q: got %+v, want %d stars", tc.title, r, tc.stars)
		}
	}
}

func TestVisitorSearchSharesDeviceAndSiteBudget(t *testing.T) {
	ctx := context.Background()
	th := hubtest.New(t)
	now := time.Date(2026, 12, 16, 15, 59, 0, 0, time.UTC)
	th.SetClock(func() time.Time { return now })
	st, err := OpenStore(filepath.Join(t.TempDir(), "guest.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	srv, err := NewServer(st, NewSyncer(st), embeddedWebFS, th.NewClient(collegehub.AppNSFCRadar))
	if err != nil {
		t.Fatal(err)
	}
	srv.nowFunc = func() time.Time { return now }
	if err := th.Store.SetDailyTrialLimit(ctx, 10); err != nil {
		t.Fatal(err)
	}
	fp := "a1bfd24e7d8ac4ff"
	var cookies []*http.Cookie
	request := func(path string, status int) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest("GET", path, nil)
		r.Header.Set("X-Device-FP", fp)
		for _, cookie := range cookies {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		srv.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatalf("%s: got %d want %d %s", path, w.Code, status, w.Body.String())
		}
		return w
	}
	cookies = request("/api/me", 200).Result().Cookies()
	request("/api/radar/pass?q=one", 200)
	request("/api/radar?q=one&free_only=1", 409)
	req := request("/api/radar?q=one&guest_only=1", 200)
	var out struct {
		Guest collegehub.GuestRadarResult `json:"guest"`
	}
	if err := json.Unmarshal(req.Body.Bytes(), &out); err != nil || out.Guest.Used != 10 || out.Guest.Remaining != 290 {
		t.Fatal(out, err)
	}
	request("/api/radar?q=one&dept=C&free_only=1", 200)
	request("/api/radar?q=one&layer=l2&offset=20&free_only=1", 200)
	request("/api/decode-grant?id=62601001", 200)
	if !strings.Contains(request("/api/radar?q=two", 429).Body.String(), collegehub.ErrCodeTrialLimit) {
		t.Fatal("missing limit message")
	}
	u, err := th.Store.DailyTrialUsage(ctx)
	if err != nil || u.Used != 10 || u.GuestUsed != 10 || u.Remaining != 0 {
		t.Fatal(u, err)
	}
	// A different device still gets all 300 points but cannot use them yet.
	_, _, other := th.CreateUserAndSession(t, "other@test.edu", "fecdb1234567", 0)
	guestCookies := cookies
	cookies = other
	request("/api/radar?q=other", 429)
	cookies = guestCookies
	now = now.Add(time.Minute)
	request("/api/radar?q=one&free_only=1", 200)
	request("/api/radar?q=two", 200)
	// Registration can use the matching fingerprint even on a fresh session.
	uid, _, userCookies := th.CreateUserAndSession(t, "guest@test.edu", fp, 0)
	b, err := th.Store.GetBalance(ctx, uid)
	if err != nil || b.Available != 280 || b.TrialLimited != 280 {
		t.Fatal(b, err)
	}
	request("/api/radar?q=three", 401)
	cookies = append(guestCookies, userCookies[0])
	request("/api/radar?q=two&free_only=1", 200)
	request("/api/radar?q=three&guest_only=1", 409)
	request("/api/radar?q=three", 429)
	now = now.Add(24 * time.Hour)
	request("/api/radar?q=three", 200)
	u, err = th.Store.DailyTrialUsage(ctx)
	if err != nil || u.Used != 10 || u.GuestUsed != 0 || u.Remaining != 0 {
		t.Fatal(u, err)
	}
}
