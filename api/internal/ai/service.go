package ai

import (
	"context"

	"github.com/google/uuid"

	"sumoslop/api/internal/audit"
	"sumoslop/api/internal/store"
)

// Service implements catalog, key management, billing, and chat orchestration.
type Service struct {
	pool     *store.Pool
	provider Provider
	auditor  *audit.Service
}

// NewService builds the AI domain service.
func NewService(pool *store.Pool, provider Provider, auditor *audit.Service) *Service {
	return &Service{pool: pool, provider: provider, auditor: auditor}
}

// ListActiveModels exposes the active catalog through the service.
func (s *Service) ListActiveModels(ctx context.Context) ([]Model, error) {
	return ListActiveModels(ctx, s.pool)
}

// ListUsage returns the caller's usage rows newest first with the total count.
func (s *Service) ListUsage(ctx context.Context, userID uuid.UUID, page, limit int) ([]Usage, int, error) {
	var total int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM ai_usage WHERE user_id = $1`, userID).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.pool.Query(ctx, `SELECT `+usageColumns+` FROM ai_usage
		WHERE user_id = $1 ORDER BY created_at DESC, id DESC LIMIT $2 OFFSET $3`,
		userID, limit, (page-1)*limit)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := make([]Usage, 0, limit)
	for rows.Next() {
		u, err := scanUsage(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, u)
	}
	return out, total, rows.Err()
}
