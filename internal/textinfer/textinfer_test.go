package textinfer

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestHTTPModeUsesBeijingSchedule(t *testing.T) {
	t.Setenv("DEEPSEEK_API_KEY", "ds-key")
	t.Setenv("DEEPSEEK_BASE_URL", "")
	t.Setenv("DEEPSEEK_MODEL", "deepseek-flash")
	t.Setenv("OLLAMA_API_KEY", "ol-key")
	t.Setenv("OLLAMA_BASE_URL", "")
	t.Setenv("OLLAMA_MODEL", "deepseek-v4.1-flash")
	t.Setenv("INFERENCE_SOCKET", "")

	var gotModel, gotAuth, gotContent string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/chat/completions" {
			http.NotFound(w, r)
			return
		}
		gotAuth = r.Header.Get("Authorization")
		var body struct {
			Model    string    `json:"model"`
			Messages []Message `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		gotModel = body.Model
		if len(body.Messages) > 0 {
			gotContent = body.Messages[0].Content
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{"message": map[string]any{"role": "assistant", "content": "  hello prompt  "}}},
		})
	}))
	defer srv.Close()

	t.Setenv("DEEPSEEK_BASE_URL", srv.URL)
	t.Setenv("OLLAMA_BASE_URL", srv.URL)

	night := time.Date(2026, 12, 16, 23, 0, 0, 0, time.FixedZone("CST", 8*3600))
	c := &Client{Now: func() time.Time { return night }, HTTPClient: srv.Client()}
	if !c.Available() {
		t.Fatal("client should be available")
	}
	out, err := c.Chat(context.Background(), []Message{{Role: "user", Content: "hi"}}, 512)
	if err != nil {
		t.Fatal(err)
	}
	if out != "hello prompt" {
		t.Fatalf("unexpected content %q", out)
	}
	if gotModel != "deepseek-flash" || gotAuth != "Bearer ds-key" || gotContent != "hi" {
		t.Fatalf("night call mismatch: model=%q auth=%q content=%q", gotModel, gotAuth, gotContent)
	}

	day := time.Date(2026, 12, 16, 10, 0, 0, 0, time.FixedZone("CST", 8*3600))
	c.Now = func() time.Time { return day }
	if _, err := c.Chat(context.Background(), []Message{{Role: "user", Content: "hi"}}, 0); err != nil {
		t.Fatal(err)
	}
	if gotModel != "deepseek-v4.1-flash" || gotAuth != "Bearer ol-key" {
		t.Fatalf("day call mismatch: model=%q auth=%q", gotModel, gotAuth)
	}
}

func TestSocketMode(t *testing.T) {
	dir := t.TempDir()
	sock := filepath.Join(dir, "infer.sock")
	ln, err := net.Listen("unix", sock)
	if err != nil {
		t.Skipf("unix socket unsupported: %v", err)
	}
	defer ln.Close()
	var gotModel string
	var gotMessages int
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			http.NotFound(w, r)
			return
		}
		var body struct {
			Model    string    `json:"model"`
			Messages []Message `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		gotModel = body.Model
		gotMessages = len(body.Messages)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{"message": map[string]any{"content": "from socket"}}},
		})
	})}
	go func() { _ = srv.Serve(ln) }()
	defer srv.Close()

	c := &Client{SocketPath: sock}
	if !c.Available() {
		t.Fatal("socket client should be available")
	}
	out, err := c.Chat(context.Background(), []Message{{Role: "system", Content: "s"}, {Role: "user", Content: "u"}}, 100)
	if err != nil {
		t.Fatal(err)
	}
	if out != "from socket" || gotMessages != 2 || gotModel != "" {
		t.Fatalf("socket mismatch: out=%q model=%q messages=%d", out, gotModel, gotMessages)
	}
}

func TestUnavailable(t *testing.T) {
	t.Setenv("INFERENCE_SOCKET", "")
	t.Setenv("DEEPSEEK_API_KEY", "")
	t.Setenv("DEEPSEEK_BASE_URL", "")
	t.Setenv("OLLAMA_API_KEY", "")
	t.Setenv("OLLAMA_BASE_URL", "")
	c := &Client{SocketPath: filepath.Join(t.TempDir(), "missing.sock")}
	if c.Available() {
		t.Fatal("client should not be available")
	}
	if _, err := c.Chat(context.Background(), []Message{{Role: "user", Content: "x"}}, 0); err == nil || !strings.Contains(err.Error(), "未配置") {
		t.Fatalf("expected unconfigured error, got %v", err)
	}
}
