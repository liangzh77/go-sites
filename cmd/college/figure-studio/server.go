package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"mime"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/liangzh77/go-sites/internal/collegehub"
)

type cachedAsset struct {
	raw         []byte
	gz          []byte
	etag        string
	contentType string
}

type Server struct {
	Cfg         *Config
	Store       *Store
	Auth        *AuthManager
	Mailer      *Mailer
	Hub         *Coordinator
	CollegeHub  *collegehub.Client
	mux         *http.ServeMux
	webFS       fs.FS
	staticCache map[string]*cachedAsset
}

func NewServer(cfg *Config, st *Store, authMgr *AuthManager, mailer *Mailer, hub *Coordinator, collegeClient ...*collegehub.Client) *Server {
	var webFS fs.FS
	var sc map[string]*cachedAsset
	if cfg.WebDir != "" {
		webFS = os.DirFS(cfg.WebDir)
	} else {
		sub, err := fs.Sub(embeddedWebFS, "web")
		if err != nil {
			panic(err)
		}
		webFS = sub
		sc = buildStaticCache(sub)
	}
	var ch *collegehub.Client
	if len(collegeClient) > 0 {
		ch = collegeClient[0]
	}
	if ch != nil {
		st.ExternalBilling = true
		if hub != nil {
			hub.CollegeHub = ch
		}
	}

	s := &Server{
		Cfg:         cfg,
		Store:       st,
		Auth:        authMgr,
		Mailer:      mailer,
		Hub:         hub,
		CollegeHub:  ch,
		mux:         http.NewServeMux(),
		webFS:       webFS,
		staticCache: sc,
	}
	s.registerRoutes()
	return s
}

func buildStaticCache(fsys fs.FS) map[string]*cachedAsset {
	out := map[string]*cachedAsset{}
	_ = fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		raw, err := fs.ReadFile(fsys, p)
		if err != nil {
			return nil
		}
		sum := sha256.Sum256(raw)
		etag := `"` + hex.EncodeToString(sum[:8]) + `"`
		ext := strings.ToLower(path.Ext(p))
		ct := mime.TypeByExtension(ext)
		switch ext {
		case ".html":
			ct = "text/html; charset=utf-8"
		case ".css":
			ct = "text/css; charset=utf-8"
		case ".js":
			ct = "application/javascript; charset=utf-8"
		case ".svg":
			ct = "image/svg+xml; charset=utf-8"
		case ".jpg", ".jpeg":
			ct = "image/jpeg"
		case ".png":
			ct = "image/png"
		}
		var gz []byte
		if ext == ".html" || ext == ".css" || ext == ".js" || ext == ".svg" || ext == ".json" {
			var buf bytes.Buffer
			gw, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
			if err == nil {
				_, _ = gw.Write(raw)
				if gw.Close() == nil && buf.Len() < len(raw) {
					gz = buf.Bytes()
				}
			}
		}
		out[p] = &cachedAsset{raw: raw, gz: gz, etag: etag, contentType: ct}
		return nil
	})
	return out
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "same-origin")
	s.mux.ServeHTTP(w, r)
}

func (s *Server) registerRoutes() {
	s.mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		online, count := s.Hub.WorkerOnline()
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":           true,
			"mode":         s.Cfg.Mode,
			"workerOnline": online,
			"workerCount":  count,
		})
	})

	// User auth & profile
	collegehub.RegisterAccountBarAssets(s.mux, "/college-assets")
	s.mux.HandleFunc("GET /api/me", s.handleGetMe)
	s.mux.HandleFunc("POST /api/auth/send-code", s.handleSendEmailCode)
	s.mux.HandleFunc("POST /api/auth/verify-code", s.handleVerifyEmailCode)
	s.mux.HandleFunc("POST /api/auth/logout", s.handleLogout)

	// Projects & jobs
	s.mux.HandleFunc("GET /api/image-models", s.handleImageModels)
	s.mux.HandleFunc("GET /api/projects", s.handleListProjects)
	s.mux.HandleFunc("POST /api/projects", s.handleCreateProject)
	s.mux.HandleFunc("POST /api/projects/{projectId}/revise", s.handleReviseProject)
	s.mux.HandleFunc("POST /api/jobs/{jobId}/cancel", s.handleCancelJob)
	s.mux.HandleFunc("GET /api/events", s.handleSSE)

	// Media downloads (generated figures, SVGs, PPTXs — immutable per version)
	s.mux.HandleFunc("GET /media/output/{path...}", s.handleServeOutputMedia)

	// Worker internal endpoints (Bearer token protected)
	s.mux.Handle("POST /api/worker/poll", s.requireWorkerAuth(http.HandlerFunc(s.handleWorkerPoll)))
	s.mux.Handle("POST /api/worker/jobs/{jobId}/progress", s.requireWorkerAuth(http.HandlerFunc(s.handleWorkerProgress)))
	s.mux.Handle("POST /api/worker/jobs/{jobId}/complete", s.requireWorkerAuth(http.HandlerFunc(s.handleWorkerComplete)))
	s.mux.Handle("POST /api/worker/jobs/{jobId}/fail", s.requireWorkerAuth(http.HandlerFunc(s.handleWorkerFail)))
	s.mux.Handle("GET /api/worker/media/{kind}/{path...}", s.requireWorkerAuth(http.HandlerFunc(s.handleWorkerMedia)))

	// Admin endpoints (no payment/topup endpoints)
	s.mux.HandleFunc("POST /api/admin/login", s.handleAdminLogin)
	s.mux.HandleFunc("POST /api/admin/logout", s.handleAdminLogout)
	s.mux.Handle("GET /api/admin/overview", s.requireAdmin(http.HandlerFunc(s.handleAdminOverview)))
	s.mux.Handle("POST /api/admin/users/{userId}/credits", s.requireAdmin(http.HandlerFunc(s.handleAdminAdjustCredits)))
	s.mux.Handle("POST /api/admin/devices/{deviceId}/unbind", s.requireAdmin(http.HandlerFunc(s.handleAdminUnbindDevice)))

	// Static frontend with pre-compressed gzip, ETag 304, and aggressive Cache-Control
	fileSrv := http.FileServer(http.FS(s.webFS))
	s.mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if s.staticCache != nil {
			clean := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
			if clean == "" || clean == "." {
				clean = "index.html"
			}
			if asset, ok := s.staticCache[clean]; ok {
				s.serveCachedAsset(w, r, clean, asset)
				return
			}
		}
		fileSrv.ServeHTTP(w, r)
	})
}

