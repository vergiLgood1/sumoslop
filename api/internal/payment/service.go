package payment

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"sumoslop/api/internal/httpx"
	"sumoslop/api/internal/store"
)

const (
	minTopupAmount = 10_000
	maxTopupAmount = 100_000_000
	topupTTL       = 30 * time.Minute
)

// Service owns the top-up lifecycle.
type Service struct {
	pool     *store.Pool
	provider Provider
	name     string
	now      func() time.Time
}

// NewService wires the service to storage and one provider.
func NewService(pool *store.Pool, provider Provider, name string) *Service {
	return &Service{pool: pool, provider: provider, name: name, now: time.Now}
}

// CreateTopup validates the amount, persists a pending row, then asks the provider for a
// reference. The whole operation is one transaction, so a provider failure leaves no row.
func (s *Service) CreateTopup(ctx context.Context, userID uuid.UUID, amount int64) (Topup, error) {
	if amount < minTopupAmount || amount > maxTopupAmount {
		return Topup{}, httpx.Validation(map[string]string{
			"amount": "nominal minimal 10000 dan maksimal 100000000",
		})
	}

	expires := s.now().UTC().Add(topupTTL)
	var out Topup
	err := s.pool.InTx(ctx, func(tx pgx.Tx) error {
		id, err := store.InsertTopup(ctx, tx, userID, amount, s.name, expires)
		if err != nil {
			return err
		}

		res, err := s.provider.CreateTopup(ctx, CreateTopupInput{
			TopupID: id, UserID: userID, Amount: amount,
			Currency: "IDR", ExpiresAt: expires,
		})
		if err != nil {
			return err
		}
		if err := store.AttachProviderRef(ctx, tx, id, res.ProviderRef, res.PaymentURL); err != nil {
			return err
		}

		out = Topup{
			ID: id, Amount: amount, Status: "pending", Provider: s.name,
			ProviderRef: res.ProviderRef, PaymentURL: res.PaymentURL,
			ExpiresAt: expires, CreatedAt: s.now().UTC(),
		}
		return nil
	})
	if err != nil {
		return Topup{}, err
	}
	return out, nil
}

// GetTopup returns one top-up owned by the caller.
func (s *Service) GetTopup(ctx context.Context, userID, id uuid.UUID) (Topup, error) {
	row, err := store.GetTopupByID(ctx, s.pool, userID, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return Topup{}, httpx.NotFound()
		}
		return Topup{}, err
	}
	return s.toTopup(row), nil
}

func (s *Service) toTopup(row store.TopupRow) Topup {
	ref := ""
	if row.ProviderRef != nil {
		ref = *row.ProviderRef
	}
	url := ""
	if row.PaymentURL != nil && *row.PaymentURL != "" {
		url = *row.PaymentURL
	} else if builder, ok := s.provider.(URLBuilder); ok && ref != "" {
		url = builder.PaymentURL(ref)
	}
	return Topup{
		ID: row.ID, Amount: row.Amount, Status: row.Status, Provider: row.Provider,
		ProviderRef: ref, PaymentURL: url, ExpiresAt: row.ExpiresAt,
		CreatedAt: row.CreatedAt, PaidAt: row.PaidAt,
	}
}
