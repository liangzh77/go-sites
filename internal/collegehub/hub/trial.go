package hub

import (
	"context"
	"encoding/hex"
	"net/http"
	"strconv"
	"time"

	"github.com/liangzh77/go-sites/internal/collegehub"
)

type DailyTrialUsage struct {
	Limit     int    `json:"limit"`
	Used      int    `json:"used"`
	GuestUsed int    `json:"guestUsed"`
	Reserved  int    `json:"reserved"`
	Remaining int    `json:"remaining"`
	Day       string `json:"day"`
}

// Count only trial_gift portions of settled tasks, never credits merely issued.
// All in-flight trial items (including those started yesterday) hold capacity
// until settlement or release. No midnight cron or process-local counters.
func dailyTrialUsage(ctx context.Context, q queryRunner, now int64) (DailyTrialUsage, error) {
	t := time.Unix(now, 0).In(ShanghaiLoc())
	start := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
	from, until := start.Unix(), start.AddDate(0, 0, 1).Unix()
	u := DailyTrialUsage{Day: start.Format("2006-01-02")}
	err := q.QueryRowContext(ctx, `
		SELECT (SELECT value FROM hub_settings WHERE key='daily_trial_limit'),
		       COALESCE(SUM(CASE WHEN r.status='settled' THEN i.amount ELSE 0 END),0),
		       COALESCE(SUM(CASE WHEN r.status='reserved' THEN i.amount ELSE 0 END),0),
		       (SELECT COALESCE(SUM(credits),0) FROM guest_radar_usage WHERE used_at>=? AND used_at<?)
		FROM credit_reservations r
		JOIN credit_reservation_items i ON i.reservation_id=r.id
		JOIN credit_grants g ON g.id=i.grant_id
		WHERE g.source_type='trial_gift' AND
		      (r.status='reserved' OR (r.status='settled' AND r.finalized_at>=? AND r.finalized_at<?))`,
		from, until, from, until).Scan(&u.Limit, &u.Used, &u.Reserved, &u.GuestUsed)
	if err != nil {
		return DailyTrialUsage{}, err
	}
	u.Used += u.GuestUsed
	u.Remaining = max(0, u.Limit-u.Used-u.Reserved)
	return u, nil
}

func (s *Store) DailyTrialUsage(ctx context.Context) (DailyTrialUsage, error) {
	return dailyTrialUsage(ctx, s.db, s.Now().Unix())
}

func (s *Store) SetDailyTrialLimit(ctx context.Context, limit int) error {
	if limit < 0 || limit > 100000000 {
		return ErrInvalidAmount
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.db.ExecContext(ctx, "UPDATE hub_settings SET value=?, updated_at=? WHERE key='daily_trial_limit'",
		strconv.Itoa(limit), s.Now().Unix())
	return err
}

func dailyLimitError(u DailyTrialUsage) error {
	msg := "今日全站免费额度不足，未扣积分。剩余体验分可在北京时间明天 0 点后继续使用。"
	if u.Limit == 0 {
		msg = "免费体验已暂停，体验积分保留，本次未扣分。"
	}
	return &collegehub.APIError{HTTPStatus: http.StatusTooManyRequests, Code: collegehub.ErrCodeTrialLimit, Message: msg}
}

// An anonymous search spends part of the original device allowance. Registration
// transfers only the remainder. A claimed device never accesses account funds.
func deviceTrial(ctx context.Context, q queryRunner, deviceID, fp string) (int, bool, error) {
	var gift, spent int
	var claimed bool
	err := q.QueryRowContext(ctx, `
		SELECT (SELECT value FROM hub_settings WHERE key='trial_gift_credits'),
		       EXISTS(SELECT 1 FROM device_trial_claims WHERE device_id=? OR (fp_hash=? AND fp_hash<>'')),
		       (SELECT COALESCE(SUM(credits),0) FROM guest_radar_usage WHERE device_id=? OR (fp_hash=? AND fp_hash<>''))`,
		deviceID, fp, deviceID, fp).Scan(&gift, &claimed, &spent)
	if err != nil {
		return 0, false, err
	}
	if claimed || (spent > 0 && spent >= gift) {
		return 0, true, nil
	}
	return max(0, gift-spent), false, nil
}

// A read never debits a visitor. The radar commits only after a successful query.
// Recheck both limits and the pass under the same writer lock as registration
// and ReserveCredits so duplicate requests and retries can only spend once.
func (s *Store) GuestRadar(ctx context.Context, req collegehub.GuestRadarRequest) (*collegehub.GuestRadarResult, error) {
	if digest, err := hex.DecodeString(req.QueryHash); err != nil || len(digest) != 32 || req.DeviceID == "" {
		return nil, &collegehub.APIError{HTTPStatus: 400, Code: "INVALID_REQUEST", Message: "缺少设备或检索标识"}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	now := s.Now().Unix()
	var fp string
	var last int64
	err = tx.QueryRowContext(ctx, `
		SELECT fp_hash, COALESCE((SELECT MAX(used_at) FROM guest_radar_usage
			WHERE device_id=devices.id AND query_hash=?),0)
		FROM devices WHERE id=?`, req.QueryHash, req.DeviceID).Scan(&fp, &last)
	if err != nil {
		return nil, err
	}
	left, _, err := deviceTrial(ctx, tx, req.DeviceID, fp)
	if err != nil {
		return nil, err
	}
	out := &collegehub.GuestRadarResult{Remaining: left}
	if last > 0 && last+collegehub.RadarPassSeconds > now {
		out.FreeUntil = last + collegehub.RadarPassSeconds
		return out, nil
	}
	if !req.Check && !req.Commit {
		return out, nil
	}
	if fp == "" {
		return nil, &collegehub.APIError{HTTPStatus: 401, Code: collegehub.ErrCodeAuthRequired, Message: "未能识别当前设备，请登录后检索。"}
	}
	var cost int
	if err := tx.QueryRowContext(ctx, "SELECT credits FROM pricing_rules WHERE app_id='nsfc-radar' AND action_type='query'").Scan(&cost); err != nil {
		return nil, err
	}
	if cost > left {
		return nil, &collegehub.APIError{HTTPStatus: 401, Code: collegehub.ErrCodeAuthRequired, Message: "本设备的体验积分已领取或不足，请登录后使用账号积分。"}
	}
	if cost > 0 {
		u, err := dailyTrialUsage(ctx, tx, now)
		if err != nil {
			return nil, err
		}
		if u.Remaining < cost {
			return nil, dailyLimitError(u)
		}
	}
	if !req.Commit {
		return out, nil
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO guest_radar_usage(device_id,fp_hash,query_hash,credits,used_at)
		VALUES (?,?,?,?,?)`, req.DeviceID, fp, req.QueryHash, cost, now); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	out.Used = cost
	out.Remaining -= cost
	out.FreeUntil = now + collegehub.RadarPassSeconds
	return out, nil
}
