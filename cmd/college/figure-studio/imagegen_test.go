package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func doJSONReq(t *testing.T, ts *httptest.Server, method, path string, body any, cookies []*http.Cookie, headers map[string]string) (*http.Response, map[string]any) {
	t.Helper()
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

func TestImageModelsEndpointAndProductionOverride(t *testing.T) {
	srv, cfg, ts, th := newTestServer(t)
	cfg.ArkAPIKey = "test"
	fp := strings.Repeat("c", 32)

	// Local (non-production): selector is enabled with all 3 models.
	resp, data := doJSONReq(t, ts, "GET", "/api/image-models", nil, nil, nil)
	if resp.StatusCode != 200 || data["selectable"] != true || data["default"] != "seedream-5.5" {
		t.Fatalf("unexpected local image-models: %d %v", resp.StatusCode, data)
	}
	if models, _ := data["models"].([]any); len(models) != 3 {
		t.Fatalf("expected 3 local models, got %v", data["models"])
	}

	userID, _, cookies := th.CreateUserAndSession(t, "model@lab.edu", fp, 2000)
	_ = userID
	wHdr := map[string]string{"Authorization": "Bearer test-worker-secret", "X-Device-FP": fp}

	// Local selection is honored and persisted in job params.
	resp, created := doJSONReq(t, ts, "POST", "/api/projects", map[string]any{
		"skillId":    "medical-illustration",
		"userPrompt": "Mouse artery cross-section",
		"imageModel": "seedream-5.5",
		"params":     map[string]any{"aspectRatio": "4:3", "labelLang": "en"},
	}, cookies, map[string]string{"X-Device-FP": fp})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create local job failed: %d %v", resp.StatusCode, created)
	}
	jobID := created["version"].(map[string]any)["jobId"].(string)
	resp, polled := doJSONReq(t, ts, "POST", "/api/worker/poll", map[string]any{"workerId": "w1", "maxConcurrent": 3}, nil, wHdr)
	if resp.StatusCode != 200 {
		t.Fatalf("poll failed: %d %v", resp.StatusCode, polled)
	}
	jobObj := polled["job"].(map[string]any)
	if jobObj["jobId"] != jobID {
		t.Fatalf("polled wrong job: %v", jobObj["jobId"])
	}
	if pj, _ := jobObj["paramsJson"].(string); !strings.Contains(pj, `"imageModel":"seedream-5.5"`) {
		t.Fatalf("local model not persisted: %s", pj)
	}

	// Production: selector hidden and client choice ignored.
	cfg.Production = true
	cfg.ImageModel = "seedream-5.0-pro"
	resp, data = doJSONReq(t, ts, "GET", "/api/image-models", nil, nil, nil)
	if resp.StatusCode != 200 || data["selectable"] != false || data["default"] != "seedream-5.0-pro" {
		t.Fatalf("unexpected production image-models: %d %v", resp.StatusCode, data)
	}
	models, _ := data["models"].([]any)
	if len(models) != 1 {
		t.Fatalf("production should only expose the fixed model, got %v", data["models"])
	}
	resp, created = doJSONReq(t, ts, "POST", "/api/projects", map[string]any{
		"skillId":    "medical-illustration",
		"userPrompt": "Another figure",
		"imageModel": "seedream-5.5",
		"params":     map[string]any{"aspectRatio": "16:9"},
	}, cookies, map[string]string{"X-Device-FP": fp})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create prod job failed: %d %v", resp.StatusCode, created)
	}
	// cancel first job so the worker can claim the second one
	_, _ = doJSONReq(t, ts, "POST", "/api/jobs/"+jobID+"/cancel", nil, cookies, map[string]string{"X-Device-FP": fp})
	resp, polled = doJSONReq(t, ts, "POST", "/api/worker/poll", map[string]any{"workerId": "w1", "maxConcurrent": 3}, nil, wHdr)
	if resp.StatusCode != 200 {
		t.Fatalf("poll prod failed: %d %v", resp.StatusCode, polled)
	}
	jobObj = polled["job"].(map[string]any)
	if pj, _ := jobObj["paramsJson"].(string); !strings.Contains(pj, `"imageModel":"seedream-5.0-pro"`) {
		t.Fatalf("production did not force configured model: %s", pj)
	}
	_ = srv
}

