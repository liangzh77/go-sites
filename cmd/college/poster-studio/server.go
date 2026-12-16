package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/liangzh77/go-sites/internal/collegehub"
)

var (
	reSimpleEmail = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	reArxivModern = regexp.MustCompile(`(?i)(?:arxiv\.org/(?:abs|pdf|e-print|html)/|arxiv:\s*|^)(\d{4}\.\d{4,5}(?:v\d+)?)(?:\.pdf)?$`)
	reArxivLegacy = regexp.MustCompile(`(?i)(?:arxiv\.org/(?:abs|pdf|e-print)/|arxiv:\s*)([a-z\-]+/\d{7}(?:v\d+)?)(?:\.pdf)?$`)
)

func ParsePaperLink(raw string) (kind, arxivID, cleanURL string, err error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", "", "", errors.New("请输入论文 arXiv 链接/ID 或 PDF 链接")
	}
	// Strip query/fragment for arXiv matching
	bare := s
	if idx := strings.IndexAny(bare, "?#"); idx > 0 {
		bare = bare[:idx]
	}
	bare = strings.TrimRight(bare, "/")

	if m := reArxivModern.FindStringSubmatch(bare); len(m) == 2 {
		id := m[1]
		return "arxiv", id, "https://arxiv.org/abs/" + id, nil
	}
	if m := reArxivLegacy.FindStringSubmatch(bare); len(m) == 2 {
		id := m[1]
		return "arxiv", id, "https://arxiv.org/abs/" + id, nil
	}

	u, parseErr := url.Parse(s)
	if parseErr != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", "", "", errors.New("无法识别该论文链接：请输入有效的 arXiv 链接/编号（如 1706.03762）或以 https:// 开头的 PDF 直链")
	}
	return "pdf_url", "", u.String(), nil
}

type cachedAsset struct {
	raw         []byte
	gzipped     []byte
	hash        string
	etag        string
	contentType string
}

type Server struct {
	Cfg        Config
	Store      *Store
	Hub        *Coordinator
	CollegeHub *collegehub.Client
	Auth       *Authenticator
	Mailer     *MailSender
	WebFS      fs.FS
	assetCache map[string]*cachedAsset
	mux        *http.ServeMux
}

func NewServer(cfg Config, st *Store, coord *Coordinator, webFS fs.FS, collegeClient ...*collegehub.Client) *Server {
	var ch *collegehub.Client
	if len(collegeClient) > 0 {
		ch = collegeClient[0]
	}
	if ch != nil {
		st.ExternalBilling = true
		if coord != nil {
			coord.CollegeHub = ch
		}
	}
	s := &Server{
		Cfg:        cfg,
		Store:      st,
		Hub:        coord,
		CollegeHub: ch,
		Auth:       NewAuthenticator(cfg.Production, cfg.WorkerToken, cfg.AdminPassword, cfg.CookieSecret, filepath.Dir(cfg.DBPath)),
		Mailer: NewMailSender(MailerConfig{
			Host: cfg.SMTPHost,
			Port: cfg.SMTPPort,
			User: cfg.SMTPUser,
			Pass: cfg.SMTPPass,
			From: cfg.SMTPFrom,
		}),
		WebFS:      webFS,
		assetCache: make(map[string]*cachedAsset),
		mux:        http.NewServeMux(),
	}
	s.initEmbeddedAssetCache()
	s.registerRoutes()
	return s
}

func buildCachedAsset(relPath string, raw []byte) *cachedAsset {
	sum := sha256.Sum256(raw)
	hash := hex.EncodeToString(sum[:6]) // 12 hex chars
	ext := strings.ToLower(filepath.Ext(relPath))
	ct := mime.TypeByExtension(ext)
	if ct == "" {
		switch ext {
		case ".svg":
			ct = "image/svg+xml"
		case ".css":
			ct = "text/css; charset=utf-8"
		case ".js":
			ct = "application/javascript; charset=utf-8"
		case ".html":
			ct = "text/html; charset=utf-8"
		case ".png":
			ct = "image/png"
		case ".pdf":
			ct = "application/pdf"
		case ".zip":
			ct = "application/zip"
		default:
			ct = http.DetectContentType(raw)
		}
	}
	var gz []byte
	if ext == ".html" || ext == ".css" || ext == ".js" || ext == ".svg" || ext == ".json" {
		var buf bytes.Buffer
		if zw, err := gzip.NewWriterLevel(&buf, gzip.BestCompression); err == nil {
			_, _ = zw.Write(raw)
			if zw.Close() == nil && buf.Len() < len(raw) {
				gz = buf.Bytes()
			}
		}
	}
	return &cachedAsset{
		raw:         raw,
		gzipped:     gz,
		hash:        hash,
		etag:        `"` + hash + `"`,
		contentType: ct,
	}
}

func (s *Server) initEmbeddedAssetCache() {
	if s.Cfg.WebDir != "" || s.WebFS == nil {
		return
	}
	sub, err := fs.Sub(s.WebFS, "web")
	if err != nil {
		return
	}
	_ = fs.WalkDir(sub, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if p == "index.html" {
			return nil
		}
		b, rErr := fs.ReadFile(sub, p)
		if rErr != nil {
			return nil
		}
		s.assetCache[filepath.ToSlash(p)] = buildCachedAsset(p, b)
		return nil
	})
	if rawHTML, err := fs.ReadFile(sub, "index.html"); err == nil {
		htmlStr := string(rawHTML)
		verURL := func(rel string) string {
			if a, ok := s.assetCache[rel]; ok {
				return "./" + rel + "?v=" + a.hash
			}
			return "./" + rel
		}
		replacements := [][2]string{
			{"./css/style.css", verURL("css/style.css")},
			{"./js/app.js", verURL("js/app.js")},
			{"./favicon.svg?v=2", verURL("favicon.svg")},
			{"./showcase/attention-preview.png", verURL("showcase/attention-preview.png")},
			{"./showcase/attention-poster.pdf", verURL("showcase/attention-poster.pdf")},
			{"./showcase/attention-source.zip", verURL("showcase/attention-source.zip")},
		}
		for _, pair := range replacements {
			htmlStr = strings.ReplaceAll(htmlStr, pair[0], pair[1])
		}
		s.assetCache["index.html"] = buildCachedAsset("index.html", []byte(htmlStr))
	}
}

func (s *Server) versionedAssetURL(rel string) string {
	if a, ok := s.assetCache[rel]; ok && a.hash != "" {
		return "./" + rel + "?v=" + a.hash
	}
	return "./" + rel
}

func serveCachedAsset(w http.ResponseWriter, r *http.Request, a *cachedAsset, isHTML bool) {
	w.Header().Set("Content-Type", a.contentType)
	w.Header().Set("ETag", a.etag)
	if isHTML {
		w.Header().Set("Cache-Control", "no-cache")
	} else if r.URL.Query().Get("v") == a.hash {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "public, max-age=86400, stale-while-revalidate=604800")
	}
	if inm := strings.TrimSpace(r.Header.Get("If-None-Match")); inm != "" && (inm == a.etag || inm == "W/"+a.etag || inm == "*") {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	if len(a.gzipped) > 0 && strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
		w.Header().Set("Content-Encoding", "gzip")
		w.Header().Add("Vary", "Accept-Encoding")
		w.Header().Set("Content-Length", strconv.Itoa(len(a.gzipped)))
		w.WriteHeader(http.StatusOK)
		if r.Method != http.MethodHead {
			_, _ = w.Write(a.gzipped)
		}
		return
	}
	w.Header().Set("Content-Length", strconv.Itoa(len(a.raw)))
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write(a.raw)
	}
}

