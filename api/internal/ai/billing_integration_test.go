//go:build integration

package ai_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"sumoslop/api/internal/ai"
	"sumoslop/api/internal/audit"
	"sumoslop/api/internal/store"
	"sumoslop/api/internal/store/storetest"
)

func newBillingFixture(t *testing.T, balance int64) (*ai.Service, *store.Pool, uuid.UUID, ai.Model) {
	t.Helper()
	pool := storetest.Open(t)
	storetest.Lock(t, pool)
	storetest.Reset(t, pool)
	ctx := context.Background()
	u, err := store.CreateUser(ctx, pool, store.CreateUserInput{
		Email: "billing@example.com", Name: "Billing", PasswordHash: "x",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.CreateWalletForUser(ctx, pool, u.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE wallets SET balance = $2 WHERE user_id = $1`, u.ID, balance); err != nil {
		t.Fatal(err)
	}
	m := ai.Model{
		ID: "test-model", DisplayName: "Test", UpstreamModel: "test-model",
		ContextWindow: 1000, MaxOutputTokens: 100,
		InputPricePer1M: 1_000_000, OutputPricePer1M: 2_000_000, SupportsVision: true, IsActive: true,
	}
	if _, err := pool.Exec(ctx, `INSERT INTO ai_models
		(id, display_name, description, upstream_model, context_window, max_output_tokens,
		 input_price_per_1m, output_price_per_1m, supports_vision, is_active)
		VALUES ($1,$2,'',$3,$4,$5,$6,$7,$8,true)`,
		m.ID, m.DisplayName, m.UpstreamModel, m.ContextWindow, m.MaxOutputTokens,
		m.InputPricePer1M, m.OutputPricePer1M, m.SupportsVision); err != nil {
		t.Fatal(err)
	}
	return ai.NewService(pool, nil, audit.NewService(pool)), pool, u.ID, m
}

func walletBalance(t *testing.T, pool *store.Pool, userID uuid.UUID) int64 {
	t.Helper()
	var balance int64
	if err := pool.QueryRow(context.Background(),
		`SELECT balance FROM wallets WHERE user_id = $1`, userID).Scan(&balance); err != nil {
		t.Fatal(err)
	}
	return balance
}

func TestBillingReserveInsufficient(t *testing.T) {
	svc, pool, userID, _ := newBillingFixture(t, 100)
	ctx := context.Background()
	_, err := svc.Reserve(ctx, ai.ReserveInput{
		UserID: userID, ModelID: "test-model", Channel: ai.ChannelPlayground, ReservedCost: 1200,
	})
	if !errors.Is(err, ai.ErrInsufficientBalance) {
		t.Fatalf("err=%v", err)
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM ai_usage`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("usage rows=%d", count)
	}
}

func TestBillingConcurrentReserve(t *testing.T) {
	svc, pool, userID, _ := newBillingFixture(t, 1500)
	ctx := context.Background()
	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i := range errs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, errs[i] = svc.Reserve(ctx, ai.ReserveInput{
				UserID: userID, ModelID: "test-model", Channel: ai.ChannelPlayground, ReservedCost: 1200,
			})
		}(i)
	}
	wg.Wait()
	success, insufficient := 0, 0
	for _, err := range errs {
		switch {
		case err == nil:
			success++
		case errors.Is(err, ai.ErrInsufficientBalance):
			insufficient++
		default:
			t.Fatalf("unexpected err=%v", err)
		}
	}
	if success != 1 || insufficient != 1 {
		t.Fatalf("success=%d insufficient=%d errs=%v", success, insufficient, errs)
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM ai_usage WHERE status='pending'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("pending=%d", count)
	}
}

func TestBillingSettleDebitsOnce(t *testing.T) {
	svc, pool, userID, m := newBillingFixture(t, 5000)
	ctx := context.Background()
	usage, err := svc.Reserve(ctx, ai.ReserveInput{
		UserID: userID, ModelID: m.ID, Channel: ai.ChannelPlayground,
		ReservedCost: ai.ReserveCost(m, nil),
	})
	if err != nil {
		t.Fatal(err)
	}
	settled, err := svc.Settle(ctx, userID, usage.ID, 100, 50, nil)
	if err != nil {
		t.Fatal(err)
	}
	// 100 input * 1 IDR + 50 output * 2 IDR = 200.
	if settled.Status != ai.StatusSucceeded || settled.Cost != 200 || settled.PromptTokens != 100 || settled.CompletionTokens != 50 {
		t.Fatalf("settled=%+v", settled)
	}
	if got := walletBalance(t, pool, userID); got != 4800 {
		t.Fatalf("balance=%d", got)
	}
	var ledgerCount int
	var amount int64
	var kind, refType string
	if err := pool.QueryRow(ctx, `SELECT count(*), COALESCE(min(amount),0), COALESCE(min(kind),''), COALESCE(min(ref_type),'')
		FROM ledger_entries WHERE user_id = $1`, userID).Scan(&ledgerCount, &amount, &kind, &refType); err != nil {
		t.Fatal(err)
	}
	if ledgerCount != 1 || amount != -200 || kind != "usage" || refType != "ai_usage" {
		t.Fatalf("ledger count=%d amount=%d kind=%q ref=%q", ledgerCount, amount, kind, refType)
	}
	if _, err := svc.Settle(ctx, userID, usage.ID, 100, 50, nil); !errors.Is(err, ai.ErrUsageNotPending) {
		t.Fatalf("second settle err=%v", err)
	}
	if got := walletBalance(t, pool, userID); got != 4800 {
		t.Fatalf("balance after replay=%d", got)
	}
}

