package main

import (
	"crypto/subtle"
	"encoding/json"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

type Server struct {
	Cfg    *Config
	Store  *Store
	Auth   *AuthManager
	Mailer *Mailer
	Hub    *Coordinator
	mux    *http.ServeMux
	webFS  fs.FS
}

func NewServer(cfg *Config, st *Store, authMgr *AuthManager, mailer *Mailer, hub *Coordinator) *Server {
	var webFS fs.FS
	if cfg.WebDir != "" {
		webFS = os.DirFS(cfg.WebDir)
	} else {
		sub, err := fs.Sub(embeddedWebFS, "web")
		if err != nil {
			panic(err)
		}
		webFS = sub
	}

	s := &Server{
		Cfg:    cfg,
		Store:  st,
		Auth:   authMgr,
		Mailer: mailer,
		Hub:    hub,
		mux:    http.NewServeMux(),
		webFS:  webFS,
	}
	s.registerRoutes()
	return s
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
	s.mux.HandleFunc("GET /api/me", s.handleGetMe)
	s.mux.HandleFunc("POST /api/auth/send-code", s.handleSendEmailCode)
	s.mux.HandleFunc("POST /api/auth/verify-code", s.handleVerifyEmailCode)
	s.mux.HandleFunc("POST /api/auth/logout", s.handleLogout)

	// Projects & jobs
	s.mux.HandleFunc("GET /api/projects", s.handleListProjects)
	s.mux.HandleFunc("POST /api/projects", s.handleCreateProject)
	s.mux.HandleFunc("POST /api/projects/{projectId}/revise", s.handleReviseProject)
	s.mux.HandleFunc("POST /api/jobs/{jobId}/cancel", s.handleCancelJob)
	s.mux.HandleFunc("GET /api/events", s.handleSSE)

	// Media downloads (generated figures, SVGs, PPTXs)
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

	// Static frontend
	fileSrv := http.FileServer(http.FS(s.webFS))
	s.mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" || strings.HasSuffix(r.URL.Path, ".html") {
			w.Header().Set("Cache-Control", "no-cache")
		}
		fileSrv.ServeHTTP(w, r)
	})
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
	if _, err := os.Stat(absTarget); err != nil {
		http.NotFound(w, r)
		return
	}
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