func (s *Server) registerRoutes() {
	s.mux.HandleFunc("GET /healthz", s.handleHealthz)

	// Worker endpoints (Bearer POSTER_WORKER_TOKEN)
	s.mux.Handle("POST /api/worker/poll", s.requireWorker(http.HandlerFunc(s.handleWorkerPoll)))
	s.mux.Handle("POST /api/worker/jobs/{jobId}/progress", s.requireWorker(http.HandlerFunc(s.handleWorkerProgress)))
	s.mux.Handle("POST /api/worker/jobs/{jobId}/complete", s.requireWorker(http.HandlerFunc(s.handleWorkerComplete)))
	s.mux.Handle("POST /api/worker/jobs/{jobId}/fail", s.requireWorker(http.HandlerFunc(s.handleWorkerFail)))
	s.mux.Handle("GET /api/worker/inputs/{jobId}", s.requireWorker(http.HandlerFunc(s.handleWorkerInputDownload)))
	s.mux.Handle("GET /api/worker/output/{path...}", s.requireWorker(http.HandlerFunc(s.handleWorkerOutputDownload)))

	// User identity, credits & Email OTP
	collegehub.RegisterAccountBarAssets(s.mux, "/college-assets")
	s.mux.HandleFunc("GET /api/me", s.handleGetMe)
	s.mux.HandleFunc("POST /api/auth/send-code", s.handleSendEmailCode)
	s.mux.HandleFunc("POST /api/auth/verify-code", s.handleVerifyEmailCode)
	s.mux.HandleFunc("POST /api/auth/logout", s.handleLogout)

	// Admin endpoints
	s.mux.HandleFunc("POST /api/admin/login", s.handleAdminLogin)
	s.mux.HandleFunc("POST /api/admin/logout", s.handleAdminLogout)
	s.mux.Handle("GET /api/admin/overview", s.requireAdmin(http.HandlerFunc(s.handleAdminOverview)))
	s.mux.Handle("POST /api/admin/credits/adjust", s.requireAdmin(http.HandlerFunc(s.handleAdminAdjustCredits)))
	s.mux.Handle("POST /api/admin/devices/unbind", s.requireAdmin(http.HandlerFunc(s.handleAdminUnbindDevice)))

	// Poster Studio workspace endpoints
	s.mux.HandleFunc("GET /favicon.ico", s.handleFavicon)
	s.mux.HandleFunc("GET /api/showcase", s.handleListShowcase)
	s.mux.HandleFunc("POST /api/showcase/{id}/revisions", s.handleCreateShowcaseRevision)
	s.mux.HandleFunc("GET /api/projects", s.handleListProjects)
	s.mux.HandleFunc("POST /api/projects", s.handleCreateProject)
	s.mux.HandleFunc("POST /api/projects/{id}/revisions", s.handleCreateRevision)
	s.mux.HandleFunc("GET /api/jobs", s.handleListJobs)
	s.mux.HandleFunc("POST /api/jobs/{jobId}/cancel", s.handleCancelJob)
	s.mux.HandleFunc("GET /api/jobs/events", s.handleJobEvents)

	// Protected user-generated poster media
	s.mux.HandleFunc("GET /media/output/{path...}", s.handleServeOutputMedia)

	// Static frontend & built-in showcase assets (content-hashed immutable cache + ETag + pre-gzip)
	if len(s.assetCache) > 0 {
		s.mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
			clean := strings.TrimPrefix(filepath.ToSlash(filepath.Clean("/"+r.URL.Path)), "/")
			if clean == "" || clean == "." {
				clean = "index.html"
			}
			a, ok := s.assetCache[clean]
			if !ok {
				http.NotFound(w, r)
				return
			}
			serveCachedAsset(w, r, a, clean == "index.html")
		})
	} else if s.Cfg.WebDir != "" {
		staticHandler := http.FileServer(http.Dir(s.Cfg.WebDir))
		s.mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-cache")
			staticHandler.ServeHTTP(w, r)
		})
	}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "same-origin")
	w.Header().Set("Content-Security-Policy",
		"default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; object-src 'self' blob:; frame-src 'self' blob:; connect-src 'self'; frame-ancestors 'self'")
	if strings.HasPrefix(r.URL.Path, "/api/") || r.URL.Path == "/healthz" {
		w.Header().Set("Cache-Control", "private, no-store")
	}
	s.mux.ServeHTTP(w, r)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]any{"error": msg})
}

func (s *Server) handleHealthz(w http.ResponseWriter, r *http.Request) {
	ws := s.Hub.WorkerStatus()
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":     true,
		"mode":   s.Cfg.Mode,
		"worker": ws,
	})
}

func writeHubErr(w http.ResponseWriter, err error) {
	var apiErr *collegehub.APIError
	if errors.As(err, &apiErr) {
		st := apiErr.HTTPStatus
		if st <= 0 {
			st = http.StatusBadRequest
		}
		writeJSON(w, st, map[string]any{
			"ok":           false,
			"code":         apiErr.Code,
			"error":        apiErr.Message,
			"required":     apiErr.Required,
			"available":    apiErr.Available,
			"currentPrice": apiErr.CurrentPrice,
		})
		return
	}
	writeJSON(w, http.StatusServiceUnavailable, map[string]any{
		"ok":    false,
		"code":  collegehub.ErrCodeHubUnavailable,
		"error": "统一账户与积分服务暂不可用，请稍后重试",
	})
}

func actorToPosterProfile(actor *collegehub.Actor, isAdmin bool) *ActorProfile {
	if actor == nil {
		return nil
	}
	cost := PosterCostCredits
	if actor.AppPricing != nil {
		if r, ok := actor.AppPricing[collegehub.ActionGenerate]; ok && r.Credits > 0 {
			cost = r.Credits
		}
	}
	prof := &ActorProfile{
		DeviceID:          actor.DeviceID,
		LoggedIn:          actor.LoggedIn,
		IsAdmin:           isAdmin,
		Credits:           actor.Balance.Available,
		FrozenCredits:     actor.Balance.Frozen,
		TotalSpentCredits: actor.Balance.TotalSpent,
		Pricing: PricingInfo{
			PosterCostCredits:   cost,
			TrialGiftCredits:    0,
			RegisterGiftCredits: actor.TrialGiftCredits,
		},
		RecentLedger: []LedgerEntry{},
	}
	if actor.LoggedIn && actor.User != nil {
		prof.User = &UserDTO{
			ID:                actor.User.ID,
			Email:             actor.User.Email,
			MaskedEmail:       actor.User.MaskedEmail,
			Credits:           actor.Balance.Available,
			FrozenCredits:     actor.Balance.Frozen,
			TotalSpentCredits: actor.Balance.TotalSpent,
			CreatedAtUnix:     actor.User.CreatedAtUnix,
		}
	}
	return prof
}

func (s *Server) claimLegacyPosterProjects(ctx context.Context, r *http.Request, unifiedUserID string) {
	if unifiedUserID == "" || r == nil {
		return
	}
	legacyTok := collegehub.ExtractLegacyPosterDeviceCookie(r)
	if legacyTok == "" {
		return
	}
	if legacyDevID := s.Auth.VerifyDeviceToken(legacyTok); legacyDevID != "" {
		_, _ = s.Store.ClaimLegacyDeviceProjects(ctx, legacyDevID, unifiedUserID)
	}
}

