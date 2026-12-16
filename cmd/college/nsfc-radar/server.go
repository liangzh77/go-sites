package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/liangzh77/go-sites/internal/collegehub"
)

const queryPassTTL = collegehub.RadarPassSeconds * time.Second

type Server struct {
	store      *Store
	syncer     *Syncer
	hub        *collegehub.Client
	production bool
	nowFunc    func() time.Time
	webFS      fs.FS
	mux        *http.ServeMux
}

func NewServer(store *Store, syncer *Syncer, embeddedFS fs.FS, hubClient ...*collegehub.Client) (*Server, error) {
	sub, err := fs.Sub(embeddedFS, "web")
	if err != nil {
		return nil, err
	}
	var hc *collegehub.Client
	if len(hubClient) > 0 {
		hc = hubClient[0]
	}
	s := &Server{
		store:   store,
		syncer:  syncer,
		hub:     hc,
		nowFunc: time.Now,
		webFS:   sub,
		mux:     http.NewServeMux(),
	}
	if hc != nil {
		s.production = hc.CookieOpts.Production
	}
	s.routes()
	return s, nil
}

func (s *Server) now() time.Time {
	if s.nowFunc != nil {
		return s.nowFunc()
	}
	return time.Now()
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /healthz", s.handleHealthz)
	s.mux.HandleFunc("GET /api/overview", s.handleOverview)
	s.mux.HandleFunc("GET /api/radar", s.handleRadar)
	s.mux.HandleFunc("GET /api/radar/pass", s.handleRadarPass)
	s.mux.HandleFunc("GET /api/decode-grant", s.handleDecodeGrant)
	s.mux.HandleFunc("POST /api/sync", s.handleTriggerSync)

	// Unified college-hub auth proxies & shared account bar assets
	collegehub.RegisterAccountBarAssets(s.mux, "/college-assets")
	s.mux.HandleFunc("GET /api/me", s.handleGetMe)
	s.mux.HandleFunc("POST /api/auth/send-code", s.handleSendCode)
	s.mux.HandleFunc("POST /api/auth/verify-code", s.handleVerifyCode)
	s.mux.HandleFunc("POST /api/auth/logout", s.handleLogout)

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

func (s *Server) handleGetMe(w http.ResponseWriter, r *http.Request) {
	if s.hub == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "code": collegehub.ErrCodeHubUnavailable, "error": "统一账户服务未配置"})
		return
	}
	actor, err := s.hub.ResolveActor(r.Context(), r)
	if err != nil {
		writeHubErr(w, err)
		return
	}
	s.hub.ApplyActorCookies(w, r, actor)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "actor": actor})
}

func (s *Server) handleSendCode(w http.ResponseWriter, r *http.Request) {
	if !collegehub.CheckSameOrigin(r, s.production) {
		writeJSON(w, http.StatusForbidden, map[string]any{"ok": false, "error": "跨站请求被拒绝"})
		return
	}
	if s.hub == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "code": collegehub.ErrCodeHubUnavailable, "error": "统一账户服务未配置"})
		return
	}
	var body struct {
		Email string `json:"email"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "无效的 JSON 请求"})
		return
	}
	resp, err := s.hub.SendCode(r.Context(), r, body.Email)
	if err != nil {
		writeHubErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleVerifyCode(w http.ResponseWriter, r *http.Request) {
	if !collegehub.CheckSameOrigin(r, s.production) {
		writeJSON(w, http.StatusForbidden, map[string]any{"ok": false, "error": "跨站请求被拒绝"})
		return
	}
	if s.hub == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "code": collegehub.ErrCodeHubUnavailable, "error": "统一账户服务未配置"})
		return
	}
	var body struct {
		Email    string `json:"email"`
		Code     string `json:"code"`
		ReturnTo string `json:"returnTo"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "无效的 JSON 请求"})
		return
	}
	ret := body.ReturnTo
	if ret == "" {
		ret = "/nsfc-radar/"
	}
	resp, err := s.hub.VerifyCode(r.Context(), r, body.Email, body.Code, ret)
	if err != nil {
		writeHubErr(w, err)
		return
	}
	if resp.Action == "logged_in" {
		s.hub.ApplyLoginCookies(w, resp.SessionToken, resp.DeviceToken)
	} else if resp.DeviceToken != "" {
		collegehub.SetDeviceCookies(w, resp.DeviceToken, s.hub.CookieOpts)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":                   true,
		"action":               resp.Action,
		"redirectUrl":          resp.RedirectURL,
		"deviceTrialAvailable": resp.DeviceTrialAvailable,
		"trialGiftCredits":     resp.TrialGiftCredits,
		"actor":                resp.Actor,
	})
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	if !collegehub.CheckSameOrigin(r, s.production) {
		writeJSON(w, http.StatusForbidden, map[string]any{"ok": false, "error": "跨站请求被拒绝"})
		return
	}
	if s.hub != nil {
		_ = s.hub.Logout(r.Context(), r)
		s.hub.ClearLoginCookies(w)
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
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

// Public overview remains login-free for discovery.
func (s *Server) handleOverview(w http.ResponseWriter, r *http.Request) {
	ov, err := s.store.GetOverview(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, ov)
}

func radarQueryHash(userID string, rq RadarQuery) string {
	// All filters belong to the same keyword search. Preserve the previous
	// unfiltered hash so active searches still work across the upgrade.
	canonical := fmt.Sprintf("u=%s|ep=radar|q=%s|dept=all|cat=all|min=0.00|max=0.00|year=all",
		userID, strings.ToLower(strings.TrimSpace(rq.Q)))
	sum := sha256.Sum256([]byte(canonical))
	return hex.EncodeToString(sum[:])
}

func newRadarTaskID(prefix string) string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return "nsfc-radar:" + prefix + "_" + hex.EncodeToString(b[:])
}

