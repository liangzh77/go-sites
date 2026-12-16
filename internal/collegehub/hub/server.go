package hub

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log"
	"net/http"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/liangzh77/go-sites/internal/collegehub"
)

type ServerConfig struct {
	Checkout         PaymentProvider
	Production       bool
	EnableSandboxPay bool
	InternalToken    string
	SandboxSecret    string
	CookieOpts       collegehub.CookieOptions
	WebFS            fs.FS
	SweepInterval    time.Duration
}

type Server struct {
	Cfg       ServerConfig
	Store     *Store
	Auth      *AuthManager
	Mailer    *Mailer
	Providers map[string]PaymentProvider
	Sandbox   *SandboxProvider
	mux       *http.ServeMux
}

func NewServer(cfg ServerConfig, st *Store, auth *AuthManager, mailer *Mailer) *Server {
	rdm := &RedeemCodeProvider{Store: st}
	providers := map[string]PaymentProvider{
		rdm.Channel(): rdm,
	}
	if cfg.Checkout != nil {
		providers[cfg.Checkout.Channel()] = cfg.Checkout
	}
	var sbx *SandboxProvider
	if cfg.EnableSandboxPay {
		sbxSecret := strings.TrimSpace(cfg.SandboxSecret)
		if sbxSecret == "" {
			if cfg.Production {
				log.Printf("[college-hub] WARNING: COLLEGE_ENABLE_SANDBOX_PAY=true in production without COLLEGE_SANDBOX_SECRET; sandbox payment channel disabled")
			} else {
				sbxSecret = "college-hub-sandbox-secret"
			}
		}
		if sbxSecret != "" {
			sbx = &SandboxProvider{Secret: sbxSecret, Store: st}
			providers[sbx.Channel()] = sbx
		}
	}
	s := &Server{
		Cfg:       cfg,
		Store:     st,
		Auth:      auth,
		Mailer:    mailer,
		Providers: providers,
		Sandbox:   sbx,
		mux:       http.NewServeMux(),
	}
	s.registerRoutes()
	return s
}

func (s *Server) enabledPaymentChannels() []string {
	chans := []string{"manual"}
	if s.Cfg.Checkout != nil {
		chans[0] = s.Cfg.Checkout.Channel()
	}
	if s.Sandbox != nil {
		chans = append(chans, "sandbox")
	}
	return append(chans, "redeem_code")
}

func (s *Server) StartBackgroundSweep(ctx context.Context) {
	interval := s.Cfg.SweepInterval
	if interval <= 0 {
		interval = 15 * time.Minute
	}
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if n, err := s.Store.SweepExpiredGrants(ctx); err != nil {
					log.Printf("[college-hub] expire sweep error: %v", err)
				} else if n > 0 {
					log.Printf("[college-hub] expired %d credits from overdue grants", n)
				}
			}
		}
	}()
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "SAMEORIGIN")
	w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
	if strings.HasPrefix(r.URL.Path, "/api/") || strings.HasPrefix(r.URL.Path, "/internal/") {
		w.Header().Set("Cache-Control", "no-store")
	}
	s.mux.ServeHTTP(w, r)
}

func (s *Server) registerRoutes() {
	health := func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":      true,
			"service": "college-hub",
			"time":    s.Store.Now().UTC().Format(time.RFC3339),
		})
	}
	s.mux.HandleFunc("GET /health", health)
	s.mux.HandleFunc("GET /healthz", health)

	// Shared Account Bar assets under /assets/
	collegehub.RegisterAccountBarAssets(s.mux, "/assets")

	// Loopback-only internal RPC endpoints
	s.mux.Handle("POST /internal/v1/actor/resolve", s.requireInternalAuth(http.HandlerFunc(s.handleInternalResolveActor)))
	s.mux.Handle("POST /internal/v1/auth/send-code", s.requireInternalAuth(http.HandlerFunc(s.handleInternalSendCode)))
	s.mux.Handle("POST /internal/v1/auth/verify-code", s.requireInternalAuth(http.HandlerFunc(s.handleInternalVerifyCode)))
	s.mux.Handle("POST /internal/v1/auth/logout", s.requireInternalAuth(http.HandlerFunc(s.handleInternalLogout)))
	s.mux.Handle("POST /internal/v1/credits/reserve", s.requireInternalAuth(http.HandlerFunc(s.handleInternalReserve)))
	s.mux.Handle("POST /internal/v1/credits/settle", s.requireInternalAuth(http.HandlerFunc(s.handleInternalSettle)))
	s.mux.Handle("POST /internal/v1/credits/release", s.requireInternalAuth(http.HandlerFunc(s.handleInternalRelease)))
	s.mux.Handle("POST /internal/v1/safety/screen-prompt", s.requireInternalAuth(http.HandlerFunc(s.handleScreenPrompt)))
	s.mux.Handle("POST /internal/v1/trial/radar", s.requireInternalAuth(http.HandlerFunc(s.handleGuestRadar)))

	// Public hub APIs
	s.mux.HandleFunc("GET /api/me", s.handlePublicMe)
	s.mux.HandleFunc("GET /api/catalog", s.handlePublicCatalog)
	s.mux.HandleFunc("POST /api/auth/send-code", s.handlePublicSendCode)
	s.mux.HandleFunc("POST /api/auth/login", s.handlePublicLogin)
	s.mux.HandleFunc("GET /api/auth/ticket", s.handlePublicInspectTicket)
	s.mux.HandleFunc("POST /api/auth/register", s.handlePublicRegister)
	s.mux.HandleFunc("POST /api/auth/recover", s.handlePublicRecover)
	s.mux.HandleFunc("POST /api/auth/logout", s.handlePublicLogout)
	s.mux.HandleFunc("POST /api/auth/logout-all", s.handlePublicLogoutAll)

	// Account, ledger, deactivation & deletion
	s.mux.HandleFunc("GET /api/account/summary", s.handleAccountSummary)
	s.mux.HandleFunc("GET /api/account/ledger", s.handleAccountLedger)
	s.mux.HandleFunc("POST /api/account/subscription/auto-renew", s.handleSetAutoRenew)
	s.mux.HandleFunc("POST /api/account/deactivate", s.handleDeactivateAccount)
	s.mux.HandleFunc("POST /api/account/delete", s.handleDeleteAccount)

	// Billing, orders, redeem codes & webhooks
	s.mux.HandleFunc("GET /api/billing/checkout", s.handleCheckoutStatus)
	s.mux.HandleFunc("POST /api/billing/orders", s.handleCreateOrder)
	s.mux.HandleFunc("GET /api/billing/orders/{orderId}", s.handleGetOrder)
	s.mux.HandleFunc("POST /api/billing/redeem", s.handleRedeemCode)
	s.mux.HandleFunc("POST /api/payments/webhook/{channel}", s.handlePaymentWebhook)

	// Admin APIs
	s.mux.HandleFunc("POST /api/admin/login", s.handleAdminLogin)
	s.mux.HandleFunc("POST /api/admin/logout", s.handleAdminLogout)
	s.mux.Handle("GET /api/admin/overview", s.requireAdmin(http.HandlerFunc(s.handleAdminOverview)))
	s.mux.Handle("GET /api/admin/users", s.requireAdmin(http.HandlerFunc(s.handleAdminSearchUsers)))
	s.mux.Handle("POST /api/admin/users/adjust", s.requireAdmin(http.HandlerFunc(s.handleAdminAdjustCredits)))
	s.mux.Handle("POST /api/admin/pricing", s.requireAdmin(http.HandlerFunc(s.handleAdminUpdatePricing)))
	s.mux.Handle("POST /api/admin/products", s.requireAdmin(http.HandlerFunc(s.handleAdminUpsertProduct)))
	s.mux.Handle("POST /api/admin/settings/trial", s.requireAdmin(http.HandlerFunc(s.handleAdminUpdateTrial)))
	s.mux.Handle("POST /api/admin/settings/daily-trial", s.requireAdmin(http.HandlerFunc(s.handleAdminDailyTrial)))
	s.mux.Handle("POST /api/admin/redeem-codes/generate", s.requireAdmin(http.HandlerFunc(s.handleAdminGenerateRedeemCodes)))
	s.mux.Handle("GET /api/admin/redeem-codes", s.requireAdmin(http.HandlerFunc(s.handleAdminListRedeemCodes)))
	s.mux.Handle("POST /api/admin/orders/{orderId}/refund", s.requireAdmin(http.HandlerFunc(s.handleAdminRefundOrder)))
	s.mux.Handle("POST /api/admin/orders/{orderId}/confirm", s.requireAdmin(http.HandlerFunc(s.handleAdminConfirmOrder)))

	// Frontend pages & static files
	if s.Cfg.WebFS != nil {
		fileSrv := http.FileServer(http.FS(s.Cfg.WebFS))
		s.mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			clean := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
			if clean == "internal" || strings.HasPrefix(clean, "internal/") {
				http.NotFound(w, r)
				return
			}
			// Serve exact static asset if present.
			if clean != "" && clean != "." && strings.Contains(path.Base(clean), ".") {
				if _, err := fs.Stat(s.Cfg.WebFS, clean); err == nil {
					fileSrv.ServeHTTP(w, r)
					return
				}
			}
			target := "index.html"
			if clean == "admin" || strings.HasPrefix(clean, "admin/") {
				if _, err := fs.Stat(s.Cfg.WebFS, "admin.html"); err == nil {
					target = "admin.html"
				}
			}
			b, err := fs.ReadFile(s.Cfg.WebFS, target)
			if err != nil {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Cache-Control", "no-cache")
			_, _ = w.Write(b)
		})
	}
}