func (s *Server) resolveActorWithHub(w http.ResponseWriter, r *http.Request) (*ActorProfile, ActorRef, *collegehub.Actor, string, error) {
	isAdmin := s.Auth.IsAdminRequest(r)
	if s.CollegeHub != nil {
		actor, err := s.CollegeHub.ResolveActor(r.Context(), r)
		if err != nil {
			return nil, ActorRef{}, nil, "", err
		}
		s.CollegeHub.ApplyActorCookies(w, r, actor)
		uid := ""
		if actor.LoggedIn && actor.User != nil {
			uid = actor.User.ID
			s.claimLegacyPosterProjects(r.Context(), r, uid)
		}
		prof := actorToPosterProfile(actor, isAdmin)
		ref := ActorRef{
			UserID:   uid,
			DeviceID: actor.DeviceID,
			IsAdmin:  isAdmin,
		}
		return prof, ref, actor, actor.DeviceToken, nil
	}

	verifiedDevID, fromCookie := s.Auth.ExtractVerifiedDeviceID(r)
	sessTok := s.Auth.ExtractUserSessionToken(r)
	fpHash := strings.TrimSpace(r.Header.Get("X-Device-FP"))
	if fpHash == "" {
		fpHash = strings.TrimSpace(r.URL.Query().Get("fp"))
	}
	hwHash := strings.TrimSpace(r.Header.Get("X-Device-HW"))
	if hwHash == "" {
		hwHash = strings.TrimSpace(r.URL.Query().Get("hw"))
	}

	prof, err := s.Store.ResolveOrCreateActor(r.Context(), ResolveActorInput{
		SessionToken:     sessTok,
		VerifiedDeviceID: verifiedDevID,
		FPHash:           fpHash,
		HWHash:           hwHash,
		IP:               ClientIP(r),
		UserAgent:        r.UserAgent(),
		IsAdmin:          isAdmin,
	})
	if err != nil {
		return nil, ActorRef{}, nil, "", err
	}

	signedDevTok := s.Auth.SignDeviceToken(prof.DeviceID)
	if w != nil && (!fromCookie || verifiedDevID != prof.DeviceID) {
		s.Auth.SetDeviceCookie(w, signedDevTok)
	}

	var uid string
	if prof.User != nil {
		uid = prof.User.ID
	}
	ref := ActorRef{
		UserID:   uid,
		DeviceID: prof.DeviceID,
		IsAdmin:  isAdmin,
	}
	return prof, ref, nil, signedDevTok, nil
}

func (s *Server) resolveActor(w http.ResponseWriter, r *http.Request) (*ActorProfile, ActorRef, string, error) {
	prof, ref, _, tok, err := s.resolveActorWithHub(w, r)
	return prof, ref, tok, err
}

// ── Auth & Admin Handlers ─────────────────────────────────────────────────────

func (s *Server) handleGetMe(w http.ResponseWriter, r *http.Request) {
	prof, _, actor, signedDevTok, err := s.resolveActorWithHub(w, r)
	if err != nil {
		if s.CollegeHub != nil {
			writeHubErr(w, err)
			return
		}
		writeErr(w, http.StatusInternalServerError, "识别访客状态失败: "+err.Error())
		return
	}
	out := map[string]any{
		"ok":          true,
		"me":          prof,
		"deviceToken": signedDevTok,
		"worker":      s.Hub.WorkerStatus(),
	}
	if actor != nil {
		out["actor"] = actor
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleSendEmailCode(w http.ResponseWriter, r *http.Request) {
	if !s.Auth.CheckSameOrigin(r) {
		writeErr(w, http.StatusForbidden, "跨站请求被拒绝")
		return
	}
	var req struct {
		Email         string `json:"email"`
		UseBoundEmail bool   `json:"useBoundEmail"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "无效的 JSON 请求")
		return
	}
	if s.CollegeHub != nil {
		resp, err := s.CollegeHub.SendCode(r.Context(), r, req.Email)
		if err != nil {
			writeHubErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, resp)
		return
	}

	prof, _, _, err := s.resolveActor(w, r)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "识别设备失败")
		return
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if req.UseBoundEmail || email == "" {
		if bound, _ := s.Store.GetDeviceBoundEmail(r.Context(), prof.DeviceID); bound != "" {
			email = bound
		}
	}
	if !reSimpleEmail.MatchString(email) || len(email) > 120 {
		writeErr(w, http.StatusBadRequest, "请输入有效的邮箱地址")
		return
	}

	code := NewSixDigitCode()
	ip := ClientIP(r)
	isNewUser, err := s.Store.PrepareEmailCode(r.Context(), prof.DeviceID, email, code, ip)
	var boundErr *DeviceBoundError
	if errors.As(err, &boundErr) {
		writeJSON(w, http.StatusConflict, map[string]any{
			"error":       boundErr.Error(),
			"code":        "DEVICE_BOUND_OTHER",
			"maskedEmail": boundErr.MaskedEmail,
		})
		return
	}
	if errors.Is(err, ErrCodeCooldown) {
		writeErr(w, http.StatusTooManyRequests, "验证码发送过于频繁，请稍候约 60 秒再试")
		return
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "生成验证码失败: "+err.Error())
		return
	}

	if s.Mailer != nil {
		if err := s.Mailer.SendVerificationCode(r.Context(), email, code, isNewUser); err != nil {
			s.Store.InvalidateUnusedEmailCodes(r.Context(), email)
			writeErr(w, http.StatusBadGateway, "发送验证码邮件失败，请检查邮箱地址或稍后重试")
			return
		}
	}

	resp := map[string]any{
		"ok":          true,
		"isNewUser":   isNewUser,
		"cooldownSec": 60,
	}
	if !s.Cfg.Production && (s.Mailer == nil || !s.Mailer.Configured()) {
		resp["devCode"] = code
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleVerifyEmailCode(w http.ResponseWriter, r *http.Request) {
	if !s.Auth.CheckSameOrigin(r) {
		writeErr(w, http.StatusForbidden, "跨站请求被拒绝")
		return
	}
	var req struct {
		Email         string `json:"email"`
		Code          string `json:"code"`
		UseBoundEmail bool   `json:"useBoundEmail"`
		ReturnTo      string `json:"returnTo"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "无效的 JSON 请求")
		return
	}
	if s.CollegeHub != nil {
		ret := req.ReturnTo
		if ret == "" {
			ret = "/poster-studio/"
		}
		resp, err := s.CollegeHub.VerifyCode(r.Context(), r, req.Email, req.Code, ret)
		if err != nil {
			writeHubErr(w, err)
			return
		}
		if resp.Action == "logged_in" {
			s.CollegeHub.ApplyLoginCookies(w, resp.SessionToken, resp.DeviceToken)
			if resp.Actor != nil && resp.Actor.User != nil {
				s.claimLegacyPosterProjects(r.Context(), r, resp.Actor.User.ID)
			}
		} else if resp.DeviceToken != "" {
			collegehub.SetDeviceCookies(w, resp.DeviceToken, s.CollegeHub.CookieOpts)
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":                   true,
			"action":               resp.Action,
			"redirectUrl":          resp.RedirectURL,
			"deviceTrialAvailable": resp.DeviceTrialAvailable,
			"trialGiftCredits":     resp.TrialGiftCredits,
			"actor":                resp.Actor,
			"me":                   actorToPosterProfile(resp.Actor, s.Auth.IsAdminRequest(r)),
			"deviceToken":          resp.DeviceToken,
		})
		return
	}

	prof, _, _, err := s.resolveActor(w, r)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "识别设备失败")
		return
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if req.UseBoundEmail || email == "" {
		if bound, _ := s.Store.GetDeviceBoundEmail(r.Context(), prof.DeviceID); bound != "" {
			email = bound
		}
	}
	code := strings.TrimSpace(req.Code)
	if !reSimpleEmail.MatchString(email) || len(code) != 6 {
		writeErr(w, http.StatusBadRequest, "请输入有效邮箱与 6 位数字验证码")
		return
	}

	rawSess := NewRandomToken(24)
	_, bonus, err := s.Store.VerifyEmailCodeAndLogin(r.Context(), prof.DeviceID, email, code, rawSess, ClientIP(r))
	var boundErr *DeviceBoundError
	if errors.As(err, &boundErr) {
		writeJSON(w, http.StatusConflict, map[string]any{
			"error":       boundErr.Error(),
			"code":        "DEVICE_BOUND_OTHER",
			"maskedEmail": boundErr.MaskedEmail,
		})
		return
	}
	if errors.Is(err, ErrInvalidCode) {
		writeErr(w, http.StatusBadRequest, "验证码错误或已过期，请重新核对")
		return
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "登录失败: "+err.Error())
		return
	}

	s.Auth.SetUserSessionCookie(w, rawSess)
	signedDevTok := s.Auth.SignDeviceToken(prof.DeviceID)
	s.Auth.SetDeviceCookie(w, signedDevTok)

	updatedProf, err := s.Store.ResolveOrCreateActor(r.Context(), ResolveActorInput{
		SessionToken:     rawSess,
		VerifiedDeviceID: prof.DeviceID,
		FPHash:           strings.TrimSpace(r.Header.Get("X-Device-FP")),
		HWHash:           strings.TrimSpace(r.Header.Get("X-Device-HW")),
		IP:               ClientIP(r),
		UserAgent:        r.UserAgent(),
		IsAdmin:          s.Auth.IsAdminRequest(r),
	})
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "加载用户信息失败")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"ok":           true,
		"bonusGranted": bonus,
		"me":           updatedProf,
		"deviceToken":  signedDevTok,
	})
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	if !s.Auth.CheckSameOrigin(r) {
		writeErr(w, http.StatusForbidden, "跨站请求被拒绝")
		return
	}
	if s.CollegeHub != nil {
		_ = s.CollegeHub.Logout(r.Context(), r)
		s.CollegeHub.ClearLoginCookies(w)
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
		return
	}
	sessTok := s.Auth.ExtractUserSessionToken(r)
	_ = s.Store.LogoutSession(r.Context(), sessTok)
	s.Auth.SetUserSessionCookie(w, "")

	verifiedDevID, _ := s.Auth.ExtractVerifiedDeviceID(r)
	prof, _ := s.Store.ResolveOrCreateActor(r.Context(), ResolveActorInput{
		VerifiedDeviceID: verifiedDevID,
		FPHash:           strings.TrimSpace(r.Header.Get("X-Device-FP")),
		HWHash:           strings.TrimSpace(r.Header.Get("X-Device-HW")),
		IP:               ClientIP(r),
		UserAgent:        r.UserAgent(),
		IsAdmin:          s.Auth.IsAdminRequest(r),
	})
	writeJSON(w, http.StatusOK, map[string]any{
		"ok": true,
		"me": prof,
	})
}

