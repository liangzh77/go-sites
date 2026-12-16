package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/liangzh77/go-sites/cmd/college/citation-check"
	"github.com/liangzh77/go-sites/internal/aiprovider"
	"github.com/liangzh77/go-sites/internal/collegehub"
)

const (
	citationRateLimitPerMin = 5
	citationRateWindow      = time.Minute
	citationMaxConcurrency  = 2
	citationRequestBackstop = 10 * time.Minute // runaway guard, not a UX timeout
	citationUsageSource     = "高校/论文引用假文献核查"
)

// --- runtime init & rate limiter --------------------------------------------

type ipRateLimiter struct {
	mu      sync.Mutex
	limit   int
	window  time.Duration
	entries map[string][]time.Time
}

func newIPRateLimiter(limit int, window time.Duration) *ipRateLimiter {
	return &ipRateLimiter{
		limit:   limit,
		window:  window,
		entries: make(map[string][]time.Time),
	}
}

func (l *ipRateLimiter) allow(ip string, now time.Time) bool {
	if l == nil || l.limit <= 0 {
		return true
	}
	if ip == "" {
		ip = "unknown"
	}
	cutoff := now.Add(-l.window)
	l.mu.Lock()
	defer l.mu.Unlock()

	if len(l.entries) > 2048 {
		for k, times := range l.entries {
			if len(times) == 0 || !times[len(times)-1].After(cutoff) {
				delete(l.entries, k)
			}
		}
	}
	prev := l.entries[ip]
	kept := prev[:0]
	for _, ts := range prev {
		if ts.After(cutoff) {
			kept = append(kept, ts)
		}
	}
	if len(kept) >= l.limit {
		l.entries[ip] = kept
		return false
	}
	kept = append(kept, now)
	l.entries[ip] = kept
	return true
}

func (s *service) initCitationRuntime() {
	s.citationOnce.Do(func() {
		if s.citationSem == nil {
			s.citationSem = make(chan struct{}, citationMaxConcurrency)
		}
		if s.citationLimiter == nil {
			s.citationLimiter = newIPRateLimiter(citationRateLimitPerMin, citationRateWindow)
		}
		if s.academic == nil {
			s.academic = citation.NewVerifierFromEnv()
		}
	})
}

func (s *service) getAcademicVerifier() *citation.Verifier {
	s.initCitationRuntime()
	return s.academic
}

// --- Unified College Hub Auth Proxies ---------------------------------------

func (s *service) handleCitationMe(w http.ResponseWriter, r *http.Request) {
	if s.hub == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "code": collegehub.ErrCodeHubUnavailable, "error": "统一账户服务未配置"})
		return
	}
	actor, err := s.hub.ResolveActor(r.Context(), r)
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "code": collegehub.ErrCodeHubUnavailable, "error": "暂时无法获取统一账户状态"})
		return
	}
	s.hub.ApplyActorCookies(w, r, actor)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "actor": actor})
}