// ── Security Middlewares ──────────────────────────────────────────────────────

func (s *Server) requireInternalAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !collegehub.IsLoopbackRemoteAddr(r.RemoteAddr) {
			writeAPIErr(w, http.StatusForbidden, "FORBIDDEN_NON_LOOPBACK", "internal API only accepts loopback connections")
			return
		}
		if collegehub.HasExternalProxyHeaders(r) {
			writeAPIErr(w, http.StatusForbidden, "FORBIDDEN_PROXIED", "internal API rejects reverse-proxied requests")
			return
		}
		tok := strings.TrimSpace(s.Cfg.InternalToken)
		if tok != "" {
			hdr := strings.TrimSpace(r.Header.Get("Authorization"))
			const prefix = "Bearer "
			if !strings.HasPrefix(hdr, prefix) {
				writeAPIErr(w, http.StatusUnauthorized, "UNAUTHORIZED_INTERNAL", "missing internal bearer token")
				return
			}
			got := strings.TrimSpace(hdr[len(prefix):])
			if len(got) != len(tok) || subtle.ConstantTimeCompare([]byte(got), []byte(tok)) != 1 {
				writeAPIErr(w, http.StatusUnauthorized, "UNAUTHORIZED_INTERNAL", "invalid internal bearer token")
				return
			}
		} else if s.Cfg.Production {
			writeAPIErr(w, http.StatusServiceUnavailable, "INTERNAL_TOKEN_UNSET", "COLLEGE_INTERNAL_TOKEN not configured")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) requireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.Auth.IsAdminRequest(r) {
			writeAPIErr(w, http.StatusUnauthorized, "ADMIN_REQUIRED", "需要管理员登录权限")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// ── Internal RPC Handlers ─────────────────────────────────────────────────────

func (s *Server) handleInternalResolveActor(w http.ResponseWriter, r *http.Request) {
	var req collegehub.ResolveActorRequest
	if err := decodeJSON(w, r, &req, 64<<10); err != nil {
		writeAPIErr(w, http.StatusBadRequest, "INVALID_JSON", "invalid json")
		return
	}
	actor, err := s.Store.ResolveActor(r.Context(), s.Auth, req)
	if err != nil {
		writeAPIErr(w, http.StatusInternalServerError, "RESOLVE_FAILED", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, actor)
}

func (s *Server) handleInternalSendCode(w http.ResponseWriter, r *http.Request) {
	var req collegehub.SendCodeRequest
	if err := decodeJSON(w, r, &req, 32<<10); err != nil {
		writeAPIErr(w, http.StatusBadRequest, "INVALID_JSON", "invalid json")
		return
	}
	s.execSendCode(w, r.Context(), req)
}

func (s *Server) execSendCode(w http.ResponseWriter, ctx context.Context, req collegehub.SendCodeRequest) {
	code, resp, err := s.Store.PrepareEmailCode(ctx, s.Auth, req)
	if errors.Is(err, ErrInvalidEmail) {
		writeAPIErr(w, http.StatusBadRequest, "INVALID_EMAIL", "请输入有效的邮箱地址")
		return
	}
	if errors.Is(err, ErrCodeCooldown) {
		writeAPIErr(w, http.StatusTooManyRequests, collegehub.ErrCodeCodeCooldown, "验证码发送过于频繁，请稍候 60 秒再试")
		return
	}
	if err != nil {
		writeAPIErr(w, http.StatusInternalServerError, "SEND_CODE_FAILED", err.Error())
		return
	}
	if s.Mailer != nil {
		if err := s.Mailer.SendVerificationCode(ctx, resp.Email, req.Purpose, code); err != nil {
			s.Store.InvalidateUnusedCodes(ctx, resp.Email, req.Purpose)
			writeAPIErr(w, http.StatusBadGateway, "MAIL_SEND_FAILED", "发送验证码邮件失败，请稍后重试")
			return
		}
	}
	if !s.Cfg.Production && (s.Mailer == nil || !s.Mailer.Configured()) {
		resp.DevCode = code
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleInternalVerifyCode(w http.ResponseWriter, r *http.Request) {
	var req collegehub.VerifyCodeRequest
	if err := decodeJSON(w, r, &req, 32<<10); err != nil {
		writeAPIErr(w, http.StatusBadRequest, "INVALID_JSON", "invalid json")
		return
	}
	resp, err := s.Store.VerifyCodeForWorkbench(r.Context(), s.Auth, req)
	if errors.Is(err, ErrInvalidEmail) {
		writeAPIErr(w, http.StatusBadRequest, "INVALID_EMAIL", "请输入有效的邮箱地址")
		return
	}
	if errors.Is(err, ErrInvalidCode) {
		writeAPIErr(w, http.StatusBadRequest, collegehub.ErrCodeInvalidCode, "验证码错误或已过期，请重新核对")
		return
	}
	if err != nil {
		writeAPIErr(w, http.StatusInternalServerError, "VERIFY_FAILED", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleInternalLogout(w http.ResponseWriter, r *http.Request) {
	var req collegehub.LogoutRequest
	_ = decodeJSON(w, r, &req, 16<<10)
	_ = s.Store.LogoutSession(r.Context(), req.SessionToken)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleGuestRadar(w http.ResponseWriter, r *http.Request) {
	var req collegehub.GuestRadarRequest
	if err := decodeJSON(w, r, &req, 8<<10); err != nil {
		writeAPIErr(w, http.StatusBadRequest, "INVALID_REQUEST", "无效请求")
		return
	}
	out, err := s.Store.GuestRadar(r.Context(), req)
	if err != nil {
		writeDomainErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleInternalReserve(w http.ResponseWriter, r *http.Request) {
	var req collegehub.ReserveRequest
	if err := decodeJSON(w, r, &req, 32<<10); err != nil {
		writeAPIErr(w, http.StatusBadRequest, "INVALID_JSON", "invalid json")
		return
	}
	resp, err := s.Store.ReserveCredits(r.Context(), req)
	if err != nil {
		writeDomainErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleInternalSettle(w http.ResponseWriter, r *http.Request) {
	var req collegehub.SettleRequest
	if err := decodeJSON(w, r, &req, 32<<10); err != nil {
		writeAPIErr(w, http.StatusBadRequest, "INVALID_JSON", "invalid json")
		return
	}
	resp, err := s.Store.SettleCredits(r.Context(), req)
	if err != nil {
		writeDomainErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleInternalRelease(w http.ResponseWriter, r *http.Request) {
	var req collegehub.ReleaseRequest
	if err := decodeJSON(w, r, &req, 32<<10); err != nil {
		writeAPIErr(w, http.StatusBadRequest, "INVALID_JSON", "invalid json")
		return
	}
	resp, err := s.Store.ReleaseCredits(r.Context(), req)
	if err != nil {
		writeDomainErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

// ── Public Hub Handlers ───────────────────────────────────────────────────────

func (s *Server) resolvePublicActor(w http.ResponseWriter, r *http.Request) (*collegehub.Actor, error) {
	actor, err := s.Store.ResolveActor(r.Context(), s.Auth, collegehub.ResolveActorRequest{
		SessionToken: collegehub.ExtractSessionToken(r),
		DeviceToken:  collegehub.ExtractDeviceToken(r),
		FPHash:       collegehub.ExtractFPHash(r),
		HWHash:       collegehub.ExtractHWHash(r),
		IP:           collegehub.ClientIP(r),
		UserAgent:    r.UserAgent(),
	})
	if err != nil {
		return nil, err
	}
	if w != nil && actor.DeviceToken != "" && collegehub.ExtractDeviceToken(r) != actor.DeviceToken {
		collegehub.SetDeviceCookies(w, actor.DeviceToken, s.Cfg.CookieOpts)
	}
	return actor, nil
}

func (s *Server) handlePublicMe(w http.ResponseWriter, r *http.Request) {
	actor, err := s.resolvePublicActor(w, r)
	if err != nil {
		writeAPIErr(w, http.StatusInternalServerError, "RESOLVE_FAILED", err.Error())
		return
	}
	rules, _ := s.Store.ListPricingRules(r.Context(), "")
	products, _ := s.Store.ListProducts(r.Context(), false)
	resp := map[string]any{
		"ok":              true,
		"actor":           actor,
		"pricingRules":    rules,
		"products":        products,
		"paymentChannels": s.enabledPaymentChannels(),
	}
	if actor.LoggedIn && actor.User != nil {
		grants, _ := s.Store.ListUserGrants(r.Context(), actor.User.ID)
		usage, _ := s.Store.GetUserAppUsage(r.Context(), actor.User.ID)
		resp["grants"] = grants
		resp["usage"] = usage
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handlePublicCatalog(w http.ResponseWriter, r *http.Request) {
	rules, _ := s.Store.ListPricingRules(r.Context(), "")
	products, _ := s.Store.ListProducts(r.Context(), false)
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":               true,
		"trialGiftCredits": s.Store.GetTrialGiftCredits(r.Context()),
		"pricingRules":     rules,
		"products":         products,
		"paymentChannels":  s.enabledPaymentChannels(),
	})
}

func (s *Server) handlePublicSendCode(w http.ResponseWriter, r *http.Request) {
	if !collegehub.CheckSameOrigin(r, s.Cfg.Production) {
		writeAPIErr(w, http.StatusForbidden, "FORBIDDEN_ORIGIN", "跨站请求被拒绝")
		return
	}
	var body struct {
		Email   string `json:"email"`
		Purpose string `json:"purpose"`
	}
	if err := decodeJSON(w, r, &body, 16<<10); err != nil {
		writeAPIErr(w, http.StatusBadRequest, "INVALID_JSON", "无效的 JSON 请求")
		return
	}
	purpose := strings.TrimSpace(body.Purpose)
	if purpose == "" {
		purpose = "login"
	}
	if purpose == "deactivate" || purpose == "delete" {
		actor, err := s.resolvePublicActor(w, r)
		if err != nil || !actor.LoggedIn || actor.User == nil {
			writeAPIErr(w, http.StatusUnauthorized, collegehub.ErrCodeAuthRequired, "请先登录账号")
			return
		}
		body.Email = actor.User.Email
	}
	s.execSendCode(w, r.Context(), collegehub.SendCodeRequest{
		Email:       body.Email,
		Purpose:     purpose,
		DeviceToken: collegehub.ExtractDeviceToken(r),
		FPHash:      collegehub.ExtractFPHash(r),
		IP:          collegehub.ClientIP(r),
		UserAgent:   r.UserAgent(),
	})
}

func (s *Server) handlePublicLogin(w http.ResponseWriter, r *http.Request) {
	if !collegehub.CheckSameOrigin(r, s.Cfg.Production) {
		writeAPIErr(w, http.StatusForbidden, "FORBIDDEN_ORIGIN", "跨站请求被拒绝")
		return
	}
	var body struct {
		Email    string `json:"email"`
		Code     string `json:"code"`
		ReturnTo string `json:"returnTo"`
	}
	if err := decodeJSON(w, r, &body, 16<<10); err != nil {
		writeAPIErr(w, http.StatusBadRequest, "INVALID_JSON", "无效的 JSON 请求")
		return
	}
	resp, err := s.Store.VerifyCodeForWorkbench(r.Context(), s.Auth, collegehub.VerifyCodeRequest{
		Email:       body.Email,
		Code:        body.Code,
		DeviceToken: collegehub.ExtractDeviceToken(r),
		FPHash:      collegehub.ExtractFPHash(r),
		HWHash:      collegehub.ExtractHWHash(r),
		IP:          collegehub.ClientIP(r),
		UserAgent:   r.UserAgent(),
		ReturnTo:    body.ReturnTo,
	})
	if errors.Is(err, ErrInvalidEmail) {
		writeAPIErr(w, http.StatusBadRequest, "INVALID_EMAIL", "请输入有效的邮箱地址")
		return
	}
	if errors.Is(err, ErrInvalidCode) {
		writeAPIErr(w, http.StatusBadRequest, collegehub.ErrCodeInvalidCode, "验证码错误或已过期，请重新核对")
		return
	}
	if err != nil {
		writeAPIErr(w, http.StatusInternalServerError, "LOGIN_FAILED", err.Error())
		return
	}
	if resp.DeviceToken != "" {
		collegehub.SetDeviceCookies(w, resp.DeviceToken, s.Cfg.CookieOpts)
	}
	if resp.Action == "logged_in" && resp.SessionToken != "" {
		collegehub.SetSessionCookies(w, resp.SessionToken, s.Cfg.CookieOpts)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":                   true,
		"action":               resp.Action,
		"ticket":               resp.Ticket,
		"redirectUrl":          resp.RedirectURL,
		"returnTo":             collegehub.SanitizeReturnTo(body.ReturnTo),
		"deviceTrialAvailable": resp.DeviceTrialAvailable,
		"trialGiftCredits":     resp.TrialGiftCredits,
		"actor":                resp.Actor,
	})
}

func (s *Server) handlePublicInspectTicket(w http.ResponseWriter, r *http.Request) {
	ticket := strings.TrimSpace(r.URL.Query().Get("ticket"))
	info, err := s.Store.InspectAuthTicket(r.Context(), ticket, collegehub.ExtractFPHash(r))
	if err != nil {
		writeAPIErr(w, http.StatusBadRequest, collegehub.ErrCodeInvalidTicket, "验证票据已失效或不存在，请重新验证邮箱")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "ticket": info})
}

func (s *Server) handlePublicRegister(w http.ResponseWriter, r *http.Request) {
	if !collegehub.CheckSameOrigin(r, s.Cfg.Production) {
		writeAPIErr(w, http.StatusForbidden, "FORBIDDEN_ORIGIN", "跨站请求被拒绝")
		return
	}
	var body struct {
		Ticket   string `json:"ticket"`
		Email    string `json:"email"`
		Code     string `json:"code"`
		ReturnTo string `json:"returnTo"`
	}
	if err := decodeJSON(w, r, &body, 16<<10); err != nil {
		writeAPIErr(w, http.StatusBadRequest, "INVALID_JSON", "无效的 JSON 请求")
		return
	}
	res, err := s.Store.CompleteRegistration(r.Context(), s.Auth, CompleteRegistrationInput{
		Ticket:      body.Ticket,
		Email:       body.Email,
		Code:        body.Code,
		DeviceToken: collegehub.ExtractDeviceToken(r),
		FPHash:      collegehub.ExtractFPHash(r),
		HWHash:      collegehub.ExtractHWHash(r),
		IP:          collegehub.ClientIP(r),
		UserAgent:   r.UserAgent(),
		ReturnTo:    body.ReturnTo,
	})
	if errors.Is(err, ErrInvalidTicket) {
		writeAPIErr(w, http.StatusBadRequest, collegehub.ErrCodeInvalidTicket, "注册票据已失效，请重新验证邮箱")
		return
	}
	if errors.Is(err, ErrInvalidCode) {
		writeAPIErr(w, http.StatusBadRequest, collegehub.ErrCodeInvalidCode, "验证码错误或已过期")
		return
	}
	if errors.Is(err, ErrInvalidEmail) {
		writeAPIErr(w, http.StatusBadRequest, "INVALID_EMAIL", "请输入有效的邮箱地址")
		return
	}
	if err != nil {
		writeAPIErr(w, http.StatusInternalServerError, "REGISTER_FAILED", err.Error())
		return
	}
	if res.DeviceToken != "" {
		collegehub.SetDeviceCookies(w, res.DeviceToken, s.Cfg.CookieOpts)
	}
	if res.SessionToken != "" {
		collegehub.SetSessionCookies(w, res.SessionToken, s.Cfg.CookieOpts)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":               true,
		"action":           res.Action,
		"userId":           res.UserID,
		"email":            res.Email,
		"trialGranted":     res.TrialGranted,
		"deviceAlreadyGot": res.DeviceAlreadyGot,
		"returnTo":         res.ReturnTo,
		"redirectUrl":      res.RedirectURL,
		"message":          res.Message,
	})
}

func (s *Server) handlePublicRecover(w http.ResponseWriter, r *http.Request) {
	if !collegehub.CheckSameOrigin(r, s.Cfg.Production) {
		writeAPIErr(w, http.StatusForbidden, "FORBIDDEN_ORIGIN", "跨站请求被拒绝")
		return
	}
	var body struct {
		Ticket string `json:"ticket"`
	}
	if err := decodeJSON(w, r, &body, 16<<10); err != nil {
		writeAPIErr(w, http.StatusBadRequest, "INVALID_JSON", "无效的 JSON 请求")
		return
	}
	res, err := s.Store.CompleteRecovery(r.Context(), s.Auth, body.Ticket, collegehub.ExtractFPHash(r), collegehub.ClientIP(r), r.UserAgent())
	if errors.Is(err, ErrInvalidTicket) {
		writeAPIErr(w, http.StatusBadRequest, collegehub.ErrCodeInvalidTicket, "恢复票据已失效，请重新通过邮箱验证码登录")
		return
	}
	if err != nil {
		writeAPIErr(w, http.StatusInternalServerError, "RECOVER_FAILED", err.Error())
		return
	}
	if res.DeviceToken != "" {
		collegehub.SetDeviceCookies(w, res.DeviceToken, s.Cfg.CookieOpts)
	}
	if res.SessionToken != "" {
		collegehub.SetSessionCookies(w, res.SessionToken, s.Cfg.CookieOpts)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":       true,
		"userId":   res.UserID,
		"email":    res.Email,
		"returnTo": res.ReturnTo,
		"balance":  res.Balance,
	})
}

func (s *Server) handlePublicLogout(w http.ResponseWriter, r *http.Request) {
	if !collegehub.CheckSameOrigin(r, s.Cfg.Production) {
		writeAPIErr(w, http.StatusForbidden, "FORBIDDEN_ORIGIN", "跨站请求被拒绝")
		return
	}
	_ = s.Store.LogoutSession(r.Context(), collegehub.ExtractSessionToken(r))
	collegehub.SetSessionCookies(w, "", s.Cfg.CookieOpts)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handlePublicLogoutAll(w http.ResponseWriter, r *http.Request) {
	if !collegehub.CheckSameOrigin(r, s.Cfg.Production) {
		writeAPIErr(w, http.StatusForbidden, "FORBIDDEN_ORIGIN", "跨站请求被拒绝")
		return
	}
	actor, err := s.resolvePublicActor(w, r)
	if err != nil || !actor.LoggedIn || actor.User == nil {
		writeAPIErr(w, http.StatusUnauthorized, collegehub.ErrCodeAuthRequired, "请先登录")
		return
	}
	_ = s.Store.LogoutAllSessions(r.Context(), actor.User.ID)
	collegehub.SetSessionCookies(w, "", s.Cfg.CookieOpts)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// ── Account Summary, Ledger, Deactivate & Delete ──────────────────────────────

func (s *Server) handleAccountSummary(w http.ResponseWriter, r *http.Request) {
	actor, err := s.resolvePublicActor(w, r)
	if err != nil || !actor.LoggedIn || actor.User == nil {
		writeAPIErr(w, http.StatusUnauthorized, collegehub.ErrCodeAuthRequired, "请先登录账号")
		return
	}
	grants, _ := s.Store.ListUserGrants(r.Context(), actor.User.ID)
	orders, _ := s.Store.ListOrders(r.Context(), actor.User.ID, 50)
	usage, _ := s.Store.GetUserAppUsage(r.Context(), actor.User.ID)
	activeRes, _ := s.Store.CountUserActiveReservations(r.Context(), actor.User.ID)
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":                 true,
		"actor":              actor,
		"grants":             grants,
		"orders":             orders,
		"usage":              usage,
		"activeReservations": activeRes,
	})
}

func (s *Server) handleAccountLedger(w http.ResponseWriter, r *http.Request) {
	actor, err := s.resolvePublicActor(w, r)
	if err != nil || !actor.LoggedIn || actor.User == nil {
		writeAPIErr(w, http.StatusUnauthorized, collegehub.ErrCodeAuthRequired, "请先登录账号")
		return
	}
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))
	items, err := s.Store.ListLedger(r.Context(), LedgerFilter{
		UserID: actor.User.ID,
		AppID:  strings.TrimSpace(q.Get("appId")),
		Kind:   strings.TrimSpace(q.Get("kind")),
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		writeAPIErr(w, http.StatusInternalServerError, "LEDGER_ERROR", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "items": items})
}

func (s *Server) handleSetAutoRenew(w http.ResponseWriter, r *http.Request) {
	if !collegehub.CheckSameOrigin(r, s.Cfg.Production) {
		writeAPIErr(w, http.StatusForbidden, "FORBIDDEN_ORIGIN", "跨站请求被拒绝")
		return
	}
	actor, err := s.resolvePublicActor(w, r)
	if err != nil || !actor.LoggedIn || actor.User == nil {
		writeAPIErr(w, http.StatusUnauthorized, collegehub.ErrCodeAuthRequired, "请先登录账号")
		return
	}
	var body struct {
		AutoRenew bool `json:"autoRenew"`
	}
	if err := decodeJSON(w, r, &body, 8<<10); err != nil {
		writeAPIErr(w, http.StatusBadRequest, "INVALID_JSON", "无效请求")
		return
	}
	sub, err := s.Store.SetSubscriptionAutoRenew(r.Context(), actor.User.ID, body.AutoRenew)
	if errors.Is(err, ErrNotFound) {
		writeAPIErr(w, http.StatusNotFound, "NO_SUBSCRIPTION", "当前无有效月度订阅")
		return
	}
	if err != nil {
		writeAPIErr(w, http.StatusInternalServerError, "UPDATE_FAILED", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "subscription": sub})
}

func (s *Server) handleDeactivateAccount(w http.ResponseWriter, r *http.Request) {
	if !collegehub.CheckSameOrigin(r, s.Cfg.Production) {
		writeAPIErr(w, http.StatusForbidden, "FORBIDDEN_ORIGIN", "跨站请求被拒绝")
		return
	}
	actor, err := s.resolvePublicActor(w, r)
	if err != nil || !actor.LoggedIn || actor.User == nil {
		writeAPIErr(w, http.StatusUnauthorized, collegehub.ErrCodeAuthRequired, "请先登录账号")
		return
	}
	var body struct {
		Code string `json:"code"`
	}
	if err := decodeJSON(w, r, &body, 8<<10); err != nil {
		writeAPIErr(w, http.StatusBadRequest, "INVALID_JSON", "无效请求")
		return
	}
	if err := s.Store.DeactivateAccount(r.Context(), actor.User.ID, actor.User.Email, body.Code); err != nil {
		if errors.Is(err, ErrInvalidCode) {
			writeAPIErr(w, http.StatusBadRequest, collegehub.ErrCodeInvalidCode, "验证码错误或已过期")
			return
		}
		writeAPIErr(w, http.StatusInternalServerError, "DEACTIVATE_FAILED", err.Error())
		return
	}
	collegehub.SetSessionCookies(w, "", s.Cfg.CookieOpts)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "message": "账号已停用，所有设备会话已注销。日后用同一邮箱登录可随时恢复原账号与仍有效积分。"})
}

func (s *Server) handleDeleteAccount(w http.ResponseWriter, r *http.Request) {
	if !collegehub.CheckSameOrigin(r, s.Cfg.Production) {
		writeAPIErr(w, http.StatusForbidden, "FORBIDDEN_ORIGIN", "跨站请求被拒绝")
		return
	}
	actor, err := s.resolvePublicActor(w, r)
	if err != nil || !actor.LoggedIn || actor.User == nil {
		writeAPIErr(w, http.StatusUnauthorized, collegehub.ErrCodeAuthRequired, "请先登录账号")
		return
	}
	var body struct {
		Code        string `json:"code"`
		ConfirmText string `json:"confirmText"`
	}
	if err := decodeJSON(w, r, &body, 8<<10); err != nil {
		writeAPIErr(w, http.StatusBadRequest, "INVALID_JSON", "无效请求")
		return
	}
	if strings.TrimSpace(body.ConfirmText) != "确认永久删除" {
		writeAPIErr(w, http.StatusBadRequest, "CONFIRM_REQUIRED", "请完整输入「确认永久删除」后再提交")
		return
	}
	if err := s.Store.DeleteAccountPermanently(r.Context(), actor.User.ID, actor.User.Email, body.Code); err != nil {
		if errors.Is(err, ErrInvalidCode) {
			writeAPIErr(w, http.StatusBadRequest, collegehub.ErrCodeInvalidCode, "验证码错误或已过期")
			return
		}
		writeAPIErr(w, http.StatusBadRequest, "DELETE_FAILED", err.Error())
		return
	}
	collegehub.SetSessionCookies(w, "", s.Cfg.CookieOpts)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "message": "账号已永久删除，个人关联已清理。"})
}

// ── Billing, Redeem & Payment Webhooks ────────────────────────────────────────

func (s *Server) checkoutNotice(ctx context.Context) (code, message string) {
	if p, ok := s.Cfg.Checkout.(*WaffoProvider); ok {
		ready, err := p.Ready(ctx)
		if err != nil {
			return "CHECKOUT_UNAVAILABLE", "暂时无法连接收银台，请稍后再试。"
		}
		if !ready {
			return "STORE_NOT_APPROVED", "科研中心尚未通过 Waffo 收款审核，暂可使用兑换码。"
		}
	}
	return "", ""
}

func (s *Server) handleCheckoutStatus(w http.ResponseWriter, r *http.Request) {
	code, message := s.checkoutNotice(r.Context())
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "ready": s.Cfg.Checkout != nil && code == "", "code": code, "message": message})
}

func (s *Server) handleCreateOrder(w http.ResponseWriter, r *http.Request) {
	if !collegehub.CheckSameOrigin(r, s.Cfg.Production) {
		writeAPIErr(w, http.StatusForbidden, "FORBIDDEN_ORIGIN", "跨站请求被拒绝")
		return
	}
	actor, err := s.resolvePublicActor(w, r)
	if err != nil || !actor.LoggedIn || actor.User == nil {
		writeAPIErr(w, http.StatusUnauthorized, collegehub.ErrCodeAuthRequired, "请先登录账号")
		return
	}
	var body struct {
		ProductID string `json:"productId"`
		AmountFen int    `json:"amountFen"`
		Channel   string `json:"channel"`
		ReturnTo  string `json:"returnTo"`
	}
	if err := decodeJSON(w, r, &body, 16<<10); err != nil {
		writeAPIErr(w, http.StatusBadRequest, "INVALID_JSON", "无效请求")
		return
	}
	custom := strings.TrimSpace(body.ProductID) == "custom"
	ch := strings.TrimSpace(body.Channel)
	if ch == "" {
		switch {
		case s.Cfg.Checkout != nil:
			ch = s.Cfg.Checkout.Channel()
		case custom:
			ch = "manual"
		case s.Sandbox != nil:
			ch = "sandbox"
		}
	}
	manual := custom && ch == "manual" && s.Cfg.Checkout == nil
	prov := s.Providers[ch]
	if !manual && (prov == nil || ch == "redeem_code") {
		writeAPIErr(w, http.StatusBadRequest, "UNSUPPORTED_CHANNEL", "支付通道暂不可用，请刷新后重试。")
		return
	}
	if !manual {
		if code, msg := s.checkoutNotice(r.Context()); code != "" {
			writeAPIErr(w, http.StatusServiceUnavailable, code, msg)
			return
		}
	}
	var order *OrderDTO
	if custom {
		order, err = s.Store.CreateCustomOrder(r.Context(), actor.User.ID, body.AmountFen, ch, body.ReturnTo)
	} else {
		order, err = s.Store.CreateOrder(r.Context(), actor.User.ID, body.ProductID, ch, body.ReturnTo)
	}
	if err != nil {
		writeAPIErr(w, http.StatusBadRequest, "CREATE_ORDER_FAILED", err.Error())
		return
	}
	if manual {
		writeJSON(w, http.StatusCreated, map[string]any{
			"ok": true, "order": order,
			"payment": map[string]any{"channel": "manual", "awaitingConfirm": true},
		})
		return
	}
	sess, err := prov.CreatePayment(r.Context(), order)
	if err != nil || sess == nil || (ch != "sandbox" && sess.CheckoutURL == "") {
		// No redirect was sent to the buyer. Do not leave a payable manual order.
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if _, closeErr := s.Store.db.ExecContext(ctx, "UPDATE orders SET status='closed', updated_at=? WHERE id=? AND status='pending'", s.Store.Now().Unix(), order.ID); closeErr != nil {
			log.Printf("[college-hub] closing checkout %s: %v", order.ID, closeErr)
		}
		log.Printf("[college-hub] checkout failed channel=%s order=%s: %v", ch, order.ID, err)
		writeAPIErr(w, http.StatusBadGateway, "PAYMENT_INIT_FAILED", "未能打开收银台，未扣款。请稍后重试。")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"ok": true, "order": order, "payment": sess,
	})
}

func (s *Server) handleGetOrder(w http.ResponseWriter, r *http.Request) {
	actor, err := s.resolvePublicActor(w, r)
	if err != nil || !actor.LoggedIn || actor.User == nil {
		writeAPIErr(w, http.StatusUnauthorized, collegehub.ErrCodeAuthRequired, "请先登录")
		return
	}
	orderID := strings.TrimSpace(r.PathValue("orderId"))
	order, err := s.Store.GetOrder(r.Context(), orderID)
	if err != nil || order.UserID != actor.User.ID {
		writeAPIErr(w, http.StatusNotFound, "ORDER_NOT_FOUND", "订单不存在")
		return
	}
	if order.Status == "pending" {
		if prov, ok := s.Providers[order.PayChannel]; ok {
			if st, err := prov.QueryOrder(r.Context(), order); err == nil && st != nil && st.Paid && st.OrderID == order.ID && st.AmountFen == order.AmountFen && st.ChannelTradeNo != "" {
				if updated, _, err := s.Store.MarkOrderPaid(r.Context(), order.ID, st.ChannelTradeNo, st.AmountFen); err == nil && updated != nil {
					order = updated
				}
			}
		}
	}
	bal, _ := s.Store.GetBalance(r.Context(), actor.User.ID)
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"order":   order,
		"balance": bal,
	})
}

func (s *Server) handleRedeemCode(w http.ResponseWriter, r *http.Request) {
	if !collegehub.CheckSameOrigin(r, s.Cfg.Production) {
		writeAPIErr(w, http.StatusForbidden, "FORBIDDEN_ORIGIN", "跨站请求被拒绝")
		return
	}
	actor, err := s.resolvePublicActor(w, r)
	if err != nil || !actor.LoggedIn || actor.User == nil {
		writeAPIErr(w, http.StatusUnauthorized, collegehub.ErrCodeAuthRequired, "请先登录账号")
		return
	}
	var body struct {
		Code     string `json:"code"`
		ReturnTo string `json:"returnTo"`
	}
	if err := decodeJSON(w, r, &body, 8<<10); err != nil {
		writeAPIErr(w, http.StatusBadRequest, "INVALID_JSON", "无效请求")
		return
	}
	order, bal, err := s.Store.RedeemCode(r.Context(), actor.User.ID, body.Code, body.ReturnTo)
	if errors.Is(err, ErrRedeemInvalid) {
		writeAPIErr(w, http.StatusBadRequest, "INVALID_REDEEM_CODE", "兑换码无效、已被使用或不存在")
		return
	}
	if err != nil {
		writeAPIErr(w, http.StatusBadRequest, "REDEEM_FAILED", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":       true,
		"order":    order,
		"balance":  bal,
		"returnTo": order.ReturnTo,
	})
}

func (s *Server) handlePaymentWebhook(w http.ResponseWriter, r *http.Request) {
	ch := strings.TrimSpace(r.PathValue("channel"))
	prov, ok := s.Providers[ch]
	if !ok {
		writeAPIErr(w, http.StatusNotFound, "UNKNOWN_CHANNEL", "unknown channel")
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 256<<10))
	if err != nil {
		writeAPIErr(w, http.StatusBadRequest, "READ_BODY_FAILED", err.Error())
		return
	}
	ev, err := prov.VerifyWebhook(r, body)
	if err != nil {
		writeAPIErr(w, http.StatusUnauthorized, "INVALID_SIGNATURE", err.Error())
		return
	}
	if ev.Status != "paid" && ev.Status != "refunded" {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "ignored": true})
		return
	}
	target, err := s.Store.GetOrder(r.Context(), ev.OrderID)
	if err != nil || target.PayChannel != ch || ev.AmountFen != target.AmountFen || ev.ChannelTradeNo == "" {
		writeAPIErr(w, http.StatusBadRequest, "ORDER_MISMATCH", "支付信息与订单不一致")
		return
	}
	if target.ChannelTradeNo != "" && target.ChannelTradeNo != ev.ChannelTradeNo {
		writeAPIErr(w, http.StatusConflict, "TRADE_MISMATCH", "支付流水号不一致")
		return
	}
	if target.Status == "refunded" {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "ignored": true})
		return
	}
	if ev.Status == "refunded" {
		if ch != "waffo" || target.Status != "paid" {
			writeAPIErr(w, http.StatusConflict, "PAYMENT_PENDING", "原订单尚未完成")
			return
		}
		if _, err := s.Store.RefundOrder(r.Context(), target.ID, ch, "Waffo 全额退款"); err != nil {
			writeAPIErr(w, http.StatusConflict, "REFUND_PENDING", "退款冲正待处理")
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
		return
	}
	order, alreadyPaid, err := s.Store.MarkOrderPaid(r.Context(), ev.OrderID, ev.ChannelTradeNo, ev.AmountFen)
	if err != nil {
		writeAPIErr(w, http.StatusBadRequest, "FULFILL_FAILED", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":          true,
		"order":       order,
		"alreadyPaid": alreadyPaid,
	})
}

