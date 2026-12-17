//go:build integration

package payment_test

import (
	"context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"sumoslop/api/internal/httpapi/handlers"
	"sumoslop/api/internal/payment"
	"sumoslop/api/internal/wallet"
)

func TestSumopodTopupEndToEnd(t *testing.T) {
	pool, _, _, userID := newPaymentFixture(t)
	ctx := context.Background()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Api-Key") != "key" {
			t.Errorf("api key = %q", r.Header.Get("X-Api-Key"))
		}
		_, _ = w.Write([]byte(`{"payment_link_url":"https://pay.example/x"}`))
	}))
	defer srv.Close()

	secret := "e2e-secret"
	provider := payment.NewSumopod(payment.SumopodConfig{
		APIKey: "key", BaseURL: srv.URL,
		WebhookSecret: "whsec_" + base64.StdEncoding.EncodeToString([]byte(secret)),
	})
	svc := payment.NewService(pool, provider, "sumopod")

	topup, err := svc.CreateTopup(ctx, userID, 50000)
	if err != nil {
		t.Fatal(err)
	}
	if topup.PaymentURL != "https://pay.example/x" || topup.ProviderRef != topup.ID.String() {
		t.Fatalf("topup = %+v", topup)
	}

	h := handlers.NewWebhook(svc, provider)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/webhooks/payments", h.Payments)

	body := `{"payment_id":"p1","order_id":"` + topup.ID.String() + `","amount":50000,"status":"completed"}`
	send := func() *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/webhooks/payments", strings.NewReader(body))
		for k, values := range svixHeaders(secret, body, time.Now()) {
			req.Header[k] = values
		}
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec
	}

	rec := send()
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"replayed":false`) {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body)
	}

	walletSvc := wallet.NewService(pool)
	bal, err := walletSvc.Balance(ctx, userID)
	if err != nil {
		t.Fatal(err)
	}
	if bal.Amount != 50000 {
		t.Fatalf("balance = %d", bal.Amount)
	}

	rec = send()
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"replayed":true`) {
		t.Fatalf("replay code=%d body=%s", rec.Code, rec.Body)
	}
	bal, err = walletSvc.Balance(ctx, userID)
	if err != nil {
		t.Fatal(err)
	}
	if bal.Amount != 50000 {
		t.Fatalf("replay balance = %d", bal.Amount)
	}
}
