package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func newTestServer(t *testing.T) (*Server, *Config, *httptest.Server) {
	t.Helper()
	tmp := t.TempDir()
	cfg := &Config{
		Mode:             "server",
		Addr:             "127.0.0.1:0",
		Production:       false,
		SharedDir:        tmp,
		DBPath:           filepath.Join(tmp, "data", "figure.db"),
		OutputDir:        filepath.Join(tmp, "output"),
		UploadsDir:       filepath.Join(tmp, "uploads"),
		WorkspacesDir:    filepath.Join(tmp, "workspaces"),
		WorkerToken:      "test-worker-secret",
		MaxConcurrent:    3,
		PollWait:         200 * time.Millisecond,
		LeaseTTL:         60 * time.Second,
		CookieSecretPath: filepath.Join(tmp, "data", "cookie.secret"),
		AdminPassword:    "super-admin-pass",
	}
	if err := cfg.EnsureDirs(); err != nil {
		t.Fatal(err)
	}
	st, err := OpenStore(cfg.DBPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	authMgr, err := NewAuthManager(cfg.CookieSecretPath, false, cfg.AdminPassword)
	if err != nil {
		t.Fatal(err)
	}
	mailer := NewMailer(SMTPConfig{})
	hub := NewCoordinator(st, cfg.MaxConcurrent, cfg.LeaseTTL)
	srv := NewServer(cfg, st, authMgr, mailer, hub)
	ts := httptest.NewServer(srv)
	t.Cleanup(ts.Close)
	return srv, cfg, ts
}

func makeDummyPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 120, 90))
	for y := 0; y < 90; y++ {
		for x := 0; x < 120; x++ {
			img.Set(x, y, color.RGBA{R: 15, G: 118, B: 110, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestAuthDeviceLockCreditsAndWorkerLifecycle(t *testing.T) {
	_, _, ts := newTestServer(t)

	doReq := func(method, path string, body any, cookies []*http.Cookie, headers map[string]string) (*http.Response, map[string]any) {
		var r io.Reader
		if body != nil {
			b, _ := json.Marshal(body)
			r = bytes.NewReader(b)
		}
		req, err := http.NewRequest(method, ts.URL+path, r)
		if err != nil {
			t.Fatal(err)
		}
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		for _, c := range cookies {
			req.AddCookie(c)
		}
		for k, v := range headers {
			req.Header.Set(k, v)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var out map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&out)
		return resp, out
	}

	fp1 := strings.Repeat("a", 32)
	fp2 := strings.Repeat("b", 32)

	// 1. Anonymous visitor gets 0 credits & cannot create project
	resp, meData := doReq("GET", "/api/me", nil, nil, map[string]string{"X-Device-FP": fp1, "X-Real-IP": "1.2.3.4"})
	if resp.StatusCode != 200 {
		t.Fatalf("GET /api/me status=%d", resp.StatusCode)
	}
	dev1Cookies := resp.Cookies()
	meObj := meData["me"].(map[string]any)
	if int(meObj["credits"].(float64)) != 0 {
		t.Fatalf("expected 0 anon credits, got %v", meObj["credits"])
	}

	resp, _ = doReq("POST", "/api/projects", map[string]any{
		"skillId":    "medical-illustration",
		"userPrompt": "Mouse artery cross-section",
	}, dev1Cookies, map[string]string{"X-Device-FP": fp1, "X-Real-IP": "1.2.3.4"})
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 for anonymous create, got %d", resp.StatusCode)
	}

	// 2. Register email A on device 1 -> receives +50 credits
	resp, codeData := doReq("POST", "/api/auth/send-code", map[string]any{"email": "alice@lab.edu"}, dev1Cookies, map[string]string{"X-Device-FP": fp1, "X-Real-IP": "1.2.3.4"})
	if resp.StatusCode != 200 {
		t.Fatalf("send-code failed: %d %v", resp.StatusCode, codeData)
	}
	devCode := codeData["devCode"].(string)

	resp, verData := doReq("POST", "/api/auth/verify-code", map[string]any{"email": "alice@lab.edu", "code": devCode}, dev1Cookies, map[string]string{"X-Device-FP": fp1, "X-Real-IP": "1.2.3.4"})
	if resp.StatusCode != 200 {
		t.Fatalf("verify-code failed: %d %v", resp.StatusCode, verData)
	}
	if int(verData["bonusGranted"].(float64)) != 50 {
		t.Fatalf("expected 50 bonus, got %v", verData["bonusGranted"])
	}
	aliceCookies := resp.Cookies()
	aliceMe := verData["me"].(map[string]any)
	if int(aliceMe["credits"].(float64)) != 50 {
		t.Fatalf("expected 50 credits, got %v", aliceMe["credits"])
	}

	// 3a. Same device (even AFTER clearing cookies, matched by fp_hash + IP!) trying to register email B -> 409 DEVICE_BOUND_OTHER
	resp, conflictData := doReq("POST", "/api/auth/send-code", map[string]any{"email": "bob@lab.edu"}, nil, map[string]string{"X-Device-FP": fp1, "X-Real-IP": "1.2.3.4"})
	if resp.StatusCode != http.StatusConflict || conflictData["code"] != "DEVICE_BOUND_OTHER" {
		t.Fatalf("expected 409 DEVICE_BOUND_OTHER on cleared cookies same fp+ip, got %d %v", resp.StatusCode, conflictData)
	}

	// 3b. Different device trying to log into alice@lab.edu -> 409 ACCOUNT_BOUND_OTHER_DEVICE
	resp, conflict2 := doReq("POST", "/api/auth/send-code", map[string]any{"email": "alice@lab.edu"}, nil, map[string]string{"X-Device-FP": fp2, "X-Real-IP": "9.9.9.9"})
	if resp.StatusCode != http.StatusConflict || conflict2["code"] != "ACCOUNT_BOUND_OTHER_DEVICE" {
		t.Fatalf("expected 409 ACCOUNT_BOUND_OTHER_DEVICE, got %d %v", resp.StatusCode, conflict2)
	}

	// 4. Create project -> holds 10 credits (40 available, 10 frozen)
	resp, createData := doReq("POST", "/api/projects", map[string]any{
		"skillId":    "medical-illustration",
		"userPrompt": "Mouse muscular artery cross-section",
		"params":     map[string]any{"aspectRatio": "4:3", "labelLang": "en"},
	}, aliceCookies, map[string]string{"X-Device-FP": fp1, "X-Real-IP": "1.2.3.4"})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create project failed: %d %v", resp.StatusCode, createData)
	}
	jobID := createData["version"].(map[string]any)["jobId"].(string)

	// 5. Worker polls & completes job with multipart PNG + SHA-256
	wHdr := map[string]string{"Authorization": "Bearer test-worker-secret"}
	resp, pollData := doReq("POST", "/api/worker/poll", map[string]any{"workerId": "mac-1", "maxConcurrent": 3, "runningSlots": 0}, nil, wHdr)
	if resp.StatusCode != 200 || pollData["job"].(map[string]any)["jobId"].(string) != jobID {
		t.Fatalf("worker poll mismatch: %d %v", resp.StatusCode, pollData)
	}

	pngBytes := makeDummyPNG(t)
	sum := sha256.Sum256(pngBytes)
	var mbuf bytes.Buffer
	mw := multipart.NewWriter(&mbuf)
	_ = mw.WriteField("sha256", hex.EncodeToString(sum[:]))
	_ = mw.WriteField("qaReport", `{"skillId":"medical-illustration","status":"passed","score":"9.5/10"}`)
	fw, _ := mw.CreateFormFile("image", "figure.png")
	_, _ = fw.Write(pngBytes)
	_ = mw.Close()

	compReq, _ := http.NewRequest("POST", ts.URL+"/api/worker/jobs/"+jobID+"/complete", &mbuf)
	compReq.Header.Set("Content-Type", mw.FormDataContentType())
	compReq.Header.Set("Authorization", "Bearer test-worker-secret")
	compResp, err := http.DefaultClient.Do(compReq)
	if err != nil || compResp.StatusCode != 200 {
		t.Fatalf("worker complete failed: err=%v status=%v", err, compResp)
	}
	compResp.Body.Close()

	// Verify settled balance: 40 available, 0 frozen, 10 spent
	_, meAfter := doReq("GET", "/api/me", nil, aliceCookies, map[string]string{"X-Device-FP": fp1, "X-Real-IP": "1.2.3.4"})
	m := meAfter["me"].(map[string]any)
	if int(m["credits"].(float64)) != 40 || int(m["frozenCredits"].(float64)) != 0 || int(m["totalSpentCredits"].(float64)) != 10 {
		t.Fatalf("unexpected settled credits: %v", m)
	}

	// 6. Cancel job -> full refund of 10 credits (stays 40)
	_, c2 := doReq("POST", "/api/projects", map[string]any{
		"skillId":    "stem-illustration",
		"userPrompt": "Atherosclerosis 3D cutaway",
	}, aliceCookies, map[string]string{"X-Device-FP": fp1, "X-Real-IP": "1.2.3.4"})
	job2 := c2["version"].(map[string]any)["jobId"].(string)
	resp, _ = doReq("POST", "/api/jobs/"+job2+"/cancel", nil, aliceCookies, map[string]string{"X-Device-FP": fp1, "X-Real-IP": "1.2.3.4"})
	if resp.StatusCode != 200 {
		t.Fatalf("cancel failed: %d", resp.StatusCode)
	}
	_, meRefund := doReq("GET", "/api/me", nil, aliceCookies, map[string]string{"X-Device-FP": fp1, "X-Real-IP": "1.2.3.4"})
	if int(meRefund["me"].(map[string]any)["credits"].(float64)) != 40 {
		t.Fatalf("expected 40 after cancel refund, got %v", meRefund["me"])
	}

	// 7. Admin login, adjust credits +50, and unbind device
	resp, _ = doReq("POST", "/api/admin/login", map[string]any{"password": "super-admin-pass"}, nil, nil)
	if resp.StatusCode != 200 {
		t.Fatalf("admin login failed: %d", resp.StatusCode)
	}
	adminCookies := resp.Cookies()
	aliceID := m["user"].(map[string]any)["id"].(string)
	devID := m["deviceId"].(string)

	resp, adjData := doReq("POST", "/api/admin/users/"+aliceID+"/credits", map[string]any{"delta": 50, "note": "科研合作赠送"}, adminCookies, nil)
	if resp.StatusCode != 200 || int(adjData["credits"].(float64)) != 90 {
		t.Fatalf("admin adjust failed: %d %v", resp.StatusCode, adjData)
	}
	resp, _ = doReq("POST", "/api/admin/devices/"+devID+"/unbind", nil, adminCookies, nil)
	if resp.StatusCode != 200 {
		t.Fatalf("admin unbind failed: %d", resp.StatusCode)
	}
}

func TestBuildLayeredPPTX(t *testing.T) {
	tmp := t.TempDir()
	imgPath := filepath.Join(tmp, "cover.png")
	if err := os.WriteFile(imgPath, makeDummyPNG(t), 0o644); err != nil {
		t.Fatal(err)
	}
	outPath := filepath.Join(tmp, "layered.pptx")
	if err := BuildLayeredPPTX(imgPath, "NANOCARRIER TARGETING", "Nature Cover Layer", []string{"Endothelium", "Nanocarrier", "Receptor"}, outPath); err != nil {
		t.Fatalf("BuildLayeredPPTX failed: %v", err)
	}
	zr, err := zip.OpenReader(outPath)
	if err != nil {
		t.Fatalf("invalid pptx zip: %v", err)
	}
	defer zr.Close()

	foundSlide, foundImg := false, false
	for _, f := range zr.File {
		if f.Name == "ppt/slides/slide1.xml" {
			foundSlide = true
			rc, _ := f.Open()
			b, _ := io.ReadAll(rc)
			rc.Close()
			if !strings.Contains(string(b), "NANOCARRIER TARGETING") || !strings.Contains(string(b), "Endothelium") {
				t.Fatalf("slide1.xml missing editable labels")
			}
		}
		if f.Name == "ppt/media/image1.png" {
			foundImg = true
		}
	}
	if !foundSlide || !foundImg {
		t.Fatalf("pptx missing slide (%v) or image (%v)", foundSlide, foundImg)
	}
}