// ── Admin Handlers ────────────────────────────────────────────────────────────

func (s *Server) handleAdminLogin(w http.ResponseWriter, r *http.Request) {
	if !collegehub.CheckSameOrigin(r, s.Cfg.Production) {
		writeAPIErr(w, http.StatusForbidden, "FORBIDDEN_ORIGIN", "跨站请求被拒绝")
		return
	}
	if !s.Auth.AdminConfigured() {
		writeAPIErr(w, http.StatusServiceUnavailable, "ADMIN_UNCONFIGURED", "未配置管理员密码")
		return
	}
	var body struct {
		Password string `json:"password"`
	}
	if err := decodeJSON(w, r, &body, 8<<10); err != nil {
		writeAPIErr(w, http.StatusBadRequest, "INVALID_JSON", "无效请求")
		return
	}
	ok, limited := s.Auth.VerifyAdminPassword(collegehub.ClientIP(r), body.Password)
	if limited {
		writeAPIErr(w, http.StatusTooManyRequests, "RATE_LIMITED", "登录尝试次数过多，请 10 分钟后再试")
		return
	}
	if !ok {
		writeAPIErr(w, http.StatusUnauthorized, "INVALID_PASSWORD", "管理员密码错误")
		return
	}
	s.Auth.SetAdminCookie(w, s.Auth.SignAdminCookie(12*time.Hour))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleAdminLogout(w http.ResponseWriter, r *http.Request) {
	s.Auth.SetAdminCookie(w, "")
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleAdminOverview(w http.ResponseWriter, r *http.Request) {
	ov, err := s.Store.GetAdminOverview(r.Context())
	if err != nil {
		writeAPIErr(w, http.StatusInternalServerError, "ADMIN_ERROR", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "overview": ov})
}

func (s *Server) handleAdminSearchUsers(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	users, err := s.Store.SearchAdminUsers(r.Context(), q, 100)
	if err != nil {
		writeAPIErr(w, http.StatusInternalServerError, "SEARCH_ERROR", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "users": users})
}

func (s *Server) handleAdminAdjustCredits(w http.ResponseWriter, r *http.Request) {
	var body struct {
		UserIDOrEmail string `json:"userIdOrEmail"`
		Delta         int    `json:"delta"`
		Operator      string `json:"operator"`
		Reason        string `json:"reason"`
	}
	if err := decodeJSON(w, r, &body, 16<<10); err != nil {
		writeAPIErr(w, http.StatusBadRequest, "INVALID_JSON", "无效请求")
		return
	}
	bal, err := s.Store.AdminAdjustCredits(r.Context(), body.UserIDOrEmail, body.Delta, body.Operator, body.Reason)
	if err != nil {
		writeAPIErr(w, http.StatusBadRequest, "ADJUST_FAILED", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "balance": bal})
}

func (s *Server) handleAdminUpdatePricing(w http.ResponseWriter, r *http.Request) {
	var body struct {
		AppID      string `json:"appId"`
		ActionType string `json:"actionType"`
		Credits    int    `json:"credits"`
		Label      string `json:"label"`
	}
	if err := decodeJSON(w, r, &body, 16<<10); err != nil {
		writeAPIErr(w, http.StatusBadRequest, "INVALID_JSON", "无效请求")
		return
	}
	rule, err := s.Store.UpdatePricingRule(r.Context(), body.AppID, body.ActionType, body.Credits, body.Label)
	if err != nil {
		writeAPIErr(w, http.StatusBadRequest, "UPDATE_PRICING_FAILED", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "rule": rule})
}

func (s *Server) handleAdminUpsertProduct(w http.ResponseWriter, r *http.Request) {
	var p ProductDTO
	if err := decodeJSON(w, r, &p, 16<<10); err != nil {
		writeAPIErr(w, http.StatusBadRequest, "INVALID_JSON", "无效请求")
		return
	}
	out, err := s.Store.UpsertProduct(r.Context(), p)
	if err != nil {
		writeAPIErr(w, http.StatusBadRequest, "UPSERT_PRODUCT_FAILED", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "product": out})
}

func (s *Server) handleAdminDailyTrial(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Limit *int `json:"limit"`
	}
	if !collegehub.CheckSameOrigin(r, s.Cfg.Production) {
		writeAPIErr(w, http.StatusForbidden, "FORBIDDEN_ORIGIN", "跨站请求被拒绝")
		return
	}
	if err := decodeJSON(w, r, &body, 8<<10); err != nil || body.Limit == nil {
		writeAPIErr(w, http.StatusBadRequest, "INVALID_REQUEST", "请填写每日上限")
		return
	}
	if err := s.Store.SetDailyTrialLimit(r.Context(), *body.Limit); err != nil {
		writeAPIErr(w, http.StatusBadRequest, "UPDATE_LIMIT_FAILED", "保存失败，请检查每日上限")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "limit": *body.Limit})
}