func (s *service) handleCitationSendCode(w http.ResponseWriter, r *http.Request) {
	if !isAllowedCitationOrigin(r) {
		writeJSON(w, http.StatusForbidden, map[string]any{"ok": false, "code": "FORBIDDEN_ORIGIN", "error": "跨站请求已被拒绝"})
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
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "无效的请求格式"})
		return
	}
	resp, err := s.hub.SendCode(r.Context(), r, body.Email)
	if err != nil {
		writeHubClientError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *service) handleCitationVerifyCode(w http.ResponseWriter, r *http.Request) {
	if !isAllowedCitationOrigin(r) {
		writeJSON(w, http.StatusForbidden, map[string]any{"ok": false, "code": "FORBIDDEN_ORIGIN", "error": "跨站请求已被拒绝"})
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
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "无效的请求格式"})
		return
	}
	ret := body.ReturnTo
	if ret == "" {
		ret = "/citation-check/"
	}
	resp, err := s.hub.VerifyCode(r.Context(), r, body.Email, body.Code, ret)
	if err != nil {
		writeHubClientError(w, err)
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

func (s *service) handleCitationLogout(w http.ResponseWriter, r *http.Request) {
	if !isAllowedCitationOrigin(r) {
		writeJSON(w, http.StatusForbidden, map[string]any{"ok": false, "code": "FORBIDDEN_ORIGIN", "error": "跨站请求已被拒绝"})
		return
	}
	if s.hub != nil {
		_ = s.hub.Logout(r.Context(), r)
		s.hub.ClearLoginCookies(w)
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func writeHubClientError(w http.ResponseWriter, err error) {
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

func newCitationTaskID() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return "citation-check:cit_" + hex.EncodeToString(b[:])
}

// --- HTTP handlers ----------------------------------------------------------

func (s *service) handleCitationStatus(w http.ResponseWriter, r *http.Request) {
	provider := s.ai.active()
	q, err := s.st.quota(s.clock(), s.dailyLimit)
	if err != nil {
		log.Printf("citation status quota: %v", err)
		q = s.quotaView(0)
	}
	window := aiprovider.Window
	if s.ai.endpoint != "" {
		window = "固定测试模型端点"
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":             true,
		"configured":     provider.Configured(),
		"wanfangEnabled": s.getAcademicVerifier().WanfangEnabled(),
		"provider":       provider.Name,
		"model":          provider.Model,
		"window":         window,
		"maxChars":       citation.MaxChars,
		"maxItems":       citation.MaxItems,
		"maxFileBytes":   citation.MaxFileBytes,
		"quota":          q,
	})
}

func (s *service) handleCitationCheck(w http.ResponseWriter, r *http.Request) {
	s.initCitationRuntime()

	if !isAllowedCitationOrigin(r) {
		writeJSON(w, http.StatusForbidden, map[string]any{
			"ok":    false,
			"code":  "FORBIDDEN_ORIGIN",
			"error": "跨站请求已被拒绝，请从本站页面提交核查。",
		})
		return
	}

	ip := citationClientIP(r)
	if !s.citationLimiter.allow(ip, s.clock()) {
		w.Header().Set("Retry-After", "60")
		writeJSON(w, http.StatusTooManyRequests, map[string]any{
			"ok":    false,
			"code":  "RATE_LIMITED",
			"error": "提交过于频繁（每分钟上限 5 次），请稍候 1 分钟再试。",
		})
		return
	}

	if !s.ai.configured() {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{
			"ok":    false,
			"code":  "no_key",
			"error": "当前时段的模型密钥尚未配置，暂时无法在线核查；你可以先浏览上方 6 条预置核查样本。",
		})
		return
	}

	text, consented, errCode, errMsg := citation.ReadSubmission(w, r)
	if errMsg != "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"ok":    false,
			"code":  errCode,
			"error": errMsg,
		})
		return
	}
	if !consented {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"ok":    false,
			"code":  "CONSENT_REQUIRED",
			"error": "请先勾选知情同意，确认同意将本次文本发送至模型服务提取引文并查询公开学术数据库。",
		})
		return
	}
	text = strings.TrimSpace(text)
	if text == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"ok":    false,
			"code":  "EMPTY_INPUT",
			"error": "没有读取到有效文字，请粘贴参考文献列表，或上传非空的 .docx / .txt / .md / .bib 文档。",
		})
		return
	}
	// Strip preceding essay body paragraphs when an explicit References heading
	// is present, so full-paper uploads neither hit the character ceiling nor
	// waste model tokens scanning body text.
	text = citation.ReferenceSection(text)
	if utf8.RuneCountInString(text) > citation.MaxChars {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"ok":    false,
			"code":  "TEXT_TOO_LONG",
			"error": fmt.Sprintf("参考文献内容超过 %d 字符上限，请仅保留文末参考文献部分或分批提交。", citation.MaxChars),
		})
		return
	}

	// Unified login & credit reservation check when college-hub client is configured.
	var actor *collegehub.Actor
	if s.hub != nil {
		var err error
		actor, err = s.hub.ResolveActor(r.Context(), r)
		if err != nil {
			writeHubClientError(w, err)
			return
		}
		s.hub.ApplyActorCookies(w, r, actor)
		if !actor.LoggedIn || actor.User == nil {
			writeJSON(w, http.StatusUnauthorized, map[string]any{
				"ok":    false,
				"code":  collegehub.ErrCodeAuthRequired,
				"error": "请先登录统一科研账号后再提交在线文献核查（新用户注册立赠 30 积分，可先免费浏览上方 6 条预置核查样本）。",
			})
			return
		}
	}

	// Global concurrency limit (cap 2) so slow external API lookups cannot
	// exhaust server resources.
	select {
	case s.citationSem <- struct{}{}:
		defer func() { <-s.citationSem }()
	default:
		writeJSON(w, http.StatusTooManyRequests, map[string]any{
			"ok":    false,
			"code":  "BUSY",
			"error": "当前同时核查人数较多，请稍等几秒后重试。",
		})
		return
	}

	day := quotaDay(s.clock())
	ok, used, err := s.st.reserveQuota(day, s.dailyLimit)
	if err != nil {
		log.Printf("citation reserve quota: %v", err)
		writeError(w, http.StatusInternalServerError, "记录今日用量失败，请稍后重试")
		return
	}
	if !ok {
		writeJSON(w, http.StatusTooManyRequests, map[string]any{
			"ok":        false,
			"code":      "QUOTA_EXCEEDED",
			"error":     fmt.Sprintf("今日 AI 核查次数已用完（%d/%d），明天 00:00 自动重置。", s.dailyLimit, s.dailyLimit),
			"quota":     s.quotaView(used),
			"remaining": 0,
		})
		return
	}
	refund := true
	defer func() {
		if refund {
			s.st.releaseQuota(day)
		}
	}()

	var taskID string
	var hubReserved bool
	releaseReason := "引文核查异常失败，自动退回积分"
	if s.hub != nil && actor != nil && actor.User != nil {
		taskID = newCitationTaskID()
		if _, err := s.hub.Reserve(r.Context(), collegehub.ReserveRequest{
			AppID:      collegehub.AppCitationCheck,
			TaskID:     taskID,
			UserID:     actor.User.ID,
			ActionType: collegehub.ActionVerify,
			Note:       "论文引用在线核查预留积分",
		}); err != nil {
			writeHubClientError(w, err)
			return
		}
		hubReserved = true
		defer func() {
			if hubReserved {
				_, _ = s.hub.Release(context.Background(), taskID, releaseReason)
			}
		}()
	}

	// The stream opens before extraction so the page can show "still working"
	// from the first second, even while the model is still parsing the text.
	stream := newSSEWriter(w, r)
	if stream != nil {
		stream.send(map[string]any{"type": "status", "stage": "extract", "message": "正在拆解参考文献…"})
	}

	// Stage 1: AI structured extraction.
	stage1Start := time.Now()
	extracted, provider, err := citation.Extract(text, func(system, user string) ([]string, aiprovider.Provider, error) {
		content, active, err := s.ai.chatJSON(r.Context(), system, user, maxTokens)
		if err != nil {
			return nil, active, err
		}
		return jsonCandidates(strings.TrimSpace(content)), active, nil
	})
	if err != nil {
		log.Printf("citation stage 1 failed: %v", err)
		msg := err.Error()
		if errors.Is(err, errNoAPIKey) {
			msg = "当前时段的模型密钥尚未配置"
		}
		if stream != nil {
			stream.send(map[string]any{"type": "error", "code": "ai_failed", "message": "引文拆解失败：" + msg})
			stream.close()
			return
		}
		writeJSON(w, http.StatusBadGateway, map[string]any{
			"ok":    false,
			"code":  "ai_failed",
			"error": "引文拆解失败：" + msg,
		})
		return
	}

	// Empty references: refund quota and reserved credits and return a friendly 200 so the UI can
	// guide the user without penalizing budget or user credits.
	if len(extracted.Items) == 0 {
		s.st.releaseQuota(day)
		refund = false
		var latestCredits *collegehub.CreditBalance
		if hubReserved && s.hub != nil {
			if relResp, relErr := s.hub.Release(context.Background(), taskID, "未提取到有效引文条目，原路退回积分"); relErr == nil && relResp != nil {
				b := relResp.Balance
				latestCredits = &b
			}
			hubReserved = false
		}
		q, _ := s.st.quota(s.clock(), s.dailyLimit)
		if stream != nil {
			payload := map[string]any{
				"type":          "done",
				"totalDetected": 0,
				"truncatedFrom": 0,
				"summary":       citation.Summary{},
				"items":         []citation.Result{},
				"feedbackDraft": "",
				"quota":         q,
				"model":         provider.Model,
				"provider":      provider.Name,
			}
			if latestCredits != nil {
				payload["credits"] = latestCredits
			}
			stream.send(payload)
			stream.close()
			return
		}
		out := map[string]any{
			"ok":            true,
			"model":         provider.Model,
			"provider":      provider.Name,
			"totalDetected": 0,
			"truncatedFrom": 0,
			"summary":       citation.Summary{},
			"items":         []citation.Result{},
			"feedbackDraft": "",
			"quota":         q,
		}
		if latestCredits != nil {
			out["credits"] = latestCredits
		}
		writeJSON(w, http.StatusOK, out)
		return
	}

	truncatedFrom := 0
	totalDetected := extracted.TotalDetected
	if totalDetected < len(extracted.Items) {
		totalDetected = len(extracted.Items)
	}
	itemsToCheck := extracted.Items
	if len(itemsToCheck) > citation.MaxItems {
		truncatedFrom = totalDetected
		itemsToCheck = itemsToCheck[:citation.MaxItems]
	} else if totalDetected > citation.MaxItems {
		truncatedFrom = totalDetected
	}

	stage1Elapsed := time.Since(stage1Start)

	// Stage 2: Concurrent authoritative open database verification.
	// Every upstream request, every citation and the model call each carry their
	// own timeout, so there is no short overall deadline here: the batch is
	// allowed to take as long as it needs, and progress is streamed instead.
	checkStart := time.Now()
	if stream != nil {
		stream.send(map[string]any{
			"type":          "meta",
			"totalDetected": totalDetected,
			"truncatedFrom": truncatedFrom,
			"checking":      len(itemsToCheck),
			"model":         provider.Model,
			"provider":      provider.Name,
		})
	}

	batchCtx, cancelBatch := context.WithTimeout(r.Context(), citationRequestBackstop)
	defer cancelBatch()
	done := 0
	onItem := func(index int, res citation.Result) {
		if stream == nil {
			return
		}
		done++
		stream.send(map[string]any{
			"type":  "item",
			"index": index,
			"done":  done,
			"total": len(itemsToCheck),
			"item":  res,
		})
	}
	results := s.getAcademicVerifier().VerifyAllStream(batchCtx, itemsToCheck, onItem)
	stage2Elapsed := time.Since(checkStart)

	// Finalize: settle reserved credits, count against daily quota, and record usage exactly once.
	refund = false
	var latestCredits *collegehub.CreditBalance
	if hubReserved && s.hub != nil {
		if setResp, setErr := s.hub.Settle(context.Background(), taskID, fmt.Sprintf("完成 %d 条论文参考文献核查", len(results))); setErr != nil {
			log.Printf("citation settle credits error task=%s: %v", taskID, setErr)
		} else if setResp != nil {
			b := setResp.Balance
			latestCredits = &b
		}
		hubReserved = false
	}
	if s.usageDB != nil {
		recordModelSuccess(s.usageDB, citationUsageSource)
	}
	q, _ := s.st.quota(s.clock(), s.dailyLimit)
	summary := citation.Summarize(results)
	feedback := citation.FeedbackDraft(results)
	log.Printf("citation-check: items=%d verified=%d high_risk=%d mismatch=%d manual=%d stream=%t provider=%s elapsed=%s (stage1=%s stage2=%s)",
		summary.Total, summary.Verified, summary.HighRisk, summary.MetadataMismatch, summary.ManualCheck,
		stream != nil, provider.Name, time.Since(stage1Start).Round(10*time.Millisecond),
		stage1Elapsed.Round(10*time.Millisecond), stage2Elapsed.Round(10*time.Millisecond))

	if stream != nil {
		payload := map[string]any{
			"type":          "done",
			"totalDetected": totalDetected,
			"truncatedFrom": truncatedFrom,
			"summary":       summary,
			"feedbackDraft": feedback,
			"quota":         q,
			"model":         provider.Model,
			"provider":      provider.Name,
			"items":         results,
		}
		if latestCredits != nil {
			payload["credits"] = latestCredits
		}
		stream.send(payload)
		stream.close()
		return
	}

	out := map[string]any{
		"ok":            true,
		"model":         provider.Model,
		"provider":      provider.Name,
		"totalDetected": totalDetected,
		"truncatedFrom": truncatedFrom,
		"summary":       summary,
		"items":         results,
		"feedbackDraft": feedback,
		"quota":         q,
	}
	if latestCredits != nil {
		out["credits"] = latestCredits
	}
	writeJSON(w, http.StatusOK, out)
}

