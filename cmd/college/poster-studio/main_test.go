package main

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/liangzh77/go-sites/internal/collegehub"
	"github.com/liangzh77/go-sites/internal/collegehub/hubtest"
)

func newTestPosterEnv(t *testing.T) (*Server, *Store, *Coordinator, Config) {
	t.Helper()
	tmp := t.TempDir()
	cfg := Config{
		Mode:          "server",
		Production:    false,
		SharedDir:     tmp,
		DBPath:        filepath.Join(tmp, "data", "poster.db"),
		InputsDir:     filepath.Join(tmp, "inputs"),
		OutputDir:     filepath.Join(tmp, "output"),
		WorkspacesDir: filepath.Join(tmp, "workspaces"),
		WorkerID:      "test-mac-worker",
		WorkerToken:   "secret-worker-token-256",
		AdminPassword: "admin-test-password",
		CookieSecret:  "test-cookie-secret-key-0123456789abcdef",
		MaxConcurrent: 2,
		LeaseTTL:      1 * time.Minute,
		PollWait:      200 * time.Millisecond,
		GitBin:        "git",
	}
	if err := cfg.EnsureDirs(); err != nil {
		t.Fatalf("ensure dirs: %v", err)
	}
	_ = os.MkdirAll(cfg.WorkspacesDir, 0o755)

	st, err := OpenStore(cfg.DBPath)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	coord := NewCoordinator(st, cfg.MaxConcurrent, cfg.LeaseTTL)
	srv := NewServer(cfg, st, coord, embeddedWebFS)
	return srv, st, coord, cfg
}

func TestParsePaperLinkAndSSRFGuard(t *testing.T) {
	cases := []struct {
		in       string
		wantKind string
		wantID   string
	}{
		{"1706.03762", "arxiv", "1706.03762"},
		{"https://arxiv.org/abs/1706.03762v7", "arxiv", "1706.03762v7"},
		{"https://arxiv.org/pdf/2310.06825.pdf", "arxiv", "2310.06825"},
		{"arXiv:cs/0112017", "arxiv", "cs/0112017"},
		{"https://openreview.net/pdf?id=abc123", "pdf_url", ""},
	}
	for _, tc := range cases {
		kind, id, _, err := ParsePaperLink(tc.in)
		if err != nil {
			t.Fatalf("ParsePaperLink(%q) unexpected err: %v", tc.in, err)
		}
		if kind != tc.wantKind || id != tc.wantID {
			t.Fatalf("ParsePaperLink(%q) = (%q, %q), want (%q, %q)", tc.in, kind, id, tc.wantKind, tc.wantID)
		}
	}

	blocked := []string{"127.0.0.1", "10.0.0.8", "192.168.1.10", "172.16.5.4", "169.254.169.254", "::1"}
	for _, ipStr := range blocked {
		if !isBlockedIP(net.ParseIP(ipStr)) {
			t.Fatalf("expected private/loopback IP %s to be blocked by SSRF guard", ipStr)
		}
	}
	if isBlockedIP(net.ParseIP("8.8.8.8")) {
		t.Fatalf("expected public IP 8.8.8.8 to be allowed")
	}

	// Verify local HTTP proxy (e.g. 127.0.0.1:7897) is permitted for public targets,
	// while SSRF targets (loopback/private/redirect-to-loopback) are still rejected before hitting the proxy.
	var proxyHits int
	localProxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		proxyHits++
		if r.URL.Path == "/redirect-to-local" {
			http.Redirect(w, r, "http://127.0.0.1:9048/healthz", http.StatusFound)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("%PDF-1.4\nproxied-ok"))
	}))
	defer localProxy.Close()

	proxyURL, err := url.Parse(localProxy.URL)
	if err != nil {
		t.Fatal(err)
	}
	client := newSafeExternalHTTPClientWithProxy(10*time.Second, http.ProxyURL(proxyURL))

	// 1. Public destination via 127.0.0.1 proxy succeeds
	resp, err := client.Get("http://8.8.8.8/paper.pdf")
	if err != nil {
		t.Fatalf("expected public URL via local proxy to succeed, got err: %v", err)
	}
	bodyBytes, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if !strings.Contains(string(bodyBytes), "proxied-ok") || proxyHits != 1 {
		t.Fatalf("unexpected proxy response body=%q hits=%d", string(bodyBytes), proxyHits)
	}

	// 2. Direct internal/loopback targets are blocked BEFORE hitting the proxy
	for _, badURL := range []string{
		"http://127.0.0.1:9048/healthz",
		"http://localhost:9048/healthz",
		"http://192.168.1.1/admin",
		"http://169.254.169.254/latest/meta-data/",
	} {
		beforeHits := proxyHits
		if r, err := client.Get(badURL); err == nil {
			r.Body.Close()
			t.Fatalf("expected SSRF target %s to be blocked even with local proxy", badURL)
		}
		if proxyHits != beforeHits {
			t.Fatalf("SSRF target %s must not reach local proxy", badURL)
		}
	}

	// 3. Redirect from public URL to loopback is also blocked
	if r, err := client.Get("http://8.8.8.8/redirect-to-local"); err == nil {
		r.Body.Close()
		t.Fatalf("expected redirect to 127.0.0.1 to be blocked by SSRF guard")
	}
}

