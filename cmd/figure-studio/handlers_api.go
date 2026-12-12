package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var reEmail = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

var validSkills = map[string]bool{
	"medical-illustration": true,
	"stem-illustration":    true,
	"happy-figure-skill":   true,
	"biorender-mechanism":  true,
	"sci-cover-layered":    true,
}

func (s *Server) resolveActor(w http.ResponseWriter, r *http.Request) (*ActorProfile, string, error) {
	verifiedDevID, fromCookie := s.Auth.ExtractVerifiedDeviceID(r)
	sessTok := s.Auth.ExtractUserSessionToken(r)
	fpHash := strings.TrimSpace(r.Header.Get("X-Device-FP"))
	if fpHash == "" {
		fpHash = strings.TrimSpace(r.URL.Query().Get("fp"))
	}
	prof, err := s.Store.ResolveOrCreateActor(r.Context(), ResolveActorInput{
		SessionToken:     sessTok,
		VerifiedDeviceID: verifiedDevID,
		FPHash:           fpHash,
		IP:               ClientIP(r),
		UserAgent:        r.UserAgent(),
		IsAdmin:          s.Auth.IsAdminRequest(r),
	})
	if err != nil {
		return nil, "", err
	}
	signedDevTok := s.Auth.SignDeviceToken(prof.DeviceID)
	if w != nil && (!fromCookie || verifiedDevID != prof.DeviceID) {
		s.Auth.SetDeviceCookie(w, signedDevTok)
	}
	return prof, signedDevTok, nil
}

func (s *Server) handleGetMe(w http.ResponseWriter, r *http.Request) {
	prof, signedDevTok, err := s.resolveActor(w, r)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "识别设备状态失败: "+err.Error())
		return
	}
	online, workerCount := s.Hub.WorkerOnline()
	writeJSON(w, http.StatusOK, map[string]any{
		"me":           prof,
		"deviceToken":  signedDevTok,
		"workerOnline": online,
		"workerCount":  workerCount,
	})
}

func (s *Server) handleSendEmailCode(w http.ResponseWriter, r *http.Request) {
	if !s.Auth.CheckSameOrigin(r) {
		writeErr(w, http.StatusForbidden, "跨站请求被拒绝")
		return
	}
	prof, _, err := s.resolveActor(w, r)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "识别设备失败")
		return
	}
	var req struct {
		Email string `json:"email"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "无效的 JSON 请求")
		return
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if !reEmail.MatchString(email) || len(email) > 120 {
		writeErr(w, http.StatusBadRequest, "请输入有效的邮箱地址")
		return
	}

	code := NewSixDigitCode()
	isNewUser, err := s.Store.PrepareEmailCode(r.Context(), prof.DeviceID, email, code, ClientIP(r))
	var boundErr *DeviceBoundError
	if errors.As(err, &boundErr) {
		writeJSON(w, http.StatusConflict, map[string]any{
			"error":       boundErr.Error(),
			"code":        boundErr.Code,
			"maskedEmail": boundErr.MaskedEmail,
		})
		return
	}
	if errors.Is(err, ErrCodeCooldown) {
		writeErr(w, http.StatusTooManyRequests, "验证码发送过于频繁，请稍候 60 秒再试")
		return
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "生成验证码失败: "+err.Error())
		return
	}

	if s.Mailer != nil {
		if err := s.Mailer.SendVerificationCode(r.Context(), email, code, isNewUser); err != nil {
			_, _ = s.Store.DB().ExecContext(r.Context(), `UPDATE email_verification_codes SET used = 1 WHERE email = ? AND used = 0`, email)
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
	prof, _, err := s.resolveActor(w, r)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "识别设备失败")
		return
	}
	var req struct {
		Email string `json:"email"`
		Code  string `json:"code"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "无效的 JSON 请求")
		return
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	code := strings.TrimSpace(req.Code)
	if !reEmail.MatchString(email) || len(code) != 6 {
		writeErr(w, http.StatusBadRequest, "请输入有效邮箱与 6 位数字验证码")
		return
	}

	rawSess := NewRandomToken(24)
	_, bonus, err := s.Store.VerifyEmailCodeAndLogin(r.Context(), prof.DeviceID, email, code, rawSess, ClientIP(r))
	var boundErr *DeviceBoundError
	if errors.As(err, &boundErr) {
		writeJSON(w, http.StatusConflict, map[string]any{
			"error":       boundErr.Error(),
			"code":        boundErr.Code,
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

	updated, err := s.Store.ResolveOrCreateActor(r.Context(), ResolveActorInput{
		SessionToken:     rawSess,
		VerifiedDeviceID: prof.DeviceID,
		FPHash:           strings.TrimSpace(r.Header.Get("X-Device-FP")),
		IP:               ClientIP(r),
		UserAgent:        r.UserAgent(),
		IsAdmin:          s.Auth.IsAdminRequest(r),
	})
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "加载账号信息失败")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":           true,
		"bonusGranted": bonus,
		"me":           updated,
		"deviceToken":  signedDevTok,
	})
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	if !s.Auth.CheckSameOrigin(r) {
		writeErr(w, http.StatusForbidden, "跨站请求被拒绝")
		return
	}
	_ = s.Store.LogoutSession(r.Context(), s.Auth.ExtractUserSessionToken(r))
	s.Auth.SetUserSessionCookie(w, "")
	prof, _, _ := s.resolveActor(w, r)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "me": prof})
}

