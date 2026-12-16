package main

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/liangzh77/go-sites/internal/collegehub"
	"github.com/liangzh77/go-sites/internal/collegehub/hub"
)

func TestCollegeHubFrontendAndPublicAdminHTTPFlows(t *testing.T) {
	tmp := t.TempDir()
	st, err := hub.OpenStore(filepath.Join(tmp, "college_hub.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	auth, err := hub.NewAuthManager(filepath.Join(tmp, "cookie.secret"), false, "ops-pass-123")
	if err != nil {
		t.Fatal(err)
	}
	sub, err := fs.Sub(embeddedWebFS, "web")
	if err != nil {
		t.Fatal(err)
	}
	srv := hub.NewServer(hub.ServerConfig{
		Production:    false,
		InternalToken: "int-secret",
		SandboxSecret: "sbx-secret",
		CookieOpts:    collegehub.CookieOptions{Production: false},
		WebFS:         sub,
	}, st, auth, hub.NewMailer(hub.SMTPConfig{}))

	// 1. Verify SPA pages & embedded assets serve 200 OK
	for _, p := range []string{"/", "/login", "/register", "/recover", "/account", "/billing", "/ledger", "/deactivate", "/delete", "/admin/", "/hub.css", "/hub.js", "/admin.js", "/assets/account-bar.js", "/assets/account-bar.css"} {
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, p, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s = %d, want 200", p, rec.Code)
		}
	}

	// 2. Verify /internal/ path through static handler returns 404
	recInt := httptest.NewRecorder()
	srv.ServeHTTP(recInt, httptest.NewRequest(http.MethodGet, "/internal/v1/actor/resolve", nil))
	if recInt.Code != http.StatusNotFound && recInt.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET /internal/v1/actor/resolve = %d", recInt.Code)
	}

	// 3. Public catalog check (verifies default seeded prices & products)
	recCat := httptest.NewRecorder()
	srv.ServeHTTP(recCat, httptest.NewRequest(http.MethodGet, "/api/catalog", nil))
	if recCat.Code != http.StatusOK || !strings.Contains(recCat.Body.String(), `"sub_monthly"`) || !strings.Contains(recCat.Body.String(), `"pack_large"`) {
		t.Fatalf("unexpected catalog: %d %s", recCat.Code, recCat.Body.String())
	}

	// 4. Admin login -> generate redeem codes -> user register via HTTP -> redeem code
	recAL := httptest.NewRecorder()
	srv.ServeHTTP(recAL, httptest.NewRequest(http.MethodPost, "/api/admin/login", bytes.NewBufferString(`{"password":"ops-pass-123"}`)))
	if recAL.Code != http.StatusOK {
		t.Fatalf("admin login = %d %s", recAL.Code, recAL.Body.String())
	}
	adminCookies := recAL.Result().Cookies()

	reqGen := httptest.NewRequest(http.MethodPost, "/api/admin/redeem-codes/generate", bytes.NewBufferString(`{"productId":"pack_small","count":1,"note":"ci"}`))
	for _, c := range adminCookies {
		reqGen.AddCookie(c)
	}
	recGen := httptest.NewRecorder()
	srv.ServeHTTP(recGen, reqGen)
	if recGen.Code != http.StatusCreated {
		t.Fatalf("generate codes = %d %s", recGen.Code, recGen.Body.String())
	}
	var genOut struct {
		Codes []string `json:"codes"`
	}
	_ = json.Unmarshal(recGen.Body.Bytes(), &genOut)
	if len(genOut.Codes) != 1 {
		t.Fatalf("expected 1 code, got %+v", genOut)
	}

	// Send code & register user
	recSend := httptest.NewRecorder()
	srv.ServeHTTP(recSend, httptest.NewRequest(http.MethodPost, "/api/auth/send-code", bytes.NewBufferString(`{"email":"hubhttp@univ.edu","purpose":"register"}`)))
	var sendOut struct {
		DevCode string `json:"devCode"`
	}
	_ = json.Unmarshal(recSend.Body.Bytes(), &sendOut)

	recReg := httptest.NewRecorder()
	srv.ServeHTTP(recReg, httptest.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewBufferString(`{"email":"hubhttp@univ.edu","code":"`+sendOut.DevCode+`","returnTo":"/figure-studio/"}`)))
	if recReg.Code != http.StatusOK {
		t.Fatalf("register = %d %s", recReg.Code, recReg.Body.String())
	}
	userCookies := recReg.Result().Cookies()

	// Redeem code -> balance jumps from 300 -> 1300
	reqRed := httptest.NewRequest(http.MethodPost, "/api/billing/redeem", bytes.NewBufferString(`{"code":"`+genOut.Codes[0]+`"}`))
	for _, c := range userCookies {
		reqRed.AddCookie(c)
	}
	recRed := httptest.NewRecorder()
	srv.ServeHTTP(recRed, reqRed)
	if recRed.Code != http.StatusOK {
		t.Fatalf("redeem = %d %s", recRed.Code, recRed.Body.String())
	}
	var redOut struct {
		Balance collegehub.CreditBalance `json:"balance"`
	}
	_ = json.Unmarshal(recRed.Body.Bytes(), &redOut)
	if redOut.Balance.Available != 1300 || redOut.Balance.PermanentAvailable != 1300 {
		t.Fatalf("expected 1300 permanent credits after redeem, got %+v", redOut.Balance)
	}
}
