package payment

import "sumoslop/api/internal/store"

// PoolForTest exposes the backing pool to integration tests in the payment_test package.
// It is compiled into production builds but has no callers there.
func PoolForTest(s *Service) *store.Pool { return s.pool }
