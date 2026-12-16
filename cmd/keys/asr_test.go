package main

import (
	"context"
	"encoding/binary"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPrivateASR(t *testing.T) {
	s := testStore(t)
	a := &app{store: s, detector: newDetector()}
	call := func(allowed bool, b string) int {
		req := httptest.NewRequest("POST", "/v1/tools/asr", strings.NewReader(b))
		req.Header.Set("Content-Type", "application/octet-stream")
		if allowed {
			req = req.WithContext(context.WithValue(req.Context(), asrCaller{}, true))
		}
		w := httptest.NewRecorder()
		a.localASR(w, req)
		if w.Code == 200 && strings.TrimSpace(w.Body.String()) != `{"text":"转写结果"}` {
			t.Fatal("unexpected response", w.Body)
		}
		return w.Code
	}
	if call(false, "ab") != 403 || call(true, "ab") != 428 || call(true, "a") != 400 || call(true, strings.Repeat("a", pcmLimit+2)) != 400 {
		t.Fatal("permissions or size")
	}
	p, e := s.createProvider(ProviderInput{Name: "deepseek", PresetID: "deepseek", BaseURL: "https://api.deepseek.com", AuthMode: authBearer, Protocol: protocolOpenAIChat})
	if e != nil {
		t.Fatal(e)
	}
	v := "synthetic-key"
	k, e := s.createAPIKey(p.ID, APIKeyInput{Alias: "deepseek", Secret: &v})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.db.Exec("INSERT INTO inference_grant VALUES(1,?,?,?,?)", k.ID, "test", k.ID, "test"); e != nil {
		t.Fatal(e)
	}
	a.detector.reviewClient = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.String() != "https://api.deepseek.com/v1/tools/asr" || r.Header.Get("Authorization") != "Bearer synthetic-key" {
			t.Fatal("unexpected destination or auth")
		}
		file, _, e := r.FormFile("file")
		if e != nil {
			t.Fatal(e)
		}
		defer file.Close()
		wav, _ := io.ReadAll(file)
		if len(wav) != 48 || string(wav[:4]) != "RIFF" || binary.LittleEndian.Uint32(wav[24:]) != 16000 || binary.LittleEndian.Uint32(wav[40:]) != 4 || string(wav[44:]) != "abcd" {
			t.Fatal("malformed WAV")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"text":"转写结果","request_id":"private"}`))}, nil
	})}
	if code := call(true, "abcd"); code != 200 {
		t.Fatal("ASR", code)
	}
	if _, e = s.db.Exec("UPDATE api_keys SET enabled=0"); e != nil || call(true, "abcd") != 503 {
		t.Fatal("disabled key", e)
	}
}
