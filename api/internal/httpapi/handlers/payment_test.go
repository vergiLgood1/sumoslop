package handlers_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"sumoslop/api/internal/httpapi/handlers"
	"sumoslop/api/internal/httpapi/middleware"
	"sumoslop/api/internal/httpx"
	"sumoslop/api/internal/payment"
)

type fakePayment struct {
	topup     payment.Topup
	getErr    error
	lastAmt   int64
	createdID uuid.UUID
}

func (f *fakePayment) CreateTopup(ctx context.Context, userID uuid.UUID, amount int64) (payment.Topup, error) {
	f.lastAmt = amount
	if amount < 10000 || amount > 100000000 {
		return payment.Topup{}, httpx.Validation(map[string]string{
			"amount": "nominal minimal 10000 dan maksimal 100000000",
		})
	}
	return f.topup, nil
}

func (f *fakePayment) GetTopup(ctx context.Context, userID, id uuid.UUID) (payment.Topup, error) {
	if f.getErr != nil {
		return payment.Topup{}, f.getErr
	}
	return f.topup, nil
}

func newPaymentServer(t *testing.T) (*fakePayment, http.Handler) {
	t.Helper()
	id := uuid.New()
	fake := &fakePayment{topup: payment.Topup{
		ID: id, Amount: 50000, Status: "pending", Provider: "sandbox",
		ProviderRef: "sbx_1", PaymentURL: "http://localhost:8080/sandbox/pay/sbx_1",
		ExpiresAt: time.Now().Add(30 * time.Minute), CreatedAt: time.Now(),
	}}
	h := handlers.NewPaymentService(fake)

	mux := http.NewServeMux()
	auth := middleware.RequireAuth(fakeAuth{}, "sumoslop_session")
	mux.Handle("POST /api/v1/topups", auth(http.HandlerFunc(h.Create)))
	mux.Handle("GET /api/v1/topups/{id}", auth(http.HandlerFunc(h.Get)))
	return fake, mux
}

func TestCreateTopupValidatesAmount(t *testing.T) {
	_, srv := newPaymentServer(t)
	for _, amount := range []string{"0", "-1"} {
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, authedRequest("POST", "/api/v1/topups", `{"amount":`+amount+`}`))
		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("amount=%s code=%d", amount, rec.Code)
		}
		var body struct {
			Errors map[string]string `json:"errors"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if body.Errors["amount"] == "" {
			t.Fatalf("amount=%s body=%s", amount, rec.Body)
		}
	}
}

func TestCreateTopupReturnsPaymentURL(t *testing.T) {
	fake, srv := newPaymentServer(t)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, authedRequest("POST", "/api/v1/topups", `{"amount":50000}`))
	if rec.Code != http.StatusCreated {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body)
	}
	if !strings.Contains(rec.Body.String(), `"payment_url":"http://localhost:8080/sandbox/pay/sbx_1"`) {
		t.Fatalf("body=%s", rec.Body)
	}
	if fake.lastAmt != 50000 {
		t.Fatalf("amount passed=%d", fake.lastAmt)
	}
}

func TestCreateTopupRejectsMalformedBody(t *testing.T) {
	_, srv := newPaymentServer(t)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, authedRequest("POST", "/api/v1/topups", `{"amount":"lima ribu"}`))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("code=%d", rec.Code)
	}
}

func TestGetTopupOfOtherUserIs404(t *testing.T) {
	fake, srv := newPaymentServer(t)
	fake.getErr = httpx.NotFound()
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, authedRequest("GET", "/api/v1/topups/"+uuid.NewString(), ""))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("code=%d", rec.Code)
	}
}

func TestGetTopupRejectsNonUUID(t *testing.T) {
	_, srv := newPaymentServer(t)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, authedRequest("GET", "/api/v1/topups/not-a-uuid", ""))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("code=%d", rec.Code)
	}
}
