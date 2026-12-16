package main

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/liangzh77/go-sites/cmd/college/citation-check/testfixture"
	"github.com/liangzh77/go-sites/internal/collegehub"
	"github.com/liangzh77/go-sites/internal/collegehub/hubtest"
	"github.com/liangzh77/go-sites/internal/modelusage"
)

func TestCitationEndToEndAPIQuotaUsageOriginAndSubpage(t *testing.T) {
	academic := testfixture.NewAcademicServer(t, nil)
	for _, source := range []string{"crossref", "openalex", "doi", "arxiv", "pubmed", "europepmc", "wanfang", "baidu"} {
		t.Setenv("CITATION_"+strings.ToUpper(source)+"_BASE", academic.URL+"/"+source)
	}
	for _, key := range []string{"WFDATA_APP_KEY", "OPENALEX_API_KEY", "BAIDU_QIANFAN_API_KEY"} {
		t.Setenv(key, "")
	}

	var modelCalls atomic.Int32
	var lastPrompt string
	fakeAI := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		modelCalls.Add(1)
		var req struct {
			Messages []struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		if len(req.Messages) > 1 {
			lastPrompt = req.Messages[1].Content
		}
		w.Header().Set("Content-Type", "application/json")

		reply := "```json\n" + `{
			"totalDetected": 3,
			"items": [
				{
					"id": "1", "marker": "[1]",
					"rawCitation": "Vaswani A, Shazeer N. Attention is all you need. NeurIPS, 2017.",
					"title": "Attention is all you need",
					"authors": ["Vaswani A", "Shazeer N"],
					"year": 2017, "venue": "NeurIPS",
					"lang": "en", "docType": "conference"
				},
				{
					"id": "2", "marker": "[2]",
					"rawCitation": "Li M, Wang Y. Generative AI and college writing: a multi-campus study. Nat Hum Behav, 2023. DOI:10.1038/nature14539",
					"title": "Generative AI and college writing: a multi-campus study",
					"authors": ["Li M", "Wang Y"],
					"year": 2023, "venue": "Nat Hum Behav",
					"doi": "10.1038/nature14539",
					"lang": "en", "docType": "journal"
				},
				{
					"id": "3", "marker": "[3]",
					"rawCitation": "王雪梅, 陈丽. 生成式人工智能融入高校教学的实践路径[J]. 现代教育技术, 2022, 32(5): 88-95.",
					"title": "生成式人工智能融入高校教学的实践路径",
					"authors": ["王雪梅", "陈丽"],
					"year": 2022, "venue": "现代教育技术",
					"lang": "zh", "docType": "journal"
				}
			]
		}` + "\n```"
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []any{map[string]any{"message": map[string]any{"content": reply}}},
		})
	}))
	defer fakeAI.Close()

	usageDB, err := modelusage.Open(t.TempDir(), time.Now())
	if err != nil {
		t.Fatalf("open modelusage: %v", err)
	}
	defer usageDB.Close()

	var fillRecorded atomic.Int32
	ai := &aiClient{
		apiKey:        "test-key",
		endpoint:      fakeAI.URL,
		model:         "fake-citation-model",
		http:          fakeAI.Client(),
		recordSuccess: func() { fillRecorded.Add(1) },
	}
	svc := newTestService(t, ai)
	svc.dailyLimit = 2
	svc.usageDB = usageDB

	// 1. Subdirectory static page 200 OK & trailing slash redirect
	pageRec := do(t, svc, httptest.NewRequest(http.MethodGet, defaultBasePath+"/cases/citation-check/", nil))
	if pageRec.Code != http.StatusOK || !strings.Contains(pageRec.Body.String(), "论文引用假文献核查") {
		t.Fatalf("subpage status = %d", pageRec.Code)
	}
	redirRec := do(t, svc, httptest.NewRequest(http.MethodGet, defaultBasePath+"/cases/citation-check", nil))
	if redirRec.Code != http.StatusMovedPermanently || redirRec.Header().Get("Location") != defaultBasePath+"/cases/citation-check/" {
		t.Fatalf("subpage redirect = %d loc=%q", redirRec.Code, redirRec.Header().Get("Location"))
	}

	// 2. Origin 403 rejection
	badOrigin := httptest.NewRequest(http.MethodPost, defaultBasePath+"/api/citation-check",
		strings.NewReader(`{"text":"hello","consent":true}`))
	badOrigin.Header.Set("Content-Type", "application/json")
	badOrigin.Header.Set("Origin", "https://evil.example")
	rec := do(t, svc, badOrigin)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("cross-origin status = %d, want 403", rec.Code)
	}

	// 3. Consent required (400)
	noConsent := httptest.NewRequest(http.MethodPost, defaultBasePath+"/api/citation-check",
		strings.NewReader(`{"text":"hello","consent":false}`))
	noConsent.Header.Set("Content-Type", "application/json")
	rec = do(t, svc, noConsent)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("missing consent status = %d, want 400", rec.Code)
	}

	// 4. Full end-to-end bibliographic check (Stage 1 + Stage 2 only; no Stage 3 model call,
	//    and oversized preceding paper body is sliced away before hitting the model).
	oversizedPaper := "目录\n五、参考文献\t23\n" + strings.Repeat("这是很长的论文正文段落，不应发给大模型浪费时间。", 600) +
		"\n五、参考文献\n[1] Vaswani A, Shazeer N. Attention is all you need. NeurIPS, 2017.\n\n致谢\n感谢各位老师。"
	bodyPayload, _ := json.Marshal(map[string]any{"text": oversizedPaper, "consent": true})
	req := httptest.NewRequest(http.MethodPost, defaultBasePath+"/api/citation-check",
		bytes.NewReader(bodyPayload))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "http://example.com")
	req.Host = "example.com"
	rec = do(t, svc, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("citation check status = %d: %s", rec.Code, rec.Body.String())
	}
	if modelCalls.Load() != 1 {
		t.Fatalf("expected exactly 1 model call (bibliographic extraction only), got %d", modelCalls.Load())
	}
	if strings.Contains(lastPrompt, "这是很长的论文正文段落") || strings.Contains(lastPrompt, "感谢各位老师") {
		t.Fatalf("expected sliceReferenceSection to strip body and acknowledgements, got prompt: %s", lastPrompt)
	}
	out := decodeBody(t, rec)
	if _, hasBodyField := out["hasBodyText"]; hasBodyField {
		t.Fatalf("hasBodyText should no longer be emitted: %+v", out)
	}
	summary := out["summary"].(map[string]any)
	if _, hasClaimField := summary["claimSuspect"]; hasClaimField {
		t.Fatalf("claimSuspect should no longer be emitted: %+v", summary)
	}
	if summary["total"] != float64(3) || summary["verified"] != float64(1) || summary["highRisk"] != float64(1) || summary["manualCheck"] != float64(1) {
		t.Fatalf("unexpected summary = %+v", summary)
	}
	draft, _ := out["feedbackDraft"].(string)
	for _, banned := range []string{"学术不端", "作弊", "造假", "实锤", "剽窃"} {
		if strings.Contains(draft, banned) {
			t.Errorf("feedbackDraft contains banned accusation word %q", banned)
		}
	}

	// Verify modelusage recorded exactly 1 time for "高校/论文引用假文献核查", and 0 times for fill callback!
	if fillRecorded.Load() != 0 {
		t.Fatalf("fill recordSuccess was called %d times, want 0", fillRecorded.Load())
	}
	todayCount, err := modelusage.TodayCount(context.Background(), usageDB, time.Now())
	if err != nil || todayCount != 1 {
		t.Fatalf("modelusage todayCount = %d (err=%v), want 1 (even though Stage 1 & 3 both called AI)", todayCount, err)
	}
	days, err := modelusage.DaysRange(context.Background(), usageDB, time.Now(), time.Now())
	if err != nil || len(days) != 1 || len(days[0].Sources) != 1 || days[0].Sources[0].Source != citationUsageSource || days[0].Sources[0].Count != 1 {
		t.Fatalf("unexpected usage sources: %+v", days)
	}

	// Verify usage_admin resolvePage mapping (both canonical /cases/ and legacy /college/)
	if href, title := resolvePage("/ai-demo/cases/citation-check/"); href != "/ai-demo/cases/citation-check/" || title != citationUsageSource {
		t.Fatalf("resolvePage canonical = (%q, %q)", href, title)
	}
	if href, title := resolvePage("/ai-demo/college/citation-check/"); href != "/ai-demo/cases/citation-check/" || title != citationUsageSource {
		t.Fatalf("resolvePage legacy = (%q, %q)", href, title)
	}

	// 5. Multipart .docx upload test (consumes 2nd quota slot)
	docxBytes := testfixture.BuildDocx(t, map[string]string{
		"word/document.xml": `<?xml version="1.0"?><w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body><w:p><w:r><w:t>[1] Vaswani A. Attention is all you need. 2017.</w:t></w:r></w:p></w:body></w:document>`,
	})
	var mbuf bytes.Buffer
	mw := multipart.NewWriter(&mbuf)
	_ = mw.WriteField("consent", "yes")
	part, _ := mw.CreateFormFile("file", "paper.docx")
	_, _ = part.Write(docxBytes)
	mw.Close()
	mreq := httptest.NewRequest(http.MethodPost, defaultBasePath+"/api/citation-check", &mbuf)
	mreq.Header.Set("Content-Type", mw.FormDataContentType())
	mrec := do(t, svc, mreq)
	if mrec.Code != http.StatusOK {
		t.Fatalf("docx upload status = %d: %s", mrec.Code, mrec.Body.String())
	}

	// 6. Quota exhausted (dailyLimit=2, now used=2) -> 429 QUOTA_EXCEEDED
	qreq := httptest.NewRequest(http.MethodPost, defaultBasePath+"/api/citation-check",
		strings.NewReader(`{"text":"再来一次","consent":true}`))
	qreq.Header.Set("Content-Type", "application/json")
	qrec := do(t, svc, qreq)
	if qrec.Code != http.StatusTooManyRequests {
		t.Fatalf("quota exceeded status = %d, want 429", qrec.Code)
	}
	if decodeBody(t, qrec)["code"] != "QUOTA_EXCEEDED" {
		t.Fatalf("expected QUOTA_EXCEEDED: %s", qrec.Body.String())
	}
}

