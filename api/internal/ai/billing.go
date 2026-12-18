package ai

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"sumoslop/api/internal/store"
)

const (
	// HoldTTL is how long a pending hold stays active without a sweeper pass.
	HoldTTL = 5 * time.Minute
	// UpstreamTimeout bounds the provider call made with the request context.
	UpstreamTimeout = 60 * time.Second
	// SettlementTimeout bounds failure/success persistence after the upstream call.
	SettlementTimeout = 10 * time.Second
)

// ErrUsageNotPending reports a settlement attempt on an already closed usage row.
var ErrUsageNotPending = errors.New("usage not pending")

// ReserveInput carries the hold request created before an upstream call.
type ReserveInput struct {
	UserID         uuid.UUID
	APIKeyID       *uuid.UUID
	ModelID        string
	Channel        string
	ReservedCost   int64
	IdempotencyKey *string
}

// AvailableBalance returns balance minus active pending holds.
func (s *Service) AvailableBalance(ctx context.Context, userID uuid.UUID) (int64, string, error) {
	return store.GetAvailableBalance(ctx, s.pool, userID)
}

func lockWallet(ctx context.Context, tx pgx.Tx, userID uuid.UUID) (int64, error) {
	var balance int64
	err := tx.QueryRow(ctx, `SELECT balance FROM wallets WHERE user_id = $1 FOR UPDATE`, userID).Scan(&balance)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrNotFound
	}
	return balance, err
}

func expireOldHolds(ctx context.Context, tx pgx.Tx, userID uuid.UUID) error {
	_, err := tx.Exec(ctx, `UPDATE ai_usage
		SET status = 'failed', failure_code = 'hold_expired', completed_at = now()
		WHERE user_id = $1 AND status = 'pending'
		  AND created_at <= now() - interval '5 minutes'`, userID)
	return err
}

func activeHoldTotal(ctx context.Context, tx pgx.Tx, userID uuid.UUID, exclude *uuid.UUID) (int64, error) {
	var total int64
	var err error
	if exclude == nil {
		err = tx.QueryRow(ctx, `SELECT COALESCE(sum(reserved_cost), 0) FROM ai_usage
			WHERE user_id = $1 AND status = 'pending'`, userID).Scan(&total)
	} else {
		err = tx.QueryRow(ctx, `SELECT COALESCE(sum(reserved_cost), 0) FROM ai_usage
			WHERE user_id = $1 AND status = 'pending' AND id <> $2`, userID, *exclude).Scan(&total)
	}
	return total, err
}

