package ai

import (
	"context"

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
