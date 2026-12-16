package arkimage

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestCatalogAndNormalize(t *testing.T) {
	opts := Options()
	if len(opts) != 3 {
		t.Fatalf("expected 3 models, got %d", len(opts))
	}
	cases := map[string]string{
		"seedream-5.0-flash":                 "seedream-5.0-flash",
		"Seedream-5.0-pro":                   "seedream-5.0-pro",
		"doubao-seedream-5-5-261028":         "seedream-5.5",
		" doubao-seedream-5-0-flash-260915 ": "seedream-5.0-flash",
	}
	for in, want := range cases {
		got, ok := NormalizeKey(in)
		if !ok || got != want {
			t.Fatalf("NormalizeKey(%q) = %q, %v; want %q", in, got, ok, want)
		}
	}
	if _, ok := NormalizeKey("seedream-4.0"); ok {
		t.Fatal("unexpected model accepted")
	}
	if _, ok := NormalizeKey(""); ok {
		t.Fatal("empty model accepted")
	}
}

func TestSizeForAspect(t *testing.T) {
	cases := []struct {
		aspect string
		w, h   float64
	}{
		{"16:9", 16.0 / 9.0, 0},
		{"4:3", 4.0 / 3.0, 0},
		{"3:4", 3.0 / 4.0, 0},
		{"1:1", 1, 0},
		{"183:120", 183.0 / 120.0, 0},
		{"", 4.0 / 3.0, 0},
	}
	for _, tc := range cases {
		got := SizeForAspect(tc.aspect)
		var w, h int
		if _, err := fmt.Sscanf(got, "%dx%d", &w, &h); err != nil {
			t.Fatalf("bad size %q for %q", got, tc.aspect)
		}
		total := w * h
		if total < 921600 || total > 4624220 {
			t.Fatalf("size %q for aspect %q out of range (total=%d)", got, tc.aspect, total)
		}
		ratio := float64(w) / float64(h)
		if diff := ratio - tc.w; diff > 0.08 || diff < -0.08 {
			t.Fatalf("size %q ratio %.3f differs from %.3f", got, ratio, tc.w)
		}
	}
}

func TestGenerateURLDownload(t *testing.T) {
	var gotBody map[string]any
	var gotAuth string
	pngBytes := []byte{0x89, 'P', 'N', 'G', 1, 2, 3}
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v3/images/generations":
			gotAuth = r.Header.Get("Authorization")
			_ = json.NewDecoder(r.Body).Decode(&gotBody)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"model": "doubao-seedream-5-0-flash-260915",
				"data": []map[string]any{{
					"url":           srv.URL + "/file/img.png",
					"size":          "2048x2048",
					"output_format": "png",
				}},
				"usage": map[string]any{"generated_images": 1},
			})
		case "/file/img.png":
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(pngBytes)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	c := New(Config{APIKey: "test-key", BaseURL: srv.URL + "/api/v3", HTTPClient: srv.Client()})
	res, err := c.Generate(context.Background(), GenerateRequest{
		Model:  "seedream-5.0-flash",
		Prompt: "a neuron",
		Size:   "2048x2048",
	})
	if err != nil {
		t.Fatal(err)
	}
	if gotAuth != "Bearer test-key" {
		t.Fatalf("auth header = %q", gotAuth)
	}
	if gotBody["model"] != "doubao-seedream-5-0-flash-260915" || gotBody["prompt"] != "a neuron" || gotBody["size"] != "2048x2048" {
		t.Fatalf("unexpected request body: %#v", gotBody)
	}
	if wm, ok := gotBody["watermark"].(bool); !ok || wm {
		t.Fatalf("watermark should default to false, body=%#v", gotBody)
	}
	if string(res.ImageBytes) != string(pngBytes) || res.MIME != "image/png" || res.Size != "2048x2048" {
		t.Fatalf("unexpected result: %+v", res)
	}
}

func TestGenerateB64AndErrors(t *testing.T) {
	img := []byte{0xff, 0xd8, 0xff, 1}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body["prompt"] == "bad" {
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]any{"code": "ModelNotOpen", "message": "model not active"}})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{{"b64_json": base64.StdEncoding.EncodeToString(img), "size": "1024x1024"}},
		})
	}))
	defer srv.Close()

	c := New(Config{APIKey: "k", BaseURL: srv.URL, HTTPClient: srv.Client()})
	res, err := c.Generate(context.Background(), GenerateRequest{Prompt: "ok", OutputFormat: "jpeg"})
	if err != nil {
		t.Fatal(err)
	}
	if string(res.ImageBytes) != string(img) || res.MIME != "image/jpeg" {
		t.Fatalf("unexpected b64 result: %+v", res)
	}
	_, err = c.Generate(context.Background(), GenerateRequest{Prompt: "bad"})
	if err == nil || !strings.Contains(err.Error(), "ModelNotOpen") {
		t.Fatalf("expected ModelNotOpen error, got %v", err)
	}
	if _, err := c.Generate(context.Background(), GenerateRequest{Model: "nope", Prompt: "x"}); err == nil {
		t.Fatal("expected unsupported model error")
	}
	if _, err := New(Config{}).Generate(context.Background(), GenerateRequest{Prompt: "x"}); err == nil {
		t.Fatal("expected missing key error")
	}
}

// TestRealArkGenerate runs only when explicitly enabled and verifies the real
// Ark API accepts each catalog model. It incurs one image charge per model.
func TestRealArkGenerate(t *testing.T) {
	key := os.Getenv("ARK_API_KEY")
	if os.Getenv("ARK_LIVE_TEST") != "1" || key == "" {
		t.Skip("set ARK_LIVE_TEST=1 and ARK_API_KEY for paid tests")
	}
	c := New(Config{APIKey: key})
	for _, m := range Options() {
		res, err := c.Generate(context.Background(), GenerateRequest{
			Model:        m.Key,
			Prompt:       "A clean flat-design scientific illustration of a neuron synapse, white background, no text",
			Size:         "1K",
			OutputFormat: "png",
		})
		if err != nil {
			t.Fatalf("%s (%s): %v", m.Label, m.ID, err)
		}
		if len(res.ImageBytes) < 1024 {
			t.Fatalf("%s returned suspiciously small image (%d bytes)", m.Label, len(res.ImageBytes))
		}
		t.Logf("%s OK model=%s size=%s mime=%s bytes=%d", m.Label, res.Model, res.Size, res.MIME, len(res.ImageBytes))
	}
}