func TestGenerateWithSeedreamFallbackPromptAndRequest(t *testing.T) {
	t.Setenv("INFERENCE_SOCKET", "")
	t.Setenv("DEEPSEEK_API_KEY", "")
	t.Setenv("DEEPSEEK_BASE_URL", "")
	t.Setenv("OLLAMA_API_KEY", "")
	t.Setenv("OLLAMA_BASE_URL", "")

	img := makeDummyPNG(t)
	var gotBody map[string]any
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v3/images/generations" {
			_ = json.NewDecoder(r.Body).Decode(&gotBody)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"model": "doubao-seedream-5-5-261028",
				"data":  []map[string]any{{"url": srv.URL + "/img.png", "size": "2048x1536", "output_format": "png"}},
			})
			return
		}
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(img)
	}))
	defer srv.Close()

	tmp := t.TempDir()
	cfg := &Config{ArkAPIKey: "k", ArkBaseURL: srv.URL + "/api/v3", ImageModel: "seedream-5.0-flash", SkillsDir: filepath.Join(tmp, "no-skills")}
	job := &ClaimedJob{JobID: "job1", SkillID: "medical-illustration", Title: "Artery", UserPrompt: "小鼠动脉横切面，显示内膜中膜外膜"}
	params := JobParams{AspectRatio: "4:3", LabelLang: "en", ImageModel: "seedream-5.5", Labels: []string{"Endothelium", "Smooth muscle"}}
	outDir := filepath.Join(tmp, "out")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}
	out, err := generateWithSeedream(context.Background(), cfg, job, params, outDir, "", "", func(string, int, string) {})
	if err != nil {
		t.Fatal(err)
	}
	if gotBody["model"] != "doubao-seedream-5-5-261028" {
		t.Fatalf("model mismatch: %v", gotBody["model"])
	}
	if gotBody["size"] != "2048x1536" {
		t.Fatalf("size mismatch: %v", gotBody["size"])
	}
	if wm, ok := gotBody["watermark"].(bool); !ok || wm {
		t.Fatalf("watermark should be false: %v", gotBody["watermark"])
	}
	prompt, _ := gotBody["prompt"].(string)
	if !strings.Contains(prompt, "小鼠动脉横切面") || !strings.Contains(prompt, "Endothelium") {
		t.Fatalf("prompt missing user content/labels: %s", prompt)
	}
	if _, err := os.Stat(out.MainImagePath); err != nil {
		t.Fatalf("main image missing: %v", err)
	}
	if b, err := os.ReadFile(out.MainImagePath); err != nil || !bytes.Equal(b, img) {
		t.Fatalf("image bytes mismatch: %v", err)
	}
	if out.CompiledPrompt == "" || !strings.Contains(string(out.QAReportJSON), "Seedream-5.5") {
		t.Fatalf("unexpected output metadata: %+v", out)
	}
	var qaMeta map[string]any
	if err := json.Unmarshal([]byte(out.QAReportJSON), &qaMeta); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(qaMeta["summary"].(string), "Seedream") {
		t.Fatalf("public QA summary should not name the image model: %v", qaMeta["summary"])
	}

	// Revision passes the base image as a data URL reference.
	basePath := filepath.Join(tmp, "base.png")
	if err := os.WriteFile(basePath, img, 0o644); err != nil {
		t.Fatal(err)
	}
	revJob := &ClaimedJob{JobID: "job2", SkillID: "medical-illustration", UserPrompt: "把血管壁加厚", ActionType: "revise"}
	revParams := JobParams{AspectRatio: "1:1", LabelLang: "zh"}
	if _, err := generateWithSeedream(context.Background(), cfg, revJob, revParams, outDir, "", basePath, func(string, int, string) {}); err != nil {
		t.Fatal(err)
	}
	ref, _ := gotBody["image"].(string)
	if !strings.HasPrefix(ref, "data:image/png;base64,") {
		t.Fatalf("expected base image data URL, got %q", truncateStr(ref, 40))
	}
	if gotBody["model"] != "doubao-seedream-5-0-flash-260915" {
		t.Fatalf("default model not applied: %v", gotBody["model"])
	}
}

