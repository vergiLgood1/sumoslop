package payment

import (
	"context"
	"errors"
	"log/slog"

	"github.com/jackc/pgx/v5"

	"sumoslop/api/internal/httpx"
	"sumoslop/api/internal/store"
)

// HandleWebhook applies a provider event exactly once. It returns replayed=true when the
// event id was already recorded, so the caller can answer 200 without touching money.
//
// Everything runs in one transaction: the event insert and the wallet credit commit
// together, so a crash can never leave a credited balance without a recorded event.
func (s *Service) HandleWebhook(ctx context.Context, ev Event) (bool, error) {
	if ev.ID == "" {
		return false, httpx.BadRequest("event_id wajib diisi")
	}

	var replayed bool
	var outcomeErr error
	var paidTopupID string
	var paidAmount int64

	err := s.pool.InTx(ctx, func(tx pgx.Tx) error {
		payload := ev.Raw
		if len(payload) == 0 {
			payload = []byte(`{}`)
		}
		eventRowID, inserted, err := store.InsertPaymentEvent(ctx, tx, s.name, ev.ID, payload)
		if err != nil {
			return err
		}
		if !inserted {
			replayed = true
			return nil
		}

		topup, err := store.GetTopupByRefForUpdate(ctx, tx, ev.ProviderRef)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return httpx.NotFound()
			}
			return err
		}

		if topup.Status == "paid" || (topup.Status != "pending" && ev.Status != "paid") {
			return store.MarkPaymentEventProcessed(ctx, tx, eventRowID)
		}

		switch ev.Status {
		case "paid":
			if ev.Amount != topup.Amount {
				if err := store.MarkTopupFailed(ctx, tx, topup.ID); err != nil {
					return err
				}
				if err := store.InsertAudit(ctx, tx, store.AuditEntry{
					ActorID: &topup.UserID,
					Action:  "payment.webhook_rejected",
					Target:  topup.ID.String(),
					Meta: map[string]any{
						"event_id": ev.ID, "expected": topup.Amount, "received": ev.Amount,
					},
				}); err != nil {
					return err
				}
				if err := store.MarkPaymentEventProcessed(ctx, tx, eventRowID); err != nil {
					return err
				}
				outcomeErr = httpx.Conflict("nominal pembayaran tidak sesuai")
				return nil
			}

			paidAt := s.now().UTC()
			if err := store.MarkTopupPaid(ctx, tx, topup.ID, paidAt); err != nil {
				return err
			}
			if err := store.CreditWallet(ctx, tx, topup.UserID, topup.Amount, "topup", strPtr("topup"), strPtr(topup.ID.String())); err != nil {
				return err
			}
			if err := store.InsertAudit(ctx, tx, store.AuditEntry{
				ActorID: &topup.UserID,
				Action:  "payment.webhook_received",
				Target:  topup.ID.String(),
				Meta:    map[string]any{"event_id": ev.ID, "amount": topup.Amount},
			}); err != nil {
				return err
			}
			if err := store.MarkPaymentEventProcessed(ctx, tx, eventRowID); err != nil {
				return err
			}

			paidTopupID = topup.ID.String()
			paidAmount = topup.Amount
			return nil

		case "failed", "expired":
			if ev.Status == "failed" {
				if err := store.MarkTopupFailed(ctx, tx, topup.ID); err != nil {
					return err
				}
			} else {
				if err := store.MarkTopupExpired(ctx, tx, topup.ID); err != nil {
					return err
				}
			}
			if err := store.InsertAudit(ctx, tx, store.AuditEntry{
				ActorID: &topup.UserID,
				Action:  "payment.webhook_received",
				Target:  topup.ID.String(),
				Meta:    map[string]any{"event_id": ev.ID, "status": ev.Status},
			}); err != nil {
				return err
			}
			return store.MarkPaymentEventProcessed(ctx, tx, eventRowID)

		default:
			return httpx.BadRequest("status pembayaran tidak dikenal")
		}
	})
	if err != nil {
		return false, err
	}
	if outcomeErr != nil {
		return false, outcomeErr
	}
	if paidTopupID != "" {
		slog.Info("topup paid", "topup_id", paidTopupID, "amount", paidAmount)
	}
	return replayed, nil
}

func strPtr(s string) *string { return &s }
