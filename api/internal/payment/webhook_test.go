//go:build integration

package payment_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"sumoslop/api/internal/httpx"
	"sumoslop/api/internal/payment"
	"sumoslop/api/internal/wallet"
)

func TestWebhookCreditsOnce(t *testing.T) {
	_, svc, _, userID := newPaymentFixture(t)
	ctx := context.Background()
	walletSvc := wallet.NewService(svcPool(t, svc))

	topup, err := svc.CreateTopup(ctx, userID, 50000)
	if err != nil {
		t.Fatal(err)
	}

	ev := payment.Event{
		ID: "evt_1", ProviderRef: topup.ProviderRef, Amount: 50000,
		Status: "paid", OccurredAt: time.Now(), Raw: []byte(`{}`),
	}
	replayed, err := svc.HandleWebhook(ctx, ev)
	if err != nil || replayed {
		t.Fatalf("replayed=%v err=%v", replayed, err)
	}
	bal, err := walletSvc.Balance(ctx, userID)
	if err != nil {
		t.Fatal(err)
	}
	if bal.Amount != 50000 {
		t.Fatalf("balance=%d", bal.Amount)
	}

	replayed, err = svc.HandleWebhook(ctx, ev)
	if err != nil || !replayed {
		t.Fatalf("second: replayed=%v err=%v", replayed, err)
	}
	bal, err = walletSvc.Balance(ctx, userID)
	if err != nil {
		t.Fatal(err)
	}
	if bal.Amount != 50000 {
		t.Fatalf("double credit: %d", bal.Amount)
	}
}

func TestWebhookAmountMismatchRejectsAndDoesNotCredit(t *testing.T) {
	pool, svc, _, userID := newPaymentFixture(t)
	ctx := context.Background()

	topup, err := svc.CreateTopup(ctx, userID, 50000)
	if err != nil {
		t.Fatal(err)
	}

	ev := payment.Event{
		ID: "evt_mismatch", ProviderRef: topup.ProviderRef, Amount: 40000,
		Status: "paid", OccurredAt: time.Now(), Raw: []byte(`{}`),
	}
	if _, err := svc.HandleWebhook(ctx, ev); err == nil {
		t.Fatal("expected conflict error")
	} else if apiErr, ok := err.(*httpx.Error); !ok || apiErr.Kind != httpx.KindConflict {
		t.Fatalf("err=%v", err)
	}

	var status string
	var paidAt *time.Time
	if err := pool.QueryRow(ctx, `SELECT status, paid_at FROM topups WHERE id = $1`, topup.ID).Scan(&status, &paidAt); err != nil {
		t.Fatal(err)
	}
	if status != "failed" || paidAt != nil {
		t.Fatalf("status=%s paid_at=%v", status, paidAt)
	}

	var balance int64
	if err := pool.QueryRow(ctx, `SELECT balance FROM wallets WHERE user_id = $1`, userID).Scan(&balance); err != nil {
		t.Fatal(err)
	}
	if balance != 0 {
		t.Fatalf("balance=%d", balance)
	}

	var audits int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_logs WHERE action = 'payment.webhook_rejected'`).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if audits != 1 {
		t.Fatalf("audit rows=%d", audits)
	}
}

func TestWebhookOnNonPendingTopupIsNoop(t *testing.T) {
	pool, svc, _, userID := newPaymentFixture(t)
	ctx := context.Background()

	topup, err := svc.CreateTopup(ctx, userID, 50000)
	if err != nil {
		t.Fatal(err)
	}
	first := payment.Event{ID: "evt_a", ProviderRef: topup.ProviderRef, Amount: 50000, Status: "paid", OccurredAt: time.Now()}
	if _, err := svc.HandleWebhook(ctx, first); err != nil {
		t.Fatal(err)
	}

	replayed, err := svc.HandleWebhook(ctx, payment.Event{
		ID: "evt_b", ProviderRef: topup.ProviderRef, Amount: 50000, Status: "paid", OccurredAt: time.Now(),
	})
	if err != nil || replayed {
		t.Fatalf("replayed=%v err=%v", replayed, err)
	}

	var balance int64
	if err := pool.QueryRow(ctx, `SELECT balance FROM wallets WHERE user_id = $1`, userID).Scan(&balance); err != nil {
		t.Fatal(err)
	}
	if balance != 50000 {
		t.Fatalf("balance=%d", balance)
	}
}

func TestWebhookUnknownRefIsNotFound(t *testing.T) {
	_, svc, _, _ := newPaymentFixture(t)
	_, err := svc.HandleWebhook(context.Background(), payment.Event{
		ID: "evt_unknown", ProviderRef: "sbx_missing", Amount: 50000, Status: "paid", OccurredAt: time.Now(),
	})
	if err == nil {
		t.Fatal("expected not found")
	}
}

func TestConcurrentDuplicateWebhookCreditsOnce(t *testing.T) {
	pool, svc, _, userID := newPaymentFixture(t)
	ctx := context.Background()

	topup, err := svc.CreateTopup(ctx, userID, 50000)
	if err != nil {
		t.Fatal(err)
	}
	ev := payment.Event{ID: "evt_race", ProviderRef: topup.ProviderRef, Amount: 50000, Status: "paid", OccurredAt: time.Now()}

	var wg sync.WaitGroup
	var mu sync.Mutex
	var fresh int
	var failures []error
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			replayed, err := svc.HandleWebhook(ctx, ev)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				failures = append(failures, err)
				return
			}
			if !replayed {
				fresh++
			}
		}()
	}
	wg.Wait()

	if len(failures) > 0 {
		t.Fatalf("errors: %v", failures)
	}
	if fresh != 1 {
		t.Fatalf("fresh credits=%d", fresh)
	}
	var balance int64
	if err := pool.QueryRow(ctx, `SELECT balance FROM wallets WHERE user_id = $1`, userID).Scan(&balance); err != nil {
		t.Fatal(err)
	}
	if balance != 50000 {
		t.Fatalf("balance=%d", balance)
	}
	var ledger int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM ledger_entries WHERE user_id = $1`, userID).Scan(&ledger); err != nil {
		t.Fatal(err)
	}
	if ledger != 1 {
		t.Fatalf("ledger rows=%d", ledger)
	}
}

