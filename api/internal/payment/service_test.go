//go:build integration

package payment_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"sumoslop/api/internal/auth"
	"sumoslop/api/internal/config"
	"sumoslop/api/internal/payment"
	"sumoslop/api/internal/store"
	"sumoslop/api/internal/store/storetest"
)

func newPaymentFixture(t *testing.T) (*store.Pool, *payment.Service, *auth.Service, uuid.UUID) {
	t.Helper()
	pool := storetest.Open(t)
	storetest.Lock(t, pool)
	storetest.Reset(t, pool)

	cfg := config.Config{SessionTTL: time.Hour}
	authSvc := auth.NewService(pool, cfg)
	s, err := authSvc.Register(context.Background(), auth.RegisterInput{
		Email: "pay@b.c", Name: "Pay", Password: "password123",
	})
	if err != nil {
		t.Fatal(err)
	}

	svc := payment.NewService(pool, payment.NewSandbox("http://localhost:8080/sandbox",
		payment.Signature{Secret: "secret"}), "sandbox")
	return pool, svc, authSvc, s.User.ID
}

func svcPool(t *testing.T, svc *payment.Service) *store.Pool {
	t.Helper()
	return payment.PoolForTest(svc)
}

func TestCreateTopupPersistsPendingWithProviderRef(t *testing.T) {
	pool, svc, _, userID := newPaymentFixture(t)
	ctx := context.Background()

	topup, err := svc.CreateTopup(ctx, userID, 50000)
	if err != nil {
		t.Fatal(err)
	}
	if topup.Status != "pending" || topup.Amount != 50000 || topup.ProviderRef == "" {
		t.Fatalf("topup=%+v", topup)
	}
	if !strings.Contains(topup.PaymentURL, topup.ProviderRef) {
		t.Fatalf("url=%s ref=%s", topup.PaymentURL, topup.ProviderRef)
	}

	var status, ref string
	if err := pool.QueryRow(ctx, `SELECT status, provider_ref FROM topups WHERE id = $1`, topup.ID).Scan(&status, &ref); err != nil {
		t.Fatal(err)
	}
	if status != "pending" || ref != topup.ProviderRef {
		t.Fatalf("row status=%s ref=%s", status, ref)
	}
}

func TestCreateTopupValidatesAmountBounds(t *testing.T) {
	_, svc, _, userID := newPaymentFixture(t)
	ctx := context.Background()

	for _, amount := range []int64{0, -1, 9999, 100000001} {
		if _, err := svc.CreateTopup(ctx, userID, amount); err == nil {
			t.Fatalf("amount %d accepted", amount)
		}
	}
}

func TestGetTopupOfOtherUserIsNotFound(t *testing.T) {
	pool, svc, authSvc, userID := newPaymentFixture(t)
	ctx := context.Background()

	topup, err := svc.CreateTopup(ctx, userID, 50000)
	if err != nil {
		t.Fatal(err)
	}

	other, err := authSvc.Register(ctx, auth.RegisterInput{
		Email: "other@b.c", Name: "Other", Password: "password123",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.GetTopup(ctx, other.User.ID, topup.ID); err == nil {
		t.Fatal("cross-user read allowed")
	}
	_ = pool
}

func TestCreateTopupRollsBackWhenProviderFails(t *testing.T) {
	pool := storetest.Open(t)
	storetest.Lock(t, pool)
	storetest.Reset(t, pool)

	cfg := config.Config{SessionTTL: time.Hour}
	authSvc := auth.NewService(pool, cfg)
	s, err := authSvc.Register(context.Background(), auth.RegisterInput{
		Email: "fail@b.c", Name: "Fail", Password: "password123",
	})
	if err != nil {
		t.Fatal(err)
	}

	svc := payment.NewService(pool, failingProvider{}, "sandbox")
	if _, err := svc.CreateTopup(context.Background(), s.User.ID, 50000); err == nil {
		t.Fatal("expected provider error")
	}
	var n int
	if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM topups`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("topup row survived rollback: %d", n)
	}
}

type failingProvider struct{}

func (failingProvider) CreateTopup(ctx context.Context, in payment.CreateTopupInput) (payment.TopupResult, error) {
	return payment.TopupResult{}, http.ErrHandlerTimeout
}
func (failingProvider) VerifyWebhook(r *http.Request, body []byte) error { return nil }
func (failingProvider) ParseWebhook(r *http.Request) (payment.Event, error) {
	return payment.Event{}, nil
}
func (failingProvider) Name() string { return "sandbox" }

type fixedURLProvider struct{}

func (fixedURLProvider) CreateTopup(ctx context.Context, in payment.CreateTopupInput) (payment.TopupResult, error) {
	return payment.TopupResult{ProviderRef: "ext_1", PaymentURL: "https://pay.example/ext_1"}, nil
}
func (fixedURLProvider) VerifyWebhook(r *http.Request, body []byte) error { return nil }
func (fixedURLProvider) ParseWebhook(r *http.Request) (payment.Event, error) {
	return payment.Event{}, nil
}
func (fixedURLProvider) Name() string { return "sumopod" }

func TestCreateTopupPersistsPaymentURL(t *testing.T) {
	pool, _, _, userID := newPaymentFixture(t)
	svc := payment.NewService(pool, fixedURLProvider{}, "sumopod")
	topup, err := svc.CreateTopup(context.Background(), userID, 50000)
	if err != nil {
		t.Fatal(err)
	}
	got, err := svc.GetTopup(context.Background(), userID, topup.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.PaymentURL != "https://pay.example/ext_1" || got.ProviderRef != "ext_1" {
		t.Fatalf("got=%+v", got)
	}
}

var (
	_ = pgx.Tx(nil)
	_ = store.ErrNotFound
)
