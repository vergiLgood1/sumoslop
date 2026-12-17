package payment

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Sandbox is a local provider that mimics the shape of a hosted payment page.
type Sandbox struct {
	baseURL string
	sig     Signature
}

// NewSandbox builds the local provider.
func NewSandbox(baseURL string, sig Signature) *Sandbox {
	return &Sandbox{baseURL: strings.TrimRight(baseURL, "/"), sig: sig}
}

// Name identifies the provider in storage.
func (s *Sandbox) Name() string { return "sandbox" }

// CreateTopup issues a local reference and a payment page URL.
func (s *Sandbox) CreateTopup(ctx context.Context, in CreateTopupInput) (TopupResult, error) {
	ref := "sbx_" + uuid.NewString()
	return TopupResult{ProviderRef: ref, PaymentURL: s.PaymentURL(ref)}, nil
}

// PaymentURL rebuilds the sandbox payment page URL for a stored reference.
func (s *Sandbox) PaymentURL(providerRef string) string {
	return s.baseURL + "/pay/" + providerRef
}

type sandboxEventPayload struct {
	EventID     string    `json:"event_id"`
	ProviderRef string    `json:"provider_ref"`
	Amount      int64     `json:"amount"`
	Status      string    `json:"status"`
	OccurredAt  time.Time `json:"occurred_at"`
}

// VerifyWebhook checks the sandbox HMAC signature header.
func (s *Sandbox) VerifyWebhook(r *http.Request, body []byte) error {
	return s.sig.Verify(r.Header.Get("X-Sumoslop-Signature"), body, time.Now())
}

// ParseWebhook decodes a sandbox callback into a normalised event.
func (s *Sandbox) ParseWebhook(r *http.Request) (Event, error) {
	raw, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		return Event{}, fmt.Errorf("read body: %w", err)
	}
	var payload sandboxEventPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return Event{}, fmt.Errorf("decode event: %w", err)
	}
	occurred := payload.OccurredAt
	if occurred.IsZero() {
		occurred = time.Now().UTC()
	}
	return Event{
		ID: payload.EventID, ProviderRef: payload.ProviderRef,
		Amount: payload.Amount, Status: payload.Status,
		OccurredAt: occurred, Raw: raw,
	}, nil
}
