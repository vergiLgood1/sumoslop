package payment

import (
	"context"
	"net/http"
	"time"

	"github.com/google/uuid"
)

// CreateTopupInput carries everything a provider needs to start a payment.
type CreateTopupInput struct {
	TopupID   uuid.UUID
	UserID    uuid.UUID
	Amount    int64
	Currency  string
	ExpiresAt time.Time
}

// TopupResult is what a provider returns after creating a payment.
type TopupResult struct {
	ProviderRef string
	PaymentURL  string
}

// Event is a normalised provider callback.
type Event struct {
	ID          string
	ProviderRef string
	Amount      int64
	Status      string
	OccurredAt  time.Time
	Raw         []byte
}

// Provider is the seam between the domain and a payment gateway.
type Provider interface {
	CreateTopup(ctx context.Context, in CreateTopupInput) (TopupResult, error)
	VerifyWebhook(r *http.Request, body []byte) error
	ParseWebhook(r *http.Request) (Event, error)
	Name() string
}

// URLBuilder lets a provider rebuild a payment URL from a stored reference, so the URL
// never has to be persisted and cannot drift from the provider's own routing.
type URLBuilder interface {
	PaymentURL(providerRef string) string
}