func TestBillingSettleZeroCostNoLedger(t *testing.T) {
	svc, pool, userID, _ := newBillingFixture(t, 1000)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `UPDATE ai_models SET input_price_per_1m = 0, output_price_per_1m = 0 WHERE id = 'test-model'`); err != nil {
		t.Fatal(err)
	}
	usage, err := svc.Reserve(ctx, ai.ReserveInput{
		UserID: userID, ModelID: "test-model", Channel: ai.ChannelPlayground, ReservedCost: 0,
	})
	if err != nil {
		t.Fatal(err)
	}
	settled, err := svc.Settle(ctx, userID, usage.ID, 10, 10, nil)
	if err != nil {
		t.Fatal(err)
	}
	if settled.Cost != 0 || settled.Status != ai.StatusSucceeded {
		t.Fatalf("settled=%+v", settled)
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM ledger_entries WHERE user_id = $1`, userID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("ledger rows=%d", count)
	}
}

func TestBillingFailureReleasesHold(t *testing.T) {
	svc, pool, userID, _ := newBillingFixture(t, 5000)
	ctx := context.Background()
	usage, err := svc.Reserve(ctx, ai.ReserveInput{
		UserID: userID, ModelID: "test-model", Channel: ai.ChannelPlayground, ReservedCost: 1200,
	})
	if err != nil {
		t.Fatal(err)
	}
	available, _, err := svc.AvailableBalance(ctx, userID)
	if err != nil || available != 3800 {
		t.Fatalf("available=%d err=%v", available, err)
	}
	if err := svc.Fail(ctx, userID, usage.ID, ai.FailureUpstream); err != nil {
		t.Fatal(err)
	}
	available, _, err = svc.AvailableBalance(ctx, userID)
	if err != nil || available != 5000 {
		t.Fatalf("available after fail=%d err=%v", available, err)
	}
	var status, code string
	var cost int64
	if err := pool.QueryRow(ctx, `SELECT status, COALESCE(failure_code,''), cost FROM ai_usage WHERE id = $1`, usage.ID).
		Scan(&status, &code, &cost); err != nil {
		t.Fatal(err)
	}
	if status != ai.StatusFailed || code != ai.FailureUpstream || cost != 0 {
		t.Fatalf("status=%q code=%q cost=%d", status, code, cost)
	}
	var ledger int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM ledger_entries`).Scan(&ledger); err != nil {
		t.Fatal(err)
	}
	if ledger != 0 {
		t.Fatalf("ledger=%d", ledger)
	}
	// A second Fail is a no-op and cannot alter the code.
	if err := svc.Fail(ctx, userID, usage.ID, ai.FailureInvalidUsage); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT COALESCE(failure_code,'') FROM ai_usage WHERE id = $1`, usage.ID).Scan(&code); err != nil {
		t.Fatal(err)
	}
	if code != ai.FailureUpstream {
		t.Fatalf("failure code changed to %q", code)
	}
}

func TestBillingExpiryAndLazyRelease(t *testing.T) {
	svc, pool, userID, _ := newBillingFixture(t, 5000)
	ctx := context.Background()
	old, err := svc.Reserve(ctx, ai.ReserveInput{
		UserID: userID, ModelID: "test-model", Channel: ai.ChannelPlayground, ReservedCost: 1200,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE ai_usage SET created_at = now() - interval '6 minutes' WHERE id = $1`, old.ID); err != nil {
		t.Fatal(err)
	}
	available, _, err := svc.AvailableBalance(ctx, userID)
	if err != nil || available != 5000 {
		t.Fatalf("available=%d err=%v", available, err)
	}
	fresh, err := svc.Reserve(ctx, ai.ReserveInput{
		UserID: userID, ModelID: "test-model", Channel: ai.ChannelPlayground, ReservedCost: 1200,
	})
	if err != nil {
		t.Fatal(err)
	}
	if fresh.Status != ai.StatusPending {
		t.Fatalf("fresh=%+v", fresh)
	}
	var status, code string
	if err := pool.QueryRow(ctx, `SELECT status, COALESCE(failure_code,'') FROM ai_usage WHERE id = $1`, old.ID).
		Scan(&status, &code); err != nil {
		t.Fatal(err)
	}
	if status != ai.StatusFailed || code != ai.FailureHoldExpired {
		t.Fatalf("old status=%q code=%q", status, code)
	}
}

