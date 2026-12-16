package hub

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/liangzh77/go-sites/internal/collegehub"
)

type ProductDTO struct {
	ID             string `json:"id"`
	ProductType    string `json:"productType"` // monthly_sub | credit_pack
	Name           string `json:"name"`
	Description    string `json:"description"`
	AmountFen      int    `json:"amountFen"`
	CreditsAmount  int    `json:"creditsAmount"`
	DurationMonths int    `json:"durationMonths"`
	Enabled        bool   `json:"enabled"`
	SortOrder      int    `json:"sortOrder"`
}

type OrderDTO struct {
	ID             string `json:"id"`
	UserID         string `json:"userId"`
	UserEmail      string `json:"userEmail,omitempty"`
	ProductID      string `json:"productId"`
	ProductType    string `json:"productType"`
	ProductName    string `json:"productName"`
	AmountFen      int    `json:"amountFen"`
	CreditsAmount  int    `json:"creditsAmount"`
	PayChannel     string `json:"payChannel"`
	ChannelTradeNo string `json:"channelTradeNo,omitempty"`
	Status         string `json:"status"`
	ReturnTo       string `json:"returnTo"`
	PaidAtUnix     int64  `json:"paidAtUnix,omitempty"`
	PaidAtBJ       string `json:"paidAtBj,omitempty"`
	RefundedAtUnix int64  `json:"refundedAtUnix,omitempty"`
	RefundReason   string `json:"refundReason,omitempty"`
	CreatedAtUnix  int64  `json:"createdAtUnix"`
	CreatedAtBJ    string `json:"createdAtBj"`
}

type RedeemCodeDTO struct {
	Code             string `json:"code"`
	BatchID          string `json:"batchId"`
	ProductID        string `json:"productId"`
	ProductName      string `json:"productName,omitempty"`
	Status           string `json:"status"`
	RedeemedByUserID string `json:"redeemedByUserId,omitempty"`
	OrderID          string `json:"orderId,omitempty"`
	Note             string `json:"note,omitempty"`
	ExpiresAtUnix    int64  `json:"expiresAtUnix,omitempty"`
	ExpiresAtBJ      string `json:"expiresAtBj,omitempty"`
	CreatedBy        string `json:"createdBy"`
	CreatedAtUnix    int64  `json:"createdAtUnix"`
	RedeemedAtUnix   int64  `json:"redeemedAtUnix,omitempty"`
}

// ── Pluggable PaymentProvider Interface ───────────────────────────────────────

type PaymentSession struct {
	OrderID        string `json:"orderId"`
	Channel        string `json:"channel"`
	CheckoutURL    string `json:"checkoutUrl,omitempty"`
	QRCodeText     string `json:"qrCodeText,omitempty"`
	CheckoutHint   string `json:"checkoutHint,omitempty"`
	WebhookSign    string `json:"webhookSign,omitempty"` // Only populated for SandboxProvider local testing
	WebhookPayload string `json:"webhookPayload,omitempty"`
}

type WebhookEvent struct {
	OrderID        string `json:"orderId"`
	ChannelTradeNo string `json:"channelTradeNo"`
	AmountFen      int    `json:"amountFen"`
	Status         string `json:"status"` // paid | closed
}

type ProviderOrderStatus struct {
	OrderID        string `json:"orderId"`
	Paid           bool   `json:"paid"`
	ChannelTradeNo string `json:"channelTradeNo"`
	AmountFen      int    `json:"amountFen"`
}

type PaymentProvider interface {
	Channel() string
	CreatePayment(ctx context.Context, order *OrderDTO) (*PaymentSession, error)
	VerifyWebhook(r *http.Request, body []byte) (*WebhookEvent, error)
	QueryOrder(ctx context.Context, order *OrderDTO) (*ProviderOrderStatus, error)
	RefundOrder(ctx context.Context, order *OrderDTO, reason string) error
}

// SandboxProvider implements a full signed-webhook & active-query payment channel
// for local integration, automated tests, and pre-merchant-approval checkout flows.
type SandboxProvider struct {
	Secret string
	Store  *Store
}

func (p *SandboxProvider) Channel() string { return "sandbox" }