func parseRadarQuery(r *http.Request) RadarQuery {
	q := r.URL.Query()
	minAmt, _ := strconv.ParseFloat(q.Get("min_amount"), 64)
	maxAmt, _ := strconv.ParseFloat(q.Get("max_amount"), 64)
	offset, _ := strconv.Atoi(q.Get("offset"))
	limit, _ := strconv.Atoi(q.Get("limit"))

	return RadarQuery{
		Q:         strings.TrimSpace(q.Get("q")),
		Dept:      strings.TrimSpace(q.Get("dept")),
		Category:  strings.TrimSpace(q.Get("category")),
		MinAmount: minAmt,
		MaxAmount: maxAmt,
		Year:      strings.TrimSpace(q.Get("year")),
		Layer:     strings.TrimSpace(q.Get("layer")),
		Offset:    offset,
		Limit:     limit,
	}
}

// Use the account pass first. A device pass can also follow its visitor
// through registration; a logged-out browser never borrows an account pass.
func (s *Server) searchPass(ctx context.Context, actor *collegehub.Actor, rq RadarQuery, check bool) (int64, *collegehub.GuestRadarResult, error) {
	logged := actor.LoggedIn && actor.User != nil
	if logged {
		expiry, err := s.store.QueryPassExpiry(ctx, radarQueryHash(actor.User.ID, rq))
		if err != nil || expiry > s.now().Unix() {
			return expiry, nil, err
		}
	}
	pass, err := s.hub.GuestRadar(ctx, collegehub.GuestRadarRequest{
		DeviceID: actor.DeviceID, QueryHash: radarQueryHash(actor.DeviceID, rq), Check: check && !logged,
	})
	if err != nil {
		return 0, nil, err
	}
	if logged {
		return pass.FreeUntil, nil, nil
	}
	return pass.FreeUntil, pass, nil
}

func (s *Server) handleRadarPass(w http.ResponseWriter, r *http.Request) {
	var expiry int64
	if s.hub != nil {
		actor, err := s.hub.ResolveActor(r.Context(), r)
		if err != nil {
			writeHubErr(w, err)
			return
		}
		s.hub.ApplyActorCookies(w, r, actor)
		expiry, _, err = s.searchPass(r.Context(), actor, parseRadarQuery(r), false)
		if err != nil {
			writeHubErr(w, err)
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]int64{"freeUntil": expiry})
}