func (s *Server) handleAdminUpdateTrial(w http.ResponseWriter, r *http.Request) {
	var body struct {
		TrialGiftCredits int `json:"trialGiftCredits"`
	}
	if err := decodeJSON(w, r, &body, 8<<10); err != nil {
		writeAPIErr(w, http.StatusBadRequest, "INVALID_JSON", "无效请求")
		return
	}
	if err := s.Store.SetTrialGiftCredits(r.Context(), body.TrialGiftCredits); err != nil {
		writeAPIErr(w, http.StatusBadRequest, "UPDATE_TRIAL_FAILED", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "trialGiftCredits": body.TrialGiftCredits})
}

func (s *Server) handleAdminGenerateRedeemCodes(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ProductID string `json:"productId"`
		Count     int    `json:"count"`
		ValidDays int    `json:"validDays"`
		Note      string `json:"note"`
	}
	if err := decodeJSON(w, r, &body, 16<<10); err != nil {
		writeAPIErr(w, http.StatusBadRequest, "INVALID_JSON", "无效请求")
		return
	}
	batchID, codes, err := s.Store.GenerateRedeemCodes(r.Context(), body.ProductID, body.Count, body.ValidDays, body.Note, "admin")
	if err != nil {
		writeAPIErr(w, http.StatusBadRequest, "GENERATE_FAILED", err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"ok": true, "batchId": batchID, "codes": codes})
}

