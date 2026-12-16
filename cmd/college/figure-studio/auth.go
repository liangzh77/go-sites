package main

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	DeviceCookieName  = "fs_device"
	SessionCookieName = "fs_session"
	AdminCookieName   = "fs_admin"
)

type AuthManager struct {
	secret        []byte
	production    bool
	adminPassword string

	mu            sync.Mutex
	adminAttempts map[string][]time.Time
}

func NewAuthManager(secretPath string, production bool, adminPassword string) (*AuthManager, error) {
	sec, err := loadOrCreateSecret(secretPath)
	if err != nil {
		return nil, err
	}
	return &AuthManager{
		secret:        sec,
		production:    production,
		adminPassword: strings.TrimSpace(adminPassword),
		adminAttempts: map[string][]time.Time{},
	}, nil
}

func loadOrCreateSecret(path string) ([]byte, error) {
	if b, err := os.ReadFile(path); err == nil && len(strings.TrimSpace(string(b))) >= 32 {
		return []byte(strings.TrimSpace(string(b))), nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return nil, err
	}
	hexStr := hex.EncodeToString(raw)
	if err := os.WriteFile(path, []byte(hexStr+"\n"), 0o600); err != nil {
		return nil, err
	}
	return []byte(hexStr), nil
}

func NewRandomToken(nBytes int) string {
	b := make([]byte, nBytes)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func NewSixDigitCode() string {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "482913"
	}
	return fmt.Sprintf("%06d", n.Int64())
}

func HashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func (a *AuthManager) sign(payload string) string {
	mac := hmac.New(sha256.New, a.secret)
	mac.Write([]byte(payload))
	return payload + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func (a *AuthManager) verify(token string) (string, bool) {
	idx := strings.LastIndexByte(token, '.')
	if idx <= 0 || idx >= len(token)-1 {
		return "", false
	}
	payload := token[:idx]
	sig := token[idx+1:]
	expected := a.sign(payload)
	if subtle.ConstantTimeCompare([]byte(token), []byte(expected)) != 1 {
		_ = sig
		return "", false
	}
	return payload, true
}

func (a *AuthManager) SignDeviceToken(deviceID string) string {
	return a.sign("dev:" + deviceID)
}

func (a *AuthManager) VerifyDeviceToken(tok string) (string, bool) {
	payload, ok := a.verify(strings.TrimSpace(tok))
	if !ok || !strings.HasPrefix(payload, "dev:") {
		return "", false
	}
	id := strings.TrimPrefix(payload, "dev:")
	if id == "" {
		return "", false
	}
	return id, true
}

func (a *AuthManager) ExtractVerifiedDeviceID(r *http.Request) (deviceID string, fromCookie bool) {
	if c, err := r.Cookie(DeviceCookieName); err == nil && c.Value != "" {
		if id, ok := a.VerifyDeviceToken(c.Value); ok {
			return id, true
		}
	}
	if hdr := strings.TrimSpace(r.Header.Get("X-Device-Token")); hdr != "" {
		if id, ok := a.VerifyDeviceToken(hdr); ok {
			return id, false
		}
	}
	return "", false
}

func (a *AuthManager) ExtractUserSessionToken(r *http.Request) string {
	if c, err := r.Cookie(SessionCookieName); err == nil && strings.TrimSpace(c.Value) != "" {
		return strings.TrimSpace(c.Value)
	}
	return ""
}

func (a *AuthManager) SetDeviceCookie(w http.ResponseWriter, signedToken string) {
	http.SetCookie(w, &http.Cookie{
		Name:     DeviceCookieName,
		Value:    signedToken,
		Path:     "/",
		MaxAge:   365 * 86400,
		HttpOnly: true,
		Secure:   a.production,
		SameSite: http.SameSiteLaxMode,
	})
}

func (a *AuthManager) SetUserSessionCookie(w http.ResponseWriter, rawToken string) {
	maxAge := 30 * 86400
	if rawToken == "" {
		maxAge = -1
	}
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    rawToken,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   a.production,
		SameSite: http.SameSiteLaxMode,
	})
}

func (a *AuthManager) AdminConfigured() bool {
	return a.adminPassword != ""
}

func (a *AuthManager) VerifyAdminPassword(ip, password string) (ok bool, rateLimited bool) {
	now := time.Now()
	a.mu.Lock()
	var kept []time.Time
	for _, t := range a.adminAttempts[ip] {
		if now.Sub(t) < 10*time.Minute {
			kept = append(kept, t)
		}
	}
	if len(kept) >= 8 {
		a.adminAttempts[ip] = kept
		a.mu.Unlock()
		return false, true
	}
	a.adminAttempts[ip] = kept
	a.mu.Unlock()

	if subtle.ConstantTimeCompare([]byte(password), []byte(a.adminPassword)) == 1 {
		return true, false
	}

	a.mu.Lock()
	a.adminAttempts[ip] = append(a.adminAttempts[ip], now)
	a.mu.Unlock()
	return false, false
}

func (a *AuthManager) SignAdminCookieValue(ttl time.Duration) string {
	exp := time.Now().Add(ttl).Unix()
	return a.sign("adm:" + strconv.FormatInt(exp, 10))
}

func (a *AuthManager) SetAdminCookie(w http.ResponseWriter, value string) {
	maxAge := 12 * 3600
	if value == "" {
		maxAge = -1
	}
	http.SetCookie(w, &http.Cookie{
		Name:     AdminCookieName,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   a.production,
		SameSite: http.SameSiteLaxMode,
	})
}

func (a *AuthManager) IsAdminRequest(r *http.Request) bool {
	if !a.AdminConfigured() {
		return false
	}
	c, err := r.Cookie(AdminCookieName)
	if err != nil || c.Value == "" {
		return false
	}
	payload, ok := a.verify(c.Value)
	if !ok || !strings.HasPrefix(payload, "adm:") {
		return false
	}
	exp, err := strconv.ParseInt(strings.TrimPrefix(payload, "adm:"), 10, 64)
	return err == nil && exp > time.Now().Unix()
}

func (a *AuthManager) CheckSameOrigin(r *http.Request) bool {
	if !a.production {
		return true
	}
	origin := strings.TrimSpace(r.Header.Get("Origin"))
	if origin == "" {
		return true
	}
	u, err := url.Parse(origin)
	if err != nil {
		return false
	}
	return strings.EqualFold(u.Host, r.Host)
}

func ClientIP(r *http.Request) string {
	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		if first, _, ok := strings.Cut(xff, ","); ok {
			return strings.TrimSpace(first)
		}
		return xff
	}
	if xri := strings.TrimSpace(r.Header.Get("X-Real-IP")); xri != "" {
		return xri
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}
	return r.RemoteAddr
}
