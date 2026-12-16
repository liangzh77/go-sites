package collegehub

import (
	"net"
	"net/http"
	"net/url"
	"path"
	"strings"
)

// AllowedReturnToPrefixes defines the strict same-site whitelist for return_to URLs.
var AllowedReturnToPrefixes = []string{
	"/college",
	"/citation-check",
	"/nsfc-radar",
	"/figure-studio",
	"/poster-studio",
	"/ai-demo/cases/citation-check",
}

// IsAllowedReturnTo checks whether raw is a safe, relative, whitelisted same-site path.
func IsAllowedReturnTo(raw string) bool {
	s := strings.TrimSpace(raw)
	if s == "" || len(s) > 1024 {
		return false
	}
	// Must begin with single '/' and never '//' or '/\' or contain backslashes/control chars.
	if !strings.HasPrefix(s, "/") || strings.HasPrefix(s, "//") || strings.Contains(s, "\\") {
		return false
	}
	for _, r := range s {
		if r < 0x20 || r == 0x7f {
			return false
		}
	}
	u, err := url.Parse(s)
	if err != nil {
		return false
	}
	if u.Scheme != "" || u.Host != "" || u.User != nil || u.Opaque != "" {
		return false
	}
	if u.Path == "" || !strings.HasPrefix(u.Path, "/") {
		return false
	}
	// Reject any path traversal attempt such as /college/../evil or /college/%2e%2e/
	if strings.Contains(strings.ToLower(s), "%2e") || strings.Contains(s, "..") {
		return false
	}
	cleaned := path.Clean(u.Path)
	if cleaned == "." || !strings.HasPrefix(cleaned, "/") {
		return false
	}
	for _, prefix := range AllowedReturnToPrefixes {
		if cleaned == prefix || strings.HasPrefix(cleaned, prefix+"/") {
			return true
		}
	}
	return false
}

// SanitizeReturnTo returns a validated same-site return URL or falls back to /college/.
func SanitizeReturnTo(raw string) string {
	s := strings.TrimSpace(raw)
	if IsAllowedReturnTo(s) {
		return s
	}
	return "/college/"
}

// IsLoopbackRemoteAddr verifies that the direct TCP peer is 127.0.0.1 or ::1.
func IsLoopbackRemoteAddr(remoteAddr string) bool {
	addr := strings.TrimSpace(remoteAddr)
	if addr == "" {
		return false
	}
	host := addr
	if h, _, err := net.SplitHostPort(addr); err == nil {
		host = h
	}
	host = strings.Trim(host, "[]")
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// HasExternalProxyHeaders detects forwarding headers injected by reverse proxies (e.g. Caddy).
// Internal RPC endpoints must reject requests carrying these headers so external clients
// cannot reach /internal/v1/* even if proxy routing were misconfigured.
func HasExternalProxyHeaders(r *http.Request) bool {
	if r == nil {
		return true
	}
	proxyHeaders := []string{
		"X-Forwarded-For",
		"X-Real-IP",
		"X-Forwarded-Host",
		"X-Forwarded-Proto",
		"Forwarded",
		"CF-Connecting-IP",
	}
	for _, h := range proxyHeaders {
		if strings.TrimSpace(r.Header.Get(h)) != "" {
			return true
		}
	}
	return false
}

// ClientIP extracts the end-user IP, trusting X-Real-IP / X-Forwarded-For only when
// the direct peer is loopback (e.g., Caddy on 127.0.0.1).
func ClientIP(r *http.Request) string {
	if r == nil {
		return ""
	}
	if IsLoopbackRemoteAddr(r.RemoteAddr) {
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
	}
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil && host != "" {
		return host
	}
	return strings.TrimSpace(r.RemoteAddr)
}

// CheckSameOrigin verifies Origin / Referer against Host in production.
func CheckSameOrigin(r *http.Request, production bool) bool {
	origin := strings.TrimSpace(r.Header.Get("Origin"))
	if origin != "" {
		u, err := url.Parse(origin)
		if err != nil {
			return false
		}
		return strings.EqualFold(u.Host, r.Host)
	}
	if !production {
		return true
	}
	ref := strings.TrimSpace(r.Header.Get("Referer"))
	if ref == "" {
		return false
	}
	u, err := url.Parse(ref)
	if err != nil {
		return false
	}
	return strings.EqualFold(u.Host, r.Host)
}
