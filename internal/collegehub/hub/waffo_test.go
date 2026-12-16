package hub

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/liangzh77/go-sites/internal/collegehub"
)

type roundTripWaffo func(*http.Request) (*http.Response, error)

func (f roundTripWaffo) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestWaffoCheckout(t *testing.T) {
	ctx := context.Background()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	p, err := NewWaffoProvider(WaffoConfig{MerchantID: "MER_test", StoreID: "STO_college", PrivateKey: base64.StdEncoding.EncodeToString(x509.MarshalPKCS1PrivateKey(key)), Products: map[string]string{"custom_recharge": "PROD_topup", "pack_small": "PROD_small", "pack_large": "PROD_large", "sub_monthly": "PROD_monthly"}})
	if err != nil {
		t.Fatal(err)
	}
	p.verifier = &key.PublicKey
	dir := t.TempDir()
	st, err := OpenStore(filepath.Join(dir, "db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	auth, err := NewAuthManager(filepath.Join(dir, "key"), true, "")
	if err != nil {
		t.Fatal(err)
	}
	s := NewServer(ServerConfig{Checkout: p, Production: true}, st, auth, nil)
	const email = "buyer@example.com"
	code, _, err := st.PrepareEmailCode(ctx, auth, collegehub.SendCodeRequest{Email: email, Purpose: "register"})
	if err != nil {
		t.Fatal(err)
	}
	reg, err := st.CompleteRegistration(ctx, auth, CompleteRegistrationInput{Email: email, Code: code})
	if err != nil {
		t.Fatal(err)
	}
	ready := false
	var checkoutRef, paidRef string
	p.client.Transport = roundTripWaffo(func(r *http.Request) (*http.Response, error) {
		b, _ := io.ReadAll(r.Body)
		hash := sha256.Sum256(b)
		msg := strings.Join([]string{"POST", r.URL.Path, r.Header.Get("X-Timestamp"), base64.StdEncoding.EncodeToString(hash[:])}, "\n")
		digest := sha256.Sum256([]byte(msg))
		sig, _ := base64.StdEncoding.DecodeString(r.Header.Get("X-Signature"))
		if r.URL.Host != "api.waffo.ai" || r.Header.Get("X-Merchant-Id") != "MER_test" || rsa.VerifyPKCS1v15(&key.PublicKey, crypto.SHA256, digest[:], sig) != nil {
			t.Fatal("bad request signature")
		}
		var response string
		switch r.URL.Path {
		case "/v1/graphql":
			if strings.Contains(string(b), "prodEnabled") {
				response = fmt.Sprintf(`{"store":{"id":"STO_college","status":"active","prodEnabled":%t}}`, ready)
			} else if paidRef != "" {
				response = fmt.Sprintf(`{"payments":[{"orderId":"ORD_b","status":"succeeded","refundStatus":"none","orderMerchantExternalId":%q,"pspAmountDetails":{"amount":"2.00","currency":"CNY"},"onetimeOrder":{"id":"ORD_b","status":"completed","testMode":false,"onetimeProduct":{"id":"PROD_topup","storeId":"STO_college"}}}]}`, paidRef)
			} else {
				response = `{"payments":[]}`
			}
		case "/v1/actions/auth/issue-session-token":
			if !strings.Contains(string(b), "college_"+reg.UserID) {
				t.Fatal("missing buyer identity")
			}
			response = `{"token":"test-token"}`
		case "/v1/actions/checkout/create-session":
			var req struct {
				ProductID, Currency, OrderMerchantExternalID, SuccessURL string
				PriceSnapshot                                            struct{ Amount string }
			}
			if err := json.Unmarshal(b, &req); err != nil {
				t.Fatal(err)
			}
			checkoutRef = req.OrderMerchantExternalID
			if req.Currency != "CNY" || req.ProductID != "PROD_topup" || req.PriceSnapshot.Amount != "2.00" || r.Header.Get("X-Idempotency-Key") != checkoutRef || req.SuccessURL != "https://liangz77.cn/college/billing?order_id="+strings.TrimPrefix(checkoutRef, "college_") {
				t.Fatal(string(b))
			}
			response = `{"checkoutUrl":"https://pancake.waffo.ai/store/college/checkout/test"}`
		default:
			t.Fatal(r.URL.Path)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"data":` + response + `}`))}, nil
	})
	request := func(method, path, body string, status int) string {
		t.Helper()
		req := httptest.NewRequest(method, "https://liangz77.cn"+path, strings.NewReader(body))
		req.Header.Set("Origin", "https://liangz77.cn")
		if path == "/api/payments/webhook/waffo" {
			ts := strconv.FormatInt(time.Now().UnixMilli(), 10)
			sum := sha256.Sum256([]byte(ts + "." + body))
			sig, _ := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
			req.Header.Set("X-Waffo-Signature", "t="+ts+",v1="+base64.StdEncoding.EncodeToString(sig))
		} else {
			req.AddCookie(&http.Cookie{Name: collegehub.SessionCookieName, Value: reg.SessionToken})
		}
		rr := httptest.NewRecorder()
		s.ServeHTTP(rr, req)
		if rr.Code != status {
			t.Fatalf("%s: %d expected %d: %s", path, rr.Code, status, rr.Body.String())
		}
		return rr.Body.String()
	}
	const endpoint = "/api/billing/orders"
	const body = `{"productId":"custom","amountFen":200,"channel":"waffo"}`
	const hook = "/api/payments/webhook/waffo"
	request("POST", endpoint, body, 503)
	if orders, err := st.ListOrders(ctx, reg.UserID, 10); err != nil || len(orders) != 0 {
		t.Fatal("pending approval created an order")
	}
	ready = true
	p.validUntil = time.Time{}
	request("POST", endpoint, strings.Replace(body, "waffo", "manual", 1), 400)
	start := func() string {
		var out struct {
			Order   OrderDTO
			Payment PaymentSession
		}
		if err := json.Unmarshal([]byte(request("POST", endpoint, body, 201)), &out); err != nil {
			t.Fatal(err)
		}
		if checkoutRef != "college_"+out.Order.ID || out.Order.PayChannel != "waffo" || out.Order.CreditsAmount != 200 || out.Payment.CheckoutURL != "https://pancake.waffo.ai/store/college/checkout/test#token=test-token" {
			t.Fatalf("bad checkout %+v", out)
		}
		return out.Order.ID
	}
	balance := func(n int) {
		t.Helper()
		b, err := st.GetBalance(ctx, reg.UserID)
		if err != nil || b.Available != n {
			t.Fatalf("got %+v, expected %d, err=%v", b, n, err)
		}
	}
	id := start()
	request("GET", endpoint+"/"+id, "", 200)
	balance(300)
	event := fmt.Sprintf(`{"eventType":"order.completed","storeId":"STO_college","mode":"prod","data":{"orderId":"ORD_a","orderMerchantExternalId":"college_%s","currency":"CNY","amount":"2.00"}}`, id)
	request("POST", hook, strings.Replace(event, "prod", "test", 1), 401)
	request("POST", hook, strings.Replace(event, "STO_college", "STO_other", 1), 401)
	request("POST", hook, strings.Replace(event, "CNY", "USD", 1), 401)
	request("POST", hook, strings.Replace(event, "2.00", "1.00", 1), 400)
	balance(300)
	request("POST", hook, event, 200)
	request("POST", hook, event, 200)
	balance(500)
	next := start()
	request("POST", hook, strings.Replace(event, id, next, 1), 400)
	paidRef = "college_" + next
	request("GET", endpoint+"/"+next, "", 200)
	request("POST", hook, strings.NewReplacer(id, next, "ORD_a", "ORD_b").Replace(event), 200)
	balance(700)
	refund := strings.Replace(event, "order.completed", "refund.succeeded", 1)
	request("POST", hook, refund, 200)
	request("POST", hook, refund, 200)
	request("POST", hook, event, 200)
	balance(500)
}