func (p *SandboxProvider) SignBody(body []byte) string {
	mac := hmac.New(sha256.New, []byte(p.Secret))
	mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

func (p *SandboxProvider) CreatePayment(ctx context.Context, order *OrderDTO) (*PaymentSession, error) {
	ev := WebhookEvent{
		OrderID:        order.ID,
		ChannelTradeNo: "sbx_" + order.ID,
		AmountFen:      order.AmountFen,
		Status:         "paid",
	}
	payload, _ := json.Marshal(ev)
	sig := p.SignBody(payload)
	return &PaymentSession{
		OrderID:        order.ID,
		Channel:        "sandbox",
		QRCodeText:     fmt.Sprintf("sandbox://pay?order_id=%s&amount_fen=%d", order.ID, order.AmountFen),
		CheckoutHint:   "沙箱模拟扫码通道：点击「模拟扫码支付回调」即会向服务端发起带 HMAC-SHA256 签名的异步通知并幂等入账。",
		WebhookSign:    sig,
		WebhookPayload: string(payload),
	}, nil
}

func (p *SandboxProvider) VerifyWebhook(r *http.Request, body []byte) (*WebhookEvent, error) {
	gotSig := strings.TrimSpace(r.Header.Get("X-Sandbox-Signature"))
	if gotSig == "" {
		return nil, errors.New("missing X-Sandbox-Signature")
	}
	wantSig := p.SignBody(body)
	if len(gotSig) != len(wantSig) || subtle.ConstantTimeCompare([]byte(gotSig), []byte(wantSig)) != 1 {
		return nil, errors.New("invalid webhook signature")
	}
	var ev WebhookEvent
	if err := json.Unmarshal(body, &ev); err != nil {
		return nil, err
	}
	if strings.TrimSpace(ev.OrderID) == "" {
		return nil, errors.New("missing orderId in webhook")
	}
	return &ev, nil
}

func (p *SandboxProvider) QueryOrder(ctx context.Context, order *OrderDTO) (*ProviderOrderStatus, error) {
	if order == nil {
		return nil, ErrOrderNotFound
	}
	return &ProviderOrderStatus{
		OrderID:        order.ID,
		Paid:           order.Status == "paid",
		ChannelTradeNo: order.ChannelTradeNo,
		AmountFen:      order.AmountFen,
	}, nil
}

func (p *SandboxProvider) RefundOrder(ctx context.Context, order *OrderDTO, reason string) error {
	return nil
}

// RedeemCodeProvider represents redemption-code based order fulfillment.
type RedeemCodeProvider struct {
	Store *Store
}

func (p *RedeemCodeProvider) Channel() string { return "redeem_code" }

func (p *RedeemCodeProvider) CreatePayment(ctx context.Context, order *OrderDTO) (*PaymentSession, error) {
	return &PaymentSession{
		OrderID:      order.ID,
		Channel:      "redeem_code",
		CheckoutHint: "请输入兑换码完成即时核销入账。",
	}, nil
}

func (p *RedeemCodeProvider) VerifyWebhook(r *http.Request, body []byte) (*WebhookEvent, error) {
	return nil, errors.New("redeem_code channel does not use external webhooks")
}

func (p *RedeemCodeProvider) QueryOrder(ctx context.Context, order *OrderDTO) (*ProviderOrderStatus, error) {
	return &ProviderOrderStatus{
		OrderID:        order.ID,
		Paid:           order.Status == "paid",
		ChannelTradeNo: order.ChannelTradeNo,
		AmountFen:      order.AmountFen,
	}, nil
}

func (p *RedeemCodeProvider) RefundOrder(ctx context.Context, order *OrderDTO, reason string) error {
	return nil
}

// ── Store Product, Order, Subscription & Redeem Code Operations ───────────────

func (s *Store) ListProducts(ctx context.Context, includeDisabled bool) ([]ProductDTO, error) {
	q := `SELECT id, product_type, name, description, amount_fen, credits_amount, duration_months, enabled, sort_order FROM products`
	if !includeDisabled {
		q += ` WHERE enabled = 1`
	}
	q += ` ORDER BY sort_order ASC, id ASC`
	rows, err := s.db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ProductDTO{}
	for rows.Next() {
		var p ProductDTO
		var en int
		if err := rows.Scan(&p.ID, &p.ProductType, &p.Name, &p.Description, &p.AmountFen, &p.CreditsAmount, &p.DurationMonths, &en, &p.SortOrder); err != nil {
			return nil, err
		}
		p.Enabled = en != 0
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) UpsertProduct(ctx context.Context, p ProductDTO) (*ProductDTO, error) {
	if strings.TrimSpace(p.ID) == "" || strings.TrimSpace(p.Name) == "" || p.AmountFen < 0 || p.CreditsAmount <= 0 {
		return nil, ErrInvalidAmount
	}
	if p.ProductType != "monthly_sub" && p.ProductType != "credit_pack" {
		return nil, errors.New("invalid productType")
	}
	en := 0
	if p.Enabled {
		en = 1
	}
	now := s.Now().Unix()
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO products (id, product_type, name, description, amount_fen, credits_amount, duration_months, enabled, sort_order, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			product_type = excluded.product_type,
			name = excluded.name,
			description = excluded.description,
			amount_fen = excluded.amount_fen,
			credits_amount = excluded.credits_amount,
			duration_months = excluded.duration_months,
			enabled = excluded.enabled,
			sort_order = excluded.sort_order,
			updated_at = excluded.updated_at`,
		p.ID, p.ProductType, p.Name, p.Description, p.AmountFen, p.CreditsAmount, p.DurationMonths, en, p.SortOrder, now)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (s *Store) CreateOrder(ctx context.Context, userID, productID, payChannel, returnTo string) (*OrderDTO, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.Now().Unix()
	var userStatus string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM users WHERE id = ?`, userID).Scan(&userStatus); err != nil {
		return nil, ErrNotFound
	}
	if userStatus != collegehub.UserStatusActive {
		return nil, ErrUserDeactivated
	}

	var p ProductDTO
	var en int
	if err := s.db.QueryRowContext(ctx, `
		SELECT id, product_type, name, description, amount_fen, credits_amount, duration_months, enabled, sort_order
		FROM products WHERE id = ?`, productID).
		Scan(&p.ID, &p.ProductType, &p.Name, &p.Description, &p.AmountFen, &p.CreditsAmount, &p.DurationMonths, &en, &p.SortOrder); err != nil {
		return nil, ErrNotFound
	}
	if en == 0 {
		return nil, errors.New("该商品已下架")
	}

	ordID := newID("ord")
	cleanReturn := collegehub.SanitizeReturnTo(returnTo)
	if _, err := s.db.ExecContext(ctx, `
		INSERT INTO orders (
			id, user_id, product_id, product_type, product_name, amount_fen, credits_amount,
			pay_channel, status, return_to, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, 'pending', ?, ?, ?)`,
		ordID, userID, p.ID, p.ProductType, p.Name, p.AmountFen, p.CreditsAmount, payChannel, cleanReturn, now, now); err != nil {
		return nil, err
	}
	return &OrderDTO{
		ID:            ordID,
		UserID:        userID,
		ProductID:     p.ID,
		ProductType:   p.ProductType,
		ProductName:   p.Name,
		AmountFen:     p.AmountFen,
		CreditsAmount: p.CreditsAmount,
		PayChannel:    payChannel,
		Status:        "pending",
		ReturnTo:      cleanReturn,
		CreatedAtUnix: now,
		CreatedAtBJ:   FormatBJ(now),
	}, nil
}

// Custom recharge bounds. One fen buys one credit, so the amount the user types
// in yuan maps to credits by a factor of 100.
const (
	CustomRechargeMinFen = 100    // ¥1
	CustomRechargeMaxFen = 500000 // ¥5000
)

// CreateCustomOrder snapshots the amount and credits. Only confirmed
// payments may fulfill the order, regardless of checkout channel.
func (s *Store) CreateCustomOrder(ctx context.Context, userID string, amountFen int, payChannel, returnTo string) (*OrderDTO, error) {
	if amountFen < CustomRechargeMinFen || amountFen > CustomRechargeMaxFen {
		return nil, fmt.Errorf("自定义充值金额需在 ¥%d 到 ¥%d 之间", CustomRechargeMinFen/100, CustomRechargeMaxFen/100)
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.Now().Unix()
	var userStatus string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM users WHERE id = ?`, userID).Scan(&userStatus); err != nil {
		return nil, ErrNotFound
	}
	if userStatus != collegehub.UserStatusActive {
		return nil, ErrUserDeactivated
	}
	if strings.TrimSpace(payChannel) == "" {
		payChannel = "manual"
	}

	ordID := newID("ord")
	cleanReturn := collegehub.SanitizeReturnTo(returnTo)
	price := fmt.Sprint(amountFen / 100)
	if amountFen%100 != 0 {
		price += fmt.Sprintf(".%02d", amountFen%100)
	}
	name := fmt.Sprintf("自定义充值 ¥%s（%d 积分）", price, amountFen)
	if _, err := s.db.ExecContext(ctx, `
		INSERT INTO orders (
			id, user_id, product_id, product_type, product_name, amount_fen, credits_amount,
			pay_channel, status, return_to, created_at, updated_at
		) VALUES (?, ?, 'custom_recharge', 'credit_pack', ?, ?, ?, ?, 'pending', ?, ?, ?)`,
		ordID, userID, name, amountFen, amountFen, payChannel, cleanReturn, now, now); err != nil {
		return nil, err
	}
	return &OrderDTO{
		ID:            ordID,
		UserID:        userID,
		ProductID:     "custom_recharge",
		ProductType:   "credit_pack",
		ProductName:   name,
		AmountFen:     amountFen,
		CreditsAmount: amountFen,
		PayChannel:    payChannel,
		Status:        "pending",
		ReturnTo:      cleanReturn,
		CreatedAtUnix: now,
		CreatedAtBJ:   FormatBJ(now),
	}, nil
}

func (s *Store) GetOrder(ctx context.Context, orderID string) (*OrderDTO, error) {
	var o OrderDTO
	err := s.db.QueryRowContext(ctx, `
		SELECT o.id, o.user_id, COALESCE(u.email, ''), o.product_id, o.product_type, o.product_name,
		       o.amount_fen, o.credits_amount, o.pay_channel, o.channel_trade_no, o.status, o.return_to,
		       o.paid_at, o.refunded_at, o.refund_reason, o.created_at
		FROM orders o
		LEFT JOIN users u ON u.id = o.user_id
		WHERE o.id = ?`, orderID).
		Scan(&o.ID, &o.UserID, &o.UserEmail, &o.ProductID, &o.ProductType, &o.ProductName,
			&o.AmountFen, &o.CreditsAmount, &o.PayChannel, &o.ChannelTradeNo, &o.Status, &o.ReturnTo,
			&o.PaidAtUnix, &o.RefundedAtUnix, &o.RefundReason, &o.CreatedAtUnix)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrOrderNotFound
	}
	if err != nil {
		return nil, err
	}
	o.CreatedAtBJ = FormatBJ(o.CreatedAtUnix)
	o.PaidAtBJ = FormatBJ(o.PaidAtUnix)
	return &o, nil
}

func (s *Store) ListOrders(ctx context.Context, userID string, limit int) ([]OrderDTO, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	q := `
		SELECT o.id, o.user_id, COALESCE(u.email, ''), o.product_id, o.product_type, o.product_name,
		       o.amount_fen, o.credits_amount, o.pay_channel, o.channel_trade_no, o.status, o.return_to,
		       o.paid_at, o.refunded_at, o.refund_reason, o.created_at
		FROM orders o
		LEFT JOIN users u ON u.id = o.user_id`
	var args []any
	if userID != "" {
		q += ` WHERE o.user_id = ?`
		args = append(args, userID)
	}
	q += ` ORDER BY o.created_at DESC LIMIT ?`
	args = append(args, limit)
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []OrderDTO{}
	for rows.Next() {
		var o OrderDTO
		if err := rows.Scan(&o.ID, &o.UserID, &o.UserEmail, &o.ProductID, &o.ProductType, &o.ProductName,
			&o.AmountFen, &o.CreditsAmount, &o.PayChannel, &o.ChannelTradeNo, &o.Status, &o.ReturnTo,
			&o.PaidAtUnix, &o.RefundedAtUnix, &o.RefundReason, &o.CreatedAtUnix); err != nil {
			return nil, err
		}
		o.CreatedAtBJ = FormatBJ(o.CreatedAtUnix)
		o.PaidAtBJ = FormatBJ(o.PaidAtUnix)
		out = append(out, o)
	}
	return out, rows.Err()
}

// MarkOrderPaid idempotently fulfills a paid order (credit_pack or monthly_sub).
// Duplicate webhooks are safely ignored without double-granting credits.
func (s *Store) MarkOrderPaid(ctx context.Context, orderID, channelTradeNo string, verifiedAmountFen int) (order *OrderDTO, alreadyPaid bool, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	nowTime := s.Now()
	now := nowTime.Unix()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, false, err
	}
	defer tx.Rollback()

	var o OrderDTO
	err = tx.QueryRowContext(ctx, `
		SELECT id, user_id, product_id, product_type, product_name, amount_fen, credits_amount,
		       pay_channel, channel_trade_no, status, return_to, paid_at, created_at
		FROM orders WHERE id = ?`, orderID).
		Scan(&o.ID, &o.UserID, &o.ProductID, &o.ProductType, &o.ProductName, &o.AmountFen, &o.CreditsAmount,
			&o.PayChannel, &o.ChannelTradeNo, &o.Status, &o.ReturnTo, &o.PaidAtUnix, &o.CreatedAtUnix)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, ErrOrderNotFound
	}
	if err != nil {
		return nil, false, err
	}
	if o.Status == "paid" {
		o.CreatedAtBJ = FormatBJ(o.CreatedAtUnix)
		o.PaidAtBJ = FormatBJ(o.PaidAtUnix)
		return &o, true, nil
	}
	if o.Status != "pending" {
		return nil, false, fmt.Errorf("order status is %s, cannot mark paid", o.Status)
	}
	if verifiedAmountFen >= 0 && verifiedAmountFen != o.AmountFen {
		return nil, false, fmt.Errorf("amount mismatch: expected %d fen, got %d fen", o.AmountFen, verifiedAmountFen)
	}

	if err := fulfillOrderTx(ctx, tx, s, &o, channelTradeNo, nowTime); err != nil {
		return nil, false, err
	}
	if err := tx.Commit(); err != nil {
		return nil, false, err
	}
	o.Status = "paid"
	o.ChannelTradeNo = channelTradeNo
	o.PaidAtUnix = now
	o.PaidAtBJ = FormatBJ(now)
	o.CreatedAtBJ = FormatBJ(o.CreatedAtUnix)
	return &o, false, nil
}

func fulfillOrderTx(ctx context.Context, tx *sql.Tx, s *Store, o *OrderDTO, channelTradeNo string, nowTime time.Time) error {
	now := nowTime.Unix()
	if _, err := tx.ExecContext(ctx, `
		UPDATE orders SET status = 'paid', channel_trade_no = ?, paid_at = ?, updated_at = ?
		WHERE id = ?`, channelTradeNo, now, now, o.ID); err != nil {
		return err
	}

	if o.ProductType == "credit_pack" {
		grantID := newID("grt")
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO credit_grants (
				id, user_id, source_type, source_ref_id, initial_credits, available_credits,
				expires_at, priority, status, note, created_at, updated_at
			) VALUES (?, ?, 'credit_pack', ?, ?, ?, NULL, ?, 'active', ?, ?, ?)`,
			grantID, o.UserID, o.ID, o.CreditsAmount, o.CreditsAmount, PriorityCreditPack,
			fmt.Sprintf("购买 %s（永久有效）", o.ProductName), now, now); err != nil {
			return err
		}
		bal, _ := s.getBalanceQuery(ctx, tx, o.UserID, now)
		return insertLedgerTx(ctx, tx, o.UserID, collegehub.AppHub, "grant", o.CreditsAmount, bal.Available, o.ID, "",
			fmt.Sprintf("订单 %s 到账：%s（+%d 永久积分）", o.ID, o.ProductName, o.CreditsAmount), now)
	}

	// Monthly subscription: compute calendar-month period anchored in Asia/Shanghai.
	months := 1
	_ = tx.QueryRowContext(ctx, `SELECT duration_months FROM products WHERE id = ?`, o.ProductID).Scan(&months)
	if months <= 0 {
		months = 1
	}

	var subID string
	var anchorDay int
	var curStart, curEnd int64
	err := tx.QueryRowContext(ctx, `
		SELECT id, anchor_day, current_period_start, current_period_end
		FROM subscriptions WHERE user_id = ?`, o.UserID).
		Scan(&subID, &anchorDay, &curStart, &curEnd)

	tNow := nowTime.In(ShanghaiLoc())
	var periodStart, periodEnd int64
	if errors.Is(err, sql.ErrNoRows) {
		subID = newID("sub")
		anchorDay = tNow.Day()
		periodStart = now
		periodEnd = AddAnchoredMonths(tNow, anchorDay, months).Unix()
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO subscriptions (
				id, user_id, product_id, status, auto_renew, anchor_day,
				current_period_start, current_period_end, monthly_credits_quota, created_at, updated_at
			) VALUES (?, ?, ?, 'active', 0, ?, ?, ?, ?, ?, ?)`,
			subID, o.UserID, o.ProductID, anchorDay, periodStart, periodEnd, o.CreditsAmount, now, now); err != nil {
			return err
		}
	} else if err == nil {
		if curEnd > now {
			// Manual renewal stacking: extend from current_period_end anchored to original anchor_day.
			periodStart = curEnd
			periodEnd = AddAnchoredMonths(time.Unix(curEnd, 0).In(ShanghaiLoc()), anchorDay, months).Unix()
		} else {
			anchorDay = tNow.Day()
			periodStart = now
			periodEnd = AddAnchoredMonths(tNow, anchorDay, months).Unix()
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE subscriptions
			SET product_id = ?, status = 'active', anchor_day = ?,
			    current_period_start = CASE WHEN current_period_end > ? THEN current_period_start ELSE ? END,
			    current_period_end = ?, monthly_credits_quota = ?, updated_at = ?
			WHERE id = ?`,
			o.ProductID, anchorDay, now, periodStart, periodEnd, o.CreditsAmount, now, subID); err != nil {
			return err
		}
	} else {
		return err
	}

	grantID := newID("grt")
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO credit_grants (
			id, user_id, source_type, source_ref_id, initial_credits, available_credits,
			expires_at, priority, status, note, created_at, updated_at
		) VALUES (?, ?, 'monthly_sub', ?, ?, ?, ?, ?, 'active', ?, ?, ?)`,
		grantID, o.UserID, o.ID, o.CreditsAmount, o.CreditsAmount, periodEnd, PriorityMonthlySub,
		fmt.Sprintf("%s（有效期至北京时间 %s）", o.ProductName, FormatBJ(periodEnd)), now, now); err != nil {
		return err
	}

	perID := newID("per")
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO subscription_periods (id, subscription_id, user_id, order_id, period_start, period_end, credits_granted, grant_id, status, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, 'active', ?)`,
		perID, subID, o.UserID, o.ID, periodStart, periodEnd, o.CreditsAmount, grantID, now); err != nil {
		return err
	}

	bal, _ := s.getBalanceQuery(ctx, tx, o.UserID, now)
	return insertLedgerTx(ctx, tx, o.UserID, collegehub.AppHub, "grant", o.CreditsAmount, bal.Available, o.ID, "",
		fmt.Sprintf("月度订阅 %s 到账（+%d 积分，有效至 %s）", o.ID, o.CreditsAmount, FormatBJ(periodEnd)), now)
}