func TestLiveArxivPrepareInput1512(t *testing.T) {
	if os.Getenv("POSTER_LIVE_ARXIV_TEST") != "1" {
		t.Skip("set POSTER_LIVE_ARXIV_TEST=1 to run live arXiv fetch check")
	}
	tmp := t.TempDir()
	job := &ClaimedJob{
		JobID:      "job_live_test",
		ActionType: "create",
		InputKind:  "arxiv",
		ArxivID:    "1512.03385",
		PaperURL:   "https://arxiv.org/abs/1512.03385",
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	if err := PreparePaperInput(ctx, job, tmp, nil, func(line string) { t.Log(line) }); err != nil {
		t.Fatalf("PreparePaperInput(1512.03385) failed: %v", err)
	}
	if !hasAnyFiles(filepath.Join(tmp, "input")) {
		t.Fatalf("expected downloaded paper files in input/")
	}
}

func TestDeviceTrialRegisterLockAndCredits(t *testing.T) {
	srv, _, _, _ := newTestPosterEnv(t)
	var lastCode string
	srv.Mailer.TestHook = func(toEmail, code string, isNewUser bool) error {
		lastCode = code
		return nil
	}

	ts := httptest.NewServer(srv)
	defer ts.Close()

	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar}
	const fpHash = "a1b2c3d4e5f60718293a4b5c6d7e8f90a1b2c3d4e5f60718293a4b5c6d7e8f90"

	doReq := func(method, path string, body any, targetClient *http.Client) (int, map[string]any) {
		var r io.Reader
		if body != nil {
			b, _ := json.Marshal(body)
			r = bytes.NewReader(b)
		}
		req, err := http.NewRequest(method, ts.URL+path, r)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("X-Device-FP", fpHash)
		req.Header.Set("X-Real-IP", "203.0.113.42")
		req.Header.Set("Origin", ts.URL)
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		resp, err := targetClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var out map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&out)
		return resp.StatusCode, out
	}

	// 1. First visit gets 20 trial credits
	code, data := doReq(http.MethodGet, "/api/me", nil, client)
	if code != 200 {
		t.Fatalf("GET /api/me status=%d", code)
	}
	me := data["me"].(map[string]any)
	devID := me["deviceId"].(string)
	if int(me["credits"].(float64)) != 20 {
		t.Fatalf("expected 20 trial credits, got %v", me["credits"])
	}

	// 2. Clearing cookies AND changing IP via VPN with same hardware FP still resolves the exact same device!
	freshClient := &http.Client{}
	vpnReq, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/me", nil)
	vpnReq.Header.Set("X-Device-FP", fpHash)
	vpnReq.Header.Set("X-Real-IP", "198.51.100.99")
	vpnResp, err := freshClient.Do(vpnReq)
	if err != nil {
		t.Fatal(err)
	}
	var data2 map[string]any
	_ = json.NewDecoder(vpnResp.Body).Decode(&data2)
	vpnResp.Body.Close()
	me2 := data2["me"].(map[string]any)
	if me2["deviceId"].(string) != devID || int(me2["credits"].(float64)) != 20 {
		t.Fatalf("expected VPN IP change + cleared cookies with same FP to return same device %s with 20 credits, got %+v", devID, me2)
	}

	// Verify SanitizePublicText & /healthz desensitization
	scrubbed := SanitizePublicText("[worker] 节点 liangdeMac-mini.local 已接单 /Users/liang/.local/bin/agy")
	if strings.Contains(scrubbed, "liangdeMac-mini") || strings.Contains(scrubbed, "/Users/liang") {
		t.Fatalf("expected machine hostname and user path to be scrubbed, got %q", scrubbed)
	}
	hzResp, err := freshClient.Get(ts.URL + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	hzBytes, _ := io.ReadAll(hzResp.Body)
	hzResp.Body.Close()
	if strings.Contains(string(hzBytes), "workerId") {
		t.Fatalf("expected /healthz to omit workerId, got %s", string(hzBytes))
	}

	// 3. Register first email -> +20 bonus => total 40 credits
	code, _ = doReq(http.MethodPost, "/api/auth/send-code", map[string]any{"email": "alice@uni.edu"}, client)
	if code != 200 || len(lastCode) != 6 {
		t.Fatalf("send-code failed: status=%d code=%q", code, lastCode)
	}
	code, vData := doReq(http.MethodPost, "/api/auth/verify-code", map[string]any{
		"email": "alice@uni.edu",
		"code":  lastCode,
	}, client)
	if code != 200 {
		t.Fatalf("verify-code failed: %d %+v", code, vData)
	}
	meAfter := vData["me"].(map[string]any)
	if int(meAfter["credits"].(float64)) != 40 {
		t.Fatalf("expected 40 credits (20 trial + 20 register), got %v", meAfter["credits"])
	}

	// 4. Attempting to register a SECOND email on the same bound machine must fail with 409 DEVICE_BOUND_OTHER
	code, errData := doReq(http.MethodPost, "/api/auth/send-code", map[string]any{"email": "bob@uni.edu"}, client)
	if code != http.StatusConflict || errData["code"] != "DEVICE_BOUND_OTHER" {
		t.Fatalf("expected 409 DEVICE_BOUND_OTHER for second account on same machine, got %d %+v", code, errData)
	}

	// 5. Queue a poster job -> holds 10 credits (available=30, frozen=10), then cancel -> full refund back to 40
	code, pData := doReq(http.MethodPost, "/api/projects", map[string]any{
		"paperUrl": "1706.03762",
		"title":    "Attention Test",
		"options":  PosterOptions{Engine: "tikzposter", PaperSize: "a0", Orientation: "landscape", Columns: 3, Language: "zh"},
	}, client)
	if code != http.StatusCreated {
		t.Fatalf("create project failed: %d %+v", code, pData)
	}
	meHold := pData["me"].(map[string]any)
	if int(meHold["credits"].(float64)) != 30 || int(meHold["frozenCredits"].(float64)) != 10 {
		t.Fatalf("expected 30 avail / 10 frozen after queuing job, got %+v", meHold)
	}
	jobID := pData["job"].(map[string]any)["jobId"].(string)

	code, cData := doReq(http.MethodPost, "/api/jobs/"+jobID+"/cancel", nil, client)
	if code != 200 {
		t.Fatalf("cancel job failed: %d %+v", code, cData)
	}
	meRefund := cData["me"].(map[string]any)
	if int(meRefund["credits"].(float64)) != 40 || int(meRefund["frozenCredits"].(float64)) != 0 {
		t.Fatalf("expected 40 avail / 0 frozen after canceling job, got %+v", meRefund)
	}
}

