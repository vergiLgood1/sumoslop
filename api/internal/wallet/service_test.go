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
