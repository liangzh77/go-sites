package hub_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/liangzh77/go-sites/internal/collegehub"
	"github.com/liangzh77/go-sites/internal/collegehub/hub"
	"github.com/liangzh77/go-sites/internal/collegehub/hubtest"
	_ "modernc.org/sqlite"
)

func TestConcurrentLastCreditsNoOversell(t *testing.T) {
	th := hubtest.New(t)
	uid, _, _ := th.CreateUserAndSession(t, "race@univ.edu.cn", "aaaa1111aaaa1111", 0)
	// User has exactly 300 credits. Pricing for figure-studio/generate is 100 -> at most 3 can succeed.
	const goroutines = 20
	var succeeded atomic.Int32
	var insufficient atomic.Int32
	var wg sync.WaitGroup
	wg.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		idx := i
		go func() {
			defer wg.Done()
			_, err := th.Store.ReserveCredits(context.Background(), collegehub.ReserveRequest{
				AppID:      collegehub.AppFigureStudio,
				TaskID:     fmt.Sprintf("figure-studio:race_%d", idx),
				UserID:     uid,
				ActionType: collegehub.ActionGenerate,
			})
			if err == nil {
				succeeded.Add(1)
				return
			}
			if _, ok := collegehub.IsAPIErrorCode(err, collegehub.ErrCodeInsufficientCredits); ok {
				insufficient.Add(1)
			} else {
				t.Errorf("unexpected error: %v", err)
			}
		}()
	}
	wg.Wait()

	if succeeded.Load() != 3 {
		t.Fatalf("expected exactly 3 reservations to succeed, got %d", succeeded.Load())
	}
	if insufficient.Load() != goroutines-3 {
		t.Fatalf("expected %d insufficient errors, got %d", goroutines-3, insufficient.Load())
	}
	bal, err := th.Store.GetBalance(context.Background(), uid)
	if err != nil {
		t.Fatal(err)
	}
	if bal.Available != 0 || bal.Frozen != 300 {
		t.Fatalf("unexpected final balance: %+v", bal)
	}
}