func TestSeedreamWorkerEndToEnd(t *testing.T) {
	t.Setenv("INFERENCE_SOCKET", "")
	t.Setenv("DEEPSEEK_API_KEY", "")
	t.Setenv("DEEPSEEK_BASE_URL", "")
	t.Setenv("OLLAMA_API_KEY", "")
	t.Setenv("OLLAMA_BASE_URL", "")

	img := makeDummyPNG(t)
	models := make(chan string, 2)
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v3/images/generations" {
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			model, _ := body["model"].(string)
			models <- model
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": []map[string]any{{"url": srv.URL + "/img.png", "size": "2048x1152"}},
			})
			return
		}
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(img)
	}))
	defer srv.Close()

	srvs, cfg, ts, th := newTestServer(t)
	cfg.ArkAPIKey = "k"
	cfg.ArkBaseURL = srv.URL + "/api/v3"
	cfg.ImageBackend = "seedream"
	cfg.ImageModel = "seedream-5.0-flash"
	cfg.WorkerID = "test-worker"

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	tr := &LocalTransport{Hub: srvs.Hub, OutputDir: cfg.OutputDir, UploadsDir: cfg.UploadsDir, PollWait: 300 * time.Millisecond}
	runner := NewWorkerRunner(cfg, tr)
	go runner.Start(ctx)

	fp := strings.Repeat("d", 32)
	_, _, cookies := th.CreateUserAndSession(t, "e2e@lab.edu", fp, 1000)
	resp, created := doJSONReq(t, ts, "POST", "/api/projects", map[string]any{
		"skillId":    "medical-illustration",
		"userPrompt": "小鼠肌性动脉三维横切剖面图，清晰展示血管壁三层结构",
		"imageModel": "seedream-5.5",
		"params":     map[string]any{"aspectRatio": "16:9", "labelLang": "zh-en"},
	}, cookies, map[string]string{"X-Device-FP": fp})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create failed: %d %v", resp.StatusCode, created)
	}
	jobID := created["version"].(map[string]any)["jobId"].(string)

	deadline := time.Now().Add(15 * time.Second)
	var final map[string]any
	for time.Now().Before(deadline) {
		resp, list := doJSONReq(t, ts, "GET", "/api/projects", nil, cookies, map[string]string{"X-Device-FP": fp})
		if resp.StatusCode == 200 {
			if projs, _ := list["projects"].([]any); len(projs) > 0 {
				vers := projs[0].(map[string]any)["versions"].([]any)
				for _, v := range vers {
					vm := v.(map[string]any)
					if vm["jobId"] == jobID && vm["status"] == "succeeded" {
						final = vm
					}
				}
			}
		}
		if final != nil {
			break
		}
		time.Sleep(250 * time.Millisecond)
	}
	if final == nil {
		t.Fatalf("job %s did not complete in time", jobID)
	}
	gotModel := <-models
	if gotModel != "doubao-seedream-5-5-261028" {
		t.Fatalf("worker did not use selected model, got %q", gotModel)
	}
	if final["mainImageUrl"] == "" || final["compiledPrompt"] == "" {
		t.Fatalf("completed version missing artifacts: %#v", final)
	}
	params, _ := final["params"].(map[string]any)
	if params["imageModel"] != "seedream-5.5" {
		t.Fatalf("params imageModel mismatch: %#v", params)
	}
}

// TestRealSeedreamWithPromptCompile exercises the real text-model prompt
// compiler and the real Ark Seedream API. It runs only when explicitly enabled.
func TestRealSeedreamWithPromptCompile(t *testing.T) {
	if os.Getenv("ARK_LIVE_TEST") != "1" || os.Getenv("ARK_API_KEY") == "" {
		t.Skip("set ARK_LIVE_TEST=1 and ARK_API_KEY for paid tests")
	}
	tmp := t.TempDir()
	cfg := &Config{
		ArkAPIKey:  os.Getenv("ARK_API_KEY"),
		ArkBaseURL: os.Getenv("ARK_BASE_URL"),
		ImageModel: "seedream-5.0-flash",
		SkillsDir:  filepath.Join("skills"),
	}
	job := &ClaimedJob{
		JobID:      "real-1",
		SkillID:    "medical-illustration",
		Title:      "Mouse artery cross-section",
		UserPrompt: "小鼠肌性动脉三维横切剖面图，显示内膜内皮细胞、中膜平滑肌细胞与弹性膜、外膜结缔组织，标注 Endothelium、Internal elastic lamina、Smooth muscle、Adventitia",
	}
	params := JobParams{AspectRatio: "4:3", LabelLang: "zh-en", ImageModel: "seedream-5.0-flash"}
	prompt, byLLM := compileSeedreamPrompt(context.Background(), cfg, job, params, "", false)
	t.Logf("compiledByLLM=%v promptLen=%d prompt=%.300s", byLLM, len([]rune(prompt)), prompt)
	if !byLLM {
		t.Fatalf("expected real text-model prompt compilation, got fallback")
	}
	out, err := generateWithSeedream(context.Background(), cfg, job, params, tmp, "", "", func(string, int, string) {})
	if err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(out.MainImagePath)
	if err != nil || st.Size() < 10000 {
		t.Fatalf("generated image missing/small: %v %v", st, err)
	}
	t.Logf("real seedream OK model=%s size=%s bytes=%d", out.ModelLabel, "see qa", st.Size())
}

func TestModelParamsEdgeCases(t *testing.T) {
	s := Server{Cfg: &Config{ImageModel: "seedream-5.0-pro", ArkAPIKey: "mock"}}
	for _, input := range []string{"null", "[]", "", `{"imageModel":"invalid"}`} {
		if got := s.applyImageModelParam(input, ""); got != `{"imageModel":"seedream-5.0-pro"}` {
			t.Errorf("%q: %s", input, got)
		}
	}
	s.Cfg.Production = true
	if got := s.applyImageModelParam(`{"imageModel":"seedream-5.5","aspectRatio":"3:4"}`, "seedream-5.0-flash"); got != `{"aspectRatio":"3:4","imageModel":"seedream-5.0-pro"}` {
		t.Fatal(got)
	}
	s.Cfg.Production = false
	s.Cfg.ImageBackend = "agy"
	if s.Cfg.ImageModelSelectable() {
		t.Fatal("unavailable model picker")
	}
}
