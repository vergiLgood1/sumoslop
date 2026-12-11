package store

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// InsertPaymentEvent records a provider event once. inserted is false on replay.
func InsertPaymentEvent(ctx context.Context, tx pgx.Tx, provider, eventID string, payload []byte) (id int64, inserted bool, err error) {
	err = tx.QueryRow(ctx, `INSERT INTO payment_events (provider, event_id, payload)
		VALUES ($1, $2, $3) ON CONFLICT (provider, event_id) DO NOTHING RETURNING id`,
		provider, eventID, payload).Scan(&id)
	if err == pgx.ErrNoRows {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return id, true, nil
}

// MarkPaymentEventProcessed stamps the event as handled.
func MarkPaymentEventProcessed(ctx context.Context, tx pgx.Tx, id int64) error {
	_, err := tx.Exec(ctx, `UPDATE payment_events SET processed_at = now() WHERE id = $1`, id)
	return err
}
