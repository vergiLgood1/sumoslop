package handlers

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"time"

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
	sig      payment.Signature
	now      func() time.Time
}

// NewWebhook builds the webhook handler.
func NewWebhook(svc WebhookService, provider payment.Provider, sig payment.Signature) *Webhook {
	return &Webhook{svc: svc, provider: provider, sig: sig, now: time.Now}
}

// Payments handles POST /api/v1/webhooks/payments.
func (h *Webhook) Payments(w http.ResponseWriter, r *http.Request) {
	raw, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		httpx.WriteError(w, httpx.BadRequest("body tidak valid"))
		return
	}

	if err := h.sig.Verify(r.Header.Get("X-Sumoslop-Signature"), raw, h.now()); err != nil {
		if errors.Is(err, payment.ErrBadSignature) {
			httpx.Fail(w, http.StatusUnauthorized, "signature tidak valid", nil)
			return
		}
		httpx.WriteError(w, err)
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
		slog.Error("webhook rejected", "event_id", ev.ID, "err", err)
		httpx.Fail(w, http.StatusInternalServerError, "webhook gagal diproses", nil)
		return
	}
	httpx.OK(w, map[string]bool{"replayed": replayed})
}