func (s *Server) serveCachedAsset(w http.ResponseWriter, r *http.Request, cleanPath string, asset *cachedAsset) {
	if cleanPath == "index.html" || strings.HasSuffix(cleanPath, ".html") {
		w.Header().Set("Cache-Control", "public, max-age=300, stale-while-revalidate=86400")
	} else if strings.HasPrefix(cleanPath, "showcase/") || r.URL.Query().Get("v") != "" {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "public, max-age=86400, stale-while-revalidate=604800")
	}

	w.Header().Set("ETag", asset.etag)
	if asset.contentType != "" {
		w.Header().Set("Content-Type", asset.contentType)
	}
	if asset.gz != nil {
		w.Header().Set("Vary", "Accept-Encoding")
	}
	if inm := strings.TrimSpace(r.Header.Get("If-None-Match")); inm != "" && (inm == asset.etag || inm == "W/"+asset.etag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}

	body := asset.raw
	if asset.gz != nil && strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
		w.Header().Set("Content-Encoding", "gzip")
		body = asset.gz
	}
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write(body)
	}
}

func (s *Server) requireWorkerAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tok := strings.TrimSpace(s.Cfg.WorkerToken)
		if tok != "" {
			got := strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
			if subtle.ConstantTimeCompare([]byte(got), []byte(tok)) != 1 {
				writeErr(w, http.StatusUnauthorized, "unauthorized worker token")
				return
			}
		} else if s.Cfg.Production {
			writeErr(w, http.StatusServiceUnavailable, "FIGURE_WORKER_TOKEN not configured")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) handleServeOutputMedia(w http.ResponseWriter, r *http.Request) {
	rel := r.PathValue("path")
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	serveSafeFile(w, r, s.Cfg.OutputDir, rel)
}

func serveSafeFile(w http.ResponseWriter, r *http.Request, baseDir, rel string) {
	cleaned := filepath.Clean(filepath.FromSlash(strings.TrimLeft(rel, "/")))
	if cleaned == "." || cleaned == "" || strings.HasPrefix(cleaned, "..") || filepath.IsAbs(cleaned) {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	absBase, err := filepath.Abs(baseDir)
	if err != nil {
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}
	absTarget, err := filepath.Abs(filepath.Join(absBase, cleaned))
	if err != nil || !strings.HasPrefix(absTarget, absBase+string(os.PathSeparator)) {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	st, err := os.Stat(absTarget)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	etag := fmt.Sprintf(`"%x-%x"`, st.Size(), st.ModTime().Unix())
	w.Header().Set("ETag", etag)
	ext := strings.ToLower(filepath.Ext(absTarget))
	switch ext {
	case ".svg":
		w.Header().Set("Content-Type", "image/svg+xml; charset=utf-8")
		if r.URL.Query().Get("download") == "1" {
			w.Header().Set("Content-Disposition", `attachment; filename="`+filepath.Base(absTarget)+`"`)
		}
	case ".pptx":
		w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.presentationml.presentation")
		w.Header().Set("Content-Disposition", `attachment; filename="`+filepath.Base(absTarget)+`"`)
	case ".png":
		w.Header().Set("Content-Type", "image/png")
	case ".jpg", ".jpeg":
		w.Header().Set("Content-Type", "image/jpeg")
	}
	if r.URL.Query().Get("download") == "1" && ext != ".svg" && ext != ".pptx" {
		w.Header().Set("Content-Disposition", `attachment; filename="`+filepath.Base(absTarget)+`"`)
	}
	http.ServeFile(w, r, absTarget)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]any{"error": msg})
}
