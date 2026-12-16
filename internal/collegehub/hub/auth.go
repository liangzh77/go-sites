package hub

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/liangzh77/go-sites/internal/collegehub"
)

const (
	codeCooldownSec   = 60
	codeTTLSec        = 600
	codeMaxAttempts   = 5
	ticketTTLSec      = 600
	sessionTTLSec     = 30 * 86400
)

type AuthManager struct {
	secret        []byte
	production    bool
	adminPassword string

	mu            sync.Mutex
	adminAttempts map[string][]time.Time
}

func NewAuthManager(secretPath string, production bool, adminPassword string) (*AuthManager, error) {
	sec, err := loadOrCreateSecret(secretPath)
	if err != nil {
		return nil, err
	}
	return &AuthManager{
		secret:        sec,
		production:    production,
		adminPassword: strings.TrimSpace(adminPassword),
		adminAttempts: map[string][]time.Time{},
	}, nil
}

func loadOrCreateSecret(path string) ([]byte, error) {
	if path != "" {
		if b, err := os.ReadFile(path); err == nil && len(strings.TrimSpace(string(b))) >= 32 {
			return []byte(strings.TrimSpace(string(b))), nil
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return nil, err
		}
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return nil, err
	}
	hexStr := hex.EncodeToString(raw)
	if path != "" {
		if err := os.WriteFile(path, []byte(hexStr+"\n"), 0o600); err != nil {
			return nil, err
		}
	}
	return []byte(hexStr), nil
}

