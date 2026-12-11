package audit

import (
	"context"
	"log/slog"

	"sumoslop/api/internal/store"
)

// Service appends audit entries. Failures are logged, never propagated, because losing an
// audit line must not roll back the action it describes.
type Service struct {
	pool *store.Pool
}

// NewService builds the audit service.
func NewService(pool *store.Pool) *Service { return &Service{pool: pool} }

// Log writes one entry.
func (s *Service) Log(ctx context.Context, e Entry) {
	if s == nil || s.pool == nil {
		return
	}
	err := store.InsertAudit(ctx, s.pool, store.AuditEntry{
		ActorID: e.ActorID, Action: e.Action, Target: e.Target, Meta: e.Meta, IP: e.IP,
	})
	if err != nil {
		slog.Error("audit write failed", "action", e.Action, "err", err)
	}
}
