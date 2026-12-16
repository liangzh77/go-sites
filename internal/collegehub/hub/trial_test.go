package hub_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/liangzh77/go-sites/internal/collegehub"
	"github.com/liangzh77/go-sites/internal/collegehub/hub"
	"github.com/liangzh77/go-sites/internal/collegehub/hubtest"
)

func requireTrialUsage(t *testing.T, st *hub.Store, used, reserved, remaining int) {
	t.Helper()
	u, err := st.DailyTrialUsage(context.Background())
	if err != nil || u.Used != used || u.Reserved != reserved || u.Remaining != remaining {
		t.Fatalf("usage = %+v (%v), want used=%d reserved=%d remaining=%d", u, err, used, reserved, remaining)
	}
}

func isTrialLimit(err error) bool {
	var api *collegehub.APIError
	return errors.As(err, &api) && api.Code == collegehub.ErrCodeTrialLimit
}

func TestDailyTrialConcurrentAcrossUsersAndApps(t *testing.T) {
	th := hubtest.New(t)
	ctx := context.Background()
	s := th.Store
	var jobs []collegehub.ReserveRequest
	// Twelve devices may all receive their entire 300-point offer. Issuing
	// 3600 points must neither spend the 1000-point cap nor halt issuance.
	for i := 0; i < 12; i++ {
		uid, _, _ := th.CreateUserAndSession(t, fmt.Sprintf("trial%d@test.edu", i), fmt.Sprintf("%024x", i+1), 0)
		if b, err := s.GetBalance(ctx, uid); err != nil || b.Available != 300 {
			t.Fatal(b, err)
		}
		app := collegehub.AppFigureStudio
		if i%2 == 0 {
			app = collegehub.AppPosterStudio
		}
		jobs = append(jobs, collegehub.ReserveRequest{TaskID: fmt.Sprintf("job%d", i), UserID: uid, AppID: app, ActionType: collegehub.ActionGenerate})
	}
	requireTrialUsage(t, s, 0, 0, 1000)
	var wg sync.WaitGroup
	success := make(chan collegehub.ReserveRequest, len(jobs))
	for _, job := range jobs {
		wg.Go(func() {
			if _, err := s.ReserveCredits(ctx, job); err == nil {
				success <- job
			} else if !isTrialLimit(err) {
				t.Errorf("reserve: %v", err)
			}
		})
	}
	wg.Wait()
	close(success)
	if len(success) != 10 {
		t.Fatalf("accepted %d requests, expected 10", len(success))
	}
	requireTrialUsage(t, s, 0, 1000, 0)
	first := <-success
	if _, err := s.ReleaseCredits(ctx, collegehub.ReleaseRequest{TaskID: first.TaskID}); err != nil {
		t.Fatal(err)
	}
	requireTrialUsage(t, s, 0, 900, 100)
	for j := range success {
		for i := 0; i < 2; i++ {
			if _, err := s.SettleCredits(ctx, collegehub.SettleRequest{TaskID: j.TaskID}); err != nil {
				t.Fatal(err)
			}
		}
	}
	for i := 0; i < 4; i++ {
		app, action := collegehub.AppCitationCheck, collegehub.ActionVerify
		if i == 3 {
			app, action = collegehub.AppNSFCRadar, collegehub.ActionQuery
		}
		j := collegehub.ReserveRequest{TaskID: fmt.Sprintf("last%d", i), UserID: first.UserID, AppID: app, ActionType: action}
		if _, err := s.ReserveCredits(ctx, j); err != nil {
			t.Fatal(err)
		}
		if _, err := s.SettleCredits(ctx, collegehub.SettleRequest{TaskID: j.TaskID}); err != nil {
			t.Fatal(err)
		}
	}
	requireTrialUsage(t, s, 1000, 0, 0)
	uid, _, _ := th.CreateUserAndSession(t, "still-register@test.edu", "fabacafeface", 0)
	if b, err := s.GetBalance(ctx, uid); err != nil || b.Available != 300 || b.TrialLimited != 300 {
		t.Fatal(b, err)
	}
	if _, err := s.ReserveCredits(ctx, collegehub.ReserveRequest{UserID: uid, TaskID: "over", AppID: collegehub.AppNSFCRadar, ActionType: collegehub.ActionQuery}); !isTrialLimit(err) {
		t.Fatalf("want daily limit, got %v", err)
	}
	reopened, err := hub.OpenStore(s.DBPath())
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	requireTrialUsage(t, reopened, 1000, 0, 0)
}

