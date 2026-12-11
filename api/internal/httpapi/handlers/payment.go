package handlers

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"sumoslop/api/internal/httpapi/middleware"
	"sumoslop/api/internal/httpx"
	"sumoslop/api/internal/payment"
)

// PaymentService is the top-up surface the handlers need.
type PaymentService interface {
	CreateTopup(ctx context.Context, userID uuid.UUID, amount int64) (payment.Topup, error)
	GetTopup(ctx context.Context, userID, id uuid.UUID) (payment.Topup, error)
}

// Payment bundles the top-up endpoints.
type Payment struct {
	svc PaymentService
}

// NewPayment builds the top-up handler set.
func NewPayment(svc PaymentService) *Payment { return &Payment{svc: svc} }

// NewPaymentService is NewPayment under a name that reads better at the call site.
func NewPaymentService(svc PaymentService) *Payment { return NewPayment(svc) }

func topupJSON(t payment.Topup) map[string]any {
	return map[string]any{
		"id":           t.ID,
		"amount":       t.Amount,
		"status":       t.Status,
		"provider":     t.Provider,
		"provider_ref": t.ProviderRef,
		"payment_url":  t.PaymentURL,
		"expires_at":   t.ExpiresAt,
		"created_at":   t.CreatedAt,
		"paid_at":      t.PaidAt,
	}
}

// Create starts a top-up and returns its payment URL.
func (h *Payment) Create(w http.ResponseWriter, r *http.Request) {
	u, ok := middleware.UserFrom(r.Context())
	if !ok {
		httpx.WriteError(w, httpx.Unauthorized())
		return
	}
	var body struct {
		Amount int64 `json:"amount"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		httpx.WriteError(w, httpx.BadRequest("body tidak valid"))
		return
	}
	topup, err := h.svc.CreateTopup(r.Context(), u.ID, body.Amount)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.Created(w, topupJSON(topup))
}

// Get returns one top-up owned by the caller.
func (h *Payment) Get(w http.ResponseWriter, r *http.Request) {
	u, ok := middleware.UserFrom(r.Context())
	if !ok {
		httpx.WriteError(w, httpx.Unauthorized())
		return
	}
	raw := chi.URLParam(r, "id")
	if raw == "" {
		raw = r.PathValue("id")
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		httpx.WriteError(w, httpx.NotFound())
		return
	}
	topup, err := h.svc.GetTopup(r.Context(), u.ID, id)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.OK(w, topupJSON(topup))
}
