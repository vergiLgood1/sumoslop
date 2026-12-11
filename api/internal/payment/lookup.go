package payment

import (
	"context"
	"errors"

	"sumoslop/api/internal/httpx"
	"sumoslop/api/internal/store"
)

// TopupByProviderRef resolves a top-up by the provider reference, without user scoping.
// It backs the sandbox payment page and the webhook path, both of which authenticate by
// the reference and signature rather than by session.
func (s *Service) TopupByProviderRef(ctx context.Context, providerRef string) (Topup, error) {
	row, err := store.GetTopupByRef(ctx, s.pool, providerRef)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return Topup{}, httpx.NotFound()
		}
		return Topup{}, err
	}
	return s.toTopup(row), nil
}