func TestCitationQuotaRefundOnModelFailure(t *testing.T) {
	failAI := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte(`{"error":{"message":"upstream down"}}`))
	}))
	defer failAI.Close()

	svc := newTestService(t, &aiClient{apiKey: "k", endpoint: failAI.URL, model: "m", http: failAI.Client()})
	svc.dailyLimit = 1

	req := httptest.NewRequest(http.MethodPost, defaultBasePath+"/api/citation-check",
		strings.NewReader(`{"text":"[1] Test paper 2024","consent":true}`))
	req.Header.Set("Content-Type", "application/json")
	rec := do(t, svc, req)
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, want 502", rec.Code)
	}

	q, err := svc.st.quota(svc.clock(), svc.dailyLimit)
	if err != nil {
		t.Fatal(err)
	}
	if q.Used != 0 || q.Remaining != 1 {
		t.Fatalf("quota should be refunded on AI failure, got %+v", q)
	}
}

func TestCitationRateLimitAndBusyConcurrency(t *testing.T) {
	t.Run("per-IP rate limit trusts X-Real-IP only from loopback", func(t *testing.T) {
		svc := newTestService(t, &aiClient{apiKey: "k", endpoint: "http://127.0.0.1:1", model: "m", http: http.DefaultClient})
		now := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
		svc.now = func() time.Time { return now }

		for i := 0; i < citationRateLimitPerMin; i++ {
			req := httptest.NewRequest(http.MethodPost, defaultBasePath+"/api/citation-check",
				strings.NewReader(`{"text":"","consent":false}`))
			req.RemoteAddr = "127.0.0.1:54321"
			req.Header.Set("X-Real-IP", "203.0.113.55")
			req.Header.Set("Content-Type", "application/json")
			rec := do(t, svc, req)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("attempt %d: status = %d, want 400 (before rate limit)", i+1, rec.Code)
			}
		}
		// 6th attempt from same X-Real-IP via loopback -> 429 RATE_LIMITED
		req6 := httptest.NewRequest(http.MethodPost, defaultBasePath+"/api/citation-check",
			strings.NewReader(`{"text":"hello","consent":true}`))
		req6.RemoteAddr = "127.0.0.1:54321"
		req6.Header.Set("X-Real-IP", "203.0.113.55")
		req6.Header.Set("Content-Type", "application/json")
		rec6 := do(t, svc, req6)
		if rec6.Code != http.StatusTooManyRequests || decodeBody(t, rec6)["code"] != "RATE_LIMITED" {
			t.Fatalf("6th attempt = %d %s, want 429 RATE_LIMITED", rec6.Code, rec6.Body.String())
		}
	})

	t.Run("concurrency semaphore returns 429 BUSY when full", func(t *testing.T) {
		svc := newTestService(t, &aiClient{apiKey: "k", endpoint: "http://127.0.0.1:1", model: "m", http: http.DefaultClient})
		svc.initCitationRuntime()
		// Fill both concurrency slots.
		svc.citationSem <- struct{}{}
		svc.citationSem <- struct{}{}
		defer func() {
			<-svc.citationSem
			<-svc.citationSem
		}()

		req := httptest.NewRequest(http.MethodPost, defaultBasePath+"/api/citation-check",
			strings.NewReader(`{"text":"[1] Some citation","consent":true}`))
		req.Header.Set("Content-Type", "application/json")
		rec := do(t, svc, req)
		if rec.Code != http.StatusTooManyRequests || decodeBody(t, rec)["code"] != "BUSY" {
			t.Fatalf("busy status = %d %s, want 429 BUSY", rec.Code, rec.Body.String())
		}
	})
}

