package hub

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/liangzh77/go-sites/internal/collegehub"
)

type CreditGrantDTO struct {
	ID               string `json:"id"`
	UserID           string `json:"userId"`
	SourceType       string `json:"sourceType"`
	SourceRefID      string `json:"sourceRefId"`
	InitialCredits   int    `json:"initialCredits"`
	AvailableCredits int    `json:"availableCredits"`
	FrozenCredits    int    `json:"frozenCredits"`
	ConsumedCredits  int    `json:"consumedCredits"`
	ExpiredCredits   int    `json:"expiredCredits"`
	RevokedCredits   int    `json:"revokedCredits"`
	ExpiresAtUnix    int64  `json:"expiresAtUnix,omitempty"`
	ExpiresAtBJ      string `json:"expiresAtBj,omitempty"`
	Priority         int    `json:"priority"`
	Status           string `json:"status"`
	Note             string `json:"note"`
	CreatedAtUnix    int64  `json:"createdAtUnix"`
}

type LedgerEntryDTO struct {
	ID             int64  `json:"id"`
	UserID         string `json:"userId"`
	UserEmail      string `json:"userEmail,omitempty"`
	AppID          string `json:"appId"`
	Kind           string `json:"kind"`
	Delta          int    `json:"delta"`
	AvailableAfter int    `json:"availableAfter"`
	RefID          string `json:"refId,omitempty"`
	Operator       string `json:"operator,omitempty"`
	Note           string `json:"note"`
	CreatedAtUnix  int64  `json:"createdAtUnix"`
	CreatedAtBJ    string `json:"createdAtBj"`
}

type AppUsageStat struct {
	AppID          string `json:"appId"`
	ConsumedCount  int    `json:"consumedCount"`
	ConsumedCredit int    `json:"consumedCredits"`
}

func (s *Store) GetTrialGiftCredits(ctx context.Context) int {
	var val string
	if err := s.db.QueryRowContext(ctx, `SELECT value FROM hub_settings WHERE key = 'trial_gift_credits'`).Scan(&val); err != nil {
		return 30
	}
	n, err := strconv.Atoi(strings.TrimSpace(val))
	if err != nil || n < 0 {
		return 30
	}
	return n
}

func (s *Store) SetTrialGiftCredits(ctx context.Context, credits int) error {
	if credits < 0 || credits > 100000 {
		return ErrInvalidAmount
	}
	now := s.Now().Unix()
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO hub_settings (key, value, updated_at) VALUES ('trial_gift_credits', ?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
		strconv.Itoa(credits), now)
	return err
}