func TestWebhookFailedAndExpiredDoNotCredit(t *testing.T) {
	pool, svc, _, userID := newPaymentFixture(t)
	ctx := context.Background()
	for _, tc := range []struct{ event, want string }{
		{"evt_failed", "failed"}, {"evt_expired", "expired"},
	} {
		topup, err := svc.CreateTopup(ctx, userID, 50000)
		if err != nil {
			t.Fatal(err)
		}
		replayed, err := svc.HandleWebhook(ctx, payment.Event{
			ID: tc.event, ProviderRef: topup.ProviderRef, Amount: 50000,
			Status: tc.want, OccurredAt: time.Now(),
		})
		if err != nil || replayed {
			t.Fatalf("status=%s replayed=%v err=%v", tc.want, replayed, err)
		}
		var status string
		if err := pool.QueryRow(ctx, `SELECT status FROM topups WHERE id = $1`, topup.ID).Scan(&status); err != nil {
			t.Fatal(err)
		}
		if status != tc.want {
			t.Fatalf("got %q want %q", status, tc.want)
		}
	}
	var balance int64
	if err := pool.QueryRow(ctx, `SELECT balance FROM wallets WHERE user_id = $1`, userID).Scan(&balance); err != nil {
		t.Fatal(err)
	}
	if balance != 0 {
		t.Fatalf("balance=%d", balance)
	}
}

func TestWebhookPaidAfterExpiredCreditsOnce(t *testing.T) {
	pool, svc, _, userID := newPaymentFixture(t)
	ctx := context.Background()

	topup, err := svc.CreateTopup(ctx, userID, 50000)
	if err != nil {
		t.Fatal(err)
	}
	replayed, err := svc.HandleWebhook(ctx, payment.Event{
		ID: "evt_expired_first", ProviderRef: topup.ProviderRef, Amount: 50000,
		Status: "expired", OccurredAt: time.Now(),
	})
	if err != nil || replayed {
		t.Fatalf("expired replayed=%v err=%v", replayed, err)
	}

	replayed, err = svc.HandleWebhook(ctx, payment.Event{
		ID: "evt_paid_late", ProviderRef: topup.ProviderRef, Amount: 50000,
		Status: "paid", OccurredAt: time.Now(),
	})
	if err != nil || replayed {
		t.Fatalf("paid replayed=%v err=%v", replayed, err)
	}
	var status string
	var paidAt *time.Time
	if err := pool.QueryRow(ctx, `SELECT status, paid_at FROM topups WHERE id = $1`, topup.ID).Scan(&status, &paidAt); err != nil {
		t.Fatal(err)
	}
	if status != "paid" || paidAt == nil {
		t.Fatalf("status=%q paid_at=%v", status, paidAt)
	}
	var balance int64
	if err := pool.QueryRow(ctx, `SELECT balance FROM wallets WHERE user_id = $1`, userID).Scan(&balance); err != nil {
		t.Fatal(err)
	}
	if balance != 50000 {
		t.Fatalf("balance=%d", balance)
	}

	replayed, err = svc.HandleWebhook(ctx, payment.Event{
		ID: "evt_paid_late", ProviderRef: topup.ProviderRef, Amount: 50000,
		Status: "paid", OccurredAt: time.Now(),
	})
	if err != nil || !replayed {
		t.Fatalf("replay replayed=%v err=%v", replayed, err)
	}
	if err := pool.QueryRow(ctx, `SELECT balance FROM wallets WHERE user_id = $1`, userID).Scan(&balance); err != nil {
		t.Fatal(err)
	}
	if balance != 50000 {
		t.Fatalf("replay balance=%d", balance)
	}
}