func (s *Server) handleRadar(w http.ResponseWriter, r *http.Request) {
	rq := parseRadarQuery(r)
	var chargedCredits int
	var freeUntil int64
	var latestCredits *collegehub.CreditBalance
	var guest *collegehub.GuestRadarResult
	var userID, taskID, deviceID string
	nowTime := s.now()
	nowUnix := nowTime.Unix()
	freeOnly := r.URL.Query().Get("free_only") == "1"
	if s.hub != nil {
		if r.Header.Get("Sec-Fetch-Site") == "cross-site" {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "请从雷达页面发起检索"})
			return
		}
		actor, err := s.hub.ResolveActor(r.Context(), r)
		if err != nil {
			writeHubErr(w, err)
			return
		}
		s.hub.ApplyActorCookies(w, r, actor)
		deviceID = actor.DeviceID
		if !actor.LoggedIn && (actor.DeviceToken == "" || collegehub.ExtractDeviceToken(r) != actor.DeviceToken) {
			writeJSON(w, http.StatusConflict, map[string]string{"code": "DEVICE_REQUIRED", "error": "请允许网站保存设备信息，再试一次。未扣积分。"})
			return
		}
		freeUntil, guest, err = s.searchPass(r.Context(), actor, rq, !freeOnly)
		if err != nil {
			writeHubErr(w, err)
			return
		}
		if freeUntil == 0 && freeOnly {
			writeJSON(w, http.StatusConflict, map[string]any{
				"code": "PASS_EXPIRED", "error": "免费复查已到期，本次未扣积分。请确认价格后重新检索。",
			})
			return
		}
		if guest == nil {
			userID = actor.User.ID
			latestCredits = &actor.Balance
			if freeUntil == 0 {
				// Another tab may have signed in since this tab showed a guest offer.
				if r.URL.Query().Get("guest_only") == "1" {
					writeJSON(w, http.StatusConflict, map[string]string{"code": "ACCOUNT_CHANGED", "error": "登录状态已更新，请确认后重新检索。未扣积分。"})
					return
				}
				taskID = newRadarTaskID("qry")
				if _, err := s.hub.Reserve(r.Context(), collegehub.ReserveRequest{
					AppID:      collegehub.AppNSFCRadar,
					TaskID:     taskID,
					UserID:     userID,
					ActionType: collegehub.ActionQuery,
					Note:       fmt.Sprintf("国自然检索：%s", strings.TrimSpace(rq.Q)),
				}); err != nil {
					writeHubErr(w, err)
					return
				}
			}
		}
	}

	resp, err := s.store.QueryRadar(r.Context(), rq)
	if err != nil {
		if taskID != "" {
			_, _ = s.hub.Release(context.Background(), taskID, "国自然雷达检索异常退回积分")
		}
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}

	if guest != nil && freeUntil == 0 {
		guest, err = s.hub.GuestRadar(r.Context(), collegehub.GuestRadarRequest{
			DeviceID: deviceID, QueryHash: radarQueryHash(deviceID, rq), Commit: true,
		})
		if err != nil {
			writeHubErr(w, err)
			return
		}
		freeUntil = guest.FreeUntil
		chargedCredits = guest.Used
	}
	if taskID != "" {
		setResp, setErr := s.hub.Settle(context.Background(), taskID, fmt.Sprintf("国自然关键词检索（命中 %d 条）", resp.Analytics.TotalHits))
		if setErr != nil {
			_, _ = s.hub.Release(context.Background(), taskID, "国自然检索结算异常")
			writeHubErr(w, setErr)
			return
		}
		chargedCredits = setResp.SettledCredits
		latestCredits = &setResp.Balance
		freeUntil = nowTime.Add(queryPassTTL).Unix()
		if err := s.store.SaveQueryPass(context.Background(), radarQueryHash(userID, rq), userID, freeUntil, nowUnix); err != nil {
			freeUntil = 0
		}
	}

	writeJSON(w, http.StatusOK, struct {
		*RadarResponse
		Guest          *collegehub.GuestRadarResult `json:"guest,omitempty"`
		Charged        bool                         `json:"charged"`
		ChargedCredits int                          `json:"chargedCredits"`
		FreeUntil      int64                        `json:"freeUntil"`
		Credits        *collegehub.CreditBalance    `json:"credits,omitempty"`
	}{
		RadarResponse:  resp,
		Guest:          guest,
		Charged:        chargedCredits > 0,
		ChargedCredits: chargedCredits,
		FreeUntil:      freeUntil,
		Credits:        latestCredits,
	})
}

func (s *Server) handleDecodeGrant(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.URL.Query().Get("id"))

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
	out := map[string]any{
		"decoded":        dec,
		"publicProjects": pub,
		"paperGrants":    pg,
		"benchmarks":     bm,
		"charged":        false,
		"chargedCredits": 0,
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleTriggerSync(w http.ResponseWriter, r *http.Request) {
	if s.syncer == nil {
		writeJSON(w, http.StatusOK, SyncRunReport{Message: "当前处于离线演示模式"})
		return
	}
	rep := s.syncer.RunOnce(r.Context(), true)
	writeJSON(w, http.StatusOK, rep)
}
