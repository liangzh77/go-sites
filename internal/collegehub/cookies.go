package collegehub

import (
	"net/http"
	"os"
	"strings"
)

const (
	SessionCookieName = "college_sess"
	DeviceCookieName  = "college_did"
	AdminCookieName   = "college_admin"
	LegacyPosterDID   = "ps_did"

	SessionMaxAgeSec = 30 * 86400
	DeviceMaxAgeSec  = 400 * 86400
)

// SuiteCookiePaths restricts SSO cookies to the 6 college suite paths so cookies
// never leak to unrelated applications hosted on the same domain (e.g. /fleeting/).
var SuiteCookiePaths = []string{
	"/college",
	"/citation-check",
	"/nsfc-radar",
	"/figure-studio",
	"/poster-studio",
	"/ai-demo/api/citation-check",
}

type CookieOptions struct {
	Production      bool
	Domain          string // Optional COLLEGE_COOKIE_DOMAIN for future dedicated subdomain
	ScopedPathsOnly bool   // When true (default in production), never sets Path="/"
}

func CookieOptionsFromEnv(production bool) CookieOptions {
	domain := strings.TrimSpace(os.Getenv("COLLEGE_COOKIE_DOMAIN"))
	scoped := production
	if v := strings.ToLower(strings.TrimSpace(os.Getenv("COLLEGE_COOKIE_SCOPED"))); v == "1" || v == "true" {
		scoped = true
	} else if v == "0" || v == "false" {
		scoped = false
	}
	return CookieOptions{
		Production:      production,
		Domain:          domain,
		ScopedPathsOnly: scoped,
	}
}

func (o CookieOptions) targetPaths() []string {
	if o.Domain != "" {
		// Dedicated subdomain can cleanly use root path.
		return []string{"/"}
	}
	if o.ScopedPathsOnly {
		out := make([]string, len(SuiteCookiePaths))
		copy(out, SuiteCookiePaths)
		return out
	}
	// In local dev / httptest where each service runs on its own localhost port at "/",
	// include "/" along with the 6 suite paths so cookies work both directly and via reverse proxy.
	out := make([]string, 0, len(SuiteCookiePaths)+1)
	out = append(out, "/")
	out = append(out, SuiteCookiePaths...)
	return out
}

// SetSessionCookies issues or clears college_sess across the college suite paths.
func SetSessionCookies(w http.ResponseWriter, rawToken string, opts CookieOptions) {
	if w == nil {
		return
	}
	maxAge := SessionMaxAgeSec
	val := strings.TrimSpace(rawToken)
	if val == "" {
		maxAge = -1
	}
	for _, p := range opts.targetPaths() {
		http.SetCookie(w, &http.Cookie{
			Name:     SessionCookieName,
			Value:    val,
			Path:     p,
			Domain:   opts.Domain,
			MaxAge:   maxAge,
			HttpOnly: true,
			Secure:   opts.Production,
			SameSite: http.SameSiteLaxMode,
		})
	}
}

// SetDeviceCookies issues college_did across the college suite paths.
func SetDeviceCookies(w http.ResponseWriter, signedToken string, opts CookieOptions) {
	if w == nil {
		return
	}
	val := strings.TrimSpace(signedToken)
	if val == "" {
		return
	}
	for _, p := range opts.targetPaths() {
		http.SetCookie(w, &http.Cookie{
			Name:     DeviceCookieName,
			Value:    val,
			Path:     p,
			Domain:   opts.Domain,
			MaxAge:   DeviceMaxAgeSec,
			HttpOnly: true,
			Secure:   opts.Production,
			SameSite: http.SameSiteLaxMode,
		})
	}
}

// ExtractSessionToken reads college_sess from the request cookies.
func ExtractSessionToken(r *http.Request) string {
	if r == nil {
		return ""
	}
	if c, err := r.Cookie(SessionCookieName); err == nil && strings.TrimSpace(c.Value) != "" {
		return strings.TrimSpace(c.Value)
	}
	return ""
}

// ExtractDeviceToken reads college_did from cookies or X-College-Device-Token header.
func ExtractDeviceToken(r *http.Request) string {
	if r == nil {
		return ""
	}
	if c, err := r.Cookie(DeviceCookieName); err == nil && strings.TrimSpace(c.Value) != "" {
		return strings.TrimSpace(c.Value)
	}
	if hdr := strings.TrimSpace(r.Header.Get("X-College-Device-Token")); hdr != "" {
		return hdr
	}
	return ""
}

// ExtractLegacyPosterDeviceCookie reads the old ps_did cookie so poster-studio can
// automatically claim anonymous legacy projects when a user logs in.
func ExtractLegacyPosterDeviceCookie(r *http.Request) string {
	if r == nil {
		return ""
	}
	if c, err := r.Cookie(LegacyPosterDID); err == nil && strings.TrimSpace(c.Value) != "" {
		return strings.TrimSpace(c.Value)
	}
	if hdr := strings.TrimSpace(r.Header.Get("X-Device-Token")); hdr != "" {
		return hdr
	}
	return ""
}

// ExtractFPHash reads the lightweight client fingerprint header/query.
func ExtractFPHash(r *http.Request) string {
	if r == nil {
		return ""
	}
	if v := strings.TrimSpace(r.Header.Get("X-Device-FP")); v != "" {
		return v
	}
	if v := strings.TrimSpace(r.Header.Get("X-College-FP")); v != "" {
		return v
	}
	return strings.TrimSpace(r.URL.Query().Get("fp"))
}

// ExtractHWHash reads optional coarse hardware hash header/query.
func ExtractHWHash(r *http.Request) string {
	if r == nil {
		return ""
	}
	if v := strings.TrimSpace(r.Header.Get("X-Device-HW")); v != "" {
		return v
	}
	return strings.TrimSpace(r.URL.Query().Get("hw"))
}
