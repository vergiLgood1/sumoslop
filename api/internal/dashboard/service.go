package dashboard

import (
	"context"

	"github.com/google/uuid"

	"sumoslop/api/internal/store"
)

// Summary is the overview aggregate returned to the UI.
type Summary struct {
	Balance               int64
	TopupsThisMonth       int64
	TransactionsThisMonth int64
	Products              int64
}

// Service computes the overview aggregate.
type Service struct {
	pool *store.Pool
}

// NewService builds the dashboard service.
func NewService(pool *store.Pool) *Service { return &Service{pool: pool} }

// Summary reads all overview counters for one user.
func (s *Service) Summary(ctx context.Context, userID uuid.UUID) (Summary, error) {
	row, err := store.DashboardSummary(ctx, s.pool, userID)
	if err != nil {
		return Summary{}, err
	}
	return Summary{
		Balance: row.Balance, TopupsThisMonth: row.TopupsThisMonth,
		TransactionsThisMonth: row.TransactionsThisMonth, Products: row.Products,
	}, nil
}
