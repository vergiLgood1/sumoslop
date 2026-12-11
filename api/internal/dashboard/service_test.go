//go:build integration

package dashboard_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"sumoslop/api/internal/auth"
	"sumoslop/api/internal/config"
	"sumoslop/api/internal/dashboard"
	"sumoslop/api/internal/product"
	"sumoslop/api/internal/store"
	"sumoslop/api/internal/store/storetest"
)

func newDashboardFixture(t *testing.T) (*store.Pool, *dashboard.Service, uuid.UUID) {
	t.Helper()
	pool := storetest.Open(t)
	storetest.Lock(t, pool)
	storetest.Reset(t, pool)

	authSvc := auth.NewService(pool, config.Config{SessionTTL: time.Hour})
	s, err := authSvc.Register(context.Background(), auth.RegisterInput{
		Email: "dash@b.c", Name: "Dash", Password: "password123",
	})
	if err != nil {
		t.Fatal(err)
	}
	return pool, dashboard.NewService(pool), s.User.ID
}

func TestDashboardSummaryReflectsBalance(t *testing.T) {
	pool, svc, userID := newDashboardFixture(t)
	ctx := context.Background()

	if err := pool.InTx(ctx, func(tx pgx.Tx) error {
		return store.CreditWallet(ctx, tx, userID, 25000, "topup", nil, nil)
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := product.NewService(pool).Create(ctx, product.Input{
		Name: "Lampu", Category: "rumah", Price: 50000,
	}); err != nil {
		t.Fatal(err)
	}

	got, err := svc.Summary(ctx, userID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Balance != 25000 {
		t.Fatalf("balance=%d", got.Balance)
	}
	if got.TransactionsThisMonth != 1 {
		t.Fatalf("transactions=%d", got.TransactionsThisMonth)
	}
	if got.Products != 1 {
		t.Fatalf("products=%d", got.Products)
	}
}
