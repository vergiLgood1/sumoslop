package ai

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"sumoslop/api/internal/store"
)

const modelColumns = `id, display_name, description, upstream_model, context_window,
	max_output_tokens, input_price_per_1m, output_price_per_1m, supports_vision, is_active, created_at`

func scanModel(row pgx.Row) (Model, error) {
	var m Model
	err := row.Scan(
		&m.ID, &m.DisplayName, &m.Description, &m.UpstreamModel, &m.ContextWindow,
		&m.MaxOutputTokens, &m.InputPricePer1M, &m.OutputPricePer1M, &m.SupportsVision, &m.IsActive, &m.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Model{}, ErrNotFound
	}
	m.Currency = "IDR"
	return m, err
}

// ListActiveModels returns active catalog entries ordered by public id.
func ListActiveModels(ctx context.Context, db store.DBTX) ([]Model, error) {
	rows, err := db.Query(ctx, `SELECT `+modelColumns+` FROM ai_models WHERE is_active ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Model, 0)
	for rows.Next() {
		m, err := scanModel(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// GetActiveModel loads an active model or returns ErrModelNotFound.
func GetActiveModel(ctx context.Context, db store.DBTX, id string) (Model, error) {
	m, err := scanModel(db.QueryRow(ctx,
		`SELECT `+modelColumns+` FROM ai_models WHERE id = $1 AND is_active`, id))
	if errors.Is(err, ErrNotFound) {
		return Model{}, ErrModelNotFound
	}
	return m, err
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

// APIKey columns are kept explicit so raw keys can never be selected.
const apiKeyColumns = `id, user_id, name, key_hint, last_used_at, revoked_at, created_at, updated_at`

func scanAPIKey(row pgx.Row) (APIKey, error) {
	var k APIKey
	err := row.Scan(&k.ID, &k.UserID, &k.Name, &k.KeyHint, &k.LastUsedAt, &k.RevokedAt, &k.CreatedAt, &k.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return APIKey{}, ErrNotFound
	}
	return k, err
}

const usageColumns = `id, user_id, api_key_id, model_id, channel, status, reserved_cost,
	cost, prompt_tokens, completion_tokens, failure_code, idempotency_key, created_at, completed_at`

func scanUsage(row pgx.Row) (Usage, error) {
	var u Usage
	err := row.Scan(
		&u.ID, &u.UserID, &u.APIKeyID, &u.ModelID, &u.Channel, &u.Status, &u.ReservedCost,
		&u.Cost, &u.PromptTokens, &u.CompletionTokens, &u.FailureCode, &u.IdempotencyKey,
		&u.CreatedAt, &u.CompletedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Usage{}, ErrNotFound
	}
	return u, err
}

func uuidPtr(id uuid.UUID) *uuid.UUID { return &id }

func timePtr(t time.Time) *time.Time { return &t }
