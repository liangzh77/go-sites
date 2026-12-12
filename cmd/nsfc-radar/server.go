package main

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"strconv"
	"strings"
)

type Server struct {
	store  *Store
	syncer *Syncer
	webFS  fs.FS
	mux    *http.ServeMux
}

func NewServer(store *Store, syncer *Syncer, embeddedFS fs.FS) (*Server, error) {
	sub, err := fs.Sub(embeddedFS, "web")
	if err != nil {
		return nil, err
	}
	s := &Server{
		store:  store,
		syncer: syncer,
		webFS:  sub,
		mux:    http.NewServeMux(),
	}
	s.routes()
	return s, nil
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /healthz", s.handleHealthz)
	s.mux.HandleFunc("GET /api/overview", s.handleOverview)
	s.mux.HandleFunc("GET /api/radar", s.handleRadar)
	s.mux.HandleFunc("GET /api/decode-grant", s.handleDecodeGrant)
	s.mux.HandleFunc("POST /api/sync", s.handleTriggerSync)
	s.mux.Handle("/", http.FileServer(http.FS(s.webFS)))
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "SAMEORIGIN")
	w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
	w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; font-src 'self' data:; base-uri 'self'; form-action 'self'")
	if strings.HasPrefix(r.URL.Path, "/api/") {
		w.Header().Set("Cache-Control", "no-store")
	}
	s.mux.ServeHTTP(w, r)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func (s *Server) handleHealthz(w http.ResponseWriter, r *http.Request) {
	ov, err := s.store.GetOverview(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":             true,
		"service":        "nsfc-radar",
		"totalRecords":   ov.TotalRecords,
		"public":         ov.PublicCount,
		"paperGrants":    ov.PaperGrantCount,
		"paper2026Count": ov.Paper2026Count,
		"guidelines":     ov.GuidelineCount,
		"benchmarks":     ov.BenchmarkCount,
	})
}

func (s *Server) handleOverview(w http.ResponseWriter, r *http.Request) {
	ov, err := s.store.GetOverview(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, ov)
}

func (s *Server) handleRadar(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	minAmt, _ := strconv.ParseFloat(q.Get("min_amount"), 64)
	maxAmt, _ := strconv.ParseFloat(q.Get("max_amount"), 64)
	offset, _ := strconv.Atoi(q.Get("offset"))
	limit, _ := strconv.Atoi(q.Get("limit"))

	resp, err := s.store.QueryRadar(r.Context(), RadarQuery{
		Q:         strings.TrimSpace(q.Get("q")),
		Dept:      strings.TrimSpace(q.Get("dept")),
		Category:  strings.TrimSpace(q.Get("category")),
		MinAmount: minAmt,
		MaxAmount: maxAmt,
		Year:      strings.TrimSpace(q.Get("year")),
		Layer:     strings.TrimSpace(q.Get("layer")),
		Offset:    offset,
		Limit:     limit,
	})
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleDecodeGrant(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	dec := DecodeGrantID(id)
	var pub []PublicProject
	var pg []PaperGrant
	var bm []BenchmarkItem
	if dec.Valid {
		pub, pg, bm = s.store.FindGrantMatches(r.Context(), dec.GrantID)
	}
	if pub == nil {
		pub = []PublicProject{}
	}
	if pg == nil {
		pg = []PaperGrant{}
	}
	if bm == nil {
		bm = []BenchmarkItem{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"decoded":        dec,
		"publicProjects": pub,
		"paperGrants":    pg,
		"benchmarks":     bm,
	})
}

func (s *Server) handleTriggerSync(w http.ResponseWriter, r *http.Request) {
	if s.syncer == nil {
		writeJSON(w, http.StatusOK, SyncRunReport{Message: "当前处于离线演示模式"})
		return
	}
	rep := s.syncer.RunOnce(r.Context(), true)
	writeJSON(w, http.StatusOK, rep)
}
