package store

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// TopupRow is a stored top-up row.
type TopupRow struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	Amount      int64
	Status      string
	Provider    string
	ProviderRef *string
	PaymentURL  *string
	ExpiresAt   time.Time
	CreatedAt   time.Time
	PaidAt      *time.Time
}

const topupColumns = `id, user_id, amount, status, provider, provider_ref, payment_url, expires_at, created_at, paid_at`

func scanTopup(row pgx.Row) (TopupRow, error) {
	var t TopupRow
	err := row.Scan(&t.ID, &t.UserID, &t.Amount, &t.Status, &t.Provider, &t.ProviderRef, &t.PaymentURL,
		&t.ExpiresAt, &t.CreatedAt, &t.PaidAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return TopupRow{}, ErrNotFound
	}
	return t, err
}

// InsertTopup writes a pending top-up.
func InsertTopup(ctx context.Context, db DBTX, userID uuid.UUID, amount int64, provider string, expiresAt time.Time) (uuid.UUID, error) {
	var id uuid.UUID
	err := db.QueryRow(ctx, `INSERT INTO topups (user_id, amount, provider, expires_at)
		VALUES ($1, $2, $3, $4) RETURNING id`, userID, amount, provider, expiresAt).Scan(&id)
	return id, err
}

// AttachProviderRef stores the reference and payment URL returned by the provider.
func AttachProviderRef(ctx context.Context, db DBTX, id uuid.UUID, ref, paymentURL string) error {
	_, err := db.Exec(ctx, `UPDATE topups SET provider_ref = $2, payment_url = $3 WHERE id = $1`, id, ref, paymentURL)
	return err
}

// GetTopupByID returns a top-up owned by the user.
func GetTopupByID(ctx context.Context, db DBTX, userID, id uuid.UUID) (TopupRow, error) {
	return scanTopup(db.QueryRow(ctx, `SELECT `+topupColumns+` FROM topups WHERE id = $1 AND user_id = $2`, id, userID))
}

// GetTopupByRefForUpdate locks a pending top-up by provider reference for webhook handling.
func GetTopupByRefForUpdate(ctx context.Context, tx pgx.Tx, ref string) (TopupRow, error) {
	return scanTopup(tx.QueryRow(ctx, `SELECT `+topupColumns+` FROM topups WHERE provider_ref = $1 FOR UPDATE`, ref))
}

// MarkTopupPaid flips a top-up to paid and stamps the payment time.
func MarkTopupPaid(ctx context.Context, db DBTX, id uuid.UUID, paidAt time.Time) error {
	_, err := db.Exec(ctx, `UPDATE topups SET status = 'paid', paid_at = $2 WHERE id = $1`, id, paidAt)
	return err
}

// MarkTopupFailed flips a top-up to failed.
func MarkTopupFailed(ctx context.Context, db DBTX, id uuid.UUID) error {
	_, err := db.Exec(ctx, `UPDATE topups SET status = 'failed' WHERE id = $1`, id)
	return err
}

// MarkTopupExpired flips a top-up to expired.
func MarkTopupExpired(ctx context.Context, db DBTX, id uuid.UUID) error {
	_, err := db.Exec(ctx, `UPDATE topups SET status = 'expired' WHERE id = $1`, id)
	return err
}

// GetTopupByRef returns a top-up by provider reference without locking.
func GetTopupByRef(ctx context.Context, db DBTX, ref string) (TopupRow, error) {
	return scanTopup(db.QueryRow(ctx, `SELECT `+topupColumns+` FROM topups WHERE provider_ref = $1`, ref))
}