func (s *Server) handleListProjects(w http.ResponseWriter, r *http.Request) {
	prof, _, err := s.resolveActor(w, r)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if !prof.LoggedIn || prof.User == nil {
		writeJSON(w, http.StatusOK, map[string]any{"projects": []ProjectDTO{}})
		return
	}
	list, err := s.Store.ListUserProjects(r.Context(), prof.User.ID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"projects": list})
}

func (s *Server) handleCreateProject(w http.ResponseWriter, r *http.Request) {
	if !s.Auth.CheckSameOrigin(r) {
		writeErr(w, http.StatusForbidden, "跨站请求被拒绝")
		return
	}
	prof, _, err := s.resolveActor(w, r)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if !prof.LoggedIn || prof.User == nil {
		writeJSON(w, http.StatusUnauthorized, map[string]any{
			"error": "请先验证邮箱注册账号（立赠 50 积分，可免费生成 5 张论文配图）",
			"code":  "AUTH_REQUIRED",
		})
		return
	}

	var title, skillID, userPrompt, paramsJSON, docRelPath string
	ct := r.Header.Get("Content-Type")
	if strings.HasPrefix(ct, "multipart/form-data") {
		if err := r.ParseMultipartForm(12 << 20); err != nil {
			writeErr(w, http.StatusBadRequest, "解析表单失败（附件上限 10MB）")
			return
		}
		title = strings.TrimSpace(r.FormValue("title"))
		skillID = strings.TrimSpace(r.FormValue("skillId"))
		userPrompt = strings.TrimSpace(r.FormValue("userPrompt"))
		paramsJSON = strings.TrimSpace(r.FormValue("params"))
		if file, hdr, err := r.FormFile("document"); err == nil && file != nil {
			defer file.Close()
			ext := strings.ToLower(filepath.Ext(hdr.Filename))
			switch ext {
			case ".md", ".txt", ".tex", ".pdf", ".docx":
				rel := fmt.Sprintf("doc_%s%s", newID("up"), ext)
				dst := filepath.Join(s.Cfg.UploadsDir, rel)
				out, err := os.Create(dst)
				if err == nil {
					_, _ = io.Copy(out, io.LimitReader(file, 10<<20))
					_ = out.Close()
					docRelPath = rel
				}
			default:
				writeErr(w, http.StatusBadRequest, "仅支持上传 .pdf / .docx / .tex / .md / .txt 文档")
				return
			}
		}
	} else {
		var req struct {
			Title      string          `json:"title"`
			SkillID    string          `json:"skillId"`
			UserPrompt string          `json:"userPrompt"`
			Params     json.RawMessage `json:"params"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 256<<10)).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "无效的 JSON 请求")
			return
		}
		title = strings.TrimSpace(req.Title)
		skillID = strings.TrimSpace(req.SkillID)
		userPrompt = strings.TrimSpace(req.UserPrompt)
		if len(req.Params) > 0 {
			paramsJSON = string(req.Params)
		}
	}

	if !validSkills[skillID] {
		writeErr(w, http.StatusBadRequest, "不支持的绘图 Skill 类型")
		return
	}
	if userPrompt == "" && docRelPath == "" {
		writeErr(w, http.StatusBadRequest, "请填写科研插画内容描述或上传论文文档")
		return
	}
	if len(userPrompt) > 12000 {
		writeErr(w, http.StatusBadRequest, "描述内容过长，请控制在 12000 字符以内")
		return
	}

	proj, ver, err := s.Store.CreateProjectAndEnqueue(r.Context(), CreateProjectInput{
		UserID:     prof.User.ID,
		DeviceID:   prof.DeviceID,
		Title:      title,
		SkillID:    skillID,
		UserPrompt: userPrompt,
		ParamsJSON: paramsJSON,
		DocRelPath: docRelPath,
	})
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
		writeErr(w, http.StatusTooManyRequests, fmt.Sprintf("同时最多运行 %d 个绘图任务，请等待当前任务完成", MaxActiveJobsPerUser))
		return
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "创建任务失败: "+err.Error())
		return
	}

	s.Hub.NotifyNewJob()
	writeJSON(w, http.StatusCreated, map[string]any{
		"ok":      true,
		"project": proj,
		"version": ver,
	})
}

func (s *Server) handleReviseProject(w http.ResponseWriter, r *http.Request) {
	if !s.Auth.CheckSameOrigin(r) {
		writeErr(w, http.StatusForbidden, "跨站请求被拒绝")
		return
	}
	prof, _, err := s.resolveActor(w, r)
	if err != nil || !prof.LoggedIn || prof.User == nil {
		writeErr(w, http.StatusUnauthorized, "请先登录账号")
		return
	}
	projectID := strings.TrimSpace(r.PathValue("projectId"))
	var req struct {
		BaseVersionNum int             `json:"baseVersionNum"`
		UserPrompt     string          `json:"userPrompt"`
		Params         json.RawMessage `json:"params"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 128<<10)).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "无效的 JSON 请求")
		return
	}
	if strings.TrimSpace(req.UserPrompt) == "" {
		writeErr(w, http.StatusBadRequest, "请填写具体的修改意见")
		return
	}

	ver, err := s.Store.CreateRevisionAndEnqueue(r.Context(), CreateRevisionInput{
		ProjectID:      projectID,
		BaseVersionNum: req.BaseVersionNum,
		UserID:         prof.User.ID,
		DeviceID:       prof.DeviceID,
		UserPrompt:     strings.TrimSpace(req.UserPrompt),
		ParamsJSON:     string(req.Params),
	})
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
		writeErr(w, http.StatusNotFound, "未找到对应的项目")
		return
	}
	if errors.Is(err, ErrTooManyActiveJobs) {
		writeErr(w, http.StatusTooManyRequests, fmt.Sprintf("同时最多运行 %d 个绘图任务", MaxActiveJobsPerUser))
		return
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.Hub.NotifyNewJob()
	writeJSON(w, http.StatusCreated, map[string]any{"ok": true, "version": ver})
}