func (s *Store) ListPricingRules(ctx context.Context, appID string) ([]collegehub.PricingRule, error) {
	query := `SELECT app_id, action_type, credits, label, version FROM pricing_rules`
	var args []any
	if strings.TrimSpace(appID) != "" {
		query += ` WHERE app_id = ?`
		args = append(args, strings.TrimSpace(appID))
	}
	query += ` ORDER BY app_id ASC, action_type ASC`
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []collegehub.PricingRule{}
	for rows.Next() {
		var r collegehub.PricingRule
		if err := rows.Scan(&r.AppID, &r.ActionType, &r.Credits, &r.Label, &r.Version); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) UpdatePricingRule(ctx context.Context, appID, actionType string, credits int, label string) (*collegehub.PricingRule, error) {
	if credits < 0 || credits > 100000 {
		return nil, ErrInvalidAmount
	}
	now := s.Now().Unix()
	res, err := s.db.ExecContext(ctx, `
		UPDATE pricing_rules
		SET credits = ?, label = CASE WHEN ? != '' THEN ? ELSE label END, version = version + 1, updated_at = ?
		WHERE app_id = ? AND action_type = ?`,
		credits, strings.TrimSpace(label), strings.TrimSpace(label), now, appID, actionType)
	if err != nil {
		return nil, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, ErrNotFound
	}
	var r collegehub.PricingRule
	if err := s.db.QueryRowContext(ctx, `SELECT app_id, action_type, credits, label, version FROM pricing_rules WHERE app_id = ? AND action_type = ?`, appID, actionType).
		Scan(&r.AppID, &r.ActionType, &r.Credits, &r.Label, &r.Version); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *Store) GetBalance(ctx context.Context, userID string) (collegehub.CreditBalance, error) {
	return s.getBalanceQuery(ctx, s.db, userID, s.Now().Unix())
}

type queryRunner interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func (s *Store) getBalanceQuery(ctx context.Context, q queryRunner, userID string, now int64) (collegehub.CreditBalance, error) {
	var bal collegehub.CreditBalance
	var trial int
	if userID == "" {
		return bal, nil
	}
	rows, err := q.QueryContext(ctx, `
		SELECT source_type, available_credits, frozen_credits, consumed_credits, expires_at, status
		FROM credit_grants
		WHERE user_id = ?`, userID)
	if err != nil {
		return bal, err
	}
	defer rows.Close()

	for rows.Next() {
		var src, status string
		var avail, frozen, consumed int
		var exp sql.NullInt64
		if err := rows.Scan(&src, &avail, &frozen, &consumed, &exp, &status); err != nil {
			return bal, err
		}
		bal.Frozen += frozen
		bal.TotalSpent += consumed
		if status != "active" || avail <= 0 {
			continue
		}
		if exp.Valid && exp.Int64 <= now {
			continue
		}
		bal.Available += avail
		if src == "trial_gift" {
			trial += avail
		}
		if !exp.Valid {
			bal.PermanentAvailable += avail
		} else {
			switch src {
			case "monthly_sub":
				bal.MonthlyAvailable += avail
			case "compensate":
				bal.CompensateAvailable += avail
			default:
				bal.MonthlyAvailable += avail
			}
			if bal.NearestExpiryUnix == 0 || exp.Int64 < bal.NearestExpiryUnix {
				bal.NearestExpiryUnix = exp.Int64
				bal.NearestExpiryCredits = avail
			} else if exp.Int64 == bal.NearestExpiryUnix {
				bal.NearestExpiryCredits += avail
			}
		}
	}
	if err := rows.Err(); err != nil {
		return bal, err
	}
	if trial > 0 {
		u, err := dailyTrialUsage(ctx, q, now)
		if err != nil {
			return bal, err
		}
		// Keep account and ledger balances intact. Indicate the temporary
		// restriction separately, as it can change with another user's task.
		bal.TrialLimited = max(0, trial-u.Remaining)
	}
	if bal.NearestExpiryUnix > 0 {
		bal.NearestExpiryBJ = FormatBJ(bal.NearestExpiryUnix)
	}
	return bal, nil
}

func insertLedgerTx(ctx context.Context, tx *sql.Tx, userID, appID, kind string, delta, availAfter int, refID, operator, note string, now int64) error {
	if appID == "" {
		appID = collegehub.AppHub
	}
	_, err := tx.ExecContext(ctx, `
		INSERT INTO credit_ledger (user_id, app_id, kind, delta, available_after, ref_id, operator, note, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		userID, appID, kind, delta, availAfter, refID, operator, truncateStr(note, 240), now)
	return err
}

func expireUserGrantsTx(ctx context.Context, tx *sql.Tx, s *Store, userID string, now int64) (int, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT id, available_credits, frozen_credits, source_type
		FROM credit_grants
		WHERE user_id = ? AND status = 'active' AND expires_at IS NOT NULL AND expires_at <= ?`, userID, now)
	if err != nil {
		return 0, err
	}
	type expRow struct {
		id     string
		avail  int
		frozen int
		src    string
	}
	var list []expRow
	for rows.Next() {
		var r expRow
		if err := rows.Scan(&r.id, &r.avail, &r.frozen, &r.src); err != nil {
			rows.Close()
			return 0, err
		}
		list = append(list, r)
	}
	rows.Close()

	totalExpired := 0
	for _, r := range list {
		newStatus := "expired"
		if r.frozen > 0 {
			// Keep row active only while in-flight frozen credits await settle/release,
			// but zero out available_credits immediately so they cannot be spent.
			newStatus = "active"
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE credit_grants
			SET available_credits = 0, expired_credits = expired_credits + ?, status = ?, updated_at = ?
			WHERE id = ?`, r.avail, newStatus, now, r.id); err != nil {
			return totalExpired, err
		}
		if r.avail > 0 {
			totalExpired += r.avail
			bal, _ := s.getBalanceQuery(ctx, tx, userID, now)
			_ = insertLedgerTx(ctx, tx, userID, collegehub.AppHub, "expire", -r.avail, bal.Available, r.id, "system",
				fmt.Sprintf("批次积分到期失效（%s）", r.src), now)
		}
	}
	return totalExpired, nil
}

// SweepExpiredGrants finds all grants past expires_at across all users and expires remaining available credits.
func (s *Store) SweepExpiredGrants(ctx context.Context) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.Now().Unix()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	rows, err := tx.QueryContext(ctx, `
		SELECT DISTINCT user_id FROM credit_grants
		WHERE status = 'active' AND expires_at IS NOT NULL AND expires_at <= ?`, now)
	if err != nil {
		return 0, err
	}
	var uids []string
	for rows.Next() {
		var u string
		if rows.Scan(&u) == nil {
			uids = append(uids, u)
		}
	}
	rows.Close()

	total := 0
	for _, uid := range uids {
		n, err := expireUserGrantsTx(ctx, tx, s, uid, now)
		if err != nil {
			return total, err
		}
		total += n
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return total, nil
}

// ReserveCredits atomically reserves credits across batches in strict expiry & priority order.
func (s *Store) ReserveCredits(ctx context.Context, req collegehub.ReserveRequest) (*collegehub.ReserveResponse, error) {
	if strings.TrimSpace(req.TaskID) == "" || strings.TrimSpace(req.UserID) == "" || strings.TrimSpace(req.AppID) == "" || strings.TrimSpace(req.ActionType) == "" {
		return nil, &collegehub.APIError{HTTPStatus: http.StatusBadRequest, Code: "INVALID_REQUEST", Message: "missing taskId, userId, appId or actionType"}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.Now().Unix()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// 1. Idempotency check by task_id.
	var existingID, existingUser, existingApp, existingStatus string
	var existingCredits int
	err = tx.QueryRowContext(ctx, `SELECT id, user_id, app_id, total_credits, status FROM credit_reservations WHERE task_id = ?`, req.TaskID).
		Scan(&existingID, &existingUser, &existingApp, &existingCredits, &existingStatus)
	if err == nil {
		if existingUser != req.UserID {
			return nil, &collegehub.APIError{HTTPStatus: http.StatusConflict, Code: "TASK_CONFLICT", Message: "taskId belongs to another user"}
		}
		if existingApp != req.AppID {
			return nil, &collegehub.APIError{HTTPStatus: http.StatusConflict, Code: "TASK_APP_MISMATCH", Message: "taskId belongs to another app"}
		}
		bal, _ := s.getBalanceQuery(ctx, tx, req.UserID, now)
		return &collegehub.ReserveResponse{
			OK:              true,
			TaskID:          req.TaskID,
			ReservationID:   existingID,
			ChargedCredits:  existingCredits,
			AlreadyReserved: true,
			Balance:         bal,
		}, nil
	} else if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	// 2. Verify user exists and is active.
	var userStatus string
	if err := tx.QueryRowContext(ctx, `SELECT status FROM users WHERE id = ?`, req.UserID).Scan(&userStatus); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, &collegehub.APIError{HTTPStatus: http.StatusUnauthorized, Code: collegehub.ErrCodeAuthRequired, Message: "用户不存在，请重新登录"}
		}
		return nil, err
	}
	if userStatus != collegehub.UserStatusActive {
		return nil, &collegehub.APIError{HTTPStatus: http.StatusForbidden, Code: collegehub.ErrCodeUserDeactivated, Message: "账号当前不可用，请先前往科研中心恢复账号"}
	}

	// 3. Look up authoritative price from pricing_rules.
	var price int
	if err := tx.QueryRowContext(ctx, `SELECT credits FROM pricing_rules WHERE app_id = ? AND action_type = ?`, req.AppID, req.ActionType).Scan(&price); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, &collegehub.APIError{HTTPStatus: http.StatusBadRequest, Code: "UNKNOWN_ACTION", Message: "未配置计费规则"}
		}
		return nil, err
	}
	if req.ExpectedCredits > 0 && req.ExpectedCredits != price {
		return nil, &collegehub.APIError{
			HTTPStatus:   http.StatusConflict,
			Code:         collegehub.ErrCodePriceChanged,
			Message:      fmt.Sprintf("服务单价已更新为 %d 积分，请刷新页面确认后重试", price),
			CurrentPrice: price,
		}
	}

	// 4. Opportunistically expire overdue grants for this user.
	if _, err := expireUserGrantsTx(ctx, tx, s, req.UserID, now); err != nil {
		return nil, err
	}

	// 5. Walk active, unexpired grants in strict order:
	//    earliest expires_at ASC (non-NULL before NULL) -> priority ASC -> created_at ASC.
	type grantCandidate struct {
		id     string
		avail  int
		source string
	}
	var cands []grantCandidate
	totalAvail := 0
	rows, err := tx.QueryContext(ctx, `
		SELECT id, available_credits, source_type
		FROM credit_grants
		WHERE user_id = ?
		  AND status = 'active'
		  AND available_credits > 0
		  AND (expires_at IS NULL OR expires_at > ?)
		ORDER BY
			CASE WHEN expires_at IS NULL THEN 1 ELSE 0 END ASC,
			expires_at ASC,
			priority ASC,
			created_at ASC,
			id ASC`, req.UserID, now)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var c grantCandidate
		if err := rows.Scan(&c.id, &c.avail, &c.source); err != nil {
			rows.Close()
			return nil, err
		}
		cands = append(cands, c)
		totalAvail += c.avail
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	if totalAvail < price {
		return nil, &collegehub.APIError{
			HTTPStatus: http.StatusPaymentRequired,
			Code:       collegehub.ErrCodeInsufficientCredits,
			Message:    fmt.Sprintf("可用积分不足：本次需要 %d 积分，当前可用 %d 积分", price, totalAvail),
			Required:   price,
			Available:  totalAvail,
		}
	}

	// Apply one shared spending ceiling to the trial portions only. A paid
	// batch later in the normal priority order can cover the difference.
	var usage *DailyTrialUsage
	left := 0
	for i := range cands {
		c := &cands[i]
		if c.source != "trial_gift" {
			continue
		}
		if usage == nil {
			u, err := dailyTrialUsage(ctx, tx, now)
			if err != nil {
				return nil, err
			}
			usage, left = &u, u.Remaining
		}
		allowed := min(left, c.avail)
		totalAvail -= c.avail - allowed
		c.avail = allowed
		left -= allowed
	}
	if totalAvail < price {
		return nil, dailyLimitError(*usage)
	}

	resID := newID("res")
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO credit_reservations (id, task_id, user_id, app_id, action_type, total_credits, price_snapshot, status, note, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, 'reserved', ?, ?)`,
		resID, req.TaskID, req.UserID, req.AppID, req.ActionType, price, price, truncateStr(req.Note, 240), now); err != nil {
		return nil, err
	}

	remaining := price
	for _, c := range cands {
		if remaining <= 0 {
			break
		}
		take := c.avail
		if take == 0 {
			continue
		}
		if take > remaining {
			take = remaining
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE credit_grants
			SET available_credits = available_credits - ?, frozen_credits = frozen_credits + ?, updated_at = ?
			WHERE id = ?`, take, take, now, c.id); err != nil {
			return nil, err
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO credit_reservation_items (reservation_id, grant_id, amount) VALUES (?, ?, ?)`,
			resID, c.id, take); err != nil {
			return nil, err
		}
		remaining -= take
	}

	bal, err := s.getBalanceQuery(ctx, tx, req.UserID, now)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &collegehub.ReserveResponse{
		OK:             true,
		TaskID:         req.TaskID,
		ReservationID:  resID,
		ChargedCredits: price,
		Balance:        bal,
	}, nil
}

// SettleCredits finalizes a reserved task into consumed credits.
// Even if a monthly grant expired while the task was running, it settles normally
// because the reservation was made while valid.
func (s *Store) SettleCredits(ctx context.Context, req collegehub.SettleRequest) (*collegehub.SettleResponse, error) {
	if strings.TrimSpace(req.TaskID) == "" {
		return nil, &collegehub.APIError{HTTPStatus: http.StatusBadRequest, Code: "INVALID_REQUEST", Message: "missing taskId"}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.Now().Unix()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var resID, userID, appID, status, note string
	var totalCredits int
	err = tx.QueryRowContext(ctx, `
		SELECT id, user_id, app_id, total_credits, status, note
		FROM credit_reservations WHERE task_id = ?`, req.TaskID).
		Scan(&resID, &userID, &appID, &totalCredits, &status, &note)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, &collegehub.APIError{HTTPStatus: http.StatusNotFound, Code: "RESERVATION_NOT_FOUND", Message: "reservation not found"}
	}
	if err != nil {
		return nil, err
	}
	if reqApp := strings.TrimSpace(req.AppID); reqApp != "" && reqApp != appID {
		return nil, &collegehub.APIError{HTTPStatus: http.StatusConflict, Code: "TASK_APP_MISMATCH", Message: "taskId belongs to another app"}
	}

	if status == "settled" {
		bal, _ := s.getBalanceQuery(ctx, tx, userID, now)
		return &collegehub.SettleResponse{
			OK:             true,
			TaskID:         req.TaskID,
			SettledCredits: totalCredits,
			AlreadySettled: true,
			Balance:        bal,
		}, nil
	}
	if status == "released" {
		return nil, &collegehub.APIError{HTTPStatus: http.StatusConflict, Code: "ALREADY_RELEASED", Message: "reservation already released"}
	}

	type resItem struct {
		grantID string
		amount  int
	}
	rows, err := tx.QueryContext(ctx, `SELECT grant_id, amount FROM credit_reservation_items WHERE reservation_id = ?`, resID)
	if err != nil {
		return nil, err
	}
	var items []resItem
	for rows.Next() {
		var it resItem
		if err := rows.Scan(&it.grantID, &it.amount); err != nil {
			rows.Close()
			return nil, err
		}
		items = append(items, it)
	}
	rows.Close()

	for _, it := range items {
		var avail, frozen int
		var exp sql.NullInt64
		if err := tx.QueryRowContext(ctx, `SELECT available_credits, frozen_credits, expires_at FROM credit_grants WHERE id = ?`, it.grantID).
			Scan(&avail, &frozen, &exp); err != nil {
			return nil, err
		}
		newFrozen := frozen - it.amount
		if newFrozen < 0 {
			newFrozen = 0
		}
		newStatus := "active"
		if avail == 0 && newFrozen == 0 {
			if exp.Valid && exp.Int64 <= now {
				newStatus = "expired"
			} else {
				newStatus = "exhausted"
			}
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE credit_grants
			SET frozen_credits = ?, consumed_credits = consumed_credits + ?, status = ?, updated_at = ?
			WHERE id = ?`, newFrozen, it.amount, newStatus, now, it.grantID); err != nil {
			return nil, err
		}
	}

	if _, err := tx.ExecContext(ctx, `UPDATE credit_reservations SET status = 'settled', finalized_at = ? WHERE id = ?`, now, resID); err != nil {
		return nil, err
	}

	bal, err := s.getBalanceQuery(ctx, tx, userID, now)
	if err != nil {
		return nil, err
	}
	ledgerNote := strings.TrimSpace(req.Note)
	if ledgerNote == "" {
		ledgerNote = note
	}
	if ledgerNote == "" {
		ledgerNote = fmt.Sprintf("%s 任务完成结算 %d 积分", appID, totalCredits)
	}
	if totalCredits > 0 {
		if err := insertLedgerTx(ctx, tx, userID, appID, "consume", -totalCredits, bal.Available, req.TaskID, "", ledgerNote, now); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &collegehub.SettleResponse{
		OK:             true,
		TaskID:         req.TaskID,
		SettledCredits: totalCredits,
		Balance:        bal,
	}, nil
}

// ReleaseCredits refunds a reserved task's frozen credits.
// Cross-period protection: if an original grant expired while the task was running,
// the expired portion goes to expired_credits on the old grant and an equivalent
// 7-day valid `compensate` grant is automatically issued!
func (s *Store) ReleaseCredits(ctx context.Context, req collegehub.ReleaseRequest) (*collegehub.ReleaseResponse, error) {
	if strings.TrimSpace(req.TaskID) == "" {
		return nil, &collegehub.APIError{HTTPStatus: http.StatusBadRequest, Code: "INVALID_REQUEST", Message: "missing taskId"}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.Now().Unix()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var resID, userID, appID, status string
	var totalCredits int
	err = tx.QueryRowContext(ctx, `
		SELECT id, user_id, app_id, total_credits, status
		FROM credit_reservations WHERE task_id = ?`, req.TaskID).
		Scan(&resID, &userID, &appID, &totalCredits, &status)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, &collegehub.APIError{HTTPStatus: http.StatusNotFound, Code: "RESERVATION_NOT_FOUND", Message: "reservation not found"}
	}
	if err != nil {
		return nil, err
	}
	if reqApp := strings.TrimSpace(req.AppID); reqApp != "" && reqApp != appID {
		return nil, &collegehub.APIError{HTTPStatus: http.StatusConflict, Code: "TASK_APP_MISMATCH", Message: "taskId belongs to another app"}
	}

	if status == "released" {
		bal, _ := s.getBalanceQuery(ctx, tx, userID, now)
		return &collegehub.ReleaseResponse{
			OK:              true,
			TaskID:          req.TaskID,
			ReleasedCredits: totalCredits,
			AlreadyReleased: true,
			Balance:         bal,
		}, nil
	}
	if status == "settled" {
		return nil, &collegehub.APIError{HTTPStatus: http.StatusConflict, Code: "ALREADY_SETTLED", Message: "reservation already settled"}
	}

	type resItem struct {
		grantID string
		amount  int
	}
	rows, err := tx.QueryContext(ctx, `SELECT grant_id, amount FROM credit_reservation_items WHERE reservation_id = ?`, resID)
	if err != nil {
		return nil, err
	}
	var items []resItem
	for rows.Next() {
		var it resItem
		if err := rows.Scan(&it.grantID, &it.amount); err != nil {
			rows.Close()
			return nil, err
		}
		items = append(items, it)
	}
	rows.Close()

	directRefunded := 0
	compensatedTotal := 0

	for _, it := range items {
		var avail, frozen int
		var exp sql.NullInt64
		var gStatus string
		if err := tx.QueryRowContext(ctx, `SELECT available_credits, frozen_credits, expires_at, status FROM credit_grants WHERE id = ?`, it.grantID).
			Scan(&avail, &frozen, &exp, &gStatus); err != nil {
			return nil, err
		}
		newFrozen := frozen - it.amount
		if newFrozen < 0 {
			newFrozen = 0
		}

		isExpired := exp.Valid && exp.Int64 <= now
		if isExpired || gStatus == "revoked" {
			// Original batch expired during task execution -> record on old grant as expired
			// and compensate user with a 7-day valid compensate grant.
			newStatus := gStatus
			if isExpired && avail == 0 && newFrozen == 0 {
				newStatus = "expired"
			}
			if _, err := tx.ExecContext(ctx, `
				UPDATE credit_grants
				SET frozen_credits = ?, expired_credits = expired_credits + ?, status = ?, updated_at = ?
				WHERE id = ?`, newFrozen, it.amount, newStatus, now, it.grantID); err != nil {
				return nil, err
			}
			compensatedTotal += it.amount
		} else {
			if _, err := tx.ExecContext(ctx, `
				UPDATE credit_grants
				SET available_credits = available_credits + ?, frozen_credits = ?, status = 'active', updated_at = ?
				WHERE id = ?`, it.amount, newFrozen, now, it.grantID); err != nil {
				return nil, err
			}
			directRefunded += it.amount
		}
	}

	if compensatedTotal > 0 {
		compID := newID("grt")
		compExp := now + 7*86400
		compRef := "comp:" + req.TaskID
		compNote := fmt.Sprintf("跨期任务失败补偿（原月度批次已到期，补发 7 天有效 %d 积分）", compensatedTotal)
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO credit_grants (
				id, user_id, source_type, source_ref_id, initial_credits, available_credits,
				expires_at, priority, status, note, created_at, updated_at
			) VALUES (?, ?, 'compensate', ?, ?, ?, ?, ?, 'active', ?, ?, ?)`,
			compID, userID, compRef, compensatedTotal, compensatedTotal,
			compExp, PriorityTrialOrCompensate, compNote, now, now); err != nil {
			return nil, err
		}
	}

	if _, err := tx.ExecContext(ctx, `UPDATE credit_reservations SET status = 'released', finalized_at = ? WHERE id = ?`, now, resID); err != nil {
		return nil, err
	}

	bal, err := s.getBalanceQuery(ctx, tx, userID, now)
	if err != nil {
		return nil, err
	}
	reason := strings.TrimSpace(req.Reason)
	if reason == "" {
		reason = "任务失败或取消释放冻结积分"
	}
	if directRefunded > 0 {
		if err := insertLedgerTx(ctx, tx, userID, appID, "refund_task", directRefunded, bal.Available, req.TaskID, "", reason, now); err != nil {
			return nil, err
		}
	}
	if compensatedTotal > 0 {
		if err := insertLedgerTx(ctx, tx, userID, appID, "compensate", compensatedTotal, bal.Available, req.TaskID, "system",
			fmt.Sprintf("%s（原批次已过到期日，自动补发 7 天有效积分）", reason), now); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &collegehub.ReleaseResponse{
		OK:                 true,
		TaskID:             req.TaskID,
		ReleasedCredits:    directRefunded,
		CompensatedCredits: compensatedTotal,
		Balance:            bal,
	}, nil
}

func (s *Store) ListUserGrants(ctx context.Context, userID string) ([]CreditGrantDTO, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, user_id, source_type, source_ref_id, initial_credits, available_credits,
		       frozen_credits, consumed_credits, expired_credits, revoked_credits,
		       expires_at, priority, status, note, created_at
		FROM credit_grants
		WHERE user_id = ?
		ORDER BY
			CASE WHEN status = 'active' THEN 0 ELSE 1 END ASC,
			CASE WHEN expires_at IS NULL THEN 1 ELSE 0 END ASC,
			expires_at ASC,
			created_at DESC
		LIMIT 100`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []CreditGrantDTO{}
	for rows.Next() {
		var g CreditGrantDTO
		var exp sql.NullInt64
		if err := rows.Scan(
			&g.ID, &g.UserID, &g.SourceType, &g.SourceRefID, &g.InitialCredits, &g.AvailableCredits,
			&g.FrozenCredits, &g.ConsumedCredits, &g.ExpiredCredits, &g.RevokedCredits,
			&exp, &g.Priority, &g.Status, &g.Note, &g.CreatedAtUnix,
		); err != nil {
			return nil, err
		}
		if exp.Valid {
			g.ExpiresAtUnix = exp.Int64
			g.ExpiresAtBJ = FormatBJ(exp.Int64)
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

type LedgerFilter struct {
	UserID string
	AppID  string
	Kind   string
	Limit  int
	Offset int
}

func (s *Store) ListLedger(ctx context.Context, f LedgerFilter) ([]LedgerEntryDTO, error) {
	if f.Limit <= 0 || f.Limit > 200 {
		f.Limit = 50
	}
	if f.Offset < 0 {
		f.Offset = 0
	}
	query := `
		SELECT l.id, l.user_id, COALESCE(u.email, ''), l.app_id, l.kind, l.delta,
		       l.available_after, l.ref_id, l.operator, l.note, l.created_at
		FROM credit_ledger l
		LEFT JOIN users u ON u.id = l.user_id
		WHERE 1=1`
	var args []any
	if f.UserID != "" {
		query += ` AND l.user_id = ?`
		args = append(args, f.UserID)
	}
	if f.AppID != "" && f.AppID != "all" {
		query += ` AND l.app_id = ?`
		args = append(args, f.AppID)
	}
	if f.Kind != "" && f.Kind != "all" {
		query += ` AND l.kind = ?`
		args = append(args, f.Kind)
	}
	query += ` ORDER BY l.id DESC LIMIT ? OFFSET ?`
	args = append(args, f.Limit, f.Offset)

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []LedgerEntryDTO{}
	for rows.Next() {
		var e LedgerEntryDTO
		if err := rows.Scan(&e.ID, &e.UserID, &e.UserEmail, &e.AppID, &e.Kind, &e.Delta,
			&e.AvailableAfter, &e.RefID, &e.Operator, &e.Note, &e.CreatedAtUnix); err != nil {
			return nil, err
		}
		e.CreatedAtBJ = FormatBJ(e.CreatedAtUnix)
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s *Store) GetUserAppUsage(ctx context.Context, userID string) ([]AppUsageStat, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT app_id, COUNT(*), COALESCE(SUM(total_credits), 0)
		FROM credit_reservations
		WHERE user_id = ? AND status = 'settled'
		GROUP BY app_id
		ORDER BY app_id ASC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []AppUsageStat{}
	for rows.Next() {
		var st AppUsageStat
		if err := rows.Scan(&st.AppID, &st.ConsumedCount, &st.ConsumedCredit); err != nil {
			return nil, err
		}
		out = append(out, st)
	}
	return out, rows.Err()
}

func (s *Store) CountUserActiveReservations(ctx context.Context, userID string) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM credit_reservations WHERE user_id = ? AND status = 'reserved'`, userID).Scan(&n)
	return n, err
}

// AdminAdjustCredits adds or deducts credits for a user with operator & reason audit trail.
func (s *Store) AdminAdjustCredits(ctx context.Context, userIDOrEmail string, delta int, operator, reason string) (collegehub.CreditBalance, error) {
	if delta == 0 || delta < -1000000 || delta > 1000000 {
		return collegehub.CreditBalance{}, ErrInvalidAmount
	}
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return collegehub.CreditBalance{}, errors.New("调账原因不能为空")
	}
	if strings.TrimSpace(operator) == "" {
		operator = "admin"
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.Now().Unix()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return collegehub.CreditBalance{}, err
	}
	defer tx.Rollback()

	key := strings.TrimSpace(userIDOrEmail)
	var uid string
	if err := tx.QueryRowContext(ctx, `SELECT id FROM users WHERE id = ? OR lower(email) = lower(?)`, key, key).Scan(&uid); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return collegehub.CreditBalance{}, ErrNotFound
		}
		return collegehub.CreditBalance{}, err
	}

	if _, err := expireUserGrantsTx(ctx, tx, s, uid, now); err != nil {
		return collegehub.CreditBalance{}, err
	}

	refID := newID("adj")
	if delta > 0 {
		grantID := newID("grt")
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO credit_grants (
				id, user_id, source_type, source_ref_id, initial_credits, available_credits,
				expires_at, priority, status, note, created_at, updated_at
			) VALUES (?, ?, 'admin_adjust', ?, ?, ?, NULL, ?, 'active', ?, ?, ?)`,
			grantID, uid, refID, delta, delta, PriorityLegacyOrAdmin, truncateStr(reason, 200), now, now); err != nil {
			return collegehub.CreditBalance{}, err
		}
	} else {
		need := -delta
		rows, err := tx.QueryContext(ctx, `
			SELECT id, available_credits, frozen_credits
			FROM credit_grants
			WHERE user_id = ? AND status = 'active' AND available_credits > 0 AND (expires_at IS NULL OR expires_at > ?)
			ORDER BY CASE WHEN expires_at IS NULL THEN 1 ELSE 0 END ASC, expires_at ASC, priority ASC, created_at ASC`, uid, now)
		if err != nil {
			return collegehub.CreditBalance{}, err
		}
		type item struct {
			id     string
			avail  int
			frozen int
		}
		var list []item
		totalAvail := 0
		for rows.Next() {
			var it item
			if err := rows.Scan(&it.id, &it.avail, &it.frozen); err != nil {
				rows.Close()
				return collegehub.CreditBalance{}, err
			}
			list = append(list, it)
			totalAvail += it.avail
		}
		rows.Close()
		if totalAvail < need {
			return collegehub.CreditBalance{}, fmt.Errorf("可用余额不足以扣减 %d 分（当前可用 %d 分）", need, totalAvail)
		}
		rem := need
		for _, it := range list {
			if rem <= 0 {
				break
			}
			take := it.avail
			if take > rem {
				take = rem
			}
			newAvail := it.avail - take
			newStatus := "active"
			if newAvail == 0 && it.frozen == 0 {
				newStatus = "exhausted"
			}
			if _, err := tx.ExecContext(ctx, `
				UPDATE credit_grants
				SET available_credits = ?, revoked_credits = revoked_credits + ?, status = ?, updated_at = ?
				WHERE id = ?`, newAvail, take, newStatus, now, it.id); err != nil {
				return collegehub.CreditBalance{}, err
			}
			rem -= take
		}
	}

	bal, err := s.getBalanceQuery(ctx, tx, uid, now)
	if err != nil {
		return collegehub.CreditBalance{}, err
	}
	if err := insertLedgerTx(ctx, tx, uid, collegehub.AppHub, "admin_adjust", delta, bal.Available, refID, operator, reason, now); err != nil {
		return collegehub.CreditBalance{}, err
	}
	if err := tx.Commit(); err != nil {
		return collegehub.CreditBalance{}, err
	}
	return bal, nil
}
