package handlers

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"sumoslop/api/internal/dashboard"
	"sumoslop/api/internal/httpapi/middleware"
	"sumoslop/api/internal/httpx"
)

// DashboardService is the overview surface the handlers need.
type DashboardService interface {
	Summary(ctx context.Context, userID uuid.UUID) (dashboard.Summary, error)
}

// Dashboard serves the overview aggregate.
type Dashboard struct {
	svc DashboardService
}

// NewDashboard builds the dashboard handler.
func NewDashboard(svc DashboardService) *Dashboard { return &Dashboard{svc: svc} }

// Summary returns the overview counters for the caller.
func (h *Dashboard) Summary(w http.ResponseWriter, r *http.Request) {
	u, ok := middleware.UserFrom(r.Context())
	if !ok {
		httpx.WriteError(w, httpx.Unauthorized())
		return
	}
	s, err := h.svc.Summary(r.Context(), u.ID)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.OK(w, map[string]any{
		"balance":                 s.Balance,
		"topups_this_month":       s.TopupsThisMonth,
		"transactions_this_month": s.TransactionsThisMonth,
		"products":                s.Products,
	})
}