func (a *AuthManager) sign(payload string) string {
	mac := hmac.New(sha256.New, a.secret)
	mac.Write([]byte(payload))
	return payload + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func (a *AuthManager) verify(token string) (string, bool) {
	idx := strings.LastIndexByte(token, '.')
	if idx <= 0 || idx >= len(token)-1 {
		return "", false
	}
	payload := token[:idx]
	expected := a.sign(payload)
	if len(token) != len(expected) || subtle.ConstantTimeCompare([]byte(token), []byte(expected)) != 1 {
		return "", false
	}
	return payload, true
}

func (a *AuthManager) SignDeviceToken(deviceID string) string {
	if strings.TrimSpace(deviceID) == "" {
		return ""
	}
	return a.sign("cdev:" + strings.TrimSpace(deviceID))
}

func (a *AuthManager) VerifyDeviceToken(tok string) (string, bool) {
	payload, ok := a.verify(strings.TrimSpace(tok))
	if !ok || !strings.HasPrefix(payload, "cdev:") {
		return "", false
	}
	id := strings.TrimPrefix(payload, "cdev:")
	if id == "" {
		return "", false
	}
	return id, true
}

func (a *AuthManager) AdminConfigured() bool {
	return a.adminPassword != ""
}

func (a *AuthManager) VerifyAdminPassword(ip, password string) (ok bool, rateLimited bool) {
	if !a.AdminConfigured() {
		return false, false
	}
	now := time.Now()
	a.mu.Lock()
	var kept []time.Time
	for _, t := range a.adminAttempts[ip] {
		if now.Sub(t) < 10*time.Minute {
			kept = append(kept, t)
		}
	}
	if len(kept) >= 8 {
		a.adminAttempts[ip] = kept
		a.mu.Unlock()
		return false, true
	}
	a.adminAttempts[ip] = kept
	a.mu.Unlock()

	if len(password) == len(a.adminPassword) && subtle.ConstantTimeCompare([]byte(password), []byte(a.adminPassword)) == 1 {
		return true, false
	}
	a.mu.Lock()
	a.adminAttempts[ip] = append(a.adminAttempts[ip], now)
	a.mu.Unlock()
	return false, false
}

func (a *AuthManager) SignAdminCookie(ttl time.Duration) string {
	exp := time.Now().Add(ttl).Unix()
	return a.sign("cadm:" + strconv.FormatInt(exp, 10))
}

func (a *AuthManager) SetAdminCookie(w http.ResponseWriter, val string) {
	maxAge := 12 * 3600
	if val == "" {
		maxAge = -1
	}
	http.SetCookie(w, &http.Cookie{
		Name:     collegehub.AdminCookieName,
		Value:    val,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   a.production,
		SameSite: http.SameSiteLaxMode,
	})
}

func (a *AuthManager) IsAdminRequest(r *http.Request) bool {
	if !a.AdminConfigured() {
		return false
	}
	c, err := r.Cookie(collegehub.AdminCookieName)
	if err != nil || c.Value == "" {
		return false
	}
	payload, ok := a.verify(c.Value)
	if !ok || !strings.HasPrefix(payload, "cadm:") {
		return false
	}
	exp, err := strconv.ParseInt(strings.TrimPrefix(payload, "cadm:"), 10, 64)
	return err == nil && exp > time.Now().Unix()
}

// ── Device, Session, Registration, Recovery, Deactivation & Permanent Deletion ─

func (s *Store) ensureDeviceTx(ctx context.Context, tx *sql.Tx, verifiedDevID, fpHash, hwHash, ip, ua string, now int64) (string, error) {
	fpHash = sanitizeHash(fpHash)
	hwHash = sanitizeHash(hwHash)
	ua = truncateStr(strings.TrimSpace(ua), 256)

	if verifiedDevID != "" {
		var exists string
		if err := tx.QueryRowContext(ctx, `SELECT id FROM devices WHERE id = ?`, verifiedDevID).Scan(&exists); err == nil {
			_, _ = tx.ExecContext(ctx, `
				UPDATE devices
				SET fp_hash = CASE WHEN ? != '' THEN ? ELSE fp_hash END,
				    hw_hash = CASE WHEN ? != '' THEN ? ELSE hw_hash END,
				    last_ip = CASE WHEN ? != '' THEN ? ELSE last_ip END,
				    user_agent = CASE WHEN ? != '' THEN ? ELSE user_agent END,
				    last_seen_at = ?
				WHERE id = ?`, fpHash, fpHash, hwHash, hwHash, ip, ip, ua, ua, now, verifiedDevID)
			return verifiedDevID, nil
		}
	}

	devID := newID("dev")
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO devices (id, fp_hash, hw_hash, first_ip, last_ip, user_agent, created_at, last_seen_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		devID, fpHash, hwHash, ip, ip, ua, now, now); err != nil {
		return "", err
	}
	return devID, nil
}

func isDeviceTrialClaimedTx(ctx context.Context, q queryRunner, deviceID, fpHash string) bool {
	if deviceID != "" {
		var tmp string
		if err := q.QueryRowContext(ctx, `SELECT device_id FROM device_trial_claims WHERE device_id = ?`, deviceID).Scan(&tmp); err == nil {
			return true
		}
	}
	fpHash = sanitizeHash(fpHash)
	if fpHash != "" {
		var tmp string
		if err := q.QueryRowContext(ctx, `SELECT device_id FROM device_trial_claims WHERE fp_hash = ? LIMIT 1`, fpHash).Scan(&tmp); err == nil {
			return true
		}
	}
	return false
}

func (s *Store) getUserSubscriptionTx(ctx context.Context, q queryRunner, userID string, now int64) *collegehub.SubscriptionSummary {
	var sub collegehub.SubscriptionSummary
	var autoRenew int
	err := q.QueryRowContext(ctx, `
		SELECT id, product_id, status, auto_renew, channel_agreement_no, anchor_day,
		       current_period_start, current_period_end, monthly_credits_quota
		FROM subscriptions WHERE user_id = ?`, userID).
		Scan(&sub.ID, &sub.ProductID, &sub.Status, &autoRenew, &sub.ChannelAgreementNo, &sub.AnchorDay,
			&sub.CurrentPeriodStart, &sub.CurrentPeriodEnd, &sub.MonthlyCreditsQuota)
	if err != nil {
		return nil
	}
	sub.AutoRenew = autoRenew != 0
	if sub.Status == "active" && sub.CurrentPeriodEnd <= now {
		sub.Status = "expired"
	}
	sub.CurrentPeriodEndBJ = FormatBJ(sub.CurrentPeriodEnd)
	return &sub
}

func (s *Store) ResolveActor(ctx context.Context, auth *AuthManager, req collegehub.ResolveActorRequest) (*collegehub.Actor, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.Now().Unix()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var verifiedDevID string
	if auth != nil && req.DeviceToken != "" {
		if id, ok := auth.VerifyDeviceToken(req.DeviceToken); ok {
			verifiedDevID = id
		}
	}
	devID, err := s.ensureDeviceTx(ctx, tx, verifiedDevID, req.FPHash, req.HWHash, req.IP, req.UserAgent, now)
	if err != nil {
		return nil, err
	}

	var storedFP string
	_ = tx.QueryRowContext(ctx, `SELECT fp_hash FROM devices WHERE id = ?`, devID).Scan(&storedFP)
	fp := sanitizeHash(req.FPHash)
	if fp == "" {
		fp = storedFP
	}
	deviceClaimed := isDeviceTrialClaimedTx(ctx, tx, devID, fp)

	actor := &collegehub.Actor{
		DeviceID:           devID,
		DeviceTrialClaimed: deviceClaimed,
		TrialGiftCredits:   30,
		HubBaseURL:         "/college",
	}
	if auth != nil {
		actor.DeviceToken = auth.SignDeviceToken(devID)
	}
	var giftVal string
	if tx.QueryRowContext(ctx, `SELECT value FROM hub_settings WHERE key = 'trial_gift_credits'`).Scan(&giftVal) == nil {
		if n, err := strconv.Atoi(strings.TrimSpace(giftVal)); err == nil && n >= 0 {
			actor.TrialGiftCredits = n
		}
	}

	// Load app pricing rules if requested.
	if req.AppID != "" {
		rows, err := tx.QueryContext(ctx, `SELECT app_id, action_type, credits, label, version FROM pricing_rules WHERE app_id = ?`, req.AppID)
		if err == nil {
			pm := map[string]collegehub.PricingRule{}
			for rows.Next() {
				var r collegehub.PricingRule
				if rows.Scan(&r.AppID, &r.ActionType, &r.Credits, &r.Label, &r.Version) == nil {
					pm[r.ActionType] = r
				}
			}
			rows.Close()
			actor.AppPricing = pm
		}
	}

	// Resolve session -> active user.
	if tok := strings.TrimSpace(req.SessionToken); tok != "" {
		var u collegehub.UserSummary
		var trialInt int
		var sessExp, revokedAt int64
		err := tx.QueryRowContext(ctx, `
			SELECT u.id, u.email, u.status, u.trial_claimed, u.deactivated_at, u.recovered_at, u.created_at, u.last_seen_at,
			       s.expires_at, s.revoked_at
			FROM user_sessions s
			JOIN users u ON u.id = s.user_id
			WHERE s.token_hash = ?`, HashToken(tok)).
			Scan(&u.ID, &u.Email, &u.Status, &trialInt, &u.DeactivatedAt, &u.RecoveredAt, &u.CreatedAtUnix, &u.LastSeenAtUnix,
				&sessExp, &revokedAt)
		if err == nil && revokedAt == 0 && sessExp > now && u.Status == collegehub.UserStatusActive {
			u.MaskedEmail = MaskEmail(u.Email)
			u.TrialClaimed = trialInt != 0
			actor.LoggedIn = true
			actor.User = &u
			_, _ = tx.ExecContext(ctx, `UPDATE users SET last_seen_at = ? WHERE id = ?`, now, u.ID)
			_, _ = expireUserGrantsTx(ctx, tx, s, u.ID, now)
			bal, _ := s.getBalanceQuery(ctx, tx, u.ID, now)
			actor.Balance = bal
			actor.Subscription = s.getUserSubscriptionTx(ctx, tx, u.ID, now)
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return actor, nil
}

// PrepareEmailCode validates email & cooldown and records a hashed 6-digit OTP.
func (s *Store) PrepareEmailCode(ctx context.Context, auth *AuthManager, req collegehub.SendCodeRequest) (code string, resp *collegehub.SendCodeResponse, err error) {
	email, err := NormalizeEmail(req.Email)
	if err != nil {
		return "", nil, err
	}
	purpose := strings.TrimSpace(req.Purpose)
	if purpose == "" {
		purpose = "login"
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.Now().Unix()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", nil, err
	}
	defer tx.Rollback()

	var verifiedDevID string
	if auth != nil && req.DeviceToken != "" {
		if id, ok := auth.VerifyDeviceToken(req.DeviceToken); ok {
			verifiedDevID = id
		}
	}
	devID, err := s.ensureDeviceTx(ctx, tx, verifiedDevID, req.FPHash, "", req.IP, req.UserAgent, now)
	if err != nil {
		return "", nil, err
	}

	// Check 60-second cooldown for this email+purpose.
	var lastCreated int64
	if err := tx.QueryRowContext(ctx, `
		SELECT created_at FROM email_verification_codes
		WHERE email = ? AND purpose = ? ORDER BY id DESC LIMIT 1`, email, purpose).Scan(&lastCreated); err == nil {
		if now-lastCreated < codeCooldownSec {
			return "", nil, ErrCodeCooldown
		}
	}

	// Determine account state for UI messaging.
	userStatus := "new"
	var dbStatus string
	if err := tx.QueryRowContext(ctx, `SELECT status FROM users WHERE email = ?`, email).Scan(&dbStatus); err == nil {
		if dbStatus == collegehub.UserStatusActive {
			userStatus = "active"
		} else if dbStatus == collegehub.UserStatusDeactivated {
			userStatus = "deactivated"
		}
	}

	code = NewSixDigitCode()
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO email_verification_codes (email, purpose, code_hash, device_id, ip, expires_at, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		email, purpose, HashToken(email+":"+purpose+":"+code), devID, req.IP, now+codeTTLSec, now); err != nil {
		return "", nil, err
	}

	var storedFP string
	_ = tx.QueryRowContext(ctx, `SELECT fp_hash FROM devices WHERE id = ?`, devID).Scan(&storedFP)
	fp := sanitizeHash(req.FPHash)
	if fp == "" {
		fp = storedFP
	}
	trialAvail := !isDeviceTrialClaimedTx(ctx, tx, devID, fp)
	gift := 30
	var giftVal string
	if tx.QueryRowContext(ctx, `SELECT value FROM hub_settings WHERE key = 'trial_gift_credits'`).Scan(&giftVal) == nil {
		if n, err := strconv.Atoi(strings.TrimSpace(giftVal)); err == nil && n >= 0 {
			gift = n
		}
	}

	if err := tx.Commit(); err != nil {
		return "", nil, err
	}
	return code, &collegehub.SendCodeResponse{
		OK:                   true,
		Email:                email,
		UserStatus:           userStatus,
		DeviceTrialAvailable: trialAvail,
		TrialGiftCredits:     gift,
		CooldownSec:          codeCooldownSec,
	}, nil
}

func (s *Store) InvalidateUnusedCodes(ctx context.Context, email, purpose string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if purpose == "" {
		purpose = "login"
	}
	_, _ = s.db.ExecContext(ctx, `UPDATE email_verification_codes SET used = 1 WHERE email = ? AND purpose = ? AND used = 0`,
		strings.ToLower(strings.TrimSpace(email)), purpose)
}

func consumeEmailCodeTx(ctx context.Context, tx *sql.Tx, email, purpose, code string, now int64) error {
	var id int64
	var codeHash string
	var attempts int
	var expiresAt int64
	err := tx.QueryRowContext(ctx, `
		SELECT id, code_hash, attempts, expires_at
		FROM email_verification_codes
		WHERE email = ? AND purpose = ? AND used = 0
		ORDER BY id DESC LIMIT 1`, email, purpose).Scan(&id, &codeHash, &attempts, &expiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrInvalidCode
	}
	if err != nil {
		return err
	}
	if expiresAt <= now || attempts >= codeMaxAttempts {
		_, _ = tx.ExecContext(ctx, `UPDATE email_verification_codes SET used = 1 WHERE id = ?`, id)
		return ErrInvalidCode
	}
	want := HashToken(email + ":" + purpose + ":" + strings.TrimSpace(code))
	if subtle.ConstantTimeCompare([]byte(want), []byte(codeHash)) != 1 {
		_, _ = tx.ExecContext(ctx, `UPDATE email_verification_codes SET attempts = attempts + 1, used = CASE WHEN attempts + 1 >= ? THEN 1 ELSE 0 END WHERE id = ?`, codeMaxAttempts, id)
		return ErrInvalidCode
	}
	_, err = tx.ExecContext(ctx, `UPDATE email_verification_codes SET used = 1 WHERE id = ?`, id)
	return err
}

func createSessionTx(ctx context.Context, tx *sql.Tx, userID, deviceID, ip, ua string, now int64) (string, error) {
	rawSess := NewRandomToken(32)
	_, err := tx.ExecContext(ctx, `
		INSERT INTO user_sessions (token_hash, user_id, device_id, ip, user_agent, expires_at, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		HashToken(rawSess), userID, deviceID, ip, truncateStr(ua, 256), now+sessionTTLSec, now)
	if err != nil {
		return "", err
	}
	_, _ = tx.ExecContext(ctx, `UPDATE users SET last_login_ip = ?, last_seen_at = ? WHERE id = ?`, ip, now, userID)
	return rawSess, nil
}

func createTicketTx(ctx context.Context, tx *sql.Tx, kind, email, userID, deviceID, returnTo string, now int64) (string, error) {
	raw := NewRandomToken(24)
	_, err := tx.ExecContext(ctx, `
		INSERT INTO auth_tickets (token_hash, kind, email, user_id, device_id, return_to, expires_at, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		HashToken(raw), kind, email, userID, deviceID, collegehub.SanitizeReturnTo(returnTo), now+ticketTTLSec, now)
	if err != nil {
		return "", err
	}
	return raw, nil
}

// VerifyCodeForWorkbench verifies an OTP sent from a workbench or login form:
// - active user -> logs in immediately
// - new email -> issues a 10-minute register ticket + redirectUrl to /college/register
// - deactivated user -> issues a 10-minute recover ticket + redirectUrl to /college/recover
func (s *Store) VerifyCodeForWorkbench(ctx context.Context, auth *AuthManager, req collegehub.VerifyCodeRequest) (*collegehub.VerifyCodeResponse, error) {
	email, err := NormalizeEmail(req.Email)
	if err != nil {
		return nil, err
	}
	code := strings.TrimSpace(req.Code)
	if len(code) != 6 {
		return nil, ErrInvalidCode
	}
	returnTo := collegehub.SanitizeReturnTo(req.ReturnTo)

	s.mu.Lock()
	locked := true
	unlock := func() {
		if locked {
			locked = false
			s.mu.Unlock()
		}
	}
	defer unlock()

	now := s.Now().Unix()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if err := consumeEmailCodeTx(ctx, tx, email, "login", code, now); err != nil {
		// Commit failed attempt increment before returning ErrInvalidCode.
		_ = tx.Commit()
		return nil, err
	}

	var verifiedDevID string
	if auth != nil && req.DeviceToken != "" {
		if id, ok := auth.VerifyDeviceToken(req.DeviceToken); ok {
			verifiedDevID = id
		}
	}
	devID, err := s.ensureDeviceTx(ctx, tx, verifiedDevID, req.FPHash, req.HWHash, req.IP, req.UserAgent, now)
	if err != nil {
		return nil, err
	}

	var storedFP string
	_ = tx.QueryRowContext(ctx, `SELECT fp_hash FROM devices WHERE id = ?`, devID).Scan(&storedFP)
	fp := sanitizeHash(req.FPHash)
	if fp == "" {
		fp = storedFP
	}
	trialAvail := !isDeviceTrialClaimedTx(ctx, tx, devID, fp)
	gift := 30
	var giftVal string
	if tx.QueryRowContext(ctx, `SELECT value FROM hub_settings WHERE key = 'trial_gift_credits'`).Scan(&giftVal) == nil {
		if n, err := strconv.Atoi(strings.TrimSpace(giftVal)); err == nil && n >= 0 {
			gift = n
		}
	}

	var signedDev string
	if auth != nil {
		signedDev = auth.SignDeviceToken(devID)
	}

	var uid, status string
	err = tx.QueryRowContext(ctx, `SELECT id, status FROM users WHERE email = ?`, email).Scan(&uid, &status)
	if err == nil && status == collegehub.UserStatusActive {
		rawSess, err := createSessionTx(ctx, tx, uid, devID, req.IP, req.UserAgent, now)
		if err != nil {
			return nil, err
		}
		if err := tx.Commit(); err != nil {
			return nil, err
		}
		// Release mutex before calling ResolveActor (which acquires s.mu).
		unlock()
		actor, _ := s.ResolveActor(ctx, auth, collegehub.ResolveActorRequest{
			SessionToken: rawSess,
			DeviceToken:  signedDev,
			FPHash:       fp,
			IP:           req.IP,
			UserAgent:    req.UserAgent,
			AppID:        req.AppID,
		})
		return &collegehub.VerifyCodeResponse{
			OK:                   true,
			Action:               "logged_in",
			SessionToken:         rawSess,
			DeviceToken:          signedDev,
			DeviceTrialAvailable: trialAvail,
			TrialGiftCredits:     gift,
			Actor:                actor,
		}, nil
	}

	if err == nil && status == collegehub.UserStatusDeactivated {
		ticket, err := createTicketTx(ctx, tx, "recover", email, uid, devID, returnTo, now)
		if err != nil {
			return nil, err
		}
		if err := tx.Commit(); err != nil {
			return nil, err
		}
		redir := fmt.Sprintf("/college/recover?ticket=%s&return_to=%s", url.QueryEscape(ticket), url.QueryEscape(returnTo))
		return &collegehub.VerifyCodeResponse{
			OK:                   true,
			Action:               "need_recover",
			DeviceToken:          signedDev,
			Ticket:               ticket,
			RedirectURL:          redir,
			DeviceTrialAvailable: trialAvail,
			TrialGiftCredits:     gift,
		}, nil
	}

	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	// Brand new email -> issue register ticket.
	ticket, err := createTicketTx(ctx, tx, "register", email, "", devID, returnTo, now)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	redir := fmt.Sprintf("/college/register?ticket=%s&return_to=%s", url.QueryEscape(ticket), url.QueryEscape(returnTo))
	return &collegehub.VerifyCodeResponse{
		OK:                   true,
		Action:               "need_register",
		DeviceToken:          signedDev,
		Ticket:               ticket,
		RedirectURL:          redir,
		DeviceTrialAvailable: trialAvail,
		TrialGiftCredits:     gift,
	}, nil
}

type TicketInspection struct {
	Kind                 string                          `json:"kind"`
	Email                string                          `json:"email"`
	ReturnTo             string                          `json:"returnTo"`
	DeviceTrialAvailable bool                            `json:"deviceTrialAvailable"`
	TrialGiftCredits     int                             `json:"trialGiftCredits"`
	DeactivatedAtBJ      string                          `json:"deactivatedAtBj,omitempty"`
	Balance              *collegehub.CreditBalance       `json:"balance,omitempty"`
	Subscription         *collegehub.SubscriptionSummary `json:"subscription,omitempty"`
}

func (s *Store) InspectAuthTicket(ctx context.Context, rawTicket, fpHash string) (*TicketInspection, error) {
	if strings.TrimSpace(rawTicket) == "" {
		return nil, ErrInvalidTicket
	}
	now := s.Now().Unix()
	var kind, email, uid, devID, returnTo string
	var used int
	var exp int64
	err := s.db.QueryRowContext(ctx, `
		SELECT kind, email, user_id, device_id, return_to, used, expires_at
		FROM auth_tickets WHERE token_hash = ?`, HashToken(strings.TrimSpace(rawTicket))).
		Scan(&kind, &email, &uid, &devID, &returnTo, &used, &exp)
	if err != nil || used != 0 || exp <= now {
		return nil, ErrInvalidTicket
	}

	var storedFP string
	_ = s.db.QueryRowContext(ctx, `SELECT fp_hash FROM devices WHERE id = ?`, devID).Scan(&storedFP)
	fp := sanitizeHash(fpHash)
	if fp == "" {
		fp = storedFP
	}
	info := &TicketInspection{
		Kind:                 kind,
		Email:                email,
		ReturnTo:             collegehub.SanitizeReturnTo(returnTo),
		DeviceTrialAvailable: !isDeviceTrialClaimedTx(ctx, s.db, devID, fp),
		TrialGiftCredits:     s.GetTrialGiftCredits(ctx),
	}
	if kind == "recover" && uid != "" {
		var deactAt int64
		_ = s.db.QueryRowContext(ctx, `SELECT deactivated_at FROM users WHERE id = ?`, uid).Scan(&deactAt)
		info.DeactivatedAtBJ = FormatBJ(deactAt)
		bal, _ := s.getBalanceQuery(ctx, s.db, uid, now)
		info.Balance = &bal
		info.Subscription = s.getUserSubscriptionTx(ctx, s.db, uid, now)
	}
	return info, nil
}

type CompleteRegistrationInput struct {
	Ticket      string
	Email       string
	Code        string
	DeviceToken string
	FPHash      string
	HWHash      string
	IP          string
	UserAgent   string
	ReturnTo    string
}

type CompleteRegistrationResult struct {
	Action           string `json:"action"` // registered | logged_in | need_recover
	UserID           string `json:"userId,omitempty"`
	Email            string `json:"email"`
	SessionToken     string `json:"-"`
	DeviceToken      string `json:"-"`
	TrialGranted     int    `json:"trialGranted"`
	DeviceAlreadyGot bool   `json:"deviceAlreadyGot"`
	ReturnTo         string `json:"returnTo"`
	RedirectURL      string `json:"redirectUrl,omitempty"`
	Message          string `json:"message"`
}

// CompleteRegistration handles account creation on /college/register via either a short-lived
// reg_ticket OR direct email+6-digit code. Atomic transaction enforces dual trial uniqueness:
// (user_id once) AND (device_id / fp_hash once across the entire platform).
func (s *Store) CompleteRegistration(ctx context.Context, auth *AuthManager, in CompleteRegistrationInput) (*CompleteRegistrationResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.Now().Unix()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var email, devID, returnTo string
	returnTo = collegehub.SanitizeReturnTo(in.ReturnTo)

	if strings.TrimSpace(in.Ticket) != "" {
		var kind, ticketUID string
		var used int
		var exp int64
		err := tx.QueryRowContext(ctx, `
			SELECT kind, email, user_id, device_id, return_to, used, expires_at
			FROM auth_tickets WHERE token_hash = ?`, HashToken(strings.TrimSpace(in.Ticket))).
			Scan(&kind, &email, &ticketUID, &devID, &returnTo, &used, &exp)
		if err != nil || used != 0 || exp <= now || kind != "register" {
			return nil, ErrInvalidTicket
		}
		if _, err := tx.ExecContext(ctx, `UPDATE auth_tickets SET used = 1 WHERE token_hash = ?`, HashToken(strings.TrimSpace(in.Ticket))); err != nil {
			return nil, err
		}
		returnTo = collegehub.SanitizeReturnTo(returnTo)
	} else {
		var nErr error
		email, nErr = NormalizeEmail(in.Email)
		if nErr != nil {
			return nil, nErr
		}
		if len(strings.TrimSpace(in.Code)) != 6 {
			return nil, ErrInvalidCode
		}
		// Accept either 'login' or 'register' purpose codes so users can verify seamlessly on /college/register.
		if err := consumeEmailCodeTx(ctx, tx, email, "register", in.Code, now); err != nil {
			if err2 := consumeEmailCodeTx(ctx, tx, email, "login", in.Code, now); err2 != nil {
				_ = tx.Commit()
				return nil, ErrInvalidCode
			}
		}
	}

	var verifiedDevID string
	if devID != "" {
		verifiedDevID = devID
	} else if auth != nil && in.DeviceToken != "" {
		if id, ok := auth.VerifyDeviceToken(in.DeviceToken); ok {
			verifiedDevID = id
		}
	}
	devID, err = s.ensureDeviceTx(ctx, tx, verifiedDevID, in.FPHash, in.HWHash, in.IP, in.UserAgent, now)
	if err != nil {
		return nil, err
	}
	var signedDev string
	if auth != nil {
		signedDev = auth.SignDeviceToken(devID)
	}

	// Check if email already exists (concurrent register protection & anti-duplicate rule).
	var existingUID, existingStatus string
	err = tx.QueryRowContext(ctx, `SELECT id, status FROM users WHERE email = ?`, email).Scan(&existingUID, &existingStatus)
	if err == nil {
		if existingStatus == collegehub.UserStatusActive {
			rawSess, err := createSessionTx(ctx, tx, existingUID, devID, in.IP, in.UserAgent, now)
			if err != nil {
				return nil, err
			}
			if err := tx.Commit(); err != nil {
				return nil, err
			}
			return &CompleteRegistrationResult{
				Action:       "logged_in",
				UserID:       existingUID,
				Email:        email,
				SessionToken: rawSess,
				DeviceToken:  signedDev,
				ReturnTo:     returnTo,
				Message:      "该邮箱已注册，已为你直接登录",
			}, nil
		}
		if existingStatus == collegehub.UserStatusDeactivated {
			ticket, err := createTicketTx(ctx, tx, "recover", email, existingUID, devID, returnTo, now)
			if err != nil {
				return nil, err
			}
			if err := tx.Commit(); err != nil {
				return nil, err
			}
			redir := fmt.Sprintf("/college/recover?ticket=%s&return_to=%s", url.QueryEscape(ticket), url.QueryEscape(returnTo))
			return &CompleteRegistrationResult{
				Action:      "need_recover",
				Email:       email,
				DeviceToken: signedDev,
				ReturnTo:    returnTo,
				RedirectURL: redir,
				Message:     "该邮箱账号已停用，请确认恢复原账号",
			}, nil
		}
	} else if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	// Create new user and atomically evaluate dual-uniqueness trial grant.
	uid := newID("usr")
	var storedFP string
	_ = tx.QueryRowContext(ctx, `SELECT fp_hash FROM devices WHERE id = ?`, devID).Scan(&storedFP)
	fp := sanitizeHash(in.FPHash)
	if fp == "" {
		fp = storedFP
	}

	deviceAlreadyClaimed := isDeviceTrialClaimedTx(ctx, tx, devID, fp)
	giftAmount := 30
	var giftVal string
	if tx.QueryRowContext(ctx, `SELECT value FROM hub_settings WHERE key = 'trial_gift_credits'`).Scan(&giftVal) == nil {
		if n, err := strconv.Atoi(strings.TrimSpace(giftVal)); err == nil && n >= 0 {
			giftAmount = n
		}
	}

	trialFlag := 0
	granted := 0
	if !deviceAlreadyClaimed && giftAmount > 0 {
		trialFlag = 1
		granted = giftAmount
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO users (id, email, status, trial_claimed, register_ip, last_login_ip, last_seen_at, created_at)
		VALUES (?, ?, 'active', ?, ?, ?, ?, ?)`,
		uid, email, trialFlag, in.IP, in.IP, now, now); err != nil {
		return nil, err
	}

	if granted > 0 {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO device_trial_claims (device_id, fp_hash, claimed_by_user_id, granted_credits, claimed_ip, claimed_at)
			VALUES (?, ?, ?, ?, ?, ?)`,
			devID, fp, uid, granted, in.IP, now); err != nil {
			return nil, err
		}
		grantID := newID("grt")
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO credit_grants (
				id, user_id, source_type, source_ref_id, initial_credits, available_credits,
				expires_at, priority, status, note, created_at, updated_at
			) VALUES (?, ?, 'trial_gift', ?, ?, ?, NULL, ?, 'active', '新用户注册体验赠分（永久有效）', ?, ?)`,
			grantID, uid, "trial:"+uid, granted, granted, PriorityTrialOrCompensate, now, now); err != nil {
			return nil, err
		}
		if err := insertLedgerTx(ctx, tx, uid, collegehub.AppHub, "grant", granted, granted, grantID, "system",
			fmt.Sprintf("新用户注册领取 %d 永久体验积分", granted), now); err != nil {
			return nil, err
		}
	}

	rawSess, err := createSessionTx(ctx, tx, uid, devID, in.IP, in.UserAgent, now)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	msg := fmt.Sprintf("注册成功，已赠送 %d 永久体验积分！", granted)
	if deviceAlreadyClaimed {
		msg = "注册成功！当前设备已领取过全平台体验赠分，本次不再重复赠送。"
	}
	return &CompleteRegistrationResult{
		Action:           "registered",
		UserID:           uid,
		Email:            email,
		SessionToken:     rawSess,
		DeviceToken:      signedDev,
		TrialGranted:     granted,
		DeviceAlreadyGot: deviceAlreadyClaimed,
		ReturnTo:         returnTo,
		Message:          msg,
	}, nil
}

type RecoveryResult struct {
	UserID       string                   `json:"userId"`
	Email        string                   `json:"email"`
	SessionToken string                   `json:"-"`
	DeviceToken  string                   `json:"-"`
	ReturnTo     string                   `json:"returnTo"`
	Balance      collegehub.CreditBalance `json:"balance"`
}

// CompleteRecovery reactivates a deactivated user using a verified recover_ticket.
// Restores original user_id, remaining permanent & unexpired monthly credits, does NOT re-grant trial credits,
// and keeps auto_renew=false so user must explicitly re-enable if desired.
func (s *Store) CompleteRecovery(ctx context.Context, auth *AuthManager, rawTicket, fpHash, ip, ua string) (*RecoveryResult, error) {
	if strings.TrimSpace(rawTicket) == "" {
		return nil, ErrInvalidTicket
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.Now().Unix()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var kind, email, uid, devID, returnTo string
	var used int
	var exp int64
	err = tx.QueryRowContext(ctx, `
		SELECT kind, email, user_id, device_id, return_to, used, expires_at
		FROM auth_tickets WHERE token_hash = ?`, HashToken(strings.TrimSpace(rawTicket))).
		Scan(&kind, &email, &uid, &devID, &returnTo, &used, &exp)
	if err != nil || used != 0 || exp <= now || kind != "recover" || uid == "" {
		return nil, ErrInvalidTicket
	}
	if _, err := tx.ExecContext(ctx, `UPDATE auth_tickets SET used = 1 WHERE token_hash = ?`, HashToken(strings.TrimSpace(rawTicket))); err != nil {
		return nil, err
	}

	var curStatus string
	if err := tx.QueryRowContext(ctx, `SELECT status FROM users WHERE id = ?`, uid).Scan(&curStatus); err != nil {
		return nil, ErrNotFound
	}
	if curStatus == collegehub.UserStatusDeleted {
		return nil, ErrUserDeleted
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE users SET status = 'active', recovered_at = ?, last_seen_at = ?, last_login_ip = ?
		WHERE id = ?`, now, now, ip, uid); err != nil {
		return nil, err
	}
	// Ensure auto_renew stays disabled upon recovery.
	_, _ = tx.ExecContext(ctx, `UPDATE subscriptions SET auto_renew = 0, updated_at = ? WHERE user_id = ?`, now, uid)

	// Calendar kept ticking while deactivated: expire any monthly grants whose expires_at <= now.
	if _, err := expireUserGrantsTx(ctx, tx, s, uid, now); err != nil {
		return nil, err
	}

	devID, err = s.ensureDeviceTx(ctx, tx, devID, fpHash, "", ip, ua, now)
	if err != nil {
		return nil, err
	}
	rawSess, err := createSessionTx(ctx, tx, uid, devID, ip, ua, now)
	if err != nil {
		return nil, err
	}
	bal, err := s.getBalanceQuery(ctx, tx, uid, now)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	var signedDev string
	if auth != nil {
		signedDev = auth.SignDeviceToken(devID)
	}
	return &RecoveryResult{
		UserID:       uid,
		Email:        email,
		SessionToken: rawSess,
		DeviceToken:  signedDev,
		ReturnTo:     collegehub.SanitizeReturnTo(returnTo),
		Balance:      bal,
	}, nil
}

// DeactivateAccount verifies a fresh OTP (purpose="deactivate"), revokes all sessions,
// disables auto_renew, and marks the account deactivated. Permanent credits remain intact
// and monthly subscription periods continue ticking per calendar time.
func (s *Store) DeactivateAccount(ctx context.Context, userID, email, code string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.Now().Unix()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	email = strings.ToLower(strings.TrimSpace(email))
	if err := consumeEmailCodeTx(ctx, tx, email, "deactivate", code, now); err != nil {
		_ = tx.Commit()
		return err
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE users SET status = 'deactivated', deactivated_at = ?, last_seen_at = ?
		WHERE id = ? AND status = 'active'`, now, now, userID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE user_sessions SET revoked_at = ? WHERE user_id = ? AND revoked_at = 0`, now, userID); err != nil {
		return err
	}
	_, _ = tx.ExecContext(ctx, `UPDATE subscriptions SET auto_renew = 0, channel_agreement_no = '', updated_at = ? WHERE user_id = ?`, now, userID)

	return tx.Commit()
}

// DeleteAccountPermanently verifies a fresh OTP (purpose="delete"), revokes all sessions,
// revokes remaining unconsumed grants, anonymizes PII on users, and keeps anonymized financial records.
func (s *Store) DeleteAccountPermanently(ctx context.Context, userID, email, code string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.Now().Unix()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	email = strings.ToLower(strings.TrimSpace(email))
	if err := consumeEmailCodeTx(ctx, tx, email, "delete", code, now); err != nil {
		_ = tx.Commit()
		return err
	}

	var activeRes int
	_ = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM credit_reservations WHERE user_id = ? AND status = 'reserved'`, userID).Scan(&activeRes)
	if activeRes > 0 {
		return errors.New("您当前仍有进行中的冻结任务，请等待任务完成或取消后再执行永久删除")
	}

	// Revoke all sessions.
	if _, err := tx.ExecContext(ctx, `UPDATE user_sessions SET revoked_at = ? WHERE user_id = ? AND revoked_at = 0`, now, userID); err != nil {
		return err
	}
	// Disable subscription auto-renew and cancel subscription.
	_, _ = tx.ExecContext(ctx, `UPDATE subscriptions SET status = 'canceled', auto_renew = 0, channel_agreement_no = '', updated_at = ? WHERE user_id = ?`, now, userID)

	// Revoke remaining available credits on active grants.
	rows, err := tx.QueryContext(ctx, `SELECT id, available_credits FROM credit_grants WHERE user_id = ? AND status = 'active' AND available_credits > 0`, userID)
	if err == nil {
		type gRow struct {
			id    string
			avail int
		}
		var list []gRow
		for rows.Next() {
			var r gRow
			if rows.Scan(&r.id, &r.avail) == nil {
				list = append(list, r)
			}
		}
		rows.Close()
		for _, r := range list {
			_, _ = tx.ExecContext(ctx, `UPDATE credit_grants SET available_credits = 0, revoked_credits = revoked_credits + ?, status = 'revoked', updated_at = ? WHERE id = ?`, r.avail, now, r.id)
			_ = insertLedgerTx(ctx, tx, userID, collegehub.AppHub, "admin_adjust", -r.avail, 0, r.id, "user_delete", "账号永久删除清理剩余积分", now)
		}
	}

	// Remove recoverable email/legacy personal links, anonymize user record while preserving user_id for financial ledger integrity.
	_, _ = tx.ExecContext(ctx, `DELETE FROM user_legacy_links WHERE user_id = ?`, userID)
	_, _ = tx.ExecContext(ctx, `DELETE FROM auth_tickets WHERE user_id = ? OR email = ?`, userID, email)
	anonEmail := fmt.Sprintf("deleted_%s@deleted.local", userID)
	if _, err := tx.ExecContext(ctx, `
		UPDATE users
		SET email = ?, status = 'deleted', deleted_at = ?, register_ip = '', last_login_ip = '', last_seen_at = ?
		WHERE id = ?`, anonEmail, now, now, userID); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) LogoutSession(ctx context.Context, rawSessionToken string) error {
	tok := strings.TrimSpace(rawSessionToken)
	if tok == "" {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.Now().Unix()
	_, err := s.db.ExecContext(ctx, `UPDATE user_sessions SET revoked_at = ? WHERE token_hash = ? AND revoked_at = 0`, now, HashToken(tok))
	return err
}

func (s *Store) LogoutAllSessions(ctx context.Context, userID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.Now().Unix()
	_, err := s.db.ExecContext(ctx, `UPDATE user_sessions SET revoked_at = ? WHERE user_id = ? AND revoked_at = 0`, now, userID)
	return err
}