// --- server-sent events -----------------------------------------------------

// sseWriter streams progress frames to the browser so the workbench can render
// each citation as soon as it is verified. Returns nil when the caller did not
// ask for a stream (or the response writer cannot flush).
type sseWriter struct {
	w    http.ResponseWriter
	fl   http.Flusher
	mu   sync.Mutex
	stop chan struct{}
	once sync.Once
}

func newSSEWriter(w http.ResponseWriter, r *http.Request) *sseWriter {
	wantsStream := false
	if strings.Contains(strings.ToLower(r.Header.Get("Accept")), "text/event-stream") ||
		r.URL.Query().Get("stream") == "1" {
		wantsStream = true
	}
	if !wantsStream {
		return nil
	}
	fl, ok := w.(http.Flusher)
	if !ok {
		return nil
	}
	h := w.Header()
	h.Set("Content-Type", "text/event-stream; charset=utf-8")
	h.Set("Cache-Control", "no-cache, no-transform")
	h.Set("Connection", "keep-alive")
	h.Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	s := &sseWriter{w: w, fl: fl, stop: make(chan struct{})}
	go s.heartbeat(8 * time.Second)
	return s
}

// heartbeat keeps the connection alive (and proves the job is still running)
// while a slow citation is being verified.
func (s *sseWriter) heartbeat(every time.Duration) {
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		select {
		case <-s.stop:
			return
		case <-ticker.C:
			s.mu.Lock()
			fmt.Fprint(s.w, ": ping\n\n")
			s.fl.Flush()
			s.mu.Unlock()
		}
	}
}

