package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
)

func (s *Server) requireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.Auth.IsAdminRequest(r) {
			writeErr(w, http.StatusUnauthorized, "需要管理员登录权限")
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
		writeErr(w, http.StatusServiceUnavailable, "服务端尚未配置 FIGURE_ADMIN_PASSWORD")
		return
	}
	var req struct {
		Password string `json:"password"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10)).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "无效的 JSON 请求")
		return
	}
	ok, limited := s.Auth.VerifyAdminPassword(ClientIP(r), req.Password)
	if limited {
		writeErr(w, http.StatusTooManyRequests, "密码错误次数过多，请 10 分钟后再试")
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
	if !s.Auth.CheckSameOrigin(r) {
		writeErr(w, http.StatusForbidden, "跨站请求被拒绝")
		return
	}
	s.Auth.SetAdminCookie(w, "")
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleAdminOverview(w http.ResponseWriter, r *http.Request) {
	ov, err := s.Store.GetAdminOverview(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	online, count := s.Hub.WorkerOnline()
	writeJSON(w, http.StatusOK, map[string]any{
		"overview":     ov,
		"workerOnline": online,
		"workerCount":  count,
	})
}

func (s *Server) handleAdminAdjustCredits(w http.ResponseWriter, r *http.Request) {
	if !s.Auth.CheckSameOrigin(r) {
		writeErr(w, http.StatusForbidden, "跨站请求被拒绝")
		return
	}
	userID := strings.TrimSpace(r.PathValue("userId"))
	var req struct {
		Delta int    `json:"delta"`
		Note  string `json:"note"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "无效的 JSON 请求")
		return
	}
	if req.Delta == 0 || req.Delta > 100000 || req.Delta < -100000 {
		writeErr(w, http.StatusBadRequest, "调整积分数值无效")
		return
	}
	newBal, err := s.Store.AdminAdjustCredits(r.Context(), userID, req.Delta, req.Note)
	if errors.Is(err, ErrNotFound) {
		writeErr(w, http.StatusNotFound, "用户不存在")
		return
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "credits": newBal})
}

func (s *Server) handleAdminUnbindDevice(w http.ResponseWriter, r *http.Request) {
	if !s.Auth.CheckSameOrigin(r) {
		writeErr(w, http.StatusForbidden, "跨站请求被拒绝")
		return
	}
	deviceID := strings.TrimSpace(r.PathValue("deviceId"))
	err := s.Store.AdminUnbindDevice(r.Context(), deviceID)
	if errors.Is(err, ErrNotFound) {
		writeErr(w, http.StatusNotFound, "设备不存在")
		return
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}
