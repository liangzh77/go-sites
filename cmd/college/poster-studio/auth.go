package main

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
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
	DeviceCookieName  = "ps_did"
	SessionCookieName = "ps_sess"
	AdminCookieName   = "ps_admin"
)

type loginBucket struct {
	failures  int
	resetUnix int64
}

type Authenticator struct {
	Production    bool
	WorkerToken   string
	AdminPassword string
	Secret        []byte

	mu           sync.Mutex
	adminBuckets map[string]*loginBucket
}

func NewAuthenticator(production bool, workerToken, adminPassword, cookieSecret, secretFileDir string) *Authenticator {
	sec := resolveCookieSecret(cookieSecret, workerToken, secretFileDir)
	return &Authenticator{
		Production:    production,
		WorkerToken:   strings.TrimSpace(workerToken),
		AdminPassword: strings.TrimSpace(adminPassword),
		Secret:        sec,
		adminBuckets:  make(map[string]*loginBucket),
	}
}

func resolveCookieSecret(explicit, workerToken, secretFileDir string) []byte {
	if s := strings.TrimSpace(explicit); s != "" {
		sum := sha256.Sum256([]byte("poster-cookie:" + s))
		return sum[:]
	}
	if secretFileDir != "" {
		p := filepath.Join(secretFileDir, "cookie.secret")
		if b, err := os.ReadFile(p); err == nil && len(strings.TrimSpace(string(b))) >= 32 {
			sum := sha256.Sum256([]byte(strings.TrimSpace(string(b))))
			return sum[:]
		}
		var rnd [32]byte
		if _, err := rand.Read(rnd[:]); err == nil {
			hexStr := hex.EncodeToString(rnd[:])
			_ = os.MkdirAll(secretFileDir, 0o700)
			if err := os.WriteFile(p, []byte(hexStr+"\n"), 0o600); err == nil {
				sum := sha256.Sum256([]byte(hexStr))
				return sum[:]
			}
		}
	}
	if s := strings.TrimSpace(workerToken); s != "" {
		sum := sha256.Sum256([]byte("poster-worker-derived:" + s))
		return sum[:]
	}
	var rnd [32]byte
	_, _ = rand.Read(rnd[:])
	return rnd[:]
}

func (a *Authenticator) signMAC(payload string) string {
	mac := hmac.New(sha256.New, a.Secret)
	_, _ = mac.Write([]byte(payload))
	return hex.EncodeToString(mac.Sum(nil)[:16])
}

func (a *Authenticator) SignDeviceToken(deviceID string) string {
	if deviceID == "" {
		return ""
	}
	return deviceID + "." + a.signMAC("dev:"+deviceID)
}

func (a *Authenticator) VerifyDeviceToken(token string) string {
	token = strings.TrimSpace(token)
	dot := strings.IndexByte(token, '.')
	if dot <= 0 || dot+1 >= len(token) {
		return ""
	}
	devID := token[:dot]
	gotSig := token[dot+1:]
	wantSig := a.signMAC("dev:" + devID)
	if len(gotSig) != len(wantSig) || subtle.ConstantTimeCompare([]byte(gotSig), []byte(wantSig)) != 1 {
		return ""
	}
	return devID
}

func (a *Authenticator) ExtractVerifiedDeviceID(r *http.Request) (deviceID string, fromCookie bool) {
	if c, err := r.Cookie(DeviceCookieName); err == nil && c.Value != "" {
		if id := a.VerifyDeviceToken(c.Value); id != "" {
			return id, true
		}
	}
	if hdr := strings.TrimSpace(r.Header.Get("X-Device-Token")); hdr != "" {
		if id := a.VerifyDeviceToken(hdr); id != "" {
			return id, false
		}
	}
	if q := strings.TrimSpace(r.URL.Query().Get("dt")); q != "" {
		if id := a.VerifyDeviceToken(q); id != "" {
			return id, false
		}
	}
	return "", false
}

func (a *Authenticator) ExtractUserSessionToken(r *http.Request) string {
	c, err := r.Cookie(SessionCookieName)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(c.Value)
}

func (a *Authenticator) SetDeviceCookie(w http.ResponseWriter, signedToken string) {
	if signedToken == "" {
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     DeviceCookieName,
		Value:    signedToken,
		Path:     "/",
		MaxAge:   400 * 86400,
		HttpOnly: true,
		Secure:   a.Production,
		SameSite: http.SameSiteLaxMode,
	})
}

func (a *Authenticator) SetUserSessionCookie(w http.ResponseWriter, rawToken string) {
	if rawToken == "" {
		http.SetCookie(w, &http.Cookie{
			Name:     SessionCookieName,
			Value:    "",
			Path:     "/",
			MaxAge:   -1,
			HttpOnly: true,
			Secure:   a.Production,
			SameSite: http.SameSiteLaxMode,
		})
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    rawToken,
		Path:     "/",
		MaxAge:   30 * 86400,
		HttpOnly: true,
		Secure:   a.Production,
		SameSite: http.SameSiteLaxMode,
	})
}