func TestBatchPriorityAndCrossPeriodProtection(t *testing.T) {
	th := hubtest.New(t)
	now := time.Date(2026, 1, 15, 10, 0, 0, 0, hub.ShanghaiLoc())
	th.SetClock(func() time.Time { return now })

	ctx := context.Background()
	uid, _, _ := th.CreateUserAndSession(t, "batch@univ.edu.cn", "bbbb2222bbbb2222", 0)
	// Starts with 300 permanent trial_gift credits.
	// Buy pack_small (1000 permanent credit_pack) and sub_monthly (10000 monthly_sub expiring Feb 15).
	ordPack, err := th.Store.CreateOrder(ctx, uid, "pack_small", "sandbox", "/college/")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := th.Store.MarkOrderPaid(ctx, ordPack.ID, "sbx_pack", ordPack.AmountFen); err != nil {
		t.Fatal(err)
	}
	ordSub, err := th.Store.CreateOrder(ctx, uid, "sub_monthly", "sandbox", "/college/")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := th.Store.MarkOrderPaid(ctx, ordSub.ID, "sbx_sub", ordSub.AmountFen); err != nil {
		t.Fatal(err)
	}

	bal, _ := th.Store.GetBalance(ctx, uid)
	if bal.Available != 11300 || bal.MonthlyAvailable != 10000 || bal.PermanentAvailable != 1300 {
		t.Fatalf("unexpected initial balance: %+v", bal)
	}

	// Consume 100 credits -> must come from monthly_sub FIRST (earliest non-null expires_at), NOT permanent!
	if _, err := th.Store.ReserveCredits(ctx, collegehub.ReserveRequest{
		AppID: collegehub.AppFigureStudio, TaskID: "fig:t1", UserID: uid, ActionType: collegehub.ActionGenerate,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := th.Store.SettleCredits(ctx, collegehub.SettleRequest{AppID: collegehub.AppFigureStudio, TaskID: "fig:t1"}); err != nil {
		t.Fatal(err)
	}
	bal, _ = th.Store.GetBalance(ctx, uid)
	if bal.MonthlyAvailable != 9900 || bal.PermanentAvailable != 1300 {
		t.Fatalf("expected monthly deducted first (9900/1300), got %+v", bal)
	}

	// Reserve two cross-period tasks (100 each) from monthly_sub BEFORE expiry.
	if _, err := th.Store.ReserveCredits(ctx, collegehub.ReserveRequest{
		AppID: collegehub.AppFigureStudio, TaskID: "fig:cross_settle", UserID: uid, ActionType: collegehub.ActionGenerate,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := th.Store.ReserveCredits(ctx, collegehub.ReserveRequest{
		AppID: collegehub.AppFigureStudio, TaskID: "fig:cross_fail", UserID: uid, ActionType: collegehub.ActionGenerate,
	}); err != nil {
		t.Fatal(err)
	}

	// Advance clock PAST Feb 15 expiry!
	now = time.Date(2026, 2, 16, 12, 0, 0, 0, hub.ShanghaiLoc())

	// Sweep expired grants -> remaining 9700 available monthly credits expire; 200 frozen remain in-flight.
	expiredN, err := th.Store.SweepExpiredGrants(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if expiredN != 9700 {
		t.Fatalf("expected 9700 expired monthly credits, got %d", expiredN)
	}

	// Task 1 finishes after expiry -> settles cleanly without error.
	if _, err := th.Store.SettleCredits(ctx, collegehub.SettleRequest{AppID: collegehub.AppFigureStudio, TaskID: "fig:cross_settle"}); err != nil {
		t.Fatalf("cross-period settle failed: %v", err)
	}

	// Task 2 fails after expiry -> original batch expired -> MUST issue 7-day valid 100-credit compensate grant!
	rel, err := th.Store.ReleaseCredits(ctx, collegehub.ReleaseRequest{
		AppID: collegehub.AppFigureStudio, TaskID: "fig:cross_fail", Reason: "worker failed",
	})
	if err != nil {
		t.Fatalf("cross-period release failed: %v", err)
	}
	if rel.CompensatedCredits != 100 {
		t.Fatalf("expected 100 compensated credits, got %+v", rel)
	}
	bal, _ = th.Store.GetBalance(ctx, uid)
	if bal.CompensateAvailable != 100 || bal.PermanentAvailable != 1300 || bal.Available != 1400 || bal.Frozen != 0 {
		t.Fatalf("unexpected balance after cross-period compensation: %+v", bal)
	}

	// Next consumption must spend the 7-day compensate grant BEFORE permanent trial_gift/credit_pack!
	if _, err := th.Store.ReserveCredits(ctx, collegehub.ReserveRequest{
		AppID: collegehub.AppFigureStudio, TaskID: "fig:use_comp", UserID: uid, ActionType: collegehub.ActionGenerate,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := th.Store.SettleCredits(ctx, collegehub.SettleRequest{AppID: collegehub.AppFigureStudio, TaskID: "fig:use_comp"}); err != nil {
		t.Fatal(err)
	}
	bal, _ = th.Store.GetBalance(ctx, uid)
	if bal.CompensateAvailable != 0 || bal.PermanentAvailable != 1300 {
		t.Fatalf("expected compensate spent before permanent, got %+v", bal)
	}

	// Now only permanent grants remain: trial_gift (300, priority 10) vs credit_pack (1000, priority 40).
	// Spending 300 must consume trial_gift first, leaving credit_pack untouched at 1000!
	for i := 0; i < 3; i++ {
		tid := fmt.Sprintf("fig:perm_%d", i)
		if _, err := th.Store.ReserveCredits(ctx, collegehub.ReserveRequest{
			AppID: collegehub.AppFigureStudio, TaskID: tid, UserID: uid, ActionType: collegehub.ActionGenerate,
		}); err != nil {
			t.Fatal(err)
		}
		if _, err := th.Store.SettleCredits(ctx, collegehub.SettleRequest{AppID: collegehub.AppFigureStudio, TaskID: tid}); err != nil {
			t.Fatal(err)
		}
	}
	grants, _ := th.Store.ListUserGrants(ctx, uid)
	for _, g := range grants {
		if g.SourceType == "trial_gift" && g.AvailableCredits != 0 {
			t.Fatalf("expected trial_gift exhausted before credit_pack, got %+v", g)
		}
		if g.SourceType == "credit_pack" && g.AvailableCredits != 1000 {
			t.Fatalf("expected credit_pack untouched at 1000, got %+v", g)
		}
	}
}

func TestTrialGiftDualUniquenessAndMultiDeviceLogin(t *testing.T) {
	th := hubtest.New(t)
	ctx := context.Background()

	// 1. User A registers on Device 1 (fp1) -> receives 300 permanent trial credits.
	codeA, _, err := th.Store.PrepareEmailCode(ctx, th.Auth, collegehub.SendCodeRequest{
		Email: "alice@univ.edu", Purpose: "register", FPHash: "fp_device_one_1111", IP: "10.0.0.1",
	})
	if err != nil {
		t.Fatal(err)
	}
	resA, err := th.Store.CompleteRegistration(ctx, th.Auth, hub.CompleteRegistrationInput{
		Email: "alice@univ.edu", Code: codeA, FPHash: "fp_device_one_1111", IP: "10.0.0.1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if resA.TrialGranted != 300 || resA.DeviceAlreadyGot {
		t.Fatalf("expected Alice to receive 300 trial credits, got %+v", resA)
	}

	// 2. User B registers on SAME Device 1 (both via same DeviceToken AND even with cleared cookie matching fp_hash!)
	//    Must SUCCEED (no one-device-one-account lock!) and receive 0 trial credits.
	codeB, sendRespB, err := th.Store.PrepareEmailCode(ctx, th.Auth, collegehub.SendCodeRequest{
		Email: "bob@univ.edu", Purpose: "register", FPHash: "fp_device_one_1111", IP: "10.0.0.1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if sendRespB.DeviceTrialAvailable {
		t.Fatal("expected DeviceTrialAvailable=false for second user on same device fp")
	}
	resB, err := th.Store.CompleteRegistration(ctx, th.Auth, hub.CompleteRegistrationInput{
		Email: "bob@univ.edu", Code: codeB, FPHash: "fp_device_one_1111", IP: "10.0.0.1",
	})
	if err != nil {
		t.Fatalf("second user on same device must be allowed to register: %v", err)
	}
	if resB.TrialGranted != 0 || !resB.DeviceAlreadyGot {
		t.Fatalf("expected Bob to get 0 trial credits on claimed device, got %+v", resB)
	}

	// 3. User A logs in on brand-new Device 2 (fp2) -> allowed, and NO duplicate trial credits!
	codeA2, _, err := th.Store.PrepareEmailCode(ctx, th.Auth, collegehub.SendCodeRequest{
		Email: "alice@univ.edu", Purpose: "login", FPHash: "fp_device_two_2222", IP: "10.0.0.2",
	})
	if err != nil {
		t.Fatal(err)
	}
	verA2, err := th.Store.VerifyCodeForWorkbench(ctx, th.Auth, collegehub.VerifyCodeRequest{
		Email: "alice@univ.edu", Code: codeA2, FPHash: "fp_device_two_2222", IP: "10.0.0.2",
	})
	if err != nil || verA2.Action != "logged_in" {
		t.Fatalf("Alice login on Device 2 failed: err=%v resp=%+v", err, verA2)
	}
	balA, _ := th.Store.GetBalance(ctx, resA.UserID)
	if balA.Available != 300 {
		t.Fatalf("Alice balance should remain 300, got %+v", balA)
	}
}

func TestAnchoredMonthDeactivateRecoverAndDelete(t *testing.T) {
	th := hubtest.New(t)
	// Anchor date: Jan 31, 2026 14:30 CST
	now := time.Date(2026, 1, 31, 14, 30, 0, 0, hub.ShanghaiLoc())
	th.SetClock(func() time.Time { return now })
	ctx := context.Background()

	// Verify AddAnchoredMonths: Jan 31 -> Feb 28 -> Mar 31.
	febEnd := hub.AddAnchoredMonths(now, 31, 1)
	if febEnd.Month() != time.February || febEnd.Day() != 28 {
		t.Fatalf("Jan 31 + 1m = %v, want Feb 28", febEnd)
	}
	marEnd := hub.AddAnchoredMonths(febEnd, 31, 1)
	if marEnd.Month() != time.March || marEnd.Day() != 31 {
		t.Fatalf("Feb 28 (anchor 31) + 1m = %v, want Mar 31", marEnd)
	}

	uid, sess, _ := th.CreateUserAndSession(t, "life@univ.edu", "cccc3333cccc3333", 0)
	// Buy pack_small (+1000 permanent) & sub_monthly (+10000 monthly expiring Feb 28).
	o1, _ := th.Store.CreateOrder(ctx, uid, "pack_small", "sandbox", "/college/")
	_, _, _ = th.Store.MarkOrderPaid(ctx, o1.ID, "sbx1", o1.AmountFen)
	o2, _ := th.Store.CreateOrder(ctx, uid, "sub_monthly", "sandbox", "/college/")
	_, _, _ = th.Store.MarkOrderPaid(ctx, o2.ID, "sbx2", o2.AmountFen)
	_, _ = th.Store.SetSubscriptionAutoRenew(ctx, uid, true)

	// Deactivate on Feb 5.
	now = time.Date(2026, 2, 5, 10, 0, 0, 0, hub.ShanghaiLoc())
	deactCode, _, err := th.Store.PrepareEmailCode(ctx, th.Auth, collegehub.SendCodeRequest{
		Email: "life@univ.edu", Purpose: "deactivate",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := th.Store.DeactivateAccount(ctx, uid, "life@univ.edu", deactCode); err != nil {
		t.Fatal(err)
	}

	// Old session must be revoked immediately, and ReserveCredits must fail.
	act, _ := th.Store.ResolveActor(ctx, th.Auth, collegehub.ResolveActorRequest{SessionToken: sess})
	if act.LoggedIn {
		t.Fatal("expected session revoked after deactivation")
	}
	if _, err := th.Store.ReserveCredits(ctx, collegehub.ReserveRequest{
		AppID: collegehub.AppNSFCRadar, TaskID: "nsfc:deact", UserID: uid, ActionType: collegehub.ActionQuery,
	}); err == nil {
		t.Fatal("expected reserve rejected for deactivated user")
	}

	// Advance to Feb 12 (BEFORE Feb 28 expiry) -> login yields need_recover -> recover restores BOTH permanent (1300) & monthly (10000)!
	now = time.Date(2026, 2, 12, 10, 0, 0, 0, hub.ShanghaiLoc())
	loginCode, _, err := th.Store.PrepareEmailCode(ctx, th.Auth, collegehub.SendCodeRequest{Email: "life@univ.edu", Purpose: "login"})
	if err != nil {
		t.Fatal(err)
	}
	vResp, err := th.Store.VerifyCodeForWorkbench(ctx, th.Auth, collegehub.VerifyCodeRequest{Email: "life@univ.edu", Code: loginCode})
	if err != nil || vResp.Action != "need_recover" {
		t.Fatalf("expected need_recover, got err=%v resp=%+v", err, vResp)
	}
	rec1, err := th.Store.CompleteRecovery(ctx, th.Auth, vResp.Ticket, "cccc3333cccc3333", "127.0.0.1", "ua")
	if err != nil {
		t.Fatal(err)
	}
	if rec1.UserID != uid || rec1.Balance.Available != 11300 || rec1.Balance.MonthlyAvailable != 10000 || rec1.Balance.PermanentAvailable != 1300 {
		t.Fatalf("unexpected early recovery state: %+v", rec1)
	}
	actAfterRec, _ := th.Store.ResolveActor(ctx, th.Auth, collegehub.ResolveActorRequest{SessionToken: rec1.SessionToken})
	if actAfterRec.Subscription == nil || actAfterRec.Subscription.AutoRenew {
		t.Fatalf("expected auto_renew to remain false after recovery: %+v", actAfterRec.Subscription)
	}

	// Deactivate again on Feb 15, then recover on Mar 5 (AFTER Feb 28 expiry) -> monthly expired, permanent 1300 intact!
	now = time.Date(2026, 2, 15, 10, 0, 0, 0, hub.ShanghaiLoc())
	dc2, _, _ := th.Store.PrepareEmailCode(ctx, th.Auth, collegehub.SendCodeRequest{Email: "life@univ.edu", Purpose: "deactivate"})
	if err := th.Store.DeactivateAccount(ctx, uid, "life@univ.edu", dc2); err != nil {
		t.Fatal(err)
	}
	now = time.Date(2026, 3, 5, 10, 0, 0, 0, hub.ShanghaiLoc())
	lc2, _, _ := th.Store.PrepareEmailCode(ctx, th.Auth, collegehub.SendCodeRequest{Email: "life@univ.edu", Purpose: "login"})
	vr2, _ := th.Store.VerifyCodeForWorkbench(ctx, th.Auth, collegehub.VerifyCodeRequest{Email: "life@univ.edu", Code: lc2})
	rec2, err := th.Store.CompleteRecovery(ctx, th.Auth, vr2.Ticket, "cccc3333cccc3333", "127.0.0.1", "ua")
	if err != nil {
		t.Fatal(err)
	}
	if rec2.Balance.MonthlyAvailable != 0 || rec2.Balance.PermanentAvailable != 1300 || rec2.Balance.Available != 1300 {
		t.Fatalf("expected monthly expired & 1300 permanent preserved, got %+v", rec2.Balance)
	}

	// Permanent deletion
	delCode, _, err := th.Store.PrepareEmailCode(ctx, th.Auth, collegehub.SendCodeRequest{Email: "life@univ.edu", Purpose: "delete"})
	if err != nil {
		t.Fatal(err)
	}
	if err := th.Store.DeleteAccountPermanently(ctx, uid, "life@univ.edu", delCode); err != nil {
		t.Fatalf("DeleteAccountPermanently: %v", err)
	}
	orders, _ := th.Store.ListOrders(ctx, uid, 10)
	if len(orders) != 2 {
		t.Fatalf("expected anonymized financial orders retained, got %d", len(orders))
	}
}

func TestPaymentWebhookIdempotencyRefundAndRedeemCode(t *testing.T) {
	th := hubtest.New(t)
	ctx := context.Background()
	uid, _, _ := th.CreateUserAndSession(t, "pay@univ.edu", "dddd4444dddd4444", 0)

	// 1. Sandbox order + signed webhook replay idempotency.
	ord, err := th.Store.CreateOrder(ctx, uid, "pack_small", "sandbox", "/figure-studio/")
	if err != nil {
		t.Fatal(err)
	}
	sess, err := th.Server.Sandbox.CreatePayment(ctx, ord)
	if err != nil {
		t.Fatal(err)
	}

	// Reject bad signature -> 401
	badReq, _ := http.NewRequest(http.MethodPost, th.HTTPServer.URL+"/api/payments/webhook/sandbox", bytes.NewBufferString(sess.WebhookPayload))
	badReq.Header.Set("X-Sandbox-Signature", "deadbeef")
	badResp, err := http.DefaultClient.Do(badReq)
	if err != nil {
		t.Fatal(err)
	}
	badResp.Body.Close()
	if badResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 for bad signature, got %d", badResp.StatusCode)
	}

	// Replay valid signed webhook 3 times -> must grant +1000 ONCE.
	for i := 0; i < 3; i++ {
		req, _ := http.NewRequest(http.MethodPost, th.HTTPServer.URL+"/api/payments/webhook/sandbox", bytes.NewBufferString(sess.WebhookPayload))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Sandbox-Signature", sess.WebhookSign)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		var out map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&out)
		resp.Body.Close()
		if resp.StatusCode != 200 {
			t.Fatalf("webhook attempt %d failed: %d %+v", i, resp.StatusCode, out)
		}
		if i > 0 && out["alreadyPaid"] != true {
			t.Fatalf("expected alreadyPaid=true on replay %d, got %+v", i, out)
		}
	}
	bal, _ := th.Store.GetBalance(ctx, uid)
	if bal.Available != 1300 { // 300 trial + 1000 pack
		t.Fatalf("expected 1300 after idempotent webhook replays, got %+v", bal)
	}

	// Consume 400 credits (uses 300 trial + 100 from pack_small, leaving 900 unconsumed in pack_small).
	for i := 0; i < 4; i++ {
		tid := fmt.Sprintf("fig:spend_%d", i)
		_, _ = th.Store.ReserveCredits(ctx, collegehub.ReserveRequest{AppID: collegehub.AppFigureStudio, TaskID: tid, UserID: uid, ActionType: collegehub.ActionGenerate})
		_, _ = th.Store.SettleCredits(ctx, collegehub.SettleRequest{AppID: collegehub.AppFigureStudio, TaskID: tid})
	}
	// Refund order -> must revoke remaining 90 unconsumed credits from pack_small!
	ref, err := th.Store.RefundOrder(ctx, ord.ID, "ops_alice", "user request")
	if err != nil {
		t.Fatalf("RefundOrder: %v", err)
	}
	if ref.RevokedCredits != 900 || ref.ConsumedCredits != 100 || ref.Balance.Available != 0 {
		t.Fatalf("unexpected refund result: %+v", ref)
	}

	// 2. Redeem code batch generate + redeem + second redeem rejected.
	_, codes, err := th.Store.GenerateRedeemCodes(ctx, "sub_monthly", 2, 30, "test batch", "admin")
	if err != nil || len(codes) != 2 {
		t.Fatalf("GenerateRedeemCodes: err=%v codes=%v", err, codes)
	}
	rOrd, rBal, err := th.Store.RedeemCode(ctx, uid, codes[0], "/college/")
	if err != nil {
		t.Fatalf("RedeemCode: %v", err)
	}
	if rOrd.Status != "paid" || rBal.MonthlyAvailable != 10000 || rBal.Available != 10000 {
		t.Fatalf("unexpected redeem outcome: ord=%+v bal=%+v", rOrd, rBal)
	}
	if _, _, err := th.Store.RedeemCode(ctx, uid, codes[0], "/college/"); err == nil {
		t.Fatal("expected duplicate redeem to fail")
	}
}

func TestLegacyMigrationReconciliation(t *testing.T) {
	tmp := t.TempDir()
	figPath := filepath.Join(tmp, "figure.db")
	posPath := filepath.Join(tmp, "poster.db")
	hubPath := filepath.Join(tmp, "college_hub.db")

	// Create realistic legacy figure.db (including the old FK on projects.owner_user_id -> users.id!).
	figDB, err := sql.Open("sqlite", "file:"+filepath.ToSlash(figPath)+"?_pragma=foreign_keys(ON)")
	if err != nil {
		t.Fatal(err)
	}
	_, err = figDB.Exec(`
		CREATE TABLE devices (id TEXT PRIMARY KEY, fp_hash TEXT, first_ip TEXT, last_ip TEXT, user_agent TEXT, bound_user_id TEXT, last_seen_at INTEGER, created_at INTEGER);
		CREATE TABLE users (id TEXT PRIMARY KEY, email TEXT UNIQUE, credits INTEGER, frozen_credits INTEGER, total_spent_credits INTEGER, total_generated_count INTEGER, bound_device_id TEXT, register_ip TEXT, last_login_ip TEXT, last_seen_at INTEGER, created_at INTEGER);
		CREATE TABLE projects (id TEXT PRIMARY KEY, owner_user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE, owner_device_id TEXT NOT NULL, title TEXT NOT NULL, skill_id TEXT NOT NULL, latest_version INTEGER NOT NULL DEFAULT 1, created_at INTEGER NOT NULL, updated_at INTEGER NOT NULL);
		CREATE TABLE project_versions (job_id TEXT PRIMARY KEY, project_id TEXT NOT NULL, version_num INTEGER, owner_user_id TEXT NOT NULL, status TEXT NOT NULL DEFAULT 'completed');

		INSERT INTO users VALUES ('fusr_1', 'shared@lab.edu', 30, 0, 20, 2, 'fdev_1', '1.1.1.1', '1.1.1.1', 1000, 1000);
		INSERT INTO users VALUES ('fusr_2', 'figonly@lab.edu', 50, 0, 0, 0, 'fdev_2', '1.1.1.2', '1.1.1.2', 1000, 1000);
		INSERT INTO devices VALUES ('fdev_1', 'fp_fig_1', '1.1.1.1', '1.1.1.1', 'ua', 'fusr_1', 1000, 1000);
		INSERT INTO projects VALUES ('fproj_1', 'fusr_1', 'fdev_1', 'Artery', 'medical-illustration', 1, 1000, 1000);
		INSERT INTO projects VALUES ('fproj_2', 'fusr_1', 'fdev_1', 'Neuron', 'stem-illustration', 1, 1000, 1000);
		INSERT INTO project_versions VALUES ('fjob_1', 'fproj_1', 1, 'fusr_1', 'completed');
	`)
	if err != nil {
		t.Fatal(err)
	}
	_ = figDB.Close()

	// Create realistic legacy poster.db matching real posterSchemaSQL (NO hw_hash column on devices!).
	posDB, err := sql.Open("sqlite", "file:"+filepath.ToSlash(posPath))
	if err != nil {
		t.Fatal(err)
	}
	_, err = posDB.Exec(`
		CREATE TABLE devices (id TEXT PRIMARY KEY, fp_hash TEXT, first_ip TEXT, last_ip TEXT, user_agent TEXT, bound_user_id TEXT, anon_credits INTEGER, anon_frozen_credits INTEGER NOT NULL DEFAULT 0, trial_granted INTEGER, last_seen_at INTEGER, created_at INTEGER);
		CREATE TABLE users (id TEXT PRIMARY KEY, email TEXT UNIQUE, credits INTEGER, frozen_credits INTEGER, total_spent_credits INTEGER, total_generated_count INTEGER, bound_device_id TEXT, register_ip TEXT, last_login_ip TEXT, last_seen_at INTEGER, created_at INTEGER);
		CREATE TABLE projects (id TEXT PRIMARY KEY, title TEXT, input_kind TEXT, owner_user_id TEXT, owner_device_id TEXT, created_at INTEGER, updated_at INTEGER);
		CREATE TABLE project_versions (id INTEGER PRIMARY KEY AUTOINCREMENT, job_id TEXT UNIQUE, project_id TEXT, owner_user_id TEXT, owner_device_id TEXT, status TEXT NOT NULL DEFAULT 'completed');

		INSERT INTO users VALUES ('pusr_1', 'SHARED@lab.edu', 40, 0, 0, 0, 'pdev_1', '2.2.2.2', '2.2.2.2', 900, 900);
		INSERT INTO devices VALUES ('pdev_1', 'fp_pos_1', '2.2.2.2', '2.2.2.2', 'ua', 'pusr_1', 0, 0, 1, 900, 900);
		INSERT INTO projects VALUES ('pproj_1', 'Transformer Poster', 'arxiv', 'pusr_1', 'pdev_1', 900, 900);
		INSERT INTO project_versions (job_id, project_id, owner_user_id, owner_device_id, status) VALUES ('pjob_1', 'pproj_1', 'pusr_1', 'pdev_1', 'running');
	`)
	if err != nil {
		t.Fatal(err)
	}
	_ = posDB.Close()

	st, err := hub.OpenStore(hubPath)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	ctx := context.Background()
	// 0. Pre-flight must reject active running jobs by default
	if _, err := st.MigrateLegacy(ctx, hub.MigrateLegacyOptions{FigureDBPath: figPath, PosterDBPath: posPath}); err == nil {
		t.Fatal("expected MigrateLegacy to reject active running job without AllowActiveJobs")
	}
	// Mark the job completed before proceeding
	posFix, _ := sql.Open("sqlite", "file:"+filepath.ToSlash(posPath))
	if _, err := posFix.Exec(`UPDATE project_versions SET status = 'completed' WHERE job_id = 'pjob_1'`); err != nil {
		t.Fatal(err)
	}
	_ = posFix.Close()

	// 1. Dry run
	dryRep, err := st.MigrateLegacy(ctx, hub.MigrateLegacyOptions{FigureDBPath: figPath, PosterDBPath: posPath, DryRun: true})
	if err != nil || !dryRep.ReconciliationPassed || dryRep.MergedUsers != 2 || dryRep.PostMigratedCreditsTotal != 1200 {
		t.Fatalf("dry run failed: err=%v rep=%+v", err, dryRep)
	}

	// 2. First real migration
	rep, err := st.MigrateLegacy(ctx, hub.MigrateLegacyOptions{FigureDBPath: figPath, PosterDBPath: posPath})
	if err != nil {
		t.Fatalf("real migration failed: %v (rep=%+v)", err, rep)
	}
	if !rep.ReconciliationPassed || rep.PostMigratedCreditsTotal != 1200 || rep.FigureProjectsRebound != 2 || rep.PosterProjectsRebound != 1 {
		t.Fatalf("unexpected migration report: %+v", rep)
	}
	if _, err := os.Stat(rep.FigureBackupPath); err != nil {
		t.Fatalf("missing figure backup: %v", err)
	}
	if _, err := os.Stat(rep.PosterBackupPath); err != nil {
		t.Fatalf("missing poster backup: %v", err)
	}

	// Verify shared@lab.edu got merged (30 + 40) * 10 = 700 permanent credits.
	var sharedUID string
	if err := st.DB().QueryRow(`SELECT id FROM users WHERE email = 'shared@lab.edu'`).Scan(&sharedUID); err != nil {
		t.Fatal(err)
	}
	bal, _ := st.GetBalance(ctx, sharedUID)
	if bal.PermanentAvailable != 700 || bal.Available != 700 {
		t.Fatalf("expected shared@lab.edu to have 700 permanent credits, got %+v", bal)
	}

	// Verify legacy_owner_user_id preserved and figure.db can accept new unified user_id with FK ON!
	fCheck, _ := sql.Open("sqlite", "file:"+filepath.ToSlash(figPath)+"?_pragma=foreign_keys(ON)")
	defer fCheck.Close()
	var ownerNow, legacyOwner string
	if err := fCheck.QueryRow(`SELECT owner_user_id, legacy_owner_user_id FROM projects WHERE id = 'fproj_1'`).Scan(&ownerNow, &legacyOwner); err != nil {
		t.Fatal(err)
	}
	if ownerNow != sharedUID || legacyOwner != "fusr_1" {
		t.Fatalf("unexpected rebound figure project: owner=%s legacy=%s want=%s", ownerNow, legacyOwner, sharedUID)
	}
	if _, err := fCheck.Exec(`INSERT INTO projects (id, owner_user_id, owner_device_id, title, skill_id, latest_version, created_at, updated_at) VALUES ('fproj_new', ?, 'dev_1', 'New', 'medical-illustration', 1, 2000, 2000)`, sharedUID); err != nil {
		t.Fatalf("figure.db should accept unified usr_... IDs with FK ON after migration: %v", err)
	}
	_ = fCheck.Close()

	// 3. User spends 100 migrated credits, then run MigrateLegacy a SECOND time to prove 100% idempotency!
	if _, err := st.ReserveCredits(ctx, collegehub.ReserveRequest{
		AppID:      collegehub.AppFigureStudio,
		TaskID:     "figure-studio:post-mig-1",
		UserID:     sharedUID,
		ActionType: collegehub.ActionGenerate,
	}); err != nil {
		t.Fatalf("post-migration reserve failed: %v", err)
	}
	if _, err := st.SettleCredits(ctx, collegehub.SettleRequest{
		AppID:  collegehub.AppFigureStudio,
		TaskID: "figure-studio:post-mig-1",
	}); err != nil {
		t.Fatalf("post-migration settle failed: %v", err)
	}

	rep2, err := st.MigrateLegacy(ctx, hub.MigrateLegacyOptions{FigureDBPath: figPath, PosterDBPath: posPath})
	if err != nil {
		t.Fatalf("second idempotent MigrateLegacy failed: %v (rep=%+v)", err, rep2)
	}
	if !rep2.ReconciliationPassed || rep2.PostMigratedCreditsTotal != 1200 || rep2.LegacyLinksCreated != 0 || rep2.FigureProjectsRebound != 0 || rep2.PosterProjectsRebound != 0 {
		t.Fatalf("unexpected second migration report: %+v", rep2)
	}
	balAfter, _ := st.GetBalance(ctx, sharedUID)
	if balAfter.Available != 600 {
		t.Fatalf("second migration must NOT double-grant credits: want 600, got %+v", balAfter)
	}
}

func TestSecurityOpenRedirectInternalAuthAndCookiePaths(t *testing.T) {
	// 1. Open Redirect whitelist
	allowed := []string{
		"/college",
		"/college/",
		"/college/billing?from=1",
		"/citation-check/",
		"/nsfc-radar/?q=llm",
		"/figure-studio/",
		"/poster-studio/",
		"/ai-demo/cases/citation-check/#workbench",
	}
	for _, u := range allowed {
		if !collegehub.IsAllowedReturnTo(u) {
			t.Errorf("expected allowed return_to: %q", u)
		}
	}
	blocked := []string{
		"",
		"https://evil.example/college/",
		"//evil.example/college/",
		"/\\evil.example",
		"/fleeting/",
		"/hairplay/",
		"/college/../fleeting/",
		"/college/%2e%2e/fleeting/",
		"javascript:alert(1)",
		"/college/\r\nSet-Cookie: a=b",
	}
	for _, u := range blocked {
		if collegehub.IsAllowedReturnTo(u) {
			t.Errorf("expected blocked return_to: %q", u)
		}
		if got := collegehub.SanitizeReturnTo(u); got != "/college/" {
			t.Errorf("SanitizeReturnTo(%q) = %q, want /college/", u, got)
		}
	}

	// 2. /internal/v1/* enforcement (loopback only, no proxy headers, Bearer token required)
	th := hubtest.New(t)
	body := `{"appId":"nsfc-radar"}`

	// Reject X-Forwarded-For
	r1 := httptest.NewRequest(http.MethodPost, "/internal/v1/actor/resolve", bytes.NewBufferString(body))
	r1.RemoteAddr = "127.0.0.1:45678"
	r1.Header.Set("Authorization", "Bearer "+th.InternalToken)
	r1.Header.Set("X-Forwarded-For", "1.2.3.4")
	w1 := httptest.NewRecorder()
	th.Server.ServeHTTP(w1, r1)
	if w1.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when X-Forwarded-For present, got %d", w1.Code)
	}

	// Reject X-Real-IP
	r2 := httptest.NewRequest(http.MethodPost, "/internal/v1/actor/resolve", bytes.NewBufferString(body))
	r2.RemoteAddr = "127.0.0.1:45678"
	r2.Header.Set("Authorization", "Bearer "+th.InternalToken)
	r2.Header.Set("X-Real-IP", "8.8.8.8")
	w2 := httptest.NewRecorder()
	th.Server.ServeHTTP(w2, r2)
	if w2.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when X-Real-IP present, got %d", w2.Code)
	}

	// Reject non-loopback RemoteAddr
	r3 := httptest.NewRequest(http.MethodPost, "/internal/v1/actor/resolve", bytes.NewBufferString(body))
	r3.RemoteAddr = "203.0.113.10:45678"
	r3.Header.Set("Authorization", "Bearer "+th.InternalToken)
	w3 := httptest.NewRecorder()
	th.Server.ServeHTTP(w3, r3)
	if w3.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-loopback RemoteAddr, got %d", w3.Code)
	}

	// Reject wrong Bearer token
	r4 := httptest.NewRequest(http.MethodPost, "/internal/v1/actor/resolve", bytes.NewBufferString(body))
	r4.RemoteAddr = "127.0.0.1:45678"
	r4.Header.Set("Authorization", "Bearer wrong-token")
	w4 := httptest.NewRecorder()
	th.Server.ServeHTTP(w4, r4)
	if w4.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for wrong bearer token, got %d", w4.Code)
	}

	// Accept clean loopback + valid Bearer token
	r5 := httptest.NewRequest(http.MethodPost, "/internal/v1/actor/resolve", bytes.NewBufferString(body))
	r5.RemoteAddr = "127.0.0.1:45678"
	r5.Header.Set("Authorization", "Bearer "+th.InternalToken)
	w5 := httptest.NewRecorder()
	th.Server.ServeHTTP(w5, r5)
	if w5.Code != http.StatusOK {
		t.Fatalf("expected 200 for valid internal request, got %d: %s", w5.Code, w5.Body.String())
	}

	// 3. Production SSO cookie path scoping (strictly the 6 suite paths, never "/")
	rec := httptest.NewRecorder()
	collegehub.SetSessionCookies(rec, "tok123", collegehub.CookieOptions{Production: true, ScopedPathsOnly: true})
	cookies := rec.Result().Cookies()
	if len(cookies) != len(collegehub.SuiteCookiePaths) {
		t.Fatalf("expected %d scoped cookies, got %d", len(collegehub.SuiteCookiePaths), len(cookies))
	}
	for _, c := range cookies {
		if c.Path == "/" || !c.HttpOnly || !c.Secure {
			t.Fatalf("unexpected production cookie attributes: %+v", c)
		}
	}
}

func TestProductionDisablesSandboxSelfMint(t *testing.T) {
	tmp := t.TempDir()
	st, err := hub.OpenStore(filepath.Join(tmp, "hub.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	auth, err := hub.NewAuthManager(filepath.Join(tmp, "cookie.secret"), true, "prod-admin-pass")
	if err != nil {
		t.Fatal(err)
	}
	// Production server without EnableSandboxPay (default in prod).
	srv := hub.NewServer(hub.ServerConfig{
		Production:       true,
		EnableSandboxPay: false,
		InternalToken:    "prod-int-token",
		CookieOpts:       collegehub.CookieOptions{Production: true, ScopedPathsOnly: true},
	}, st, auth, hub.NewMailer(hub.SMTPConfig{}))

	if srv.Sandbox != nil {
		t.Fatal("expected Sandbox provider to be nil in production")
	}

	// Catalog must expose only redeem_code, never sandbox.
	catRec := httptest.NewRecorder()
	srv.ServeHTTP(catRec, httptest.NewRequest(http.MethodGet, "/api/catalog", nil))
	if catRec.Code != http.StatusOK {
		t.Fatalf("catalog status = %d", catRec.Code)
	}
	var catResp struct {
		PaymentChannels []string `json:"paymentChannels"`
	}
	if err := json.Unmarshal(catRec.Body.Bytes(), &catResp); err != nil {
		t.Fatal(err)
	}
	// production must expose offline confirmation and redemption, never sandbox self-mint
	if len(catResp.PaymentChannels) != 2 || catResp.PaymentChannels[0] != "manual" || catResp.PaymentChannels[1] != "redeem_code" {
		t.Fatalf("unexpected production paymentChannels: %+v", catResp.PaymentChannels)
	}

	// Register a user directly via Store and try to mint credits via sandbox order & webhook.
	ctx := context.Background()
	code, _, err := st.PrepareEmailCode(ctx, auth, collegehub.SendCodeRequest{
		Email:   "attacker@univ.edu",
		Purpose: "register",
		FPHash:  "ffff1111ffff1111",
		IP:      "127.0.0.1",
	})
	if err != nil {
		t.Fatal(err)
	}
	reg, err := st.CompleteRegistration(ctx, auth, hub.CompleteRegistrationInput{
		Email:  "attacker@univ.edu",
		Code:   code,
		FPHash: "ffff1111ffff1111",
		IP:     "127.0.0.1",
	})
	if err != nil {
		t.Fatal(err)
	}

	// Attempt POST /api/billing/orders with channel="sandbox" -> must reject with 400
	ordReq := httptest.NewRequest(http.MethodPost, "/api/billing/orders", bytes.NewBufferString(`{"productId":"pack_large","channel":"sandbox"}`))
	ordReq.Host = "liangz77.cn"
	ordReq.Header.Set("Origin", "https://liangz77.cn")
	ordReq.AddCookie(&http.Cookie{Name: collegehub.SessionCookieName, Value: reg.SessionToken})
	ordRec := httptest.NewRecorder()
	srv.ServeHTTP(ordRec, ordReq)
	if ordRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 rejecting sandbox order in production, got %d: %s", ordRec.Code, ordRec.Body.String())
	}

	// Attempt POST /api/payments/webhook/sandbox -> must reject with 404
	whReq := httptest.NewRequest(http.MethodPost, "/api/payments/webhook/sandbox", bytes.NewBufferString(`{"orderId":"ord_fake","channelTradeNo":"sbx_fake","amountFen":5000,"status":"paid"}`))
	whRec := httptest.NewRecorder()
	srv.ServeHTTP(whRec, whReq)
	if whRec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 rejecting sandbox webhook in production, got %d: %s", whRec.Code, whRec.Body.String())
	}

	// Even if someone passes EnableSandboxPay: true in Production with empty SandboxSecret,
	// hardcoded secret fallback must be refused!
	srvNoSecret := hub.NewServer(hub.ServerConfig{
		Production:       true,
		EnableSandboxPay: true,
		SandboxSecret:    "",
		InternalToken:    "prod-int-token",
	}, st, auth, hub.NewMailer(hub.SMTPConfig{}))
	if srvNoSecret.Sandbox != nil {
		t.Fatal("production must NEVER enable sandbox with empty/default secret")
	}

	// Balance must remain unchanged at 300 trial credits.
	bal, _ := st.GetBalance(ctx, reg.UserID)
	if bal.Available != 300 {
		t.Fatalf("attacker balance changed: %+v", bal)
	}
}

func TestCrossAppTaskIsolation(t *testing.T) {
	th := hubtest.New(t)
	ctx := context.Background()
	uid, _, _ := th.CreateUserAndSession(t, "iso@univ.edu", "eeee1111eeee1111", 0)

	// Reserve task under figure-studio
	if _, err := th.Store.ReserveCredits(ctx, collegehub.ReserveRequest{
		AppID:      collegehub.AppFigureStudio,
		TaskID:     "shared-task-id-1",
		UserID:     uid,
		ActionType: collegehub.ActionGenerate,
	}); err != nil {
		t.Fatalf("reserve failed: %v", err)
	}

	// Poster-studio trying to settle or release figure-studio's task must fail with 409 TASK_APP_MISMATCH
	if _, err := th.Store.SettleCredits(ctx, collegehub.SettleRequest{
		AppID:  collegehub.AppPosterStudio,
		TaskID: "shared-task-id-1",
	}); err == nil {
		t.Fatal("expected cross-app settle to fail")
	} else if apiErr, ok := collegehub.IsAPIErrorCode(err, "TASK_APP_MISMATCH"); !ok || apiErr.HTTPStatus != http.StatusConflict {
		t.Fatalf("expected 409 TASK_APP_MISMATCH on settle, got %v", err)
	}

	if _, err := th.Store.ReleaseCredits(ctx, collegehub.ReleaseRequest{
		AppID:  collegehub.AppPosterStudio,
		TaskID: "shared-task-id-1",
	}); err == nil {
		t.Fatal("expected cross-app release to fail")
	} else if apiErr, ok := collegehub.IsAPIErrorCode(err, "TASK_APP_MISMATCH"); !ok || apiErr.HTTPStatus != http.StatusConflict {
		t.Fatalf("expected 409 TASK_APP_MISMATCH on release, got %v", err)
	}

	// Original owner app can settle cleanly.
	if _, err := th.Store.SettleCredits(ctx, collegehub.SettleRequest{
		AppID:  collegehub.AppFigureStudio,
		TaskID: "shared-task-id-1",
	}); err != nil {
		t.Fatalf("owning app settle failed: %v", err)
	}
}