func (s *Server) handleAdminListRedeemCodes(w http.ResponseWriter, r *http.Request) {
	batch := strings.TrimSpace(r.URL.Query().Get("batchId"))
	items, err := s.Store.ListRedeemCodes(r.Context(), batch, 200)
	if err != nil {
		writeAPIErr(w, http.StatusInternalServerError, "LIST_FAILED", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "items": items})
}

// handleAdminConfirmOrder marks a manual (offline) order as paid once the
// operator has actually received the money. Online orders are never eligible.
func (s *Server) handleAdminConfirmOrder(w http.ResponseWriter, r *http.Request) {
	orderID := strings.TrimSpace(r.PathValue("orderId"))
	var body struct {
		Operator string `json:"operator"`
		Note     string `json:"note"`
	}
	_ = decodeJSON(w, r, &body, 16<<10)
	order, err := s.Store.GetOrder(r.Context(), orderID)
	if err != nil {
		writeAPIErr(w, http.StatusNotFound, "ORDER_NOT_FOUND", "订单不存在")
		return
	}
	if order.PayChannel != "manual" {
		writeAPIErr(w, http.StatusBadRequest, "NOT_MANUAL_ORDER", "该订单不是人工确认订单，请通过对应支付通道核账")
		return
	}
	if order.Status != "pending" {
		writeAPIErr(w, http.StatusBadRequest, "ORDER_NOT_PENDING", "订单状态为 "+order.Status+"，无法确认到账")
		return
	}
	operator := strings.TrimSpace(body.Operator)
	if operator == "" {
		operator = "admin"
	}
	paid, already, err := s.Store.MarkOrderPaid(r.Context(), orderID, "manual:"+operator, order.AmountFen)
	if err != nil {
		writeAPIErr(w, http.StatusBadRequest, "CONFIRM_FAILED", err.Error())
		return
	}
	bal, _ := s.Store.GetBalance(r.Context(), paid.UserID)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "order": paid, "alreadyPaid": already, "balance": bal})
}