func TestSSEWriterFrames(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/citation-check", nil)
	req.Header.Set("Accept", "text/event-stream")
	s := newSSEWriter(rec, req)
	if s == nil {
		t.Fatal("expected an SSE writer for text/event-stream")
	}
	s.send(map[string]any{"type": "meta", "checking": 2})
	s.send(map[string]any{"type": "item", "index": 0})
	s.close()

	body := rec.Body.String()
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "text/event-stream") {
		t.Fatalf("content-type = %q", ct)
	}
	if strings.Count(body, "data: ") < 3 {
		t.Fatalf("expected 3 frames, got %q", body)
	}
	if !strings.Contains(body, `"type":"meta"`) || !strings.Contains(body, `"type":"end"`) {
		t.Fatalf("missing expected frames: %q", body)
	}

	// Requests that do not ask for a stream keep the JSON behaviour.
	plainReq := httptest.NewRequest(http.MethodPost, "/api/citation-check", nil)
	if got := newSSEWriter(httptest.NewRecorder(), plainReq); got != nil {
		t.Fatal("non-streaming request should not get an SSE writer")
	}
}

func TestCitationUnifiedBillingAndZeroCitationRefund(t *testing.T) {
	academic := testfixture.NewAcademicServer(t, nil)
	for _, source := range []string{"crossref", "openalex", "doi", "arxiv", "pubmed", "europepmc", "wanfang", "baidu"} {
		t.Setenv("CITATION_"+strings.ToUpper(source)+"_BASE", academic.URL+"/"+source)
	}
	for _, key := range []string{"WFDATA_APP_KEY", "OPENALEX_API_KEY", "BAIDU_QIANFAN_API_KEY"} {
		t.Setenv(key, "")
	}

	var returnZero atomic.Bool
	fakeAI := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		reply := `{"totalDetected":0,"items":[]}`
		if !returnZero.Load() {
			reply = `{"totalDetected":1,"items":[{"id":"1","marker":"[1]","rawCitation":"Vaswani A. Attention is all you need. NeurIPS, 2017.","title":"Attention is all you need","authors":["Vaswani A"],"year":2017,"venue":"NeurIPS","lang":"en","docType":"conference"}]}`
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []any{map[string]any{"message": map[string]any{"content": reply}}},
		})
	}))
	defer fakeAI.Close()

	th := hubtest.New(t)
	uid, _, cookies := th.CreateUserAndSession(t, "cituser@univ.edu", "eeee5555eeee5555", 0) // 300 credits

	svc := newTestService(t, &aiClient{apiKey: "k", endpoint: fakeAI.URL, model: "m", http: fakeAI.Client()})
	svc.dailyLimit = 10
	svc.hub = th.NewClient(collegehub.AppCitationCheck)

	// 1. Anonymous submit -> 401 AUTH_REQUIRED
	anonReq := httptest.NewRequest(http.MethodPost, defaultBasePath+"/api/citation-check",
		strings.NewReader(`{"text":"[1] Vaswani 2017","consent":true}`))
	anonReq.Header.Set("Content-Type", "application/json")
	anonRec := do(t, svc, anonReq)
	if anonRec.Code != http.StatusUnauthorized || decodeBody(t, anonRec)["code"] != collegehub.ErrCodeAuthRequired {
		t.Fatalf("expected 401 AUTH_REQUIRED, got %d %s", anonRec.Code, anonRec.Body.String())
	}

	// 2. Logged-in check with 0 extracted citations -> 200 OK AND full refund (balance stays 300!)
	returnZero.Store(true)
	zeroReq := httptest.NewRequest(http.MethodPost, defaultBasePath+"/api/citation-check",
		strings.NewReader(`{"text":"这里没有任何参考文献","consent":true}`))
	zeroReq.Header.Set("Content-Type", "application/json")
	for _, c := range cookies {
		zeroReq.AddCookie(c)
	}
	zeroRec := do(t, svc, zeroReq)
	if zeroRec.Code != http.StatusOK {
		t.Fatalf("zero citation check status=%d body=%s", zeroRec.Code, zeroRec.Body.String())
	}
	bal, _ := th.Store.GetBalance(context.Background(), uid)
	if bal.Available != 300 || bal.Frozen != 0 {
		t.Fatalf("expected full refund (300/0) on 0 extracted citations, got %+v", bal)
	}

	// 3. Logged-in successful check -> deducts 3 credits (balance becomes 27) and returns updated credits!
	returnZero.Store(false)
	okReq := httptest.NewRequest(http.MethodPost, defaultBasePath+"/api/citation-check",
		strings.NewReader(`{"text":"[1] Vaswani A. Attention is all you need. NeurIPS, 2017.","consent":true}`))
	okReq.Header.Set("Content-Type", "application/json")
	for _, c := range cookies {
		okReq.AddCookie(c)
	}
	okRec := do(t, svc, okReq)
	if okRec.Code != http.StatusOK {
		t.Fatalf("valid citation check status=%d body=%s", okRec.Code, okRec.Body.String())
	}
	bal, _ = th.Store.GetBalance(context.Background(), uid)
	if bal.Available != 270 || bal.TotalSpent != 30 {
		t.Fatalf("expected 270 available / 30 spent after check, got %+v", bal)
	}
	out := decodeBody(t, okRec)
	credObj, _ := out["credits"].(map[string]any)
	if int(credObj["available"].(float64)) != 270 {
		t.Fatalf("expected credits.available=270 in response, got %+v", out["credits"])
	}
}
