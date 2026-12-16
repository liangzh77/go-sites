package hub

import (
	"context"
	"strings"

	"github.com/liangzh77/go-sites/internal/collegehub"
)

type AdminUserRow struct {
	ID                string                          `json:"id"`
	Email             string                          `json:"email"`
	Status            string                          `json:"status"`
	TrialClaimed      bool                            `json:"trialClaimed"`
	AvailableCredits  int                             `json:"availableCredits"`
	MonthlyCredits    int                             `json:"monthlyCredits"`
	PermanentCredits  int                             `json:"permanentCredits"`
	FrozenCredits     int                             `json:"frozenCredits"`
	TotalSpentCredits int                             `json:"totalSpentCredits"`
	Subscription      *collegehub.SubscriptionSummary `json:"subscription,omitempty"`
	CreatedAtUnix     int64                           `json:"createdAtUnix"`
	CreatedAtBJ       string                          `json:"createdAtBj"`
	LastSeenAtUnix    int64                           `json:"lastSeenAtUnix"`
}

type AdminOverview struct {
	DailyTrial           DailyTrialUsage          `json:"dailyTrial"`
	TotalUsers           int                      `json:"totalUsers"`
	ActiveUsers          int                      `json:"activeUsers"`
	DeactivatedUsers     int                      `json:"deactivatedUsers"`
	ActiveSubscriptions  int                      `json:"activeSubscriptions"`
	TotalAvailableCredit int                      `json:"totalAvailableCredits"`
	TotalFrozenCredit    int                      `json:"totalFrozenCredits"`
	TotalConsumedCredit  int                      `json:"totalConsumedCredits"`
	PaidOrdersCount      int                      `json:"paidOrdersCount"`
	PaidAmountFen        int                      `json:"paidAmountFen"`
	TrialGiftCredits     int                      `json:"trialGiftCredits"`
	AppUsage             []AppUsageStat           `json:"appUsage"`
	PricingRules         []collegehub.PricingRule `json:"pricingRules"`
	Products             []ProductDTO             `json:"products"`
	RecentUsers          []AdminUserRow           `json:"recentUsers"`
	RecentOrders         []OrderDTO               `json:"recentOrders"`
	RecentLedger         []LedgerEntryDTO         `json:"recentLedger"`
	RecentRedeemCodes    []RedeemCodeDTO          `json:"recentRedeemCodes"`
}

func (s *Store) SearchAdminUsers(ctx context.Context, query string, limit int) ([]AdminUserRow, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	now := s.Now().Unix()
	q := `SELECT id, email, status, trial_claimed, created_at, last_seen_at FROM users`
	var args []any
	if sTrim := strings.TrimSpace(query); sTrim != "" {
		like := "%" + strings.ToLower(sTrim) + "%"
		q += ` WHERE lower(email) LIKE ? OR lower(id) LIKE ?`
		args = append(args, like, like)
	}
	q += ` ORDER BY created_at DESC LIMIT ?`
	args = append(args, limit)

	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	var out []AdminUserRow
	for rows.Next() {
		var u AdminUserRow
		var tc int
		if err := rows.Scan(&u.ID, &u.Email, &u.Status, &tc, &u.CreatedAtUnix, &u.LastSeenAtUnix); err != nil {
			rows.Close()
			return nil, err
		}
		u.TrialClaimed = tc != 0
		u.CreatedAtBJ = FormatBJ(u.CreatedAtUnix)
		out = append(out, u)
	}
	rows.Close()

	for i := range out {
		bal, _ := s.getBalanceQuery(ctx, s.db, out[i].ID, now)
		out[i].AvailableCredits = bal.Available
		out[i].MonthlyCredits = bal.MonthlyAvailable
		out[i].PermanentCredits = bal.PermanentAvailable
		out[i].FrozenCredits = bal.Frozen
		out[i].TotalSpentCredits = bal.TotalSpent
		out[i].Subscription = s.getUserSubscriptionTx(ctx, s.db, out[i].ID, now)
	}
	if out == nil {
		out = []AdminUserRow{}
	}
	return out, nil
}

func (s *Store) GetAdminOverview(ctx context.Context) (*AdminOverview, error) {
	now := s.Now().Unix()
	usage, err := dailyTrialUsage(ctx, s.db, now)
	if err != nil {
		return nil, err
	}
	ov := &AdminOverview{
		DailyTrial:       usage,
		TrialGiftCredits: s.GetTrialGiftCredits(ctx),
	}
	_ = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users`).Scan(&ov.TotalUsers)
	_ = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE status = 'active'`).Scan(&ov.ActiveUsers)
	_ = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE status = 'deactivated'`).Scan(&ov.DeactivatedUsers)
	_ = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM subscriptions WHERE status = 'active' AND current_period_end > ?`, now).Scan(&ov.ActiveSubscriptions)
	_ = s.db.QueryRowContext(ctx, `SELECT COALESCE(SUM(available_credits), 0) FROM credit_grants WHERE status = 'active' AND (expires_at IS NULL OR expires_at > ?)`, now).Scan(&ov.TotalAvailableCredit)
	_ = s.db.QueryRowContext(ctx, `SELECT COALESCE(SUM(frozen_credits), 0) FROM credit_grants`).Scan(&ov.TotalFrozenCredit)
	_ = s.db.QueryRowContext(ctx, `SELECT COALESCE(SUM(consumed_credits), 0) FROM credit_grants`).Scan(&ov.TotalConsumedCredit)
	_ = s.db.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(SUM(amount_fen), 0) FROM orders WHERE status = 'paid'`).Scan(&ov.PaidOrdersCount, &ov.PaidAmountFen)

	rows, err := s.db.QueryContext(ctx, `
		SELECT app_id, COUNT(*), COALESCE(SUM(total_credits), 0)
		FROM credit_reservations WHERE status = 'settled'
		GROUP BY app_id ORDER BY app_id ASC`)
	if err == nil {
		for rows.Next() {
			var st AppUsageStat
			if rows.Scan(&st.AppID, &st.ConsumedCount, &st.ConsumedCredit) == nil {
				ov.AppUsage = append(ov.AppUsage, st)
			}
		}
		rows.Close()
	}
	if ov.AppUsage == nil {
		ov.AppUsage = []AppUsageStat{}
	}

	ov.PricingRules, _ = s.ListPricingRules(ctx, "")
	ov.Products, _ = s.ListProducts(ctx, true)
	ov.RecentUsers, _ = s.SearchAdminUsers(ctx, "", 50)
	ov.RecentOrders, _ = s.ListOrders(ctx, "", 50)
	ov.RecentLedger, _ = s.ListLedger(ctx, LedgerFilter{Limit: 60})
	ov.RecentRedeemCodes, _ = s.ListRedeemCodes(ctx, "", 60)
	return ov, nil
}
