package hub

import (
	"bytes"
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"
)

// Waffo production webhook key distributed with @waffo/pancake-ts 0.30.0.
// Never accept test-signed notifications on this channel.
const waffoProductionKey = `-----BEGIN PUBLIC KEY-----
MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEAz+xApdTIb4ua+DgZKQ54
iBsD82ybyhGCLRETONW4Jgbb3A8DUM1LqBk6r/CmTOCHqLalTQHNigvP3R5zkDNX
iRJz6gA4MJ/+8K0+mnEE2RISQzN+Qu65TNd6svb+INm/kMaftY4uIXr6y6kchtTJ
dwnQhcKdAL2v7h7IFnkVelQsKxDdb2PqX8xX/qwd01iXvMcpCCaXovUwZsxH2QN5
ZKBTseJivbhUeyJCco4fdUyxOMHe2ybCVhyvim2uxAl1nkvL5L8RCWMCAV55LLo0
9OhmLahz/DYNu13YLVP6dvIT09ZFBYU6Owj1NxdinTynlJCFS9VYwBgmftosSE1U
dwIDAQAB
-----END PUBLIC KEY-----`

type WaffoConfig struct {
	MerchantID, PrivateKey, StoreID string
	Products                        map[string]string
}

type WaffoProvider struct {
	merchantID, storeID string
	products            map[string]string
	key                 *rsa.PrivateKey
	verifier            *rsa.PublicKey
	client              *http.Client
	statusMu            sync.Mutex
	validUntil          time.Time
	ready               bool
}

func NewWaffoProvider(cfg WaffoConfig) (*WaffoProvider, error) {
	if cfg.MerchantID == "" || cfg.StoreID == "" {
		return nil, errors.New("missing Waffo merchant or store")
	}
	for _, sku := range []string{"custom_recharge", "pack_small", "pack_large", "sub_monthly"} {
		if !strings.HasPrefix(cfg.Products[sku], "PROD_") {
			return nil, fmt.Errorf("missing Waffo product for %s", sku)
		}
	}
	s := strings.ReplaceAll(strings.TrimSpace(cfg.PrivateKey), "\\n", "\n")
	der, _ := base64.StdEncoding.DecodeString(s)
	if block, _ := pem.Decode([]byte(s)); block != nil {
		der = block.Bytes
	}
	key, err := x509.ParsePKCS1PrivateKey(der)
	if err != nil {
		raw, _ := x509.ParsePKCS8PrivateKey(der)
		key, _ = raw.(*rsa.PrivateKey)
	}
	if key == nil || key.Validate() != nil {
		return nil, errors.New("invalid Waffo signing key")
	}
	block, _ := pem.Decode([]byte(waffoProductionKey))
	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	return &WaffoProvider{merchantID: cfg.MerchantID, storeID: cfg.StoreID, products: cfg.Products, key: key, verifier: pub.(*rsa.PublicKey),
		client: &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}, nil
}

func (p *WaffoProvider) Channel() string { return "waffo" }

// Approval is per store and separate from publication of the products.
// Query only for billing visits and orders, never on unrelated account calls.
func (p *WaffoProvider) Ready(ctx context.Context) (bool, error) {
	p.statusMu.Lock()
	defer p.statusMu.Unlock()
	if time.Now().Before(p.validUntil) {
		return p.ready, nil
	}
	var data struct {
		Store struct {
			ID, Status  string
			ProdEnabled bool
		}
	}
	err := p.post(ctx, "/v1/graphql", map[string]any{
		"query":     `query ($s:String!) { store(id:$s) { id status prodEnabled } }`,
		"variables": map[string]string{"s": p.storeID},
	}, "", &data)
	if err != nil {
		return false, err
	}
	if data.Store.ID != p.storeID || data.Store.Status != "active" {
		return false, errors.New("inactive Waffo store")
	}
	p.ready = data.Store.ProdEnabled
	p.validUntil = time.Now().Add(time.Minute)
	return p.ready, nil
}

func (p *WaffoProvider) post(ctx context.Context, path string, body any, idempotency string, result any) error {
	b, err := json.Marshal(body)
	if err != nil {
		return err
	}
	ts := strconv.FormatInt(time.Now().Unix(), 10)
	hash := sha256.Sum256(b)
	digest := sha256.Sum256([]byte("POST\n" + path + "\n" + ts + "\n" + base64.StdEncoding.EncodeToString(hash[:])))
	sig, err := rsa.SignPKCS1v15(rand.Reader, p.key, crypto.SHA256, digest[:])
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.waffo.ai"+path, bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Merchant-Id", p.merchantID)
	req.Header.Set("X-Timestamp", ts)
	req.Header.Set("X-Signature", base64.StdEncoding.EncodeToString(sig))
	if idempotency != "" {
		req.Header.Set("X-Idempotency-Key", idempotency)
	}
	resp, err := p.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	var env struct {
		Data   json.RawMessage
		Errors []json.RawMessage
	}
	if err = json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&env); err != nil || resp.StatusCode/100 != 2 || len(env.Errors) > 0 || len(env.Data) == 0 || string(env.Data) == "null" {
		return fmt.Errorf("Waffo %s failed (HTTP %d)", path, resp.StatusCode)
	}
	return json.Unmarshal(env.Data, result)
}