func TestRemoteWorkerEndToEndAndRevision(t *testing.T) {
	srv, _, _, cfg := newTestPosterEnv(t)
	ts := httptest.NewServer(srv)
	defer ts.Close()

	// Start remote HTTP worker connected to ts.URL using Bearer WorkerToken
	cfg.ServerURL = ts.URL
	tr := NewHTTPTransport(ts.URL, cfg.WorkerToken, 150*time.Millisecond)
	runner := NewWorkerRunner(cfg, tr)

	// Stub execution hook: writes poster.tex, valid single-page minimal PDF, and preview.png
	runner.CustomExecHook = func(ctx context.Context, job *ClaimedJob, jobDir string, report func(stage string, pct int, line string)) (string, error) {
		report("3/5 编写 LaTeX 海报源码...", 55, "[test] writing poster.tex")
		tex := "\\documentclass{tikzposter}\n\\title{" + job.ProjectTitle + "}\\begin{document}\\maketitle\\end{document}\n"
		if err := os.WriteFile(filepath.Join(jobDir, "poster.tex"), []byte(tex), 0o644); err != nil {
			return "", err
		}
		outDir := filepath.Join(jobDir, "out")
		_ = os.MkdirAll(outDir, 0o755)
		if err := os.WriteFile(filepath.Join(outDir, "poster.pdf"), minimalValidPDFBytes(), 0o644); err != nil {
			return "", err
		}
		if err := writeDummyPNG(filepath.Join(outDir, "preview.png"), 400, 280); err != nil {
			return "", err
		}
		return "conv_test_123", nil
	}

	wCtx, stopWorker := context.WithCancel(context.Background())
	workerDone := make(chan struct{})
	go func() {
		defer close(workerDone)
		runner.Start(wCtx)
	}()
	defer func() {
		stopWorker()
		<-workerDone
	}()

	jar, _ := cookiejar.New(nil)
	userClient := &http.Client{Jar: jar}

	// Upload a valid PDF via multipart/form-data to create v1 (costs 10 of 20 trial credits)
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	part, _ := mw.CreateFormFile("file", "sample-paper.pdf")
	_, _ = part.Write(minimalValidPDFBytes())
	_ = mw.WriteField("title", "Transformer 海报测试")
	_ = mw.WriteField("options", `{"engine":"tikzposter","paperSize":"a0","orientation":"landscape","columns":3,"language":"zh"}`)
	_ = mw.Close()

	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/projects", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Origin", ts.URL)
	resp, err := userClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	var createOut map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&createOut)
	resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("multipart create failed: %d %+v", resp.StatusCode, createOut)
	}
	projID := createOut["project"].(map[string]any)["id"].(string)

	// Wait for worker to finish v1
	var v1PDFURL, v1ZipURL string
	deadline := time.Now().Add(12 * time.Second)
	for time.Now().Before(deadline) {
		r, err := userClient.Get(ts.URL + "/api/projects")
		if err == nil {
			var pList struct {
				Projects []ProjectDTO `json:"projects"`
			}
			_ = json.NewDecoder(r.Body).Decode(&pList)
			r.Body.Close()
			if len(pList.Projects) == 1 && len(pList.Projects[0].Versions) == 1 {
				v := pList.Projects[0].Versions[0]
				if v.Status == "succeeded" {
					v1PDFURL = v.PDFURL
					v1ZipURL = v.SourceZipURL
					break
				}
				if v.Status == "failed" {
					t.Fatalf("worker job failed unexpectedly: %s", v.ErrorMsg)
				}
			}
		}
		time.Sleep(120 * time.Millisecond)
	}
	if v1PDFURL == "" || v1ZipURL == "" {
		t.Fatalf("timed out waiting for v1 completion (pdf=%q zip=%q)", v1PDFURL, v1ZipURL)
	}

	// Owner can download PDF & source.zip; stranger device gets 404
	pdfResp, err := userClient.Get(ts.URL + "/" + strings.TrimPrefix(v1PDFURL, "./"))
	if err != nil || pdfResp.StatusCode != 200 {
		t.Fatalf("owner failed to download generated PDF: %v status=%d", err, pdfResp.StatusCode)
	}
	pdfResp.Body.Close()

	strangerResp, err := (&http.Client{}).Get(ts.URL + "/" + strings.TrimPrefix(v1PDFURL, "./"))
	if err != nil || strangerResp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 for unauthorized device accessing private poster PDF, got %d", strangerResp.StatusCode)
	}
	strangerResp.Body.Close()

	// Submit v2 revision (consumes remaining 10 credits -> balance becomes 0)
	revBody, _ := json.Marshal(map[string]any{
		"baseVersionNum": 1,
		"userPrompt":     "把主题配色改成学院酒红并精简结论",
	})
	revReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/projects/"+projID+"/revisions", bytes.NewReader(revBody))
	revReq.Header.Set("Content-Type", "application/json")
	revReq.Header.Set("Origin", ts.URL)
	revResp, err := userClient.Do(revReq)
	if err != nil {
		t.Fatal(err)
	}
	revResp.Body.Close()
	if revResp.StatusCode != http.StatusCreated {
		t.Fatalf("create revision v2 failed: status=%d", revResp.StatusCode)
	}

	// Wait for v2 completion
	v2Done := false
	deadline = time.Now().Add(12 * time.Second)
	for time.Now().Before(deadline) {
		r, err := userClient.Get(ts.URL + "/api/projects")
		if err == nil {
			var pList struct {
				Projects []ProjectDTO `json:"projects"`
			}
			_ = json.NewDecoder(r.Body).Decode(&pList)
			r.Body.Close()
			if len(pList.Projects) == 1 && len(pList.Projects[0].Versions) == 2 {
				if pList.Projects[0].Versions[1].Status == "succeeded" {
					v2Done = true
					break
				}
			}
		}
		time.Sleep(120 * time.Millisecond)
	}
	if !v2Done {
		t.Fatalf("timed out waiting for v2 revision completion")
	}

	// Now credits are 0 -> third submission must fail with 402 Payment Required (INSUFFICIENT_CREDITS)
	revReq3, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/projects/"+projID+"/revisions", bytes.NewReader(revBody))
	revReq3.Header.Set("Content-Type", "application/json")
	revReq3.Header.Set("Origin", ts.URL)
	revResp3, err := userClient.Do(revReq3)
	if err != nil {
		t.Fatal(err)
	}
	revResp3.Body.Close()
	if revResp3.StatusCode != http.StatusPaymentRequired {
		t.Fatalf("expected 402 when 0 credits left, got %d", revResp3.StatusCode)
	}
}

