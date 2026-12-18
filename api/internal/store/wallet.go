package store

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// GetBalance returns the wallet balance and currency for a user.
func GetBalance(ctx context.Context, db DBTX, userID uuid.UUID) (int64, string, error) {
	var amount int64
	var currency string
	err := db.QueryRow(ctx, `SELECT balance, currency FROM wallets WHERE user_id = $1`, userID).Scan(&amount, &currency)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, "", ErrNotFound
	}
	return amount, currency, err
}

// CreditWallet applies a signed amount to the wallet and appends a ledger entry.
// It locks the wallet row so concurrent credits cannot interleave.
func CreditWallet(ctx context.Context, tx pgx.Tx, userID uuid.UUID, amount int64, kind string, refType, refID *string) error {
	var balance int64
	if err := tx.QueryRow(ctx, `SELECT balance FROM wallets WHERE user_id = $1 FOR UPDATE`, userID).Scan(&balance); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}

	next := balance + amount
	if next < 0 {
		return ErrInsufficientBalance
	}

	if _, err := tx.Exec(ctx, `UPDATE wallets SET balance = $2, updated_at = now() WHERE user_id = $1`, userID, next); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `INSERT INTO ledger_entries (user_id, amount, kind, ref_type, ref_id)
		VALUES ($1, $2, $3, $4, NULLIF($5,'')::uuid)`, userID, amount, kind, refType, refID)
	return err
}

// GetAvailableBalance returns balance minus active pending AI holds.
func GetAvailableBalance(ctx context.Context, db DBTX, userID uuid.UUID) (int64, string, error) {
	var amount int64
	var currency string
	err := db.QueryRow(ctx, `
		SELECT w.balance - COALESCE((
			SELECT sum(u.reserved_cost) FROM ai_usage u
			WHERE u.user_id = w.user_id AND u.status = 'pending'
			  AND u.created_at > now() - interval '5 minutes'
		), 0), w.currency
		FROM wallets w WHERE w.user_id = $1`, userID).Scan(&amount, &currency)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, "", ErrNotFound
	}
	return amount, currency, err
}

// ErrInsufficientBalance reports a debit that would push the wallet below zero.
var ErrInsufficientBalance = errors.New("insufficient balance")
