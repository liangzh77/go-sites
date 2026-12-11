package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func newRecommendationsTestApp(t *testing.T, dataDir string) *app {
	t.Helper()
	return &app{
		dataDir:       dataDir,
		demosDir:      filepath.Join(dataDir, "demos"),
		manifestPath:  filepath.Join(dataDir, "manifest.json"),
		adminPassword: "secret-password",
		sessionSecret: []byte("test-secret"),
		publicOrigin:  "https://example.test",
	}
}

func TestRecommendationsPublicReadAndAuthWrite(t *testing.T) {
	dataDir := t.TempDir()
	a := newRecommendationsTestApp(t, dataDir)
	handler := a.routes()

	// 1. Unauthenticated GET works and returns empty overrides with no-store.
	getReq := httptest.NewRequest(http.MethodGet, "/api/demo/recommendations", nil)
	getRec := httptest.NewRecorder()
	handler.ServeHTTP(getRec, getReq)
	if getRec.Code != http.StatusOK {
		t.Fatalf("GET status = %d, want 200, body = %s", getRec.Code, getRec.Body.String())
	}
	if got := getRec.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("Cache-Control = %q, want no-store", got)
	}
	var initial recommendationsPayload
	if err := json.NewDecoder(getRec.Body).Decode(&initial); err != nil {
		t.Fatal(err)
	}
	if initial.Overrides == nil || len(initial.Overrides) != 0 {
		t.Fatalf("initial overrides = %#v, want empty non-nil map", initial.Overrides)
	}

	// 2. Unauthenticated PATCH and PUT are rejected with 401.
	for _, method := range []string{http.MethodPatch, http.MethodPut} {
		req := httptest.NewRequest(method, "/api/demo/recommendations", strings.NewReader(`{"key":"A::https://a.test","recommended":true}`))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("%s without auth status = %d, want 401", method, rec.Code)
		}
	}

	// 3. Authenticated PATCH persists and is visible to unauthenticated GET.
	sessionCookie := &http.Cookie{Name: cookieName, Value: a.sessionToken()}

	patch1 := httptest.NewRequest(http.MethodPatch, "/api/demo/recommendations", strings.NewReader(`{"key":"ChatGPT::https://chatgpt.com","recommended":true}`))
	patch1.AddCookie(sessionCookie)
	patchRec1 := httptest.NewRecorder()
	handler.ServeHTTP(patchRec1, patch1)
	if patchRec1.Code != http.StatusOK {
		t.Fatalf("PATCH 1 status = %d, body = %s", patchRec1.Code, patchRec1.Body.String())
	}

	patch2 := httptest.NewRequest(http.MethodPatch, "/api/demo/recommendations", strings.NewReader(`{"key":"Claude::https://claude.ai","recommended":false}`))
	patch2.AddCookie(sessionCookie)
	patchRec2 := httptest.NewRecorder()
	handler.ServeHTTP(patchRec2, patch2)
	if patchRec2.Code != http.StatusOK {
		t.Fatalf("PATCH 2 status = %d, body = %s", patchRec2.Code, patchRec2.Body.String())
	}

	// 4. Verify persistence across a fresh app instance (simulating restart / another client).
	a2 := newRecommendationsTestApp(t, dataDir)
	getReq2 := httptest.NewRequest(http.MethodGet, "/api/demo/recommendations", nil)
	getRec2 := httptest.NewRecorder()
	a2.routes().ServeHTTP(getRec2, getReq2)
	if getRec2.Code != http.StatusOK {
		t.Fatalf("GET after restart status = %d, body = %s", getRec2.Code, getRec2.Body.String())
	}
	var persisted recommendationsPayload
	if err := json.NewDecoder(getRec2.Body).Decode(&persisted); err != nil {
		t.Fatal(err)
	}
	if len(persisted.Overrides) != 2 || !persisted.Overrides["ChatGPT::https://chatgpt.com"] || persisted.Overrides["Claude::https://claude.ai"] {
		t.Fatalf("persisted overrides = %#v", persisted.Overrides)
	}

	// 5. Authenticated PUT replaces overrides map cleanly.
	putReq := httptest.NewRequest(http.MethodPut, "/api/demo/recommendations", strings.NewReader(`{"overrides":{"Only::https://only.test":true}}`))
	putReq.AddCookie(sessionCookie)
	putRec := httptest.NewRecorder()
	handler.ServeHTTP(putRec, putReq)
	if putRec.Code != http.StatusOK {
		t.Fatalf("PUT status = %d, body = %s", putRec.Code, putRec.Body.String())
	}
	var replaced recommendationsPayload
	if err := json.NewDecoder(putRec.Body).Decode(&replaced); err != nil {
		t.Fatal(err)
	}
	if len(replaced.Overrides) != 1 || !replaced.Overrides["Only::https://only.test"] {
		t.Fatalf("replaced overrides = %#v", replaced.Overrides)
	}
}

func TestRecommendationsValidation(t *testing.T) {
	a := newRecommendationsTestApp(t, t.TempDir())
	handler := a.routes()
	sessionCookie := &http.Cookie{Name: cookieName, Value: a.sessionToken()}

	cases := []struct {
		name   string
		method string
		body   string
	}{
		{"invalid json", http.MethodPatch, `{bad`},
		{"empty key", http.MethodPatch, `{"key":"   ","recommended":true}`},
		{"missing recommended", http.MethodPatch, `{"key":"A::https://a.test"}`},
		{"missing overrides on put", http.MethodPut, `{}`},
		{"empty key on put", http.MethodPut, `{"overrides":{"":true}}`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, "/api/demo/recommendations", strings.NewReader(tc.body))
			req.AddCookie(sessionCookie)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400, body = %s", rec.Code, rec.Body.String())
			}
		})
	}
}