func (s *sseWriter) send(payload any) {
	if s == nil {
		return
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	fmt.Fprintf(s.w, "event: %s\ndata: %s\n\n", "message", raw)
	s.fl.Flush()
}

func (s *sseWriter) close() {
	if s == nil {
		return
	}
	s.send(map[string]any{"type": "end"})
	s.once.Do(func() { close(s.stop) })
}

// --- security & request parsing helpers -------------------------------------

func isAllowedCitationOrigin(r *http.Request) bool {
	origin := strings.TrimSpace(r.Header.Get("Origin"))
	if origin == "" {
		return true
	}
	if origin == "https://liangz77.cn" {
		return true
	}
	host := strings.TrimSpace(r.Host)
	if host != "" && (origin == "http://"+host || origin == "https://"+host) {
		return true
	}
	return false
}

// citationClientIP trusts X-Real-IP only when the direct peer is loopback
// (e.g. Caddy on 127.0.0.1 / ::1), preventing external callers from spoofing it.
func citationClientIP(r *http.Request) string {
	remoteHost := strings.TrimSpace(r.RemoteAddr)
	if host, _, err := net.SplitHostPort(remoteHost); err == nil {
		remoteHost = host
	}
	remoteIP := net.ParseIP(remoteHost)
	if remoteIP != nil && remoteIP.IsLoopback() {
		if realIP := strings.TrimSpace(r.Header.Get("X-Real-IP")); realIP != "" {
			if parsed := net.ParseIP(realIP); parsed != nil {
				return parsed.String()
			}
		}
	}
	if remoteIP != nil {
		return remoteIP.String()
	}
	return remoteHost
}
