package wallet

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"sumoslop/api/internal/httpx"
	"sumoslop/api/internal/store"
)

// Service reads wallet state. Money mutations live in the payment service, because they
// must be transactionally bound to a top-up or a webhook.
type Service struct {
	pool *store.Pool
}

// NewService builds the wallet service.
func NewService(pool *store.Pool) *Service { return &Service{pool: pool} }

// Balance returns the available balance for a user, excluding active AI holds.
func (s *Service) Balance(ctx context.Context, userID uuid.UUID) (Balance, error) {
	amount, currency, err := store.GetAvailableBalance(ctx, s.pool, userID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return Balance{}, httpx.NotFound()
		}
		return Balance{}, err
	}
	return Balance{Amount: amount, Currency: currency}, nil
}

// Transactions returns a page of ledger entries.
func (s *Service) Transactions(ctx context.Context, userID uuid.UUID, p ListParams) (Page, error) {
	if p.Page < 1 {
		p.Page = 1
	}
	if p.Limit < 1 {
		p.Limit = 10
	}

	rows, total, err := store.ListLedger(ctx, s.pool, store.ListLedgerParams{
		UserID: userID, Page: p.Page, Limit: p.Limit, Kind: p.Kind,
	})
	if err != nil {
		return Page{}, err
	}

	items := make([]Transaction, 0, len(rows))
	for _, r := range rows {
		items = append(items, Transaction{
			ID: r.ID, Amount: r.Amount, Kind: r.Kind,
			RefType: r.RefType, RefID: r.RefID, CreatedAt: r.CreatedAt,
		})
	}
	return Page{Items: items, Total: total}, nil
}