type RefundResult struct {
	OrderID         string                   `json:"orderId"`
	RevokedCredits  int                      `json:"revokedCredits"`
	ConsumedCredits int                      `json:"consumedCredits"`
	Balance         collegehub.CreditBalance `json:"balance"`
}

// RefundOrder refunds a paid order and reverses unconsumed credits from the order's grant batch.
func (s *Store) RefundOrder(ctx context.Context, orderID, operator, reason string) (*RefundResult, error) {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		reason = "运营后台退款冲正"
	}
	if strings.TrimSpace(operator) == "" {
		operator = "admin"
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.Now().Unix()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var userID, prodType, status string
	if err := tx.QueryRowContext(ctx, `SELECT user_id, product_type, status FROM orders WHERE id = ?`, orderID).
		Scan(&userID, &prodType, &status); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrOrderNotFound
		}
		return nil, err
	}
	if status != "paid" {
		return nil, ErrRefundNotAllowed
	}

	srcType := "credit_pack"
	if prodType == "monthly_sub" {
		srcType = "monthly_sub"
	}
	var grantID string
	var avail, frozen, consumed int
	err = tx.QueryRowContext(ctx, `
		SELECT id, available_credits, frozen_credits, consumed_credits
		FROM credit_grants WHERE source_type = ? AND source_ref_id = ?`, srcType, orderID).
		Scan(&grantID, &avail, &frozen, &consumed)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	revoked := 0
	if grantID != "" {
		if frozen > 0 {
			return nil, errors.New("该订单关联批次仍有冻结中的在途任务，请待任务结束后再退款")
		}
		revoked = avail
		if _, err := tx.ExecContext(ctx, `
			UPDATE credit_grants
			SET available_credits = 0, revoked_credits = revoked_credits + ?, status = 'revoked', updated_at = ?
			WHERE id = ?`, revoked, now, grantID); err != nil {
			return nil, err
		}
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE orders SET status = 'refunded', refunded_at = ?, refund_reason = ?, updated_at = ?
		WHERE id = ?`, now, truncateStr(reason, 200), now, orderID); err != nil {
		return nil, err
	}

	if prodType == "monthly_sub" {
		_, _ = tx.ExecContext(ctx, `UPDATE subscription_periods SET status = 'refunded' WHERE order_id = ?`, orderID)
		// Recalculate subscription current_period_end from remaining active periods.
		var maxEnd sql.NullInt64
		_ = tx.QueryRowContext(ctx, `SELECT MAX(period_end) FROM subscription_periods WHERE user_id = ? AND status = 'active'`, userID).Scan(&maxEnd)
		if maxEnd.Valid && maxEnd.Int64 > now {
			_, _ = tx.ExecContext(ctx, `UPDATE subscriptions SET current_period_end = ?, updated_at = ? WHERE user_id = ?`, maxEnd.Int64, now, userID)
		} else {
			_, _ = tx.ExecContext(ctx, `UPDATE subscriptions SET status = 'canceled', auto_renew = 0, current_period_end = ?, updated_at = ? WHERE user_id = ?`, now, now, userID)
		}
	}

	bal, _ := s.getBalanceQuery(ctx, tx, userID, now)
	if err := insertLedgerTx(ctx, tx, userID, collegehub.AppHub, "order_refund", -revoked, bal.Available, orderID, operator,
		fmt.Sprintf("订单 %s 退款冲正（扣回未消费 %d 积分，原因：%s）", orderID, revoked, reason), now); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &RefundResult{
		OrderID:         orderID,
		RevokedCredits:  revoked,
		ConsumedCredits: consumed,
		Balance:         bal,
	}, nil
}

// SetSubscriptionAutoRenew toggles or cancels auto_renew on the user's subscription.
func (s *Store) SetSubscriptionAutoRenew(ctx context.Context, userID string, autoRenew bool) (*collegehub.SubscriptionSummary, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.Now().Unix()
	val := 0
	if autoRenew {
		val = 1
	}
	res, err := s.db.ExecContext(ctx, `
		UPDATE subscriptions
		SET auto_renew = ?,
		    channel_agreement_no = CASE WHEN ? = 0 THEN '' ELSE channel_agreement_no END,
		    updated_at = ?
		WHERE user_id = ?`, val, val, now, userID)
	if err != nil {
		return nil, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, ErrNotFound
	}
	return s.getUserSubscriptionTx(ctx, s.db, userID, now), nil
}

// ── Redeem Code Batch Generation & Redemption ─────────────────────────────────

const redeemAlphabet = "23456789ABCDEFGHJKLMNPQRSTUVWXYZ"

func generateRedeemCodeString() string {
	var buf [12]byte
	_, _ = rand.Read(buf[:])
	chars := make([]byte, 12)
	for i := 0; i < 12; i++ {
		chars[i] = redeemAlphabet[int(buf[i])%len(redeemAlphabet)]
	}
	return fmt.Sprintf("COL-%s-%s-%s", string(chars[0:4]), string(chars[4:8]), string(chars[8:12]))
}

func (s *Store) GenerateRedeemCodes(ctx context.Context, productID string, count int, validDays int, note, createdBy string) (batchID string, codes []string, err error) {
	if count <= 0 || count > 200 {
		return "", nil, errors.New("单次生成数量须在 1 到 200 之间")
	}
	if strings.TrimSpace(createdBy) == "" {
		createdBy = "admin"
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.Now().Unix()
	var prodExists string
	if err := s.db.QueryRowContext(ctx, `SELECT id FROM products WHERE id = ?`, productID).Scan(&prodExists); err != nil {
		return "", nil, ErrNotFound
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", nil, err
	}
	defer tx.Rollback()

	batchID = newID("rcb")
	var exp sql.NullInt64
	if validDays > 0 {
		exp = sql.NullInt64{Int64: now + int64(validDays)*86400, Valid: true}
	}

	codes = make([]string, 0, count)
	for len(codes) < count {
		c := generateRedeemCodeString()
		_, err := tx.ExecContext(ctx, `
			INSERT INTO redeem_codes (code, batch_id, product_id, status, note, expires_at, created_by, created_at)
			VALUES (?, ?, ?, 'unused', ?, ?, ?, ?)`,
			c, batchID, productID, truncateStr(strings.TrimSpace(note), 160), exp, createdBy, now)
		if err != nil {
			if strings.Contains(err.Error(), "UNIQUE") {
				continue
			}
			return "", nil, err
		}
		codes = append(codes, c)
	}
	if err := tx.Commit(); err != nil {
		return "", nil, err
	}
	return batchID, codes, nil
}

func (s *Store) ListRedeemCodes(ctx context.Context, batchID string, limit int) ([]RedeemCodeDTO, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	q := `
		SELECT r.code, r.batch_id, r.product_id, COALESCE(p.name, ''), r.status,
		       r.redeemed_by_user_id, r.order_id, r.note, r.expires_at, r.created_by, r.created_at, r.redeemed_at
		FROM redeem_codes r
		LEFT JOIN products p ON p.id = r.product_id`
	var args []any
	if strings.TrimSpace(batchID) != "" {
		q += ` WHERE r.batch_id = ?`
		args = append(args, strings.TrimSpace(batchID))
	}
	q += ` ORDER BY r.created_at DESC, r.code ASC LIMIT ?`
	args = append(args, limit)
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []RedeemCodeDTO{}
	for rows.Next() {
		var item RedeemCodeDTO
		var exp sql.NullInt64
		if err := rows.Scan(&item.Code, &item.BatchID, &item.ProductID, &item.ProductName, &item.Status,
			&item.RedeemedByUserID, &item.OrderID, &item.Note, &exp, &item.CreatedBy, &item.CreatedAtUnix, &item.RedeemedAtUnix); err != nil {
			return nil, err
		}
		if exp.Valid {
			item.ExpiresAtUnix = exp.Int64
			item.ExpiresAtBJ = FormatBJ(exp.Int64)
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

// RedeemCode atomically consumes an unused redeem code and fulfills its associated product
// (credit_pack or monthly_sub) inside a single transaction.
func (s *Store) RedeemCode(ctx context.Context, userID, rawCode, returnTo string) (*OrderDTO, collegehub.CreditBalance, error) {
	code := strings.ToUpper(strings.TrimSpace(rawCode))
	if code == "" {
		return nil, collegehub.CreditBalance{}, ErrRedeemInvalid
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	nowTime := s.Now()
	now := nowTime.Unix()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, collegehub.CreditBalance{}, err
	}
	defer tx.Rollback()

	var userStatus string
	if err := tx.QueryRowContext(ctx, `SELECT status FROM users WHERE id = ?`, userID).Scan(&userStatus); err != nil {
		return nil, collegehub.CreditBalance{}, ErrNotFound
	}
	if userStatus != collegehub.UserStatusActive {
		return nil, collegehub.CreditBalance{}, ErrUserDeactivated
	}

	var productID, rStatus string
	var exp sql.NullInt64
	err = tx.QueryRowContext(ctx, `SELECT product_id, status, expires_at FROM redeem_codes WHERE code = ?`, code).
		Scan(&productID, &rStatus, &exp)
	if errors.Is(err, sql.ErrNoRows) || rStatus != "unused" {
		return nil, collegehub.CreditBalance{}, ErrRedeemInvalid
	}
	if err != nil {
		return nil, collegehub.CreditBalance{}, err
	}
	if exp.Valid && exp.Int64 <= now {
		return nil, collegehub.CreditBalance{}, errors.New("该兑换码已过期")
	}

	var p ProductDTO
	if err := tx.QueryRowContext(ctx, `
		SELECT id, product_type, name, description, amount_fen, credits_amount, duration_months
		FROM products WHERE id = ?`, productID).
		Scan(&p.ID, &p.ProductType, &p.Name, &p.Description, &p.AmountFen, &p.CreditsAmount, &p.DurationMonths); err != nil {
		return nil, collegehub.CreditBalance{}, ErrNotFound
	}

	ordID := newID("ord")
	cleanRet := collegehub.SanitizeReturnTo(returnTo)
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO orders (
			id, user_id, product_id, product_type, product_name, amount_fen, credits_amount,
			pay_channel, channel_trade_no, status, return_to, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, 'redeem_code', ?, 'pending', ?, ?, ?)`,
		ordID, userID, p.ID, p.ProductType, p.Name, p.AmountFen, p.CreditsAmount, code, cleanRet, now, now); err != nil {
		return nil, collegehub.CreditBalance{}, err
	}

	o := &OrderDTO{
		ID:             ordID,
		UserID:         userID,
		ProductID:      p.ID,
		ProductType:    p.ProductType,
		ProductName:    p.Name,
		AmountFen:      p.AmountFen,
		CreditsAmount:  p.CreditsAmount,
		PayChannel:     "redeem_code",
		ChannelTradeNo: code,
		Status:         "paid",
		ReturnTo:       cleanRet,
		PaidAtUnix:     now,
		PaidAtBJ:       FormatBJ(now),
		CreatedAtUnix:  now,
		CreatedAtBJ:    FormatBJ(now),
	}
	if err := fulfillOrderTx(ctx, tx, s, o, code, nowTime); err != nil {
		return nil, collegehub.CreditBalance{}, err
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE redeem_codes SET status = 'redeemed', redeemed_by_user_id = ?, order_id = ?, redeemed_at = ?
		WHERE code = ? AND status = 'unused'`, userID, ordID, now, code); err != nil {
		return nil, collegehub.CreditBalance{}, err
	}

	bal, err := s.getBalanceQuery(ctx, tx, userID, now)
	if err != nil {
		return nil, collegehub.CreditBalance{}, err
	}
	if err := tx.Commit(); err != nil {
		return nil, collegehub.CreditBalance{}, err
	}
	return o, bal, nil
}
