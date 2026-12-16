package collegehub

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"
)

//go:embed assets/account-bar.js assets/account-bar.css
var accountBarAssets embed.FS

// AccountBarJS returns the embedded account-bar.js bytes.
func AccountBarJS() []byte {
	b, _ := fs.ReadFile(accountBarAssets, "assets/account-bar.js")
	return b
}

// AccountBarCSS returns the embedded account-bar.css bytes.
func AccountBarCSS() []byte {
	b, _ := fs.ReadFile(accountBarAssets, "assets/account-bar.css")
	return b
}

// RegisterAccountBarAssets registers /account-bar.js and /account-bar.css under prefix
// (for example, prefix="/college-assets" or prefix="/ai-demo/api/citation-check").
func RegisterAccountBarAssets(mux *http.ServeMux, prefix string) {
	p := strings.TrimRight(prefix, "/")
	mux.HandleFunc("GET "+p+"/account-bar.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		_, _ = w.Write(AccountBarJS())
	})
	mux.HandleFunc("GET "+p+"/account-bar.css", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		_, _ = w.Write(AccountBarCSS())
	})
}
