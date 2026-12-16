package main

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

const (
	TrialGiftCredits     = 0   // 未登录访客不赠体验分，需邮箱注册后领取 50 积分
	RegisterGiftCredits  = 50  // 邮箱验证首次注册立赠 50 积分（可生成 5 张科研配图）
	CreditsPerFigure     = 100 // 每生成/微调 1 张图消耗 100 积分（线上价格以统一账户服务为准）
	MaxActiveJobsPerUser = 2   // 单用户最大并发任务数
)

type InsufficientCreditsError struct {
	Required  int
	Available int
}

func (e *InsufficientCreditsError) Error() string {
	return fmt.Sprintf("积分不足：本次生成需要 %d 积分，当前可用 %d 积分", e.Required, e.Available)
}

type DeviceBoundError struct {
	Code        string
	MaskedEmail string
	Message     string
}

func (e *DeviceBoundError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return fmt.Sprintf("当前设备已绑定账号 %s，每台设备仅限注册或登录一个账号", e.MaskedEmail)
}

type PricingInfo struct {
	CreditsPerFigure     int  `json:"creditsPerFigure"`
	RegisterGiftCredits  int  `json:"registerGiftCredits"`
	TrialGiftCredits     int  `json:"trialGiftCredits"`
	PaymentEnabled       bool `json:"paymentEnabled"`
	MaxActiveJobsPerUser int  `json:"maxActiveJobsPerUser"`
}

type UserDTO struct {
	ID                  string `json:"id"`
	Email               string `json:"email"`
	MaskedEmail         string `json:"maskedEmail"`
	Credits             int    `json:"credits"`
	FrozenCredits       int    `json:"frozenCredits"`
	TotalSpentCredits   int    `json:"totalSpentCredits"`
	TotalGeneratedCount int    `json:"totalGeneratedCount"`
	BoundDeviceID       string `json:"boundDeviceId,omitempty"`
	RegisterIP          string `json:"registerIp,omitempty"`
	LastLoginIP         string `json:"lastLoginIp,omitempty"`
	LastSeenAtUnix      int64  `json:"lastSeenAtUnix"`
	CreatedAtUnix       int64  `json:"createdAtUnix"`
}

type DeviceDTO struct {
	ID             string `json:"id"`
	FPHashPrefix   string `json:"fpHashPrefix"`
	FirstIP        string `json:"firstIp"`
	LastIP         string `json:"lastIp"`
	BoundUserID    string `json:"boundUserId,omitempty"`
	BoundUserEmail string `json:"boundUserEmail,omitempty"`
	LastSeenAtUnix int64  `json:"lastSeenAtUnix"`
	CreatedAtUnix  int64  `json:"createdAtUnix"`
}

type LedgerEntry struct {
	ID            int64  `json:"id"`
	UserID        string `json:"userId"`
	DeviceID      string `json:"deviceId,omitempty"`
	JobID         string `json:"jobId,omitempty"`
	Kind          string `json:"kind"`
	Delta         int    `json:"delta"`
	BalanceAfter  int    `json:"balanceAfter"`
	Note          string `json:"note"`
	CreatedAtUnix int64  `json:"createdAtUnix"`
}

type ActorProfile struct {
	DeviceID          string        `json:"deviceId"`
	LoggedIn          bool          `json:"loggedIn"`
	IsAdmin           bool          `json:"isAdmin"`
	User              *UserDTO      `json:"user,omitempty"`
	DeviceBoundEmail  string        `json:"deviceBoundEmail,omitempty"`
	Credits           int           `json:"credits"`
	FrozenCredits     int           `json:"frozenCredits"`
	TotalSpentCredits int           `json:"totalSpentCredits"`
	Pricing           PricingInfo   `json:"pricing"`
	RecentLedger      []LedgerEntry `json:"recentLedger"`
}

type ResolveActorInput struct {
	SessionToken     string
	VerifiedDeviceID string
	FPHash           string
	IP               string
	UserAgent        string
	IsAdmin          bool
}

