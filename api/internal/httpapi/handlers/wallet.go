package handlers

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"sumoslop/api/internal/httpapi/middleware"
	"sumoslop/api/internal/httpx"
	"sumoslop/api/internal/wallet"
)

// WalletService is the wallet surface the handlers need.
type WalletService interface {
	Balance(ctx context.Context, userID uuid.UUID) (wallet.Balance, error)
	Transactions(ctx context.Context, userID uuid.UUID, p wallet.ListParams) (wallet.Page, error)
}

// Wallet bundles the wallet handlers.
type Wallet struct {
	svc WalletService
}

// NewWallet builds the wallet handler set.
func NewWallet(svc WalletService) *Wallet { return &Wallet{svc: svc} }

// NewWalletService is NewWallet under a name that reads better at the call site.
func NewWalletService(svc WalletService) *Wallet { return NewWallet(svc) }

func transactionJSON(t wallet.Transaction) map[string]any {
	return map[string]any{
		"id":         t.ID,
		"amount":     t.Amount,
		"kind":       t.Kind,
		"ref_type":   t.RefType,
		"ref_id":     t.RefID,
		"created_at": t.CreatedAt,
	}
}

// Balance reports the current wallet.
func (h *Wallet) Balance(w http.ResponseWriter, r *http.Request) {
	u, ok := middleware.UserFrom(r.Context())
	if !ok {
		httpx.WriteError(w, httpx.Unauthorized())
		return
	}
	bal, err := h.svc.Balance(r.Context(), u.ID)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.OK(w, map[string]any{"amount": bal.Amount, "currency": bal.Currency})
}

// Transactions lists ledger entries.
func (h *Wallet) Transactions(w http.ResponseWriter, r *http.Request) {
	u, ok := middleware.UserFrom(r.Context())
	if !ok {
		httpx.WriteError(w, httpx.Unauthorized())
		return
	}
	page, limit, err := httpx.Pagination(r)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	res, err := h.svc.Transactions(r.Context(), u.ID, wallet.ListParams{
		Page: page, Limit: limit, Kind: r.URL.Query().Get("kind"),
	})
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	items := make([]map[string]any, 0, len(res.Items))
	for _, t := range res.Items {
		items = append(items, transactionJSON(t))
	}
	httpx.List(w, items, res.Total)
}
