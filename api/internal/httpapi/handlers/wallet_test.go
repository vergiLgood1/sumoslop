package handlers_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"sumoslop/api/internal/config"
	"sumoslop/api/internal/httpapi/handlers"
	"sumoslop/api/internal/httpapi/middleware"
	"sumoslop/api/internal/wallet"

	"context"
	"github.com/google/uuid"
)

type fakeWallet struct {
	balance  wallet.Balance
	page     wallet.Page
	lastList wallet.ListParams
}

func (f *fakeWallet) Balance(ctx context.Context, id uuid.UUID) (wallet.Balance, error) {
	return f.balance, nil
}

func (f *fakeWallet) Transactions(ctx context.Context, id uuid.UUID, p wallet.ListParams) (wallet.Page, error) {
	f.lastList = p
	return f.page, nil
}

func newWalletServer(t *testing.T) (*fakeWallet, http.Handler) {
	t.Helper()
	fake := &fakeWallet{
		balance: wallet.Balance{Amount: 50000, Currency: "IDR"},
		page: wallet.Page{
			Total: 1,
			Items: []wallet.Transaction{{
				ID: 7, Amount: 50000, Kind: "topup", CreatedAt: time.Now(),
			}},
		},
	}
	// handlers.NewWallet takes the concrete service; the fake exercises the same interface
	// through the exported methods below.
	h := handlers.NewWalletService(fake)
	mux := http.NewServeMux()
	mux.Handle("GET /api/v1/wallet", middleware.RequireAuth(fakeAuth{}, "sumoslop_session")(http.HandlerFunc(h.Balance)))
	mux.Handle("GET /api/v1/wallet/transactions", middleware.RequireAuth(fakeAuth{}, "sumoslop_session")(http.HandlerFunc(h.Transactions)))
	return fake, mux
}

func TestWalletBalanceShape(t *testing.T) {
	_, srv := newWalletServer(t)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, authedRequest("GET", "/api/v1/wallet", ""))
	if rec.Code != 200 {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body)
	}
	var body struct {
		Success bool
		Data    struct {
			Amount   int64  `json:"amount"`
			Currency string `json:"currency"`
		}
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if !body.Success || body.Data.Amount != 50000 || body.Data.Currency != "IDR" {
		t.Fatalf("body=%s", rec.Body)
	}
}

func TestWalletTransactionsEnvelope(t *testing.T) {
	fake, srv := newWalletServer(t)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, authedRequest("GET", "/api/v1/wallet/transactions?page=2&limit=5&kind=topup", ""))
	if rec.Code != 200 {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body)
	}
	if !strings.Contains(rec.Body.String(), `"total":1`) {
		t.Fatalf("body=%s", rec.Body)
	}
	if !strings.Contains(rec.Body.String(), `"ref_type":null`) {
		t.Fatalf("missing nullable ref_type: %s", rec.Body)
	}
	if fake.lastList.Page != 2 || fake.lastList.Limit != 5 || fake.lastList.Kind != "topup" {
		t.Fatalf("params=%+v", fake.lastList)
	}
}

var _ = config.Config{}
