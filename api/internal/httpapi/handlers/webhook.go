package handlers

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"sumoslop/api/internal/httpx"
	"sumoslop/api/internal/payment"
)

// WebhookService applies a verified provider event.
type WebhookService interface {
	HandleWebhook(ctx context.Context, ev payment.Event) (bool, error)
}

// Webhook verifies and applies payment callbacks.
type Webhook struct {
	svc      WebhookService
	provider payment.Provider
}

// NewWebhook builds the webhook handler.
func NewWebhook(svc WebhookService, provider payment.Provider) *Webhook {
	return &Webhook{svc: svc, provider: provider}
}

// Payments handles POST /api/v1/webhooks/payments.
func (h *Webhook) Payments(w http.ResponseWriter, r *http.Request) {
	raw, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		httpx.WriteError(w, httpx.BadRequest("body tidak valid"))
		return
	}

	if err := h.provider.VerifyWebhook(r, raw); err != nil {
		if errors.Is(err, payment.ErrBadSignature) {
			httpx.Fail(w, http.StatusUnauthorized, "signature tidak valid", nil)
			return
		}
		httpx.WriteError(w, httpx.BadRequest("signature tidak valid"))
		return
	}

	r.Body = io.NopCloser(bytes.NewReader(raw))
	ev, err := h.provider.ParseWebhook(r)
	if err != nil {
		httpx.WriteError(w, httpx.BadRequest("event tidak valid"))
		return
	}

	replayed, err := h.svc.HandleWebhook(r.Context(), ev)
	if err != nil {
		var apiErr *httpx.Error
		if errors.As(err, &apiErr) {
			httpx.WriteError(w, err)
			return
		}
		slog.Error("webhook rejected", "event_id", ev.ID, "err", err)
		httpx.Fail(w, http.StatusInternalServerError, "webhook gagal diproses", nil)
		return
	}
	httpx.OK(w, map[string]bool{"replayed": replayed})
}