func (s *Server) requireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.Auth.IsAdminRequest(r) {
			writeErr(w, http.StatusUnauthorized, "需要管理员权限")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) handleAdminLogin(w http.ResponseWriter, r *http.Request) {
	if !s.Auth.CheckSameOrigin(r) {
		writeErr(w, http.StatusForbidden, "跨站请求被拒绝")
		return
	}
	if !s.Auth.AdminConfigured() {
		writeErr(w, http.StatusServiceUnavailable, "未配置管理员密码")
		return
	}
	var req struct {
		Password string `json:"password"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10)).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "无效请求")
		return
	}
	ok, limited := s.Auth.VerifyAdminPassword(ClientIP(r), req.Password)
	if limited {
		writeErr(w, http.StatusTooManyRequests, "尝试次数过多，请 10 分钟后再试")
		return
	}
	if !ok {
		writeErr(w, http.StatusUnauthorized, "管理员密码错误")
		return
	}
	s.Auth.SetAdminCookie(w, s.Auth.SignAdminCookieValue(12*time.Hour))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleAdminLogout(w http.ResponseWriter, r *http.Request) {
	s.Auth.SetAdminCookie(w, "")
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleAdminOverview(w http.ResponseWriter, r *http.Request) {
	ov, err := s.Store.GetAdminOverview(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, ov)
}

func (s *Server) handleAdminAdjustCredits(w http.ResponseWriter, r *http.Request) {
	var req struct {
		EmailOrUserID string `json:"emailOrUserId"`
		DeviceID      string `json:"deviceId"`
		Delta         int    `json:"delta"`
		Note          string `json:"note"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "无效 JSON")
		return
	}
	after, err := s.Store.AdminAdjustCredits(r.Context(), req.EmailOrUserID, req.DeviceID, req.Delta, req.Note)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "balanceAfter": after})
}