func (s *Server) handleAdminRefundOrder(w http.ResponseWriter, r *http.Request) {
	orderID := strings.TrimSpace(r.PathValue("orderId"))
	var body struct {
		Reason   string `json:"reason"`
		Operator string `json:"operator"`
	}
	_ = decodeJSON(w, r, &body, 16<<10)
	order, err := s.Store.GetOrder(r.Context(), orderID)
	if err != nil {
		writeAPIErr(w, http.StatusNotFound, "ORDER_NOT_FOUND", "订单不存在")
		return
	}
	if order.PayChannel == "waffo" && s.Providers["waffo"] == nil {
		writeAPIErr(w, http.StatusServiceUnavailable, "CHECKOUT_OFFLINE", "请先核对 Waffo 退款状态")
		return
	}
	if prov, ok := s.Providers[order.PayChannel]; ok {
		if err := prov.RefundOrder(r.Context(), order, body.Reason); err != nil {
			writeAPIErr(w, http.StatusBadGateway, "PROVIDER_REFUND_FAILED", err.Error())
			return
		}
	}
	res, err := s.Store.RefundOrder(r.Context(), orderID, body.Operator, body.Reason)
	if err != nil {
		writeAPIErr(w, http.StatusBadRequest, "REFUND_FAILED", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "refund": res})
}

// ── JSON Helpers ──────────────────────────────────────────────────────────────

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any, maxBytes int64) error {
	return json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBytes)).Decode(dst)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeAPIErr(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, map[string]any{
		"ok":    false,
		"code":  code,
		"error": msg,
	})
}

func writeDomainErr(w http.ResponseWriter, err error) {
	var apiErr *collegehub.APIError
	if errors.As(err, &apiErr) {
		status := apiErr.HTTPStatus
		if status <= 0 {
			status = http.StatusBadRequest
		}
		writeJSON(w, status, apiErr)
		return
	}
	writeAPIErr(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
}