func TestShowcaseDirectRevisionFlow(t *testing.T) {
	srv, _, _, cfg := newTestPosterEnv(t)
	ts := httptest.NewServer(srv)
	defer ts.Close()

	cfg.ServerURL = ts.URL
	tr := NewHTTPTransport(ts.URL, cfg.WorkerToken, 120*time.Millisecond)
	runner := NewWorkerRunner(cfg, tr)

	var sawPromotedTex atomic.Bool
	runner.CustomExecHook = func(ctx context.Context, job *ClaimedJob, jobDir string, report func(stage string, pct int, line string)) (string, error) {
		if _, err := os.Stat(filepath.Join(jobDir, "poster.tex")); err == nil {
			sawPromotedTex.Store(true)
		}
		outDir := filepath.Join(jobDir, "out")
		_ = os.MkdirAll(outDir, 0o755)
		_ = os.WriteFile(filepath.Join(outDir, "poster.pdf"), minimalValidPDFBytes(), 0o644)
		_ = writeDummyPNG(filepath.Join(outDir, "preview.png"), 400, 280)
		return "conv_showcase_rev", nil
	}

	wCtx, stop := context.WithCancel(context.Background())
	workerDone := make(chan struct{})
	go func() {
		defer close(workerDone)
		runner.Start(wCtx)
	}()
	defer func() {
		stop()
		<-workerDone
	}()

	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar}

	body, _ := json.Marshal(map[string]any{"userPrompt": "把内置样片配色换成学院酒红色"})
	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/showcase/showcase_attention/revisions", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", ts.URL)
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("showcase revision expected 201, got %d", resp.StatusCode)
	}

	deadline := time.Now().Add(10 * time.Second)
	done := false
	for time.Now().Before(deadline) {
		r, err := client.Get(ts.URL + "/api/projects")
		if err == nil {
			var pList struct {
				Projects []ProjectDTO `json:"projects"`
			}
			_ = json.NewDecoder(r.Body).Decode(&pList)
			r.Body.Close()
			if len(pList.Projects) == 1 && len(pList.Projects[0].Versions) == 1 && pList.Projects[0].Versions[0].Status == "succeeded" {
				done = true
				break
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	if promoted := sawPromotedTex.Load(); !done || !promoted {
		t.Fatalf("showcase revision did not complete or seed poster.tex was not promoted (done=%v promoted=%v)", done, promoted)
	}
}

func minimalValidPDFBytes() []byte {
	// Valid 1-page minimal PDF (> 512 bytes) renderable by CoreGraphics / PDF readers
	pdf := `%PDF-1.4
1 0 obj
<< /Type /Catalog /Pages 2 0 R >>
endobj
2 0 obj
<< /Type /Pages /Kids [3 0 R] /Count 1 >>
endobj
3 0 obj
<< /Type /Page /Parent 2 0 R /MediaBox [0 0 842 595] /Contents 4 0 R >>
endobj
4 0 obj
<< /Length 44 >>
stream
0.95 0.97 1.0 rg 0 0 842 595 re f
endstream
endobj
xref
0 5
0000000000 65535 f 
0000000009 00000 n 
0000000058 00000 n 
0000000115 00000 n 
0000000198 00000 n 
trailer
<< /Size 5 /Root 1 0 R >>
startxref
292
%%EOF
` + strings.Repeat("% padding for size check\n", 16)
	return []byte(pdf)
}

func writeDummyPNG(path string, w, h int) error {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{R: 15, G: 52, B: 96, A: 255})
		}
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

func TestPosterUnifiedHubBillingAndLegacyGuestClaim(t *testing.T) {
	tmp := t.TempDir()
	cfg := Config{
		Mode:          "server",
		Production:    false,
		SharedDir:     tmp,
		DBPath:        filepath.Join(tmp, "data", "poster.db"),
		InputsDir:     filepath.Join(tmp, "inputs"),
		OutputDir:     filepath.Join(tmp, "output"),
		WorkspacesDir: filepath.Join(tmp, "workspaces"),
		WorkerID:      "test-mac-worker",
		WorkerToken:   "secret-worker-token-256",
		AdminPassword: "admin-test-password",
		CookieSecret:  "test-cookie-secret-key-0123456789abcdef",
		MaxConcurrent: 2,
		LeaseTTL:      1 * time.Minute,
		PollWait:      200 * time.Millisecond,
	}
	if err := cfg.EnsureDirs(); err != nil {
		t.Fatal(err)
	}
	st, err := OpenStore(cfg.DBPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	// Seed a legacy anonymous guest poster owned only by legacy ps_did device 'dev_oldguest123'.
	_, err = st.DB().Exec(`
		INSERT INTO projects (id, title, input_kind, arxiv_id, paper_url, owner_user_id, owner_device_id, created_at, updated_at)
		VALUES ('pst_legacy_guest', 'Legacy Guest Poster', 'arxiv', '1706.03762', 'https://arxiv.org/abs/1706.03762', NULL, 'dev_oldguest123', 1000, 1000);
		INSERT INTO project_versions (job_id, project_id, version_num, action_type, conv_mode, owner_user_id, owner_device_id, status, created_at)
		VALUES ('job_legacy_guest', 'pst_legacy_guest', 1, 'create', 'new', NULL, 'dev_oldguest123', 'succeeded', 1000);
	`)
	if err != nil {
		t.Fatal(err)
	}

	th := hubtest.New(t)
	coord := NewCoordinator(st, cfg.MaxConcurrent, cfg.LeaseTTL)
	srv := NewServer(cfg, st, coord, embeddedWebFS, th.NewClient(collegehub.AppPosterStudio))
	ts := httptest.NewServer(srv)
	defer ts.Close()

	// 1. Anonymous user cannot create poster -> 401 AUTH_REQUIRED
	reqAnon, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/projects", strings.NewReader(`{"paperUrl":"1706.03762","title":"Anon"}`))
	reqAnon.Header.Set("Content-Type", "application/json")
	reqAnon.Header.Set("Origin", ts.URL)
	respAnon, err := http.DefaultClient.Do(reqAnon)
	if err != nil {
		t.Fatal(err)
	}
	respAnon.Body.Close()
	if respAnon.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 for anonymous poster create, got %d", respAnon.StatusCode)
	}

	// 2. Logged-in unified user carrying old signed ps_did cookie automatically claims legacy guest poster!
	uid, _, cookies := th.CreateUserAndSession(t, "poster@univ.edu", "1122334455667788", 0) // 30 credits
	legacyCookie := &http.Cookie{
		Name:  collegehub.LegacyPosterDID,
		Value: srv.Auth.SignDeviceToken("dev_oldguest123"),
		Path:  "/",
	}

	reqList, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/projects", nil)
	for _, c := range cookies {
		reqList.AddCookie(c)
	}
	reqList.AddCookie(legacyCookie)
	respList, err := http.DefaultClient.Do(reqList)
	if err != nil {
		t.Fatal(err)
	}
	var listOut struct {
		Projects []ProjectDTO `json:"projects"`
	}
	_ = json.NewDecoder(respList.Body).Decode(&listOut)
	respList.Body.Close()
	if len(listOut.Projects) != 1 || listOut.Projects[0].ID != "pst_legacy_guest" || listOut.Projects[0].OwnerUserID != uid {
		t.Fatalf("expected legacy guest poster claimed by %s, got %+v", uid, listOut.Projects)
	}

	// 3. Create poster -> reserves 100 credits (200 avail, 100 frozen)
	reqCreate, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/projects", strings.NewReader(`{"paperUrl":"1706.03762","title":"Unified Poster"}`))
	reqCreate.Header.Set("Content-Type", "application/json")
	reqCreate.Header.Set("Origin", ts.URL)
	for _, c := range cookies {
		reqCreate.AddCookie(c)
	}
	respCreate, err := http.DefaultClient.Do(reqCreate)
	if err != nil {
		t.Fatal(err)
	}
	var createOut map[string]any
	_ = json.NewDecoder(respCreate.Body).Decode(&createOut)
	respCreate.Body.Close()
	if respCreate.StatusCode != http.StatusCreated {
		t.Fatalf("create poster failed: %d %+v", respCreate.StatusCode, createOut)
	}
	jobID := createOut["job"].(map[string]any)["jobId"].(string)
	bal, _ := th.Store.GetBalance(context.Background(), uid)
	if bal.Available != 200 || bal.Frozen != 100 {
		t.Fatalf("expected 200 avail / 100 frozen after poster create, got %+v", bal)
	}

	// 4. Worker completes job -> settles 100 credits (200 avail, 0 frozen, 100 spent)
	if _, err := coord.ReportComplete(context.Background(), jobID, CompleteJobInput{
		PDFFile:       "generated/p/v1/poster.pdf",
		PreviewFile:   "generated/p/v1/preview.png",
		SourceZipFile: "generated/p/v1/source.zip",
	}); err != nil {
		t.Fatalf("ReportComplete: %v", err)
	}
	bal, _ = th.Store.GetBalance(context.Background(), uid)
	if bal.Available != 200 || bal.Frozen != 0 || bal.TotalSpent != 100 {
		t.Fatalf("expected 20/0/10 after poster settle, got %+v", bal)
	}

	// 5. Create & Cancel -> releases 10 credits back to 20
	reqCreate2, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/projects", strings.NewReader(`{"paperUrl":"2010.11929","title":"Cancel Me"}`))
	reqCreate2.Header.Set("Content-Type", "application/json")
	reqCreate2.Header.Set("Origin", ts.URL)
	for _, c := range cookies {
		reqCreate2.AddCookie(c)
	}
	respCreate2, err := http.DefaultClient.Do(reqCreate2)
	if err != nil {
		t.Fatal(err)
	}
	var c2 map[string]any
	_ = json.NewDecoder(respCreate2.Body).Decode(&c2)
	respCreate2.Body.Close()
	job2 := c2["job"].(map[string]any)["jobId"].(string)

	reqCancel, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/jobs/"+job2+"/cancel", nil)
	reqCancel.Header.Set("Origin", ts.URL)
	for _, c := range cookies {
		reqCancel.AddCookie(c)
	}
	respCancel, err := http.DefaultClient.Do(reqCancel)
	if err != nil || respCancel.StatusCode != http.StatusOK {
		t.Fatalf("cancel poster failed: err=%v resp=%v", err, respCancel)
	}
	respCancel.Body.Close()
	bal, _ = th.Store.GetBalance(context.Background(), uid)
	if bal.Available != 200 || bal.Frozen != 0 {
		t.Fatalf("expected 20/0 after cancel release, got %+v", bal)
	}
}