func TestBillingInvalidUsageFailsWithoutDebit(t *testing.T) {
	svc, pool, userID, m := newBillingFixture(t, 5000)
	ctx := context.Background()
	usage, err := svc.Reserve(ctx, ai.ReserveInput{
		UserID: userID, ModelID: m.ID, Channel: ai.ChannelPlayground,
		ReservedCost: ai.ReserveCost(m, nil),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Settle(ctx, userID, usage.ID, m.ContextWindow+1, 10, nil); !errors.Is(err, ai.ErrInvalidUsage) {
		t.Fatalf("err=%v", err)
	}
	var status, code string
	var cost int64
	if err := pool.QueryRow(ctx, `SELECT status, COALESCE(failure_code,''), cost FROM ai_usage WHERE id = $1`, usage.ID).
		Scan(&status, &code, &cost); err != nil {
		t.Fatal(err)
	}
	if status != ai.StatusFailed || code != ai.FailureInvalidUsage || cost != 0 {
		t.Fatalf("status=%q code=%q cost=%d", status, code, cost)
	}
	if got := walletBalance(t, pool, userID); got != 5000 {
		t.Fatalf("balance=%d", got)
	}

	// Completion tokens above the request max_tokens bound also fail settlement.
	usage2, err := svc.Reserve(ctx, ai.ReserveInput{
		UserID: userID, ModelID: m.ID, Channel: ai.ChannelPlayground, ReservedCost: 1100,
	})
	if err != nil {
		t.Fatal(err)
	}
	maxTokens := 10
	if _, err := svc.Settle(ctx, userID, usage2.ID, 1, 11, &maxTokens); !errors.Is(err, ai.ErrInvalidUsage) {
		t.Fatalf("max tokens err=%v", err)
	}
}

func TestBillingIdempotencyReuse(t *testing.T) {
	svc, pool, userID, _ := newBillingFixture(t, 5000)
	ctx := context.Background()
	key := "retry-1"
	first, err := svc.Reserve(ctx, ai.ReserveInput{
		UserID: userID, ModelID: "test-model", Channel: ai.ChannelAPI, ReservedCost: 100,
		IdempotencyKey: &key,
	})
	if err != nil {
		t.Fatal(err)
	}
	if first.IdempotencyKey == nil || *first.IdempotencyKey != key {
		t.Fatalf("first=%+v", first)
	}
	_, err = svc.Reserve(ctx, ai.ReserveInput{
		UserID: userID, ModelID: "test-model", Channel: ai.ChannelAPI, ReservedCost: 100,
		IdempotencyKey: &key,
	})
	if !errors.Is(err, ai.ErrIdempotencyReused) {
		t.Fatalf("err=%v", err)
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM ai_usage`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("usage rows=%d", count)
	}
}

func TestSweeperMarksOnlyOldHolds(t *testing.T) {
	svc, pool, userID, _ := newBillingFixture(t, 5000)
	ctx := context.Background()
	old, err := svc.Reserve(ctx, ai.ReserveInput{
		UserID: userID, ModelID: "test-model", Channel: ai.ChannelPlayground, ReservedCost: 100,
	})
	if err != nil {
		t.Fatal(err)
	}
	recent, err := svc.Reserve(ctx, ai.ReserveInput{
		UserID: userID, ModelID: "test-model", Channel: ai.ChannelPlayground, ReservedCost: 100,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE ai_usage SET created_at = now() - interval '6 minutes' WHERE id = $1`, old.ID); err != nil {
		t.Fatal(err)
	}
	n, err := svc.SweepExpired(ctx)
	if err != nil || n != 1 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	var oldStatus, oldCode, recentStatus string
	if err := pool.QueryRow(ctx, `SELECT status, COALESCE(failure_code,'') FROM ai_usage WHERE id = $1`, old.ID).Scan(&oldStatus, &oldCode); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT status FROM ai_usage WHERE id = $1`, recent.ID).Scan(&recentStatus); err != nil {
		t.Fatal(err)
	}
	if oldStatus != ai.StatusFailed || oldCode != ai.FailureHoldExpired || recentStatus != ai.StatusPending {
		t.Fatalf("old=%q/%q recent=%q", oldStatus, oldCode, recentStatus)
	}
	n, err = svc.SweepExpired(ctx)
	if err != nil || n != 0 {
		t.Fatalf("second sweep n=%d err=%v", n, err)
	}
}

func TestAvailableBalanceUsesFreshHoldWindow(t *testing.T) {
	svc, pool, userID, _ := newBillingFixture(t, 1000)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `INSERT INTO ai_usage
		(user_id, model_id, channel, status, reserved_cost, created_at)
		VALUES ($1, 'test-model', 'playground', 'pending', 300, now() - interval '6 minutes')`, userID); err != nil {
		t.Fatal(err)
	}
	available, currency, err := svc.AvailableBalance(ctx, userID)
	if err != nil || available != 1000 || currency != "IDR" {
		t.Fatalf("available=%d currency=%q err=%v", available, currency, err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO ai_usage
		(user_id, model_id, channel, status, reserved_cost, created_at)
		VALUES ($1, 'test-model', 'playground', 'pending', 300, $2)`, userID, time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	available, _, err = svc.AvailableBalance(ctx, userID)
	if err != nil || available != 700 {
		t.Fatalf("available=%d err=%v", available, err)
	}
}