func (a *Authenticator) AdminConfigured() bool {
	return a.AdminPassword != ""
}

func (a *Authenticator) VerifyAdminPassword(ip, candidate string) (ok bool, rateLimited bool) {
	if a.AdminPassword == "" {
		return false, false
	}
	now := time.Now().Unix()

	a.mu.Lock()
	b, exists := a.adminBuckets[ip]
	if !exists || now > b.resetUnix {
		b = &loginBucket{failures: 0, resetUnix: now + 600}
		a.adminBuckets[ip] = b
	}
	if b.failures >= 8 {
		a.mu.Unlock()
		return false, true
	}
	a.mu.Unlock()

	cand := strings.TrimSpace(candidate)
	matched := len(cand) == len(a.AdminPassword) &&
		subtle.ConstantTimeCompare([]byte(cand), []byte(a.AdminPassword)) == 1

	a.mu.Lock()
	if matched {
		delete(a.adminBuckets, ip)
	} else {
		b.failures++
	}
	a.mu.Unlock()
	return matched, false
}

func (a *Authenticator) SignAdminCookieValue(ttl time.Duration) string {
	exp := time.Now().Add(ttl).Unix()
	payload := fmt.Sprintf("admin:%d", exp)
	return fmt.Sprintf("%d.%s", exp, a.signMAC(payload))
}

func (a *Authenticator) SetAdminCookie(w http.ResponseWriter, signed string) {
	maxAge := 12 * 3600
	if signed == "" {
		maxAge = -1
	}
	http.SetCookie(w, &http.Cookie{
		Name:     AdminCookieName,
		Value:    signed,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   a.Production,
		SameSite: http.SameSiteLaxMode,
	})
}

func (a *Authenticator) IsAdminRequest(r *http.Request) bool {
	c, err := r.Cookie(AdminCookieName)
	if err != nil || c.Value == "" {
		return false
	}
	dot := strings.IndexByte(c.Value, '.')
	if dot <= 0 || dot+1 >= len(c.Value) {
		return false
	}
	expStr := c.Value[:dot]
	gotSig := c.Value[dot+1:]
	exp, err := strconv.ParseInt(expStr, 10, 64)
	if err != nil || exp < time.Now().Unix() {
		return false
	}
	wantSig := a.signMAC(fmt.Sprintf("admin:%d", exp))
	return len(gotSig) == len(wantSig) && subtle.ConstantTimeCompare([]byte(gotSig), []byte(wantSig)) == 1
}

func (a *Authenticator) WorkerAuthorized(r *http.Request) bool {
	if a.WorkerToken == "" {
		return !a.Production
	}
	hdr := strings.TrimSpace(r.Header.Get("Authorization"))
	const prefix = "Bearer "
	if !strings.HasPrefix(hdr, prefix) {
		return false
	}
	got := strings.TrimSpace(hdr[len(prefix):])
	return len(got) == len(a.WorkerToken) &&
		subtle.ConstantTimeCompare([]byte(got), []byte(a.WorkerToken)) == 1
}

func (a *Authenticator) CheckSameOrigin(r *http.Request) bool {
	origin := strings.TrimSpace(r.Header.Get("Origin"))
	if origin == "" {
		ref := strings.TrimSpace(r.Header.Get("Referer"))
		if ref == "" {
			return !a.Production
		}
		u, err := url.Parse(ref)
		if err != nil {
			return false
		}
		return strings.EqualFold(u.Host, r.Host)
	}
	u, err := url.Parse(origin)
	if err != nil {
		return false
	}
	return strings.EqualFold(u.Host, r.Host)
}

func ClientIP(r *http.Request) string {
	if xr := strings.TrimSpace(r.Header.Get("X-Real-IP")); xr != "" {
		if ip := net.ParseIP(xr); ip != nil {
			return ip.String()
		}
	}
	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		first := strings.TrimSpace(strings.Split(xff, ",")[0])
		if ip := net.ParseIP(first); ip != nil {
			return ip.String()
		}
	}
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil && host != "" {
		return host
	}
	return strings.TrimSpace(r.RemoteAddr)
}

func NewRandomToken(bytesLen int) string {
	if bytesLen <= 0 {
		bytesLen = 24
	}
	b := make([]byte, bytesLen)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func NewSixDigitCode() string {
	var b [4]byte
	_, _ = rand.Read(b[:])
	n := (uint32(b[0])<<24 | uint32(b[1])<<16 | uint32(b[2])<<8 | uint32(b[3])) % 1000000
	return fmt.Sprintf("%06d", n)
}