func (s *Server) handleAdminUnbindDevice(w http.ResponseWriter, r *http.Request) {
	var req struct {
		DeviceID string `json:"deviceId"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10)).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "无效 JSON")
		return
	}
	if err := s.Store.AdminUnbindDevice(r.Context(), strings.TrimSpace(req.DeviceID)); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// ── Showcase, Projects & Queue Handlers ───────────────────────────────────────

func (s *Server) handleFavicon(w http.ResponseWriter, r *http.Request) {
	if s.WebFS != nil {
		if b, err := fs.ReadFile(s.WebFS, "web/favicon.svg"); err == nil {
			w.Header().Set("Content-Type", "image/svg+xml")
			w.Header().Set("Cache-Control", "public, max-age=86400")
			_, _ = w.Write(b)
			return
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleListShowcase(w http.ResponseWriter, r *http.Request) {
	items := []map[string]any{
		{
			"id":            "showcase_attention",
			"title":         "Attention Is All You Need（注意力机制即一切）",
			"authors":       "Ashish Vaswani et al. · Google Brain / Google Research",
			"venue":         "NeurIPS 2017 · arXiv:1706.03762",
			"arxivId":       "1706.03762",
			"specLabel":     "tikzposter · A0 横版 · 3 栏 · 现代学术蓝 · 中文解读版",
			"previewUrl":    s.versionedAssetURL("showcase/attention-preview.png"),
			"pdfUrl":        s.versionedAssetURL("showcase/attention-poster.pdf"),
			"sourceZipUrl":  s.versionedAssetURL("showcase/attention-source.zip"),
			"previewWidth":  5600,
			"previewHeight": 3960,
		},
	}
	w.Header().Set("Cache-Control", "public, max-age=300, stale-while-revalidate=3600")
	writeJSON(w, http.StatusOK, map[string]any{"showcase": items})
}

func (s *Server) handleCreateShowcaseRevision(w http.ResponseWriter, r *http.Request) {
	if !s.Auth.CheckSameOrigin(r) {
		writeErr(w, http.StatusForbidden, "跨站请求被拒绝")
		return
	}
	_, actor, _, err := s.resolveActor(w, r)
	if err != nil {
		if s.CollegeHub != nil {
			writeHubErr(w, err)
			return
		}
		writeErr(w, http.StatusInternalServerError, "识别访客状态失败")
		return
	}
	if s.CollegeHub != nil && actor.UserID == "" {
		writeJSON(w, http.StatusUnauthorized, map[string]any{
			"error": "请先登录统一科研账号后再基于样片生成定制海报（新用户注册立赠 30 积分，10 积分/版）",
			"code":  collegehub.ErrCodeAuthRequired,
		})
		return
	}

	showcaseID := strings.TrimSpace(r.PathValue("id"))
	if showcaseID != "showcase_attention" {
		writeErr(w, http.StatusNotFound, "未找到该内置示范样片")
		return
	}

	var req struct {
		UserPrompt string         `json:"userPrompt"`
		Options    *PosterOptions `json:"options,omitempty"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "无效的 JSON 请求")
		return
	}
	prompt := strings.TrimSpace(req.UserPrompt)
	if prompt == "" {
		writeErr(w, http.StatusBadRequest, "请填写具体的修改意见")
		return
	}

	var zipBytes []byte
	if s.Cfg.WebDir != "" {
		zipBytes, err = os.ReadFile(filepath.Join(s.Cfg.WebDir, "showcase", "attention-source.zip"))
	} else if s.WebFS != nil {
		zipBytes, err = fs.ReadFile(s.WebFS, "web/showcase/attention-source.zip")
	}
	if err != nil || len(zipBytes) == 0 {
		writeErr(w, http.StatusInternalServerError, "读取内置示范样片源码包失败")
		return
	}

	savedKind, savedRel, origName, saveErr := s.saveUploadedPaper(bytes.NewReader(zipBytes), "attention-poster-seed.zip")
	if saveErr != nil {
		writeErr(w, http.StatusInternalServerError, saveErr.Error())
		return
	}

	opts := PosterOptions{
		Engine:      "tikzposter",
		PaperSize:   "a0",
		Orientation: "landscape",
		Columns:     3,
		Palette:     "academic-blue",
		Language:    "zh",
		Density:     "balanced",
		ExtraNotes:  prompt,
	}
	if req.Options != nil {
		opts = *req.Options
		opts.ExtraNotes = prompt
	}

	jobID := newID("job")
	reservedCost := PosterCostCredits
	var latestBalance *collegehub.CreditBalance
	if s.CollegeHub != nil {
		if s.Store.CountActiveJobsForActor(r.Context(), actor) >= 3 {
			_ = os.Remove(filepath.Join(s.Cfg.InputsDir, filepath.FromSlash(savedRel)))
			writeErr(w, http.StatusTooManyRequests, "您当前已有 3 个任务正在进行中，请稍候再试")
			return
		}
		if err := s.CollegeHub.ScreenPrompt(r.Context(), prompt); err != nil {
			_ = os.Remove(filepath.Join(s.Cfg.InputsDir, filepath.FromSlash(savedRel)))
			writeHubErr(w, err)
			return
		}
		resResp, rErr := s.CollegeHub.Reserve(r.Context(), collegehub.ReserveRequest{
			AppID:      collegehub.AppPosterStudio,
			TaskID:     "poster-studio:" + jobID,
			UserID:     actor.UserID,
			ActionType: collegehub.ActionGenerate,
			Note:       "基于样片定制学术海报",
		})
		if rErr != nil {
			_ = os.Remove(filepath.Join(s.Cfg.InputsDir, filepath.FromSlash(savedRel)))
			writeHubErr(w, rErr)
			return
		}
		reservedCost = resResp.ChargedCredits
		b := resResp.Balance
		latestBalance = &b
	}

	proj, aj, err := s.Store.CreateProjectAndQueueJob(r.Context(), CreateProjectInput{
		JobID:           jobID,
		Title:           "Attention Is All You Need（微调定制版）",
		InputKind:       savedKind,
		ArxivID:         "1706.03762",
		PaperURL:        "https://arxiv.org/abs/1706.03762",
		InputFileRel:    savedRel,
		UploadedName:    origName,
		Options:         opts,
		Actor:           actor,
		ReservedCredits: reservedCost,
	})
	if err != nil {
		if s.CollegeHub != nil {
			_, _ = s.CollegeHub.Release(context.Background(), "poster-studio:"+jobID, "样片微调入队失败退回积分")
		}
		_ = os.Remove(filepath.Join(s.Cfg.InputsDir, filepath.FromSlash(savedRel)))
		var insErr *InsufficientCreditsError
		if errors.As(err, &insErr) {
			writeJSON(w, http.StatusPaymentRequired, map[string]any{
				"error":     insErr.Error(),
				"code":      "INSUFFICIENT_CREDITS",
				"required":  insErr.Required,
				"available": insErr.Available,
			})
			return
		}
		if errors.Is(err, ErrTooManyActiveJobs) {
			writeErr(w, http.StatusTooManyRequests, "您当前已有 3 个任务正在进行中，请稍候再试")
			return
		}
		writeErr(w, http.StatusInternalServerError, "创建微调任务失败: "+err.Error())
		return
	}

	s.Hub.OnJobQueued(aj)
	prof, _, _, _ := s.resolveActor(nil, r)
	out := map[string]any{
		"ok":      true,
		"project": proj,
		"job":     aj,
		"me":      prof,
	}
	if latestBalance != nil {
		out["credits"] = latestBalance
	}
	writeJSON(w, http.StatusCreated, out)
}

func (s *Server) handleListProjects(w http.ResponseWriter, r *http.Request) {
	_, actor, _, err := s.resolveActor(w, r)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	projects, err := s.Store.ListProjectsForActor(r.Context(), actor)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"projects": projects})
}