func (s *Server) handleCancelJob(w http.ResponseWriter, r *http.Request) {
	if !s.Auth.CheckSameOrigin(r) {
		writeErr(w, http.StatusForbidden, "跨站请求被拒绝")
		return
	}
	prof, _, err := s.resolveActor(w, r)
	if err != nil || (!prof.LoggedIn && !prof.IsAdmin) {
		writeErr(w, http.StatusUnauthorized, "请先登录账号")
		return
	}
	uid := ""
	if prof.User != nil {
		uid = prof.User.ID
	}
	jobID := strings.TrimSpace(r.PathValue("jobId"))
	ownerUID, err := s.Store.CancelJob(r.Context(), jobID, uid, prof.IsAdmin)
	if errors.Is(err, ErrNotFound) {
		writeErr(w, http.StatusNotFound, "任务不存在")
		return
	}
	if errors.Is(err, ErrAlreadyTerminated) {
		writeErr(w, http.StatusConflict, "任务已结束，无法取消")
		return
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.Hub.Broadcast(ownerUID, SSEEvent{
		Type:    "job_canceled",
		Payload: map[string]any{"jobId": jobID},
	})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleSSE(w http.ResponseWriter, r *http.Request) {
	prof, _, err := s.resolveActor(w, r)
	if err != nil || !prof.LoggedIn || prof.User == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	ch, unsub := s.Hub.Subscribe(prof.User.ID)
	defer unsub()

	_, _ = fmt.Fprintf(w, "event: ready\ndata: {\"ok\":true}\n\n")
	flusher.Flush()

	ping := time.NewTicker(25 * time.Second)
	defer ping.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case msg := <-ch:
			_, _ = fmt.Fprintf(w, "data: %s\n\n", msg)
			flusher.Flush()
		case <-ping.C:
			_, _ = fmt.Fprintf(w, ": ping\n\n")
			flusher.Flush()
		}
	}
}
