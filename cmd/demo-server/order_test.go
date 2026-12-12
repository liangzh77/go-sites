package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func TestOrderPublicReadAuthWriteAndPrivacyFilter(t *testing.T) {
	dataDir := t.TempDir()
	a := newRecommendationsTestApp(t, dataDir)
	handler := a.routes()

	// 1. Unauthenticated GET returns empty non-nil pages with no-store.
	getReq := httptest.NewRequest(http.MethodGet, "/api/demo/order", nil)
	getRec := httptest.NewRecorder()
	handler.ServeHTTP(getRec, getReq)
	if getRec.Code != http.StatusOK {
		t.Fatalf("GET status = %d, want 200, body = %s", getRec.Code, getRec.Body.String())
	}
	if got := getRec.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("Cache-Control = %q, want no-store", got)
	}
	var initial orderPayload
	if err := json.NewDecoder(getRec.Body).Decode(&initial); err != nil {
		t.Fatal(err)
	}
	if initial.Pages == nil || len(initial.Pages) != 0 {
		t.Fatalf("initial pages = %#v, want empty non-nil map", initial.Pages)
	}

	// 2. Unauthenticated PATCH and PUT are rejected with 401.
	for _, method := range []string{http.MethodPatch, http.MethodPut} {
		req := httptest.NewRequest(method, "/api/demo/order", strings.NewReader(`{"page":"AI工具","types":["AI绘画","AI模型"]}`))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("%s without auth status = %d, want 401", method, rec.Code)
		}
	}

	sessionCookie := &http.Cookie{Name: cookieName, Value: a.sessionToken()}

	// 3. Authenticated PATCH updates types and items on public and private pages.
	patch1 := httptest.NewRequest(http.MethodPatch, "/api/demo/order", strings.NewReader(`{"page":"AI工具","types":["AI绘画","AI模型","AI绘画"]}`))
	patch1.AddCookie(sessionCookie)
	rec1 := httptest.NewRecorder()
	handler.ServeHTTP(rec1, patch1)
	if rec1.Code != http.StatusOK {
		t.Fatalf("PATCH 1 status = %d, body = %s", rec1.Code, rec1.Body.String())
	}

	patch2 := httptest.NewRequest(http.MethodPatch, "/api/demo/order", strings.NewReader(`{"page":"AI工具","type":"AI模型","items":["Claude::claude.ai","ChatGPT::chatgpt.com"]}`))
	patch2.AddCookie(sessionCookie)
	rec2 := httptest.NewRecorder()
	handler.ServeHTTP(rec2, patch2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("PATCH 2 status = %d, body = %s", rec2.Code, rec2.Body.String())
	}

	// Mark only Motion Studio as recommended; AI 雷达 stays unrecommended private.
	recPatch := httptest.NewRequest(http.MethodPatch, "/api/demo/recommendations", strings.NewReader(`{"key":"Motion Studio::https://liangz77.cn/motion-studio/","recommended":true}`))
	recPatch.AddCookie(sessionCookie)
	recPatchRec := httptest.NewRecorder()
	handler.ServeHTTP(recPatchRec, recPatch)
	if recPatchRec.Code != http.StatusOK {
		t.Fatalf("recommendations PATCH status = %d, body = %s", recPatchRec.Code, recPatchRec.Body.String())
	}

	patchPrivate := httptest.NewRequest(http.MethodPatch, "/api/demo/order", strings.NewReader(`{"page":"我的","type":"应用","items":["Motion Studio::https://liangz77.cn/motion-studio/","AI 雷达::https://liangz77.cn/ai-radar/"]}`))
	patchPrivate.AddCookie(sessionCookie)
	recPrivate := httptest.NewRecorder()
	handler.ServeHTTP(recPrivate, patchPrivate)
	if recPrivate.Code != http.StatusOK {
		t.Fatalf("PATCH private status = %d, body = %s", recPrivate.Code, recPrivate.Body.String())
	}

	patchDemo := httptest.NewRequest(http.MethodPatch, "/api/demo/order", strings.NewReader(`{"page":"演示","type":"演示","items":["demo::secret-demo"]}`))
	patchDemo.AddCookie(sessionCookie)
	recDemo := httptest.NewRecorder()
	handler.ServeHTTP(recDemo, patchDemo)
	if recDemo.Code != http.StatusOK {
		t.Fatalf("PATCH demo status = %d, body = %s", recDemo.Code, recDemo.Body.String())
	}

	patchRecPage := httptest.NewRequest(http.MethodPatch, "/api/demo/order", strings.NewReader(`{"page":"推荐","types":["我的","演示","AI工具"],"type":"我的","items":["Motion Studio::https://liangz77.cn/motion-studio/"]}`))
	patchRecPage.AddCookie(sessionCookie)
	recRecPage := httptest.NewRecorder()
	handler.ServeHTTP(recRecPage, patchRecPage)
	if recRecPage.Code != http.StatusOK {
		t.Fatalf("PATCH rec page status = %d, body = %s", recRecPage.Code, recRecPage.Body.String())
	}

	// 4. Unauthenticated GET across fresh app instance sees public order, recommended items from 我的,
	// and NEVER non-recommended private items or 演示.
	a2 := newRecommendationsTestApp(t, dataDir)
	pubReq := httptest.NewRequest(http.MethodGet, "/api/demo/order", nil)
	pubRec := httptest.NewRecorder()
	a2.routes().ServeHTTP(pubRec, pubReq)
	if pubRec.Code != http.StatusOK {
		t.Fatalf("public GET status = %d, body = %s", pubRec.Code, pubRec.Body.String())
	}
	var pubPayload orderPayload
	if err := json.NewDecoder(pubRec.Body).Decode(&pubPayload); err != nil {
		t.Fatal(err)
	}
	if _, leaked := pubPayload.Pages["演示"]; leaked {
		t.Fatalf("unauthenticated GET leaked 演示 page: %#v", pubPayload.Pages)
	}
	if want := []string{"Motion Studio::https://liangz77.cn/motion-studio/"}; !reflect.DeepEqual(pubPayload.Pages["我的"].Items["应用"], want) {
		t.Fatalf("public 我的 items = %#v, want only recommended %#v", pubPayload.Pages["我的"].Items["应用"], want)
	}
	if want := []string{"AI绘画", "AI模型"}; !reflect.DeepEqual(pubPayload.Pages["AI工具"].Types, want) {
		t.Fatalf("AI工具 types = %#v, want %#v", pubPayload.Pages["AI工具"].Types, want)
	}
	if want := []string{"Claude::claude.ai", "ChatGPT::chatgpt.com"}; !reflect.DeepEqual(pubPayload.Pages["AI工具"].Items["AI模型"], want) {
		t.Fatalf("AI工具 items = %#v, want %#v", pubPayload.Pages["AI工具"].Items["AI模型"], want)
	}
	if want := []string{"我的", "AI工具"}; !reflect.DeepEqual(pubPayload.Pages["推荐"].Types, want) {
		t.Fatalf("推荐 public types = %#v, want %#v", pubPayload.Pages["推荐"].Types, want)
	}
	if want := []string{"Motion Studio::https://liangz77.cn/motion-studio/"}; !reflect.DeepEqual(pubPayload.Pages["推荐"].Items["我的"], want) {
		t.Fatalf("推荐 public 我的 items = %#v, want %#v", pubPayload.Pages["推荐"].Items["我的"], want)
	}

	// 5. Authenticated GET sees both public and private pages intact.
	authReq := httptest.NewRequest(http.MethodGet, "/api/demo/order", nil)
	authReq.AddCookie(sessionCookie)
	authRec := httptest.NewRecorder()
	a2.routes().ServeHTTP(authRec, authReq)
	if authRec.Code != http.StatusOK {
		t.Fatalf("auth GET status = %d, body = %s", authRec.Code, authRec.Body.String())
	}
	var authPayload orderPayload
	if err := json.NewDecoder(authRec.Body).Decode(&authPayload); err != nil {
		t.Fatal(err)
	}
	if want := []string{"Motion Studio::https://liangz77.cn/motion-studio/", "AI 雷达::https://liangz77.cn/ai-radar/"}; !reflect.DeepEqual(authPayload.Pages["我的"].Items["应用"], want) {
		t.Fatalf("auth 我的 items = %#v, want %#v", authPayload.Pages["我的"].Items["应用"], want)
	}

	// 6. Authenticated PUT replaces order map cleanly.
	putReq := httptest.NewRequest(http.MethodPut, "/api/demo/order", strings.NewReader(`{"pages":{"实用工具":{"types":["其他","工具"]}}}`))
	putReq.AddCookie(sessionCookie)
	putRec := httptest.NewRecorder()
	handler.ServeHTTP(putRec, putReq)
	if putRec.Code != http.StatusOK {
		t.Fatalf("PUT status = %d, body = %s", putRec.Code, putRec.Body.String())
	}
	var replaced orderPayload
	if err := json.NewDecoder(putRec.Body).Decode(&replaced); err != nil {
		t.Fatal(err)
	}
	if len(replaced.Pages) != 1 || !reflect.DeepEqual(replaced.Pages["实用工具"].Types, []string{"其他", "工具"}) {
		t.Fatalf("replaced pages = %#v", replaced.Pages)
	}
}

func TestOrderValidation(t *testing.T) {
	a := newRecommendationsTestApp(t, t.TempDir())
	handler := a.routes()
	sessionCookie := &http.Cookie{Name: cookieName, Value: a.sessionToken()}

	cases := []struct {
		name   string
		method string
		body   string
	}{
		{"invalid json", http.MethodPatch, `{bad`},
		{"empty page", http.MethodPatch, `{"page":"   ","types":["A"]}`},
		{"missing types and items", http.MethodPatch, `{"page":"AI工具"}`},
		{"items without type", http.MethodPatch, `{"page":"AI工具","items":["A::a"]}`},
		{"empty item key", http.MethodPatch, `{"page":"AI工具","type":"AI模型","items":["  "]}`},
		{"empty type key", http.MethodPatch, `{"page":"AI工具","types":[""]}`},
		{"missing pages on put", http.MethodPut, `{}`},
		{"empty page on put", http.MethodPut, `{"pages":{"":{"types":["A"]}}}`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, "/api/demo/order", strings.NewReader(tc.body))
			req.AddCookie(sessionCookie)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400, body = %s", rec.Code, rec.Body.String())
			}
		})
	}
}