func (s *Server) handleCreateProject(w http.ResponseWriter, r *http.Request) {
	if !s.Auth.CheckSameOrigin(r) {
		writeErr(w, http.StatusForbidden, "跨站请求被拒绝")
		return
	}
	_, actor, _, err := s.resolveActor(w, r)
	if err != nil {
		if s.CollegeHub != nil {
			writeHubErr(w, err)
			return
		}
		writeErr(w, http.StatusInternalServerError, "识别访客状态失败")
		return
	}
	if s.CollegeHub != nil && actor.UserID == "" {
		writeJSON(w, http.StatusUnauthorized, map[string]any{
			"error": "请先登录统一科研账号后再新建学术海报（新用户注册立赠 30 积分，10 积分/版，PDF 与 LaTeX 源码包合并计费）",
			"code":  collegehub.ErrCodeAuthRequired,
		})
		return
	}

	ct := strings.ToLower(strings.TrimSpace(r.Header.Get("Content-Type")))
	var in CreateProjectInput
	in.Actor = actor

	if strings.HasPrefix(ct, "multipart/form-data") {
		// Limit total upload body to 85 MB
		r.Body = http.MaxBytesReader(w, r.Body, 85<<20)
		if err := r.ParseMultipartForm(16 << 20); err != nil {
			writeErr(w, http.StatusBadRequest, "上传文件过大或表单格式无效（PDF 上限 50MB，压缩包上限 80MB）")
			return
		}
		defer func() {
			if r.MultipartForm != nil {
				_ = r.MultipartForm.RemoveAll()
			}
		}()

		in.Title = strings.TrimSpace(r.FormValue("title"))
		optRaw := strings.TrimSpace(r.FormValue("options"))
		if optRaw != "" {
			_ = json.Unmarshal([]byte(optRaw), &in.Options)
		}

		paperLink := strings.TrimSpace(r.FormValue("paperUrl"))
		file, hdr, fileErr := r.FormFile("file")
		if fileErr == nil && file != nil {
			defer file.Close()
			savedKind, savedRel, origName, saveErr := s.saveUploadedPaper(file, hdr.Filename)
			if saveErr != nil {
				writeErr(w, http.StatusBadRequest, saveErr.Error())
				return
			}
			in.InputKind = savedKind
			in.InputFileRel = savedRel
			in.UploadedName = origName
			if in.Title == "" {
				in.Title = strings.TrimSuffix(origName, filepath.Ext(origName))
			}
		} else if paperLink != "" {
			kind, arxivID, cleanURL, linkErr := ParsePaperLink(paperLink)
			if linkErr != nil {
				writeErr(w, http.StatusBadRequest, linkErr.Error())
				return
			}
			in.InputKind = kind
			in.ArxivID = arxivID
			in.PaperURL = cleanURL
			if in.Title == "" {
				if arxivID != "" {
					in.Title = "arXiv:" + arxivID
				} else {
					in.Title = guessTitleFromURL(cleanURL)
				}
			}
		} else {
			writeErr(w, http.StatusBadRequest, "请填写论文链接（如 arXiv 链接）或上传论文 PDF / LaTeX 压缩包")
			return
		}
	} else {
		var req struct {
			Title    string        `json:"title"`
			PaperURL string        `json:"paperUrl"`
			Options  PosterOptions `json:"options"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "无效的 JSON 请求")
			return
		}
		kind, arxivID, cleanURL, linkErr := ParsePaperLink(req.PaperURL)
		if linkErr != nil {
			writeErr(w, http.StatusBadRequest, linkErr.Error())
			return
		}
		in.Title = strings.TrimSpace(req.Title)
		in.InputKind = kind
		in.ArxivID = arxivID
		in.PaperURL = cleanURL
		in.Options = req.Options
		if in.Title == "" {
			if arxivID != "" {
				in.Title = "arXiv:" + arxivID
			} else {
				in.Title = guessTitleFromURL(cleanURL)
			}
		}
	}

	jobID := newID("job")
	in.JobID = jobID
	in.ReservedCredits = PosterCostCredits
	var latestBalance *collegehub.CreditBalance
	if s.CollegeHub != nil {
		if s.Store.CountActiveJobsForActor(r.Context(), actor) >= 3 {
			if in.InputFileRel != "" {
				_ = os.Remove(filepath.Join(s.Cfg.InputsDir, filepath.FromSlash(in.InputFileRel)))
			}
			writeErr(w, http.StatusTooManyRequests, "您当前已有 3 个海报任务正在排队或生成中，请等待其中一个完成后再提交")
			return
		}
		if err := s.CollegeHub.ScreenPrompt(r.Context(), in.Options.ExtraNotes); err != nil {
			if in.InputFileRel != "" {
				_ = os.Remove(filepath.Join(s.Cfg.InputsDir, filepath.FromSlash(in.InputFileRel)))
			}
			writeHubErr(w, err)
			return
		}
		resResp, rErr := s.CollegeHub.Reserve(r.Context(), collegehub.ReserveRequest{
			AppID:      collegehub.AppPosterStudio,
			TaskID:     "poster-studio:" + jobID,
			UserID:     actor.UserID,
			ActionType: collegehub.ActionGenerate,
			Note:       fmt.Sprintf("新建学术海报：%s", truncateStr(in.Title, 48)),
		})
		if rErr != nil {
			if in.InputFileRel != "" {
				_ = os.Remove(filepath.Join(s.Cfg.InputsDir, filepath.FromSlash(in.InputFileRel)))
			}
			writeHubErr(w, rErr)
			return
		}
		in.ReservedCredits = resResp.ChargedCredits
		b := resResp.Balance
		latestBalance = &b
	}

	proj, aj, err := s.Store.CreateProjectAndQueueJob(r.Context(), in)
	if err != nil {
		if s.CollegeHub != nil {
			_, _ = s.CollegeHub.Release(context.Background(), "poster-studio:"+jobID, "海报入队失败退回积分")
		}
		if in.InputFileRel != "" {
			_ = os.Remove(filepath.Join(s.Cfg.InputsDir, filepath.FromSlash(in.InputFileRel)))
		}
		var insErr *InsufficientCreditsError
		if errors.As(err, &insErr) {
			writeJSON(w, http.StatusPaymentRequired, map[string]any{
				"error":     insErr.Error(),
				"code":      "INSUFFICIENT_CREDITS",
				"required":  insErr.Required,
				"available": insErr.Available,
			})
			return
		}
		if errors.Is(err, ErrTooManyActiveJobs) {
			writeErr(w, http.StatusTooManyRequests, "您当前已有 3 个海报任务正在排队或生成中，请等待其中一个完成后再提交")
			return
		}
		writeErr(w, http.StatusInternalServerError, "创建任务失败: "+err.Error())
		return
	}

	s.Hub.OnJobQueued(aj)
	prof, _, _, _ := s.resolveActor(nil, r)
	out := map[string]any{
		"ok":      true,
		"project": proj,
		"job":     aj,
		"me":      prof,
	}
	if latestBalance != nil {
		out["credits"] = latestBalance
	}
	writeJSON(w, http.StatusCreated, out)
}

func (s *Server) saveUploadedPaper(src io.Reader, origFilename string) (inputKind, relPath, cleanOrig string, err error) {
	base := filepath.Base(strings.TrimSpace(origFilename))
	if base == "" || base == "." || base == "/" {
		base = "paper.pdf"
	}
	cleanOrig = truncateStr(base, 120)
	lower := strings.ToLower(cleanOrig)

	var ext string
	var maxBytes int64
	switch {
	case strings.HasSuffix(lower, ".pdf"):
		inputKind = "upload_pdf"
		ext = ".pdf"
		maxBytes = 50 << 20
	case strings.HasSuffix(lower, ".tar.gz"):
		inputKind = "upload_archive"
		ext = ".tar.gz"
		maxBytes = 80 << 20
	case strings.HasSuffix(lower, ".tgz"):
		inputKind = "upload_archive"
		ext = ".tar.gz"
		maxBytes = 80 << 20
	case strings.HasSuffix(lower, ".zip"):
		inputKind = "upload_archive"
		ext = ".zip"
		maxBytes = 80 << 20
	default:
		return "", "", "", errors.New("仅支持上传 .pdf 论文文件，或 .zip / .tar.gz 格式的 LaTeX 源码压缩包")
	}

	subDir := time.Now().Format("200601")
	absDir := filepath.Join(s.Cfg.InputsDir, subDir)
	if err := os.MkdirAll(absDir, 0o755); err != nil {
		return "", "", "", fmt.Errorf("准备上传目录失败: %w", err)
	}

	fileID := newID("in") + ext
	absDst := filepath.Join(absDir, fileID)
	f, err := os.Create(absDst)
	if err != nil {
		return "", "", "", fmt.Errorf("创建文件失败: %w", err)
	}
	cleanup := true
	defer func() {
		_ = f.Close()
		if cleanup {
			_ = os.Remove(absDst)
		}
	}()

	var head [8]byte
	nHead, readErr := io.ReadFull(src, head[:])
	if readErr != nil && !errors.Is(readErr, io.ErrUnexpectedEOF) && !errors.Is(readErr, io.EOF) {
		return "", "", "", errors.New("读取上传文件失败")
	}
	if nHead < 4 {
		return "", "", "", errors.New("上传的文件内容为空或损坏")
	}

	if inputKind == "upload_pdf" && !bytes.HasPrefix(head[:nHead], []byte("%PDF-")) {
		return "", "", "", errors.New("上传的文件不是合法的 PDF 文档")
	}
	if ext == ".zip" && !bytes.HasPrefix(head[:nHead], []byte("PK\x03\x04")) {
		return "", "", "", errors.New("上传的文件不是合法的 ZIP 压缩包")
	}
	if ext == ".tar.gz" && !(head[0] == 0x1f && head[1] == 0x8b) {
		return "", "", "", errors.New("上传的文件不是合法的 GZIP (.tar.gz) 压缩包")
	}

	if _, err := f.Write(head[:nHead]); err != nil {
		return "", "", "", err
	}
	written, err := io.Copy(f, io.LimitReader(src, maxBytes+1))
	if err != nil {
		return "", "", "", errors.New("保存上传文件失败")
	}
	if int64(nHead)+written > maxBytes {
		return "", "", "", fmt.Errorf("文件超出大小限制（最大 %d MB）", maxBytes>>20)
	}
	if err := f.Close(); err != nil {
		return "", "", "", err
	}
	cleanup = false
	return inputKind, filepath.ToSlash(filepath.Join(subDir, fileID)), cleanOrig, nil
}

func guessTitleFromURL(u string) string {
	parsed, err := url.Parse(u)
	if err == nil {
		base := filepath.Base(parsed.Path)
		base = strings.TrimSuffix(base, filepath.Ext(base))
		if base != "" && base != "." && base != "/" {
			return truncateStr(base, 80)
		}
	}
	return "学术研究海报"
}

func (s *Server) handleCreateRevision(w http.ResponseWriter, r *http.Request) {
	if !s.Auth.CheckSameOrigin(r) {
		writeErr(w, http.StatusForbidden, "跨站请求被拒绝")
		return
	}
	_, actor, _, err := s.resolveActor(w, r)
	if err != nil {
		if s.CollegeHub != nil {
			writeHubErr(w, err)
			return
		}
		writeErr(w, http.StatusInternalServerError, "识别访客状态失败")
		return
	}
	if s.CollegeHub != nil && actor.UserID == "" {
		writeJSON(w, http.StatusUnauthorized, map[string]any{
			"error": "请先登录统一科研账号后再提交海报微调（10 积分/版）",
			"code":  collegehub.ErrCodeAuthRequired,
		})
		return
	}

	projID := strings.TrimSpace(r.PathValue("id"))
	var req struct {
		BaseVersionNum int            `json:"baseVersionNum"`
		UserPrompt     string         `json:"userPrompt"`
		Options        *PosterOptions `json:"options,omitempty"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "无效的 JSON 请求")
		return
	}

	jobID := newID("job")
	reservedCost := PosterCostCredits
	var latestBalance *collegehub.CreditBalance
	if s.CollegeHub != nil {
		if !s.Store.CanReviseProject(r.Context(), projID, actor) {
			writeErr(w, http.StatusNotFound, "未找到对应海报项目或无权操作")
			return
		}
		if s.Store.CountActiveJobsForActor(r.Context(), actor) >= 3 {
			writeErr(w, http.StatusTooManyRequests, "您当前已有 3 个任务正在进行中，请稍候再试")
			return
		}
		prompt := strings.TrimSpace(req.UserPrompt)
		if prompt == "" && req.Options != nil {
			prompt = NormalizePosterOptions(*req.Options).ExtraNotes
		}
		if err := s.CollegeHub.ScreenPrompt(r.Context(), prompt); err != nil {
			writeHubErr(w, err)
			return
		}
		resResp, rErr := s.CollegeHub.Reserve(r.Context(), collegehub.ReserveRequest{
			AppID:      collegehub.AppPosterStudio,
			TaskID:     "poster-studio:" + jobID,
			UserID:     actor.UserID,
			ActionType: collegehub.ActionRevise,
			Note:       fmt.Sprintf("微调学术海报 (%s)", projID),
		})
		if rErr != nil {
			writeHubErr(w, rErr)
			return
		}
		reservedCost = resResp.ChargedCredits
		b := resResp.Balance
		latestBalance = &b
	}

	ver, aj, err := s.Store.CreateRevisionAndQueueJob(r.Context(), CreateRevisionInput{
		JobID:           jobID,
		ProjectID:       projID,
		BaseVersionNum:  req.BaseVersionNum,
		UserPrompt:      req.UserPrompt,
		Options:         req.Options,
		Actor:           actor,
		ReservedCredits: reservedCost,
	})
	if err != nil {
		if s.CollegeHub != nil {
			_, _ = s.CollegeHub.Release(context.Background(), "poster-studio:"+jobID, "海报微调入队失败退回积分")
		}
		var insErr *InsufficientCreditsError
		if errors.As(err, &insErr) {
			writeJSON(w, http.StatusPaymentRequired, map[string]any{
				"error":     insErr.Error(),
				"code":      "INSUFFICIENT_CREDITS",
				"required":  insErr.Required,
				"available": insErr.Available,
			})
			return
		}
		if errors.Is(err, ErrNotFound) {
			writeErr(w, http.StatusNotFound, "未找到对应海报项目或无权操作")
			return
		}
		if errors.Is(err, ErrTooManyActiveJobs) {
			writeErr(w, http.StatusTooManyRequests, "您当前已有 3 个任务正在进行中，请稍候再试")
			return
		}
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}

	s.Hub.OnJobQueued(aj)
	prof, _, _, _ := s.resolveActor(nil, r)
	out := map[string]any{
		"ok":      true,
		"version": ver,
		"job":     aj,
		"me":      prof,
	}
	if latestBalance != nil {
		out["credits"] = latestBalance
	}
	writeJSON(w, http.StatusCreated, out)
}