// Reserve locks the wallet, expires stale holds, checks available balance, and inserts
// one pending usage row. Insufficient balance creates no row.
func (s *Service) Reserve(ctx context.Context, in ReserveInput) (Usage, error) {
	if in.Channel != ChannelAPI && in.Channel != ChannelPlayground {
		return Usage{}, validation(CodeInvalidRequest, "channel", "channel tidak valid")
	}
	var out Usage
	err := s.pool.InTx(ctx, func(tx pgx.Tx) error {
		balance, err := lockWallet(ctx, tx, in.UserID)
		if err != nil {
			return err
		}
		if err := expireOldHolds(ctx, tx, in.UserID); err != nil {
			return err
		}
		holds, err := activeHoldTotal(ctx, tx, in.UserID, nil)
		if err != nil {
			return err
		}
		if balance-holds < in.ReservedCost {
			return ErrInsufficientBalance
		}
		var idem *string
		if in.IdempotencyKey != nil && *in.IdempotencyKey != "" {
			idem = in.IdempotencyKey
		}
		row := tx.QueryRow(ctx, `INSERT INTO ai_usage
			(user_id, api_key_id, model_id, channel, status, reserved_cost, idempotency_key)
			VALUES ($1, $2, $3, $4, 'pending', $5, $6)
			RETURNING `+usageColumns,
			in.UserID, in.APIKeyID, in.ModelID, in.Channel, in.ReservedCost, idem)
		out, err = scanUsage(row)
		if err != nil {
			if isUniqueViolation(err) {
				return ErrIdempotencyReused
			}
			return err
		}
		if in.Channel == ChannelAPI && in.APIKeyID != nil {
			if _, err := tx.Exec(ctx, `UPDATE ai_api_keys SET last_used_at = now()
				WHERE id = $1 AND user_id = $2`, *in.APIKeyID, in.UserID); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return Usage{}, err
	}
	return out, nil
}

func loadModelByID(ctx context.Context, tx pgx.Tx, id string) (Model, error) {
	m, err := scanModel(tx.QueryRow(ctx, `SELECT `+modelColumns+` FROM ai_models WHERE id = $1`, id))
	if errors.Is(err, ErrNotFound) {
		return Model{}, ErrModelNotFound
	}
	return m, err
}

// Settle debits the final cost once, writes a usage ledger entry when cost > 0, and
// closes the hold. Invalid token counts close the row as failed without a debit.
func (s *Service) Settle(ctx context.Context, userID, usageID uuid.UUID, promptTokens, completionTokens int, maxTokens *int) (Usage, error) {
	var out Usage
	var closedErr error
	err := s.pool.InTx(ctx, func(tx pgx.Tx) error {
		balance, err := lockWallet(ctx, tx, userID)
		if err != nil {
			return err
		}
		if err := expireOldHolds(ctx, tx, userID); err != nil {
			return err
		}
		row := tx.QueryRow(ctx, `SELECT `+usageColumns+` FROM ai_usage
			WHERE id = $1 AND user_id = $2 FOR UPDATE`, usageID, userID)
		usage, err := scanUsage(row)
		if err != nil {
			return err
		}
		if usage.Status != StatusPending {
			return ErrUsageNotPending
		}
		model, err := loadModelByID(ctx, tx, usage.ModelID)
		if err != nil {
			return err
		}
		outputUpper := model.MaxOutputTokens
		if maxTokens != nil {
			outputUpper = *maxTokens
		}
		if promptTokens < 0 || completionTokens < 0 ||
			promptTokens > model.ContextWindow || completionTokens > outputUpper {
			closedErr = ErrInvalidUsage
			_, err := tx.Exec(ctx, `UPDATE ai_usage
				SET status = 'failed', cost = 0, prompt_tokens = 0, completion_tokens = 0,
				    failure_code = 'invalid_usage', completed_at = now()
				WHERE id = $1`, usage.ID)
			return err
		}
		cost := UsageCost(model, promptTokens, completionTokens)
		otherHolds, err := activeHoldTotal(ctx, tx, userID, &usage.ID)
		if err != nil {
			return err
		}
		if balance-otherHolds < cost {
			closedErr = ErrInsufficientBalance
			_, err := tx.Exec(ctx, `UPDATE ai_usage
				SET status = 'failed', cost = 0, prompt_tokens = 0, completion_tokens = 0,
				    failure_code = 'insufficient_balance', completed_at = now()
				WHERE id = $1`, usage.ID)
			return err
		}
		updated, err := scanUsage(tx.QueryRow(ctx, `UPDATE ai_usage
			SET status = 'succeeded', cost = $2, prompt_tokens = $3, completion_tokens = $4,
			    completed_at = now()
			WHERE id = $1 RETURNING `+usageColumns, usage.ID, cost, promptTokens, completionTokens))
		if err != nil {
			return err
		}
		if cost > 0 {
			refType := "ai_usage"
			refID := usage.ID.String()
			if err := store.CreditWallet(ctx, tx, userID, -cost, "usage", &refType, &refID); err != nil {
				if errors.Is(err, store.ErrInsufficientBalance) {
					return ErrInsufficientBalance
				}
				return err
			}
		}
		out = updated
		return nil
	})
	if err != nil {
		return Usage{}, err
	}
	if closedErr != nil {
		return Usage{}, closedErr
	}
	return out, nil
}

// Fail closes a pending hold with no charge. It is a no-op for already closed rows.
func (s *Service) Fail(ctx context.Context, userID, usageID uuid.UUID, code string) error {
	return s.pool.InTx(ctx, func(tx pgx.Tx) error {
		if _, err := lockWallet(ctx, tx, userID); err != nil {
			return err
		}
		var status string
		err := tx.QueryRow(ctx, `SELECT status FROM ai_usage
			WHERE id = $1 AND user_id = $2 FOR UPDATE`, usageID, userID).Scan(&status)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if status != StatusPending {
			return nil
		}
		_, err = tx.Exec(ctx, `UPDATE ai_usage
			SET status = 'failed', cost = 0, prompt_tokens = 0, completion_tokens = 0,
			    failure_code = $2, completed_at = now()
			WHERE id = $1`, usageID, code)
		return err
	})
}
