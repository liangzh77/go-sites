package citation

import (
	"embed"
	"html"
	"io/fs"
	"net/http"
	"strings"
)

//go:embed web
var assets embed.FS

// RegisterPages mirrors the static release layout when running the Go server
// directly. The case and the workbench share one client and the same API.
func RegisterPages(mux *http.ServeMux, demoBase string) {
	root, err := fs.Sub(assets, "web")
	if err != nil {
		panic(err)
	}
	index, err := fs.ReadFile(root, "index.html")
	if err != nil {
		panic(err)
	}
	page := strings.ReplaceAll(string(index), `"/ai-demo`, `"`+html.EscapeString(demoBase))
	mux.HandleFunc("GET /citation-check/{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(page))
	})
	files := http.FileServerFS(root)
	mux.Handle("GET /citation-check/", http.StripPrefix("/citation-check/", files))
	casePath := demoBase + "/cases/citation-check/"
	for _, name := range []string{"citation.css", "citation.js"} {
		mux.Handle("GET "+casePath+name, http.StripPrefix(casePath, files))
	}
}