func (s *Server) handleListJobs(w http.ResponseWriter, r *http.Request) {
	_, actor, _, err := s.resolveActor(w, r)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.Hub.SnapshotForActor(r.Context(), actor))
}

func (s *Server) handleCancelJob(w http.ResponseWriter, r *http.Request) {
	if !s.Auth.CheckSameOrigin(r) {
		writeErr(w, http.StatusForbidden, "跨站请求被拒绝")
		return
	}
	_, actor, _, err := s.resolveActor(w, r)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "识别访客状态失败")
		return
	}
	jobID := strings.TrimSpace(r.PathValue("jobId"))
	if err := s.Hub.CancelJob(r.Context(), jobID, actor); err != nil {
		if errors.Is(err, ErrNotFound) {
			writeErr(w, http.StatusNotFound, "未找到该任务")
			return
		}
		if errors.Is(err, ErrAlreadyTerminated) {
			writeErr(w, http.StatusConflict, "该任务已结束")
			return
		}
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	prof, _, _, _ := s.resolveActor(nil, r)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "me": prof})
}

func (s *Server) handleJobEvents(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
		return
	}
	_, actor, _, err := s.resolveActor(w, r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache, no-transform")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	client, unsub := s.Hub.Broker.Subscribe(actor)
	defer unsub()

	snap, _ := json.Marshal(s.Hub.SnapshotForActor(r.Context(), actor))
	if err := writeSSE(w, flusher, "snapshot", snap); err != nil {
		return
	}

	ping := time.NewTicker(25 * time.Second)
	defer ping.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case ev, ok := <-client.ch:
			if !ok {
				return
			}
			if err := writeSSE(w, flusher, ev.Name, ev.Data); err != nil {
				return
			}
		case <-ping.C:
			if _, err := fmt.Fprint(w, ": ping\n\n"); err != nil {
				return
			}
			flusher.Flush()
		}
	}
}

func (s *Server) handleServeOutputMedia(w http.ResponseWriter, r *http.Request) {
	rel := filepath.ToSlash(strings.TrimPrefix(strings.TrimSpace(r.PathValue("path")), "/"))
	if rel == "" || strings.Contains(rel, "..") {
		http.NotFound(w, r)
		return
	}
	_, actor, _, err := s.resolveActor(w, r)
	if err != nil || !s.Store.CanAccessOutputFile(r.Context(), actor, rel) {
		http.NotFound(w, r)
		return
	}
	abs := filepath.Join(s.Cfg.OutputDir, filepath.FromSlash(rel))
	cleanOut := filepath.Clean(s.Cfg.OutputDir) + string(os.PathSeparator)
	if !strings.HasPrefix(filepath.Clean(abs), cleanOut) {
		http.NotFound(w, r)
		return
	}
	if st, err := os.Stat(abs); err == nil && !st.IsDir() {
		etag := fmt.Sprintf(`"%x-%x"`, st.Size(), st.ModTime().UnixNano())
		w.Header().Set("ETag", etag)
		// Each generated poster version path (/generated/<projId>/v<N>/...) is immutable once finalized
		w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
		if inm := strings.TrimSpace(r.Header.Get("If-None-Match")); inm != "" && (inm == etag || inm == "W/"+etag) {
			w.WriteHeader(http.StatusNotModified)
			return
		}
	}
	if r.URL.Query().Get("dl") == "1" {
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filepath.Base(abs)))
	}
	http.ServeFile(w, r, abs)
}

// ── Worker Protocol Handlers ──────────────────────────────────────────────────

