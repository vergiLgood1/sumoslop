package payment

import (
	"time"

	"github.com/google/uuid"
)

// Topup is a wallet top-up attempt.
type Topup struct {
	ID          uuid.UUID
	Amount      int64
	Status      string
	Provider    string
	ProviderRef string
	PaymentURL  string
	ExpiresAt   time.Time
	CreatedAt   time.Time
	PaidAt      *time.Time
}
