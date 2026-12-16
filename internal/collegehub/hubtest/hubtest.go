package hubtest

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/liangzh77/go-sites/internal/collegehub"
	"github.com/liangzh77/go-sites/internal/collegehub/hub"
)

// TestHub bundles a real temporary SQLite college-hub server for seamless unit/integration
// testing across all four tools without requiring any external background process.
type TestHub struct {
	Store         *hub.Store
	Auth          *hub.AuthManager
	Server        *hub.Server
	HTTPServer    *httptest.Server
	InternalToken string
	AdminPassword string
}

// New spins up a real SQLite-backed college-hub httptest.Server tied to t.Cleanup.
func New(t *testing.T) *TestHub {
	t.Helper()
	tmp := t.TempDir()
	st, err := hub.OpenStore(filepath.Join(tmp, "college_hub.db"))
	if err != nil {
		t.Fatalf("hubtest OpenStore: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	adminPass := "test-hub-admin"
	auth, err := hub.NewAuthManager(filepath.Join(tmp, "cookie.secret"), false, adminPass)
	if err != nil {
		t.Fatalf("hubtest NewAuthManager: %v", err)
	}
	internalToken := "test-internal-secret"
	srv := hub.NewServer(hub.ServerConfig{
		Production:       false,
		EnableSandboxPay: true,
		InternalToken:    internalToken,
		SandboxSecret:    "test-sandbox-secret",
		CookieOpts: collegehub.CookieOptions{
			Production:      false,
			ScopedPathsOnly: false,
		},
	}, st, auth, hub.NewMailer(hub.SMTPConfig{}))

	ts := httptest.NewServer(srv)
	t.Cleanup(ts.Close)

	return &TestHub{
		Store:         st,
		Auth:          auth,
		Server:        srv,
		HTTPServer:    ts,
		InternalToken: internalToken,
		AdminPassword: adminPass,
	}
}

// NewClient creates a collegehub.Client wired to this TestHub for appID.
func (h *TestHub) NewClient(appID string) *collegehub.Client {
	return &collegehub.Client{
		BaseURL:       h.HTTPServer.URL,
		InternalToken: h.InternalToken,
		AppID:         appID,
		CookieOpts: collegehub.CookieOptions{
			Production:      false,
			ScopedPathsOnly: false,
		},
		HTTPClient: h.HTTPServer.Client(),
	}
}

// CreateUserAndSession registers a user directly via Store (getting default trial credits + optional extra credits)
// and returns userID, rawSessionToken, and ready-to-attach cookies.
func (h *TestHub) CreateUserAndSession(t *testing.T, email, fpHash string, extraCredits int) (userID string, sessionToken string, cookies []*http.Cookie) {
	t.Helper()
	ctx := context.Background()
	code, _, err := h.Store.PrepareEmailCode(ctx, h.Auth, collegehub.SendCodeRequest{
		Email:   email,
		Purpose: "register",
		FPHash:  fpHash,
		IP:      "127.0.0.1",
	})
	if err != nil {
		t.Fatalf("CreateUserAndSession PrepareEmailCode: %v", err)
	}
	res, err := h.Store.CompleteRegistration(ctx, h.Auth, hub.CompleteRegistrationInput{
		Email:  email,
		Code:   code,
		FPHash: fpHash,
		IP:     "127.0.0.1",
	})
	if err != nil {
		t.Fatalf("CreateUserAndSession CompleteRegistration: %v", err)
	}
	if extraCredits > 0 {
		if _, err := h.Store.AdminAdjustCredits(ctx, res.UserID, extraCredits, "test", "test seed credits"); err != nil {
			t.Fatalf("CreateUserAndSession AdminAdjustCredits: %v", err)
		}
	}
	cookies = []*http.Cookie{
		{Name: collegehub.SessionCookieName, Value: res.SessionToken, Path: "/"},
		{Name: collegehub.DeviceCookieName, Value: res.DeviceToken, Path: "/"},
	}
	return res.UserID, res.SessionToken, cookies
}

// SetClock sets a controllable clock on the underlying Store.
func (h *TestHub) SetClock(fn func() time.Time) {
	h.Store.NowFunc = fn
}