func (s *Server) requireWorker(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.Auth.WorkerAuthorized(r) {
			writeErr(w, http.StatusUnauthorized, "unauthorized worker token")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) handleWorkerPoll(w http.ResponseWriter, r *http.Request) {
	var req struct {
		WorkerID      string `json:"workerId"`
		MaxConcurrent int    `json:"maxConcurrent"`
		RunningSlots  int    `json:"runningSlots"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32<<10)).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json")
		return
	}
	if req.WorkerID == "" {
		req.WorkerID = "mac-worker"
	}
	job, err := s.Hub.PollForJob(r.Context(), req.WorkerID, req.MaxConcurrent, req.RunningSlots, s.Cfg.PollWait)
	if err != nil {
		if r.Context().Err() != nil {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if job == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"job": job})
}

func (s *Server) handleWorkerProgress(w http.ResponseWriter, r *http.Request) {
	jobID := strings.TrimSpace(r.PathValue("jobId"))
	var req struct {
		WorkerID          string   `json:"workerId"`
		Stage             string   `json:"stage"`
		Pct               int      `json:"pct"`
		AgyConversationID string   `json:"agyConversationId"`
		Lines             []string `json:"lines"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json")
		return
	}
	cancelReq, err := s.Hub.ReportProgress(r.Context(), req.WorkerID, jobID, req.Stage, req.Pct, req.AgyConversationID, req.Lines)
	if errors.Is(err, ErrNotFound) || errors.Is(err, ErrAlreadyTerminated) {
		writeJSON(w, http.StatusOK, map[string]any{"cancel": true})
		return
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"cancel": cancelReq})
}

func (s *Server) handleWorkerInputDownload(w http.ResponseWriter, r *http.Request) {
	jobID := strings.TrimSpace(r.PathValue("jobId"))
	rel, err := s.Store.GetJobInputFile(r.Context(), jobID)
	if err != nil || rel == "" || strings.Contains(rel, "..") {
		http.NotFound(w, r)
		return
	}
	abs := filepath.Join(s.Cfg.InputsDir, filepath.FromSlash(rel))
	http.ServeFile(w, r, abs)
}

func (s *Server) handleWorkerOutputDownload(w http.ResponseWriter, r *http.Request) {
	rel := filepath.ToSlash(strings.TrimPrefix(strings.TrimSpace(r.PathValue("path")), "/"))
	if rel == "" || strings.Contains(rel, "..") {
		http.NotFound(w, r)
		return
	}
	abs := filepath.Join(s.Cfg.OutputDir, filepath.FromSlash(rel))
	cleanOut := filepath.Clean(s.Cfg.OutputDir) + string(os.PathSeparator)
	if !strings.HasPrefix(filepath.Clean(abs), cleanOut) {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, abs)
}

func (s *Server) handleWorkerComplete(w http.ResponseWriter, r *http.Request) {
	jobID := strings.TrimSpace(r.PathValue("jobId"))
	if jobID == "" {
		writeErr(w, http.StatusBadRequest, "missing jobId")
		return
	}

	// Cap total multipart upload (PDF + preview PNG + source.zip) at 160 MB
	r.Body = http.MaxBytesReader(w, r.Body, 160<<20)
	mr, err := r.MultipartReader()
	if err != nil {
		writeErr(w, http.StatusBadRequest, "multipart form required")
		return
	}

	var projID string
	var verNum int
	if err := s.Store.DB().QueryRowContext(r.Context(),
		`SELECT project_id, version_num FROM project_versions WHERE job_id = ?`, jobID).Scan(&projID, &verNum); err != nil {
		writeErr(w, http.StatusNotFound, "job not found")
		return
	}

	relDir := filepath.ToSlash(filepath.Join("generated", projID, fmt.Sprintf("v%d", verNum)))
	absDir := filepath.Join(s.Cfg.OutputDir, filepath.FromSlash(relDir))
	if err := os.MkdirAll(absDir, 0o755); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}

	tmpPDF := filepath.Join(absDir, "poster.pdf.tmp")
	tmpPNG := filepath.Join(absDir, "preview.png.tmp")
	tmpZIP := filepath.Join(absDir, "source.zip.tmp")
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPDF)
			_ = os.Remove(tmpPNG)
			_ = os.Remove(tmpZIP)
		}
	}()

	var expectedSHA, agyConvID, gitTag string
	var previewW, previewH int
	var pdfSize int64
	gotPDF, gotPNG, gotZIP := false, false, false
	pdfHasher := sha256.New()

	savePart := func(dst string, src io.Reader, h io.Writer) (int64, error) {
		f, err := os.Create(dst)
		if err != nil {
			return 0, err
		}
		defer f.Close()
		var w io.Writer = f
		if h != nil {
			w = io.MultiWriter(f, h)
		}
		return io.Copy(w, src)
	}

	for {
		part, err := mr.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			writeErr(w, http.StatusBadRequest, "read multipart: "+err.Error())
			return
		}
		switch part.FormName() {
		case "pdfSha256":
			b, _ := io.ReadAll(io.LimitReader(part, 128))
			expectedSHA = strings.TrimSpace(string(b))
		case "agyConversationId":
			b, _ := io.ReadAll(io.LimitReader(part, 256))
			agyConvID = strings.TrimSpace(string(b))
		case "gitTag":
			b, _ := io.ReadAll(io.LimitReader(part, 64))
			gitTag = strings.TrimSpace(string(b))
		case "previewWidth":
			b, _ := io.ReadAll(io.LimitReader(part, 32))
			previewW, _ = strconv.Atoi(strings.TrimSpace(string(b)))
		case "previewHeight":
			b, _ := io.ReadAll(io.LimitReader(part, 32))
			previewH, _ = strconv.Atoi(strings.TrimSpace(string(b)))
		case "pdf":
			n, err := savePart(tmpPDF, part, pdfHasher)
			if err != nil {
				part.Close()
				writeErr(w, http.StatusInternalServerError, "save pdf: "+err.Error())
				return
			}
			pdfSize = n
			gotPDF = true
		case "preview":
			if _, err := savePart(tmpPNG, part, nil); err != nil {
				part.Close()
				writeErr(w, http.StatusInternalServerError, "save preview: "+err.Error())
				return
			}
			gotPNG = true
		case "sourceZip":
			if _, err := savePart(tmpZIP, part, nil); err != nil {
				part.Close()
				writeErr(w, http.StatusInternalServerError, "save zip: "+err.Error())
				return
			}
			gotZIP = true
		}
		part.Close()
	}

	if !gotPDF || !gotPNG {
		writeErr(w, http.StatusBadRequest, "missing required pdf or preview image")
		return
	}
	actualSHA := hex.EncodeToString(pdfHasher.Sum(nil))
	if expectedSHA != "" && !strings.EqualFold(expectedSHA, actualSHA) {
		writeErr(w, http.StatusBadRequest, "pdf sha256 mismatch")
		return
	}

	finalPDF := filepath.Join(absDir, "poster.pdf")
	finalPNG := filepath.Join(absDir, "preview.png")
	finalZIP := filepath.Join(absDir, "source.zip")
	if err := os.Rename(tmpPDF, finalPDF); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := os.Rename(tmpPNG, finalPNG); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	relZip := ""
	if gotZIP {
		if err := os.Rename(tmpZIP, finalZIP); err == nil {
			relZip = relDir + "/source.zip"
		}
	}
	cleanup = false

	ver, err := s.Hub.ReportComplete(r.Context(), jobID, CompleteJobInput{
		PDFFile:       relDir + "/poster.pdf",
		PreviewFile:   relDir + "/preview.png",
		SourceZipFile: relZip,
		PDFSizeBytes:  pdfSize,
		PreviewWidth:  previewW,
		PreviewHeight: previewH,
		AgyConvID:     agyConvID,
		GitTag:        gitTag,
	})
	if errors.Is(err, ErrAlreadyTerminated) {
		_ = os.RemoveAll(absDir)
		writeErr(w, http.StatusConflict, "job already terminated")
		return
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "version": ver})
}

func (s *Server) handleWorkerFail(w http.ResponseWriter, r *http.Request) {
	jobID := strings.TrimSpace(r.PathValue("jobId"))
	var req struct {
		ErrorMsg string `json:"errorMsg"`
	}
	_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&req)
	_ = s.Hub.ReportFail(r.Context(), jobID, req.ErrorMsg)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}
