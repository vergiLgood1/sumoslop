//go:build integration

package wallet_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"sumoslop/api/internal/auth"
	"sumoslop/api/internal/config"
	"sumoslop/api/internal/store"
	"sumoslop/api/internal/store/storetest"
	"sumoslop/api/internal/wallet"
)

func newWalletFixture(t *testing.T) (*store.Pool, *wallet.Service, uuid.UUID) {
	t.Helper()
	pool := storetest.Open(t)
	storetest.Lock(t, pool)
	storetest.Reset(t, pool)

	authSvc := auth.NewService(pool, config.Config{SessionTTL: time.Hour})
	s, err := authSvc.Register(context.Background(), auth.RegisterInput{
		Email: "wallet@b.c", Name: "Wallet", Password: "password123",
	})
	if err != nil {
		t.Fatal(err)
	}
	return pool, wallet.NewService(pool), s.User.ID
}

func TestCreditWalletUpdatesBalanceAndLedger(t *testing.T) {
	pool, svc, userID := newWalletFixture(t)
	ctx := context.Background()

	if err := pool.InTx(ctx, func(tx pgx.Tx) error {
		return store.CreditWallet(ctx, tx, userID, 25000, "topup", nil, nil)
	}); err != nil {
		t.Fatal(err)
	}

	bal, err := svc.Balance(ctx, userID)
	if err != nil {
		t.Fatal(err)
	}
	if bal.Amount != 25000 {
		t.Fatalf("balance=%d", bal.Amount)
	}
	if bal.Currency != "IDR" {
		t.Fatalf("currency=%s", bal.Currency)
	}

	page, err := svc.Transactions(ctx, userID, wallet.ListParams{Page: 1, Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 1 || len(page.Items) != 1 {
		t.Fatalf("page=%+v", page)
	}
	if page.Items[0].Amount != 25000 || page.Items[0].Kind != "topup" {
		t.Fatalf("item=%+v", page.Items[0])
	}
}

func seedModel(t *testing.T, pool *store.Pool) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), `INSERT INTO ai_models
		(id, display_name, upstream_model, context_window, max_output_tokens,
		 input_price_per_1m, output_price_per_1m)
		VALUES ('gpt-4o-mini', 'GPT-4o mini', 'gpt-4o-mini', 128000, 16384, 2000, 8000)`); err != nil {
		t.Fatal(err)
	}
}

func TestBalanceSubtractsActiveHoldsOnly(t *testing.T) {
	pool, svc, userID := newWalletFixture(t)
	ctx := context.Background()
	seedModel(t, pool)
	if _, err := pool.Exec(ctx, `UPDATE wallets SET balance = 1000 WHERE user_id = $1`, userID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO ai_usage
		(user_id, model_id, channel, status, reserved_cost, created_at)
		VALUES ($1, 'gpt-4o-mini', 'playground', 'pending', 300, now()), ($1, 'gpt-4o-mini', 'playground', 'pending', 200, now() - interval '6 minutes')`, userID); err != nil {
		t.Fatal(err)
	}
	bal, err := svc.Balance(ctx, userID)
	if err != nil {
		t.Fatal(err)
	}
	if bal.Amount != 700 {
		t.Fatalf("available balance=%d", bal.Amount)
	}

	// A settled usage ledger row is readable as kind usage.
	if _, err := pool.Exec(ctx, `INSERT INTO ledger_entries (user_id, amount, kind, ref_type, ref_id)
		VALUES ($1, -50, 'usage', 'ai_usage', gen_random_uuid())`, userID); err != nil {
		t.Fatal(err)
	}
	page, err := svc.Transactions(ctx, userID, wallet.ListParams{Page: 1, Limit: 10, Kind: "usage"})
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 1 || page.Items[0].Kind != "usage" || page.Items[0].Amount != -50 {
		t.Fatalf("usage ledger=%+v", page)
	}
}

func TestCreditWalletRejectsNegativeResult(t *testing.T) {
	pool, svc, userID := newWalletFixture(t)
	ctx := context.Background()

	err := pool.InTx(ctx, func(tx pgx.Tx) error {
		return store.CreditWallet(ctx, tx, userID, -1, "adjustment", nil, nil)
	})
	if err == nil {
		t.Fatal("expected error crediting below zero")
	}

	bal, err := svc.Balance(ctx, userID)
	if err != nil {
		t.Fatal(err)
	}
	if bal.Amount != 0 {
		t.Fatalf("balance changed to %d", bal.Amount)
	}
	page, err := svc.Transactions(ctx, userID, wallet.ListParams{Page: 1, Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 0 {
		t.Fatalf("ledger wrote %d rows", page.Total)
	}
}

func TestTransactionsPaginateNewestFirst(t *testing.T) {
	pool, svc, userID := newWalletFixture(t)
	ctx := context.Background()

	for _, amount := range []int64{10000, 20000, 30000} {
		if err := pool.InTx(ctx, func(tx pgx.Tx) error {
			return store.CreditWallet(ctx, tx, userID, amount, "topup", nil, nil)
		}); err != nil {
			t.Fatal(err)
		}
	}

	page, err := svc.Transactions(ctx, userID, wallet.ListParams{Page: 1, Limit: 2})
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 3 || len(page.Items) != 2 {
		t.Fatalf("page=%+v", page)
	}
	if page.Items[0].Amount != 30000 || page.Items[1].Amount != 20000 {
		t.Fatalf("order=%+v", page.Items)
	}

	page2, err := svc.Transactions(ctx, userID, wallet.ListParams{Page: 2, Limit: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(page2.Items) != 1 || page2.Items[0].Amount != 10000 {
		t.Fatalf("page2=%+v", page2)
	}
}

func TestBalanceOfUnknownUserIsNotFound(t *testing.T) {
	_, svc, _ := newWalletFixture(t)
	if _, err := svc.Balance(context.Background(), uuid.New()); err == nil {
		t.Fatal("expected not found")
	}
}

var _ = store.ErrNotFound
