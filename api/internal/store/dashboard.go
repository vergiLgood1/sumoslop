package store

import (
	"context"

	"github.com/google/uuid"
)

// DashboardRow aggregates the numbers shown on the overview page.
type DashboardRow struct {
	Balance               int64
	TopupsThisMonth       int64
	TransactionsThisMonth int64
	Products              int64
}

// DashboardSummary reads the overview aggregate in one round trip.
func DashboardSummary(ctx context.Context, db DBTX, userID uuid.UUID) (DashboardRow, error) {
	var out DashboardRow
	err := db.QueryRow(ctx, `
		SELECT
			COALESCE((SELECT balance FROM wallets WHERE user_id = $1), 0),
			COALESCE((SELECT sum(amount) FROM topups
				WHERE user_id = $1 AND status = 'paid'
				  AND created_at >= date_trunc('month', now())), 0),
			COALESCE((SELECT count(*) FROM ledger_entries
				WHERE user_id = $1
				  AND created_at >= date_trunc('month', now())), 0),
			COALESCE((SELECT count(*) FROM products), 0)
	`, userID).Scan(&out.Balance, &out.TopupsThisMonth, &out.TransactionsThisMonth, &out.Products)
	return out, err
}
