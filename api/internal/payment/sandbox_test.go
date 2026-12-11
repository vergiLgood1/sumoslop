package payment_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"sumoslop/api/internal/payment"
)

func TestSandboxPaymentURLContainsRef(t *testing.T) {
	p := payment.NewSandbox("http://localhost:8080/sandbox", payment.Signature{Secret: "s"})
	res, err := p.CreateTopup(context.Background(), payment.CreateTopupInput{
		TopupID: uuid.New(), Amount: 50000, Currency: "IDR", ExpiresAt: time.Now().Add(30 * time.Minute),
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(res.ProviderRef, "sbx_") {
		t.Fatalf("ref=%s", res.ProviderRef)
	}
	if !strings.Contains(res.PaymentURL, res.ProviderRef) {
		t.Fatalf("url=%s ref=%s", res.PaymentURL, res.ProviderRef)
	}
	if p.Name() != "sandbox" {
		t.Fatalf("name=%s", p.Name())
	}
}

func TestSandboxParseWebhookReadsEvent(t *testing.T) {
	p := payment.NewSandbox("http://localhost:8080/sandbox", payment.Signature{Secret: "s"})
	body := `{"event_id":"evt_1","provider_ref":"sbx_1","amount":50000,"status":"paid","occurred_at":"2026-01-01T00:00:00Z"}`
	req, _ := newJSONRequest(body)
	ev, err := p.ParseWebhook(req)
	if err != nil {
		t.Fatal(err)
	}
	if ev.ID != "evt_1" || ev.ProviderRef != "sbx_1" || ev.Amount != 50000 || ev.Status != "paid" {
		t.Fatalf("event=%+v", ev)
	}
	if len(ev.Raw) == 0 {
		t.Fatal("raw body not captured")
	}
	if !ev.OccurredAt.Equal(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("occurred_at=%s", ev.OccurredAt)
	}
}