func TestDailyTrialMixedPaymentAndBeijingMidnight(t *testing.T) {
	th := hubtest.New(t)
	ctx := context.Background()
	s := th.Store
	now := time.Date(2026, 12, 16, 15, 59, 59, 0, time.UTC)
	th.SetClock(func() time.Time { return now })
	uid, _, _ := th.CreateUserAndSession(t, "mix@test.edu", "abcabcabcabc1234", 0)
	order, err := s.CreateOrder(ctx, uid, "pack_small", "manual", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.MarkOrderPaid(ctx, order.ID, "test-mixed", order.AmountFen); err != nil {
		t.Fatal(err)
	}
	if err := s.SetDailyTrialLimit(ctx, 40); err != nil {
		t.Fatal(err)
	}
	reserve := func(id string, app, action string) {
		t.Helper()
		if _, err := s.ReserveCredits(ctx, collegehub.ReserveRequest{UserID: uid, AppID: app, ActionType: action, TaskID: id}); err != nil {
			t.Fatal(err)
		}
	}
	settle := func(id string) {
		t.Helper()
		if _, err := s.SettleCredits(ctx, collegehub.SettleRequest{TaskID: id}); err != nil {
			t.Fatal(err)
		}
	}
	reserve("search", collegehub.AppNSFCRadar, collegehub.ActionQuery)
	settle("search")
	reserve("mixed", collegehub.AppPosterStudio, collegehub.ActionGenerate)
	requireTrialUsage(t, s, 10, 30, 0)
	now = now.Add(time.Second)
	requireTrialUsage(t, s, 0, 30, 10)
	settle("mixed")
	requireTrialUsage(t, s, 30, 0, 10)
	grants, err := s.ListUserGrants(ctx, uid)
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range grants {
		if g.SourceType == "trial_gift" && g.ConsumedCredits != 40 || g.SourceType == "credit_pack" && g.ConsumedCredits != 70 {
			t.Fatal(g)
		}
	}
	if err := s.SetDailyTrialLimit(ctx, 0); err != nil {
		t.Fatal(err)
	}
	reserve("paid", collegehub.AppCitationCheck, collegehub.ActionVerify)
	settle("paid")
	requireTrialUsage(t, s, 30, 0, 0)
	if b, err := s.GetBalance(ctx, uid); err != nil || b.Available != 1160 || b.TrialLimited != 260 {
		t.Fatal(b, err)
	}
	now = now.Add(24 * time.Hour)
	if err := s.SetDailyTrialLimit(ctx, 1000); err != nil {
		t.Fatal(err)
	}
	requireTrialUsage(t, s, 0, 0, 1000)
	if b, err := s.GetBalance(ctx, uid); err != nil || b.Available != 1160 || b.TrialLimited != 0 {
		t.Fatal(b, err)
	}
}

func TestGuestTrialConcurrentSearchAndAccountShareLastCredits(t *testing.T) {
	th := hubtest.New(t)
	ctx := context.Background()
	s := th.Store
	if err := s.SetDailyTrialLimit(ctx, 20); err != nil {
		t.Fatal(err)
	}
	uid, _, _ := th.CreateUserAndSession(t, "account@test.edu", "abcdef9876543210", 0)
	a, err := s.ResolveActor(ctx, th.Auth, collegehub.ResolveActorRequest{
		FPHash: "fedcba0123456789", AppID: collegehub.AppNSFCRadar,
	})
	if err != nil {
		t.Fatal(err)
	}
	// Overlapping retries for the same visitor search must pay only once.
	query := collegehub.GuestRadarRequest{DeviceID: a.DeviceID, QueryHash: fmt.Sprintf("%064x", 1), Commit: true}
	var wg sync.WaitGroup
	for range 12 {
		wg.Go(func() {
			if res, err := s.GuestRadar(ctx, query); err != nil || res.Remaining != 290 || res.FreeUntil == 0 {
				t.Errorf("guest retry: %+v, %v", res, err)
			}
		})
	}
	wg.Wait()
	requireTrialUsage(t, s, 10, 0, 10)
	// A second guest query and an account reservation contest the last 10.
	query.QueryHash = fmt.Sprintf("%064x", 2)
	var guestErr, accountErr error
	wg.Go(func() { _, guestErr = s.GuestRadar(ctx, query) })
	wg.Go(func() {
		_, accountErr = s.ReserveCredits(ctx, collegehub.ReserveRequest{
			TaskID: "last", UserID: uid, AppID: collegehub.AppNSFCRadar, ActionType: collegehub.ActionQuery,
		})
	})
	wg.Wait()
	switch {
	case guestErr == nil && isTrialLimit(accountErr):
		requireTrialUsage(t, s, 20, 0, 0)
	case isTrialLimit(guestErr) && accountErr == nil:
		requireTrialUsage(t, s, 10, 10, 0)
	default:
		t.Fatalf("guest=%v, account=%v, want exactly one accepted", guestErr, accountErr)
	}
}