func (s *Server) handleScreenPrompt(w http.ResponseWriter, r *http.Request) {
	var in struct{ Prompt string }
	if err := decodeJSON(w, r, &in, 128<<10); err != nil {
		writeAPIErr(w, http.StatusBadRequest, "INVALID_PROMPT", "无法读取生成要求")
		return
	}
	prompt := strings.TrimSpace(in.Prompt)
	if utf8.RuneCountInString(prompt) > 10000 {
		writeAPIErr(w, http.StatusBadRequest, "PROMPT_TOO_LONG", "请将生成要求缩短至 10000 字符以内")
		return
	}
	provider, configured := s.Cfg.Checkout.(*WaffoProvider)
	if !configured && !s.Cfg.Production {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if !configured {
		writeAPIErr(w, http.StatusServiceUnavailable, "PROMPT_SCAN_UNAVAILABLE", "内容安全检查暂不可用，请稍后重试")
		return
	}
	if prompt == "" {
		prompt = "根据用户提供的学术资料制作科研图表。"
	}
	locale := "en"
	for _, char := range prompt {
		if unicode.Is(unicode.Han, char) {
			locale = "zh"
			break
		}
	}
	var result struct{ Action string }
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	if err := provider.post(ctx, "/v1/actions/verification/scan-prompt", map[string]string{
		"prompt": prompt, "locale": locale,
	}, "", &result); err != nil {
		writeAPIErr(w, http.StatusServiceUnavailable, "PROMPT_SCAN_UNAVAILABLE", "内容安全检查暂不可用，请稍后重试")
		return
	}
	if result.Action != "allow" {
		writeAPIErr(w, http.StatusUnprocessableEntity, "PROMPT_NOT_ALLOWED", "生成要求未通过内容安全检查，请修改后重试")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (p *WaffoProvider) CreatePayment(ctx context.Context, o *OrderDTO) (*PaymentSession, error) {
	product := p.products[o.ProductID]
	if product == "" || o.AmountFen <= 0 || o.PayChannel != p.Channel() || o.Status != "pending" {
		return nil, errors.New("invalid checkout order")
	}
	var auth struct{ Token string }
	if err := p.post(ctx, "/v1/actions/auth/issue-session-token", map[string]string{
		"productId": product, "buyerIdentity": "college_" + o.UserID,
	}, "", &auth); err != nil {
		return nil, err
	}
	if auth.Token == "" {
		return nil, errors.New("missing buyer token")
	}
	ref := "college_" + o.ID
	var session struct{ CheckoutURL string }
	err := p.post(ctx, "/v1/actions/checkout/create-session", map[string]any{
		"productId": product, "currency": "CNY", "orderMerchantExternalId": ref,
		"priceSnapshot": map[string]string{"amount": fmt.Sprintf("%d.%02d", o.AmountFen/100, o.AmountFen%100), "taxCategory": "saas"},
		"metadata":      map[string]string{"sku": o.ProductID, "app": "college-hub"},
		"successUrl":    "https://liangz77.cn/college/billing?order_id=" + url.QueryEscape(o.ID),
	}, ref, &session)
	if err != nil {
		return nil, err
	}
	u, err := url.Parse(session.CheckoutURL)
	if err != nil || u.Scheme != "https" || u.Host != "pancake.waffo.ai" || u.User != nil || u.Fragment != "" {
		return nil, errors.New("invalid Waffo checkout URL")
	}
	u.Fragment = "token=" + auth.Token
	return &PaymentSession{Channel: p.Channel(), OrderID: o.ID, CheckoutURL: u.String()}, nil
}

// Waffo returns decimal display strings. Do not round fractional fen or
// accept other currencies, including for the active check on browser return.
func yuanToFen(value string) (int, error) {
	whole, fraction, _ := strings.Cut(value, ".")
	if whole == "" || len(whole) > 9 || len(fraction) > 2 {
		return 0, ErrInvalidAmount
	}
	for _, d := range whole + fraction {
		if d < '0' || d > '9' {
			return 0, ErrInvalidAmount
		}
	}
	n, err := strconv.Atoi(whole + (fraction + "00")[:2])
	if err != nil || n <= 0 {
		return 0, ErrInvalidAmount
	}
	return n, nil
}

const queryWaffoPayments = `query ($ref: String!) { payments(filter:{orderMerchantExternalId:{eq:$ref}}) { id orderId status refundStatus pspAmountDetails { currency amount } orderMerchantExternalId snapshotAmountDetails {currency total} onetimeOrder { id status testMode onetimeProduct { id storeId } } } }`

func (p *WaffoProvider) QueryOrder(ctx context.Context, o *OrderDTO) (*ProviderOrderStatus, error) {
	ref := "college_" + o.ID
	var result struct {
		Payments []struct {
			OrderID, Status, OrderMerchantExternalID, RefundStatus string
			SnapshotAmountDetails                                  struct{ Currency, Total string }
			PSPAmountDetails                                       struct{ Currency, Amount string }
			OnetimeOrder                                           struct {
				ID, Status     string
				TestMode       *bool
				OnetimeProduct struct{ ID, StoreID string }
			}
		}
	}
	if err := p.post(ctx, "/v1/graphql", map[string]any{"query": queryWaffoPayments, "variables": map[string]string{"ref": ref}}, "", &result); err != nil {
		return nil, err
	}
	for _, pay := range result.Payments {
		order := pay.OnetimeOrder
		product := order.OnetimeProduct
		if pay.Status != "succeeded" || pay.OrderMerchantExternalID != ref || pay.OrderID == "" || order.ID != pay.OrderID || order.TestMode == nil || *order.TestMode || order.Status != "completed" || pay.RefundStatus != "none" || product.StoreID != p.storeID || product.ID == "" || product.ID != p.products[o.ProductID] {
			continue
		}
		currency, amount := pay.PSPAmountDetails.Currency, pay.PSPAmountDetails.Amount
		if amount == "" {
			currency, amount = pay.SnapshotAmountDetails.Currency, pay.SnapshotAmountDetails.Total
		}
		fen, err := yuanToFen(amount)
		if err != nil || currency != "CNY" || fen != o.AmountFen {
			return nil, errors.New("Waffo payment amount mismatch")
		}
		return &ProviderOrderStatus{Paid: true, OrderID: o.ID, ChannelTradeNo: pay.OrderID, AmountFen: fen}, nil
	}
	return &ProviderOrderStatus{OrderID: o.ID}, nil
}

func (p *WaffoProvider) VerifyWebhook(r *http.Request, body []byte) (*WebhookEvent, error) {
	var ts, encoded string
	for _, part := range strings.Split(r.Header.Get("X-Waffo-Signature"), ",") {
		k, v, _ := strings.Cut(strings.TrimSpace(part), "=")
		switch k {
		case "t":
			ts = v
		case "v1":
			encoded = v
		}
	}
	stamp, err := strconv.ParseInt(ts, 10, 64)
	age := time.Since(time.UnixMilli(stamp))
	if err != nil || age < -time.Minute || age > 45*time.Minute {
		return nil, errors.New("invalid webhook timestamp")
	}
	signature, err := base64.StdEncoding.DecodeString(encoded)
	hash := sha256.Sum256(append([]byte(ts+"."), body...))
	if err != nil || rsa.VerifyPKCS1v15(p.verifier, crypto.SHA256, hash[:], signature) != nil {
		return nil, errors.New("invalid webhook signature")
	}
	var event struct {
		StoreID, Mode, EventType string
		Data                     struct{ OrderID, OrderMerchantExternalID, Currency, ChargedAmount, RefundedAmount, Amount, OrderStatus string }
	}
	if json.Unmarshal(body, &event) != nil || event.StoreID != p.storeID || event.Mode != "prod" {
		return nil, errors.New("invalid webhook origin")
	}
	data := event.Data
	if !strings.HasPrefix(data.OrderMerchantExternalID, "college_ord_") {
		return &WebhookEvent{Status: "ignored"}, nil
	}
	out := &WebhookEvent{OrderID: strings.TrimPrefix(data.OrderMerchantExternalID, "college_"), ChannelTradeNo: data.OrderID}
	var value string
	switch event.EventType {
	case "order.completed":
		if data.OrderStatus != "" && data.OrderStatus != "completed" {
			return nil, errors.New("order not completed")
		}
		out.Status, value = "paid", data.ChargedAmount
	case "refund.succeeded":
		out.Status, value = "refunded", data.RefundedAmount
	default:
		return &WebhookEvent{Status: "ignored"}, nil
	}
	if value == "" {
		value = data.Amount
	}
	out.AmountFen, err = yuanToFen(value)
	if err != nil || data.Currency != "CNY" || data.OrderID == "" {
		return nil, errors.New("invalid transaction details")
	}
	return out, nil
}

func (p *WaffoProvider) RefundOrder(context.Context, *OrderDTO, string) error {
	return errors.New("请在 Waffo 后台办理原路退款，收到全额退款通知后会自动冲正积分。")
}