func DefaultPricing() PricingInfo {
	return PricingInfo{
		CreditsPerFigure:     CreditsPerFigure,
		RegisterGiftCredits:  RegisterGiftCredits,
		TrialGiftCredits:     TrialGiftCredits,
		PaymentEnabled:       false,
		MaxActiveJobsPerUser: MaxActiveJobsPerUser,
	}
}

func MaskEmail(email string) string {
	at := strings.IndexByte(email, '@')
	if at <= 0 {
		return email
	}
	local := email[:at]
	domain := email[at:]
	if len(local) <= 2 {
		return local[:1] + "***" + domain
	}
	return local[:1] + "***" + local[len(local)-1:] + domain
}

// ResolveOrCreateActor resolves the caller's device via 4-layer anchors (cookie -> X-Device-Token -> session -> fp_hash+IP)
// and active user session while enforcing the 1-machine-1-account invariant.
func (s *Store) ResolveOrCreateActor(ctx context.Context, in ResolveActorInput) (*ActorProfile, error) {
	now := time.Now().Unix()
	fp := sanitizeFPHash(in.FPHash)
	ip := strings.TrimSpace(in.IP)
	ua := truncateStr(strings.TrimSpace(in.UserAgent), 240)

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var sessUser *UserDTO
	var sessDeviceID string
	if tok := strings.TrimSpace(in.SessionToken); tok != "" {
		th := HashToken(tok)
		var u UserDTO
		var exp int64
		err := tx.QueryRowContext(ctx, `
			SELECT u.id, u.email, u.credits, u.frozen_credits, u.total_spent_credits,
			       u.total_generated_count, u.bound_device_id, u.register_ip, u.last_login_ip,
			       u.last_seen_at, u.created_at, s.device_id, s.expires_at
			FROM user_sessions s
			JOIN users u ON u.id = s.user_id
			WHERE s.token_hash = ?`, th).Scan(
			&u.ID, &u.Email, &u.Credits, &u.FrozenCredits, &u.TotalSpentCredits,
			&u.TotalGeneratedCount, &u.BoundDeviceID, &u.RegisterIP, &u.LastLoginIP,
			&u.LastSeenAtUnix, &u.CreatedAtUnix, &sessDeviceID, &exp,
		)
		if err == nil && exp > now {
			u.MaskedEmail = MaskEmail(u.Email)
			sessUser = &u
		} else if err == nil && exp <= now {
			_, _ = tx.ExecContext(ctx, `DELETE FROM user_sessions WHERE token_hash = ?`, th)
		}
	}

	var devID string
	var devBoundUser sql.NullString
	var existingFP string

	tryLoadDevice := func(candidateID string) bool {
		if candidateID == "" {
			return false
		}
		err := tx.QueryRowContext(ctx, `
			SELECT id, fp_hash, bound_user_id FROM devices WHERE id = ?`, candidateID).
			Scan(&devID, &existingFP, &devBoundUser)
		return err == nil
	}

	found := tryLoadDevice(strings.TrimSpace(in.VerifiedDeviceID))
	if !found && sessDeviceID != "" {
		found = tryLoadDevice(sessDeviceID)
	}
	if !found && len(fp) >= 16 && ip != "" {
		var matchedID string
		err := tx.QueryRowContext(ctx, `
			SELECT id FROM devices
			WHERE fp_hash = ? AND (last_ip = ? OR first_ip = ?)
			ORDER BY CASE WHEN bound_user_id IS NOT NULL THEN 0 ELSE 1 END, created_at ASC
			LIMIT 1`, fp, ip, ip).Scan(&matchedID)
		if err == nil && matchedID != "" {
			found = tryLoadDevice(matchedID)
		}
	}

	if !found {
		devID = newID("dev")
		_, err := tx.ExecContext(ctx, `
			INSERT INTO devices (id, fp_hash, first_ip, last_ip, user_agent, last_seen_at, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?)`,
			devID, fp, ip, ip, ua, now, now,
		)
		if err != nil {
			return nil, fmt.Errorf("insert device: %w", err)
		}
	} else {
		newFP := existingFP
		if fp != "" {
			newFP = fp
		}
		_, _ = tx.ExecContext(ctx, `
			UPDATE devices
			SET fp_hash = ?,
			    last_ip = CASE WHEN ? != '' THEN ? ELSE last_ip END,
			    user_agent = CASE WHEN ? != '' THEN ? ELSE user_agent END,
			    last_seen_at = ?
			WHERE id = ?`,
			newFP, ip, ip, ua, ua, now, devID,
		)
	}

	// Enforce 1-device-1-account invariant on active sessions
	if sessUser != nil {
		deviceMismatch := devBoundUser.Valid && devBoundUser.String != "" && devBoundUser.String != sessUser.ID
		userMismatch := sessUser.BoundDeviceID != "" && sessUser.BoundDeviceID != devID
		if deviceMismatch || userMismatch {
			if tok := strings.TrimSpace(in.SessionToken); tok != "" {
				_, _ = tx.ExecContext(ctx, `DELETE FROM user_sessions WHERE token_hash = ?`, HashToken(tok))
			}
			sessUser = nil
		} else {
			_, _ = tx.ExecContext(ctx, `UPDATE users SET last_seen_at = ? WHERE id = ?`, now, sessUser.ID)
		}
	}

	var boundEmailMasked string
	if devBoundUser.Valid && devBoundUser.String != "" {
		var bEmail string
		if err := tx.QueryRowContext(ctx, `SELECT email FROM users WHERE id = ?`, devBoundUser.String).Scan(&bEmail); err == nil && bEmail != "" {
			boundEmailMasked = MaskEmail(bEmail)
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	prof := &ActorProfile{
		DeviceID:         devID,
		LoggedIn:         sessUser != nil,
		IsAdmin:          in.IsAdmin,
		User:             sessUser,
		DeviceBoundEmail: boundEmailMasked,
		Pricing:          DefaultPricing(),
		RecentLedger:     []LedgerEntry{},
	}
	if sessUser != nil {
		prof.Credits = sessUser.Credits
		prof.FrozenCredits = sessUser.FrozenCredits
		prof.TotalSpentCredits = sessUser.TotalSpentCredits
		prof.RecentLedger, _ = s.ListUserLedger(ctx, sessUser.ID, 15)
	}
	return prof, nil
}

func (s *Store) ListUserLedger(ctx context.Context, userID string, limit int) ([]LedgerEntry, error) {
	if limit <= 0 || limit > 100 {
		limit = 15
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, user_id, COALESCE(device_id, ''), COALESCE(job_id, ''),
		       kind, delta, balance_after, note, created_at
		FROM credit_ledger
		WHERE user_id = ?
		ORDER BY id DESC LIMIT ?`, userID, limit)
	if err != nil {
		return []LedgerEntry{}, err
	}
	defer rows.Close()

	out := []LedgerEntry{}
	for rows.Next() {
		var e LedgerEntry
		if err := rows.Scan(&e.ID, &e.UserID, &e.DeviceID, &e.JobID, &e.Kind, &e.Delta, &e.BalanceAfter, &e.Note, &e.CreatedAtUnix); err != nil {
			return out, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// PrepareEmailCode enforces bidirectional 1-machine-1-account lock and cooldowns before issuing a 6-digit OTP.
func (s *Store) PrepareEmailCode(ctx context.Context, deviceID, email, rawCode, ip string) (isNewUser bool, err error) {
	now := time.Now().Unix()
	normEmail := strings.ToLower(strings.TrimSpace(email))

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()

	// 1. Device -> User check: has this machine already bound a different account?
	var boundUID sql.NullString
	err = tx.QueryRowContext(ctx, `SELECT bound_user_id FROM devices WHERE id = ?`, deviceID).Scan(&boundUID)
	if err != nil && err != sql.ErrNoRows {
		return false, err
	}
	if boundUID.Valid && boundUID.String != "" {
		var boundEmail string
		if err := tx.QueryRowContext(ctx, `SELECT email FROM users WHERE id = ?`, boundUID.String).Scan(&boundEmail); err == nil && boundEmail != "" {
			if !strings.EqualFold(boundEmail, normEmail) {
				return false, &DeviceBoundError{
					Code:        "DEVICE_BOUND_OTHER",
					MaskedEmail: MaskEmail(boundEmail),
					Message:     fmt.Sprintf("当前设备已绑定账号 %s，每台设备仅限注册或登录一个账号", MaskEmail(boundEmail)),
				}
			}
		}
	}

	// 2. User -> Device check: if email already exists, is it bound to a different machine?
	var existingUID, existingBoundDev string
	err = tx.QueryRowContext(ctx, `SELECT id, bound_device_id FROM users WHERE email = ?`, normEmail).Scan(&existingUID, &existingBoundDev)
	if err == sql.ErrNoRows {
		isNewUser = true
	} else if err != nil {
		return false, err
	} else if existingBoundDev != "" && existingBoundDev != deviceID {
		return false, &DeviceBoundError{
			Code:        "ACCOUNT_BOUND_OTHER_DEVICE",
			MaskedEmail: MaskEmail(normEmail),
			Message:     "该邮箱账号已绑定其他设备，每台设备仅限绑定一个账号；如需更换电脑请联系管理员解绑",
		}
	}

	// 3. Cooldown (55s per email/device) & IP rate limit (10/hour)
	var recent int
	_ = tx.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM email_verification_codes
		WHERE used = 0 AND (email = ? OR (device_id != '' AND device_id = ?)) AND created_at > ?`,
		normEmail, deviceID, now-55).Scan(&recent)
	if recent > 0 {
		return false, ErrCodeCooldown
	}
	if ip != "" {
		var ipHourCount int
		_ = tx.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM email_verification_codes WHERE ip = ? AND created_at > ?`,
			ip, now-3600).Scan(&ipHourCount)
		if ipHourCount >= 10 {
			return false, ErrCodeCooldown
		}
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO email_verification_codes (email, code_hash, device_id, ip, attempts, used, expires_at, created_at)
		VALUES (?, ?, ?, ?, 0, 0, ?, ?)`,
		normEmail, HashToken(rawCode), deviceID, ip, now+600, now,
	)
	if err != nil {
		return false, err
	}
	return isNewUser, tx.Commit()
}

// VerifyEmailCodeAndLogin validates the 6-digit OTP, registers (with +50 gift credits) or logs in
// while atomically enforcing bidirectional 1-machine-1-account lock.
func (s *Store) VerifyEmailCodeAndLogin(ctx context.Context, deviceID, email, rawCode, rawSessionToken, ip string) (*UserDTO, int, error) {
	now := time.Now().Unix()
	normEmail := strings.ToLower(strings.TrimSpace(email))
	wantHash := HashToken(strings.TrimSpace(rawCode))

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, 0, err
	}
	defer tx.Rollback()

	// 1. Atomic re-check of device binding
	var boundUID sql.NullString
	err = tx.QueryRowContext(ctx, `SELECT bound_user_id FROM devices WHERE id = ?`, deviceID).Scan(&boundUID)
	if err != nil {
		return nil, 0, fmt.Errorf("device lookup: %w", err)
	}
	if boundUID.Valid && boundUID.String != "" {
		var boundEmail string
		if err := tx.QueryRowContext(ctx, `SELECT email FROM users WHERE id = ?`, boundUID.String).Scan(&boundEmail); err == nil && boundEmail != "" {
			if !strings.EqualFold(boundEmail, normEmail) {
				return nil, 0, &DeviceBoundError{
					Code:        "DEVICE_BOUND_OTHER",
					MaskedEmail: MaskEmail(boundEmail),
					Message:     fmt.Sprintf("当前设备已绑定账号 %s，每台设备仅限注册或登录一个账号", MaskEmail(boundEmail)),
				}
			}
		}
	}

	// 2. Validate latest unused code
	var codeID int64
	var storedHash string
	var attempts int
	var expiresAt int64
	err = tx.QueryRowContext(ctx, `
		SELECT id, code_hash, attempts, expires_at
		FROM email_verification_codes
		WHERE email = ? AND used = 0
		ORDER BY id DESC LIMIT 1`, normEmail).
		Scan(&codeID, &storedHash, &attempts, &expiresAt)
	if err == sql.ErrNoRows || expiresAt < now || attempts >= 5 {
		return nil, 0, ErrInvalidCode
	}
	if err != nil {
		return nil, 0, err
	}
	if storedHash != wantHash {
		_, _ = tx.ExecContext(ctx, `UPDATE email_verification_codes SET attempts = attempts + 1 WHERE id = ?`, codeID)
		_ = tx.Commit()
		return nil, 0, ErrInvalidCode
	}
	if _, err := tx.ExecContext(ctx, `UPDATE email_verification_codes SET used = 1 WHERE id = ?`, codeID); err != nil {
		return nil, 0, err
	}

	// 3. Register new user (+50 gift) or log in existing user
	var user UserDTO
	var bonusGranted int
	err = tx.QueryRowContext(ctx, `
		SELECT id, email, credits, frozen_credits, total_spent_credits, total_generated_count,
		       bound_device_id, register_ip, last_login_ip, last_seen_at, created_at
		FROM users WHERE email = ?`, normEmail).
		Scan(&user.ID, &user.Email, &user.Credits, &user.FrozenCredits, &user.TotalSpentCredits,
			&user.TotalGeneratedCount, &user.BoundDeviceID, &user.RegisterIP, &user.LastLoginIP,
			&user.LastSeenAtUnix, &user.CreatedAtUnix)

	if err == sql.ErrNoRows {
		if boundUID.Valid && boundUID.String != "" {
			return nil, 0, &DeviceBoundError{Code: "DEVICE_BOUND_OTHER", MaskedEmail: "已注册账号"}
		}
		user = UserDTO{
			ID:             newID("usr"),
			Email:          normEmail,
			MaskedEmail:    MaskEmail(normEmail),
			Credits:        RegisterGiftCredits,
			BoundDeviceID:  deviceID,
			RegisterIP:     ip,
			LastLoginIP:    ip,
			LastSeenAtUnix: now,
			CreatedAtUnix:  now,
		}
		bonusGranted = RegisterGiftCredits

		_, err = tx.ExecContext(ctx, `
			INSERT INTO users (id, email, credits, frozen_credits, total_spent_credits, total_generated_count,
			                   bound_device_id, register_ip, last_login_ip, last_seen_at, created_at)
			VALUES (?, ?, ?, 0, 0, 0, ?, ?, ?, ?, ?)`,
			user.ID, user.Email, user.Credits, deviceID, ip, ip, now, now,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("insert user: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `UPDATE devices SET bound_user_id = ?, last_seen_at = ? WHERE id = ?`, user.ID, now, deviceID); err != nil {
			return nil, 0, err
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO credit_ledger (user_id, device_id, kind, delta, balance_after, note, created_at)
			VALUES (?, ?, 'register_gift', ?, ?, '邮箱验证首次注册赠送 50 积分', ?)`,
			user.ID, deviceID, RegisterGiftCredits, user.Credits, now); err != nil {
			return nil, 0, err
		}
	} else if err != nil {
		return nil, 0, err
	} else {
		user.MaskedEmail = MaskEmail(user.Email)
		if user.BoundDeviceID != "" && user.BoundDeviceID != deviceID {
			return nil, 0, &DeviceBoundError{
				Code:        "ACCOUNT_BOUND_OTHER_DEVICE",
				MaskedEmail: user.MaskedEmail,
				Message:     "该邮箱账号已绑定其他设备，每台设备仅限绑定一个账号；如需更换电脑请联系管理员解绑",
			}
		}
		// If admin previously unbound the user's device, re-bind cleanly to this device (without granting extra bonus).
		if user.BoundDeviceID == "" {
			user.BoundDeviceID = deviceID
			_, _ = tx.ExecContext(ctx, `UPDATE users SET bound_device_id = ? WHERE id = ?`, deviceID, user.ID)
			_, _ = tx.ExecContext(ctx, `UPDATE devices SET bound_user_id = ?, last_seen_at = ? WHERE id = ?`, user.ID, now, deviceID)
		}
		_, _ = tx.ExecContext(ctx, `UPDATE users SET last_login_ip = ?, last_seen_at = ? WHERE id = ?`, ip, now, user.ID)
	}

	// 4. Create 30-day session
	_, err = tx.ExecContext(ctx, `
		INSERT INTO user_sessions (token_hash, user_id, device_id, ip, expires_at, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		HashToken(rawSessionToken), user.ID, deviceID, ip, now+30*86400, now,
	)
	if err != nil {
		return nil, 0, err
	}
	if err := tx.Commit(); err != nil {
		return nil, 0, err
	}
	return &user, bonusGranted, nil
}

func (s *Store) LogoutSession(ctx context.Context, rawSessionToken string) error {
	if strings.TrimSpace(rawSessionToken) == "" {
		return nil
	}
	_, err := s.db.ExecContext(ctx, `DELETE FROM user_sessions WHERE token_hash = ?`, HashToken(rawSessionToken))
	return err
}

func holdCreditsTx(ctx context.Context, tx *sql.Tx, userID, deviceID, jobID string, amount int, note string, now int64) error {
	var cur int
	if err := tx.QueryRowContext(ctx, `SELECT credits FROM users WHERE id = ?`, userID).Scan(&cur); err != nil {
		return err
	}
	if cur < amount {
		return &InsufficientCreditsError{Required: amount, Available: cur}
	}
	newBal := cur - amount
	if _, err := tx.ExecContext(ctx, `
		UPDATE users SET credits = ?, frozen_credits = frozen_credits + ?, last_seen_at = ?
		WHERE id = ?`, newBal, amount, now, userID); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `
		INSERT INTO credit_ledger (user_id, device_id, job_id, kind, delta, balance_after, note, created_at)
		VALUES (?, NULLIF(?, ''), ?, 'job_hold', ?, ?, ?, ?)`,
		userID, deviceID, jobID, -amount, newBal, note, now)
	return err
}

func settleCreditsTx(ctx context.Context, tx *sql.Tx, userID, jobID string, amount int, note string, now int64) error {
	var cur int
	if err := tx.QueryRowContext(ctx, `SELECT credits FROM users WHERE id = ?`, userID).Scan(&cur); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE users
		SET frozen_credits = MAX(0, frozen_credits - ?),
		    total_spent_credits = total_spent_credits + ?,
		    total_generated_count = total_generated_count + 1,
		    last_seen_at = ?
		WHERE id = ?`, amount, amount, now, userID); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `
		INSERT INTO credit_ledger (user_id, job_id, kind, delta, balance_after, note, created_at)
		VALUES (?, ?, 'job_settle', 0, ?, ?, ?)`,
		userID, jobID, cur, note, now)
	return err
}

func refundCreditsTx(ctx context.Context, tx *sql.Tx, userID, jobID string, amount int, note string, now int64) error {
	var cur int
	if err := tx.QueryRowContext(ctx, `SELECT credits FROM users WHERE id = ?`, userID).Scan(&cur); err != nil {
		return err
	}
	newBal := cur + amount
	if _, err := tx.ExecContext(ctx, `
		UPDATE users
		SET credits = ?,
		    frozen_credits = MAX(0, frozen_credits - ?),
		    last_seen_at = ?
		WHERE id = ?`, newBal, amount, now, userID); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `
		INSERT INTO credit_ledger (user_id, job_id, kind, delta, balance_after, note, created_at)
		VALUES (?, ?, 'job_refund', ?, ?, ?, ?)`,
		userID, jobID, amount, newBal, note, now)
	return err
}

// ── Admin queries ────────────────────────────────────────────────────────────

type AdminOverview struct {
	TotalUsers        int         `json:"totalUsers"`
	TotalDevices      int         `json:"totalDevices"`
	TotalJobs         int         `json:"totalJobs"`
	SucceededJobs     int         `json:"succeededJobs"`
	RunningJobs       int         `json:"runningJobs"`
	QueuedJobs        int         `json:"queuedJobs"`
	Users             []UserDTO   `json:"users"`
	Devices           []DeviceDTO `json:"devices"`
}

func (s *Store) GetAdminOverview(ctx context.Context) (*AdminOverview, error) {
	ov := &AdminOverview{Users: []UserDTO{}, Devices: []DeviceDTO{}}
	_ = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users`).Scan(&ov.TotalUsers)
	_ = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM devices`).Scan(&ov.TotalDevices)
	_ = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM project_versions`).Scan(&ov.TotalJobs)
	_ = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM project_versions WHERE status='succeeded'`).Scan(&ov.SucceededJobs)
	_ = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM project_versions WHERE status='running'`).Scan(&ov.RunningJobs)
	_ = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM project_versions WHERE status='queued'`).Scan(&ov.QueuedJobs)

	uRows, err := s.db.QueryContext(ctx, `
		SELECT id, email, credits, frozen_credits, total_spent_credits, total_generated_count,
		       bound_device_id, register_ip, last_login_ip, last_seen_at, created_at
		FROM users ORDER BY created_at DESC LIMIT 200`)
	if err == nil {
		defer uRows.Close()
		for uRows.Next() {
			var u UserDTO
			if uRows.Scan(&u.ID, &u.Email, &u.Credits, &u.FrozenCredits, &u.TotalSpentCredits,
				&u.TotalGeneratedCount, &u.BoundDeviceID, &u.RegisterIP, &u.LastLoginIP,
				&u.LastSeenAtUnix, &u.CreatedAtUnix) == nil {
				u.MaskedEmail = MaskEmail(u.Email)
				ov.Users = append(ov.Users, u)
			}
		}
	}

	dRows, err := s.db.QueryContext(ctx, `
		SELECT d.id, d.fp_hash, d.first_ip, d.last_ip, COALESCE(d.bound_user_id, ''),
		       COALESCE(u.email, ''), d.last_seen_at, d.created_at
		FROM devices d
		LEFT JOIN users u ON u.id = d.bound_user_id
		ORDER BY d.last_seen_at DESC LIMIT 200`)
	if err == nil {
		defer dRows.Close()
		for dRows.Next() {
			var d DeviceDTO
			var fp string
			if dRows.Scan(&d.ID, &fp, &d.FirstIP, &d.LastIP, &d.BoundUserID,
				&d.BoundUserEmail, &d.LastSeenAtUnix, &d.CreatedAtUnix) == nil {
				if len(fp) > 12 {
					d.FPHashPrefix = fp[:12]
				} else {
					d.FPHashPrefix = fp
				}
				ov.Devices = append(ov.Devices, d)
			}
		}
	}
	return ov, nil
}

func (s *Store) AdminAdjustCredits(ctx context.Context, userID string, delta int, note string) (int, error) {
	now := time.Now().Unix()
	if strings.TrimSpace(note) == "" {
		note = "管理员手动调整积分"
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	var cur int
	if err := tx.QueryRowContext(ctx, `SELECT credits FROM users WHERE id = ?`, userID).Scan(&cur); err != nil {
		if err == sql.ErrNoRows {
			return 0, ErrNotFound
		}
		return 0, err
	}
	newBal := cur + delta
	if newBal < 0 {
		newBal = 0
	}
	actualDelta := newBal - cur
	if _, err := tx.ExecContext(ctx, `UPDATE users SET credits = ? WHERE id = ?`, newBal, userID); err != nil {
		return 0, err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO credit_ledger (user_id, kind, delta, balance_after, note, created_at)
		VALUES (?, 'admin_adjust', ?, ?, ?, ?)`, userID, actualDelta, newBal, note, now); err != nil {
		return 0, err
	}
	return newBal, tx.Commit()
}

func (s *Store) AdminUnbindDevice(ctx context.Context, deviceID string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var boundUID sql.NullString
	if err := tx.QueryRowContext(ctx, `SELECT bound_user_id FROM devices WHERE id = ?`, deviceID).Scan(&boundUID); err != nil {
		if err == sql.ErrNoRows {
			return ErrNotFound
		}
		return err
	}
	_, err = tx.ExecContext(ctx, `UPDATE devices SET bound_user_id = NULL WHERE id = ?`, deviceID)
	if err != nil {
		return err
	}
	if boundUID.Valid && boundUID.String != "" {
		_, _ = tx.ExecContext(ctx, `UPDATE users SET bound_device_id = '' WHERE id = ? AND bound_device_id = ?`, boundUID.String, deviceID)
		_, _ = tx.ExecContext(ctx, `DELETE FROM user_sessions WHERE user_id = ? AND device_id = ?`, boundUID.String, deviceID)
	}
	return tx.Commit()
}
