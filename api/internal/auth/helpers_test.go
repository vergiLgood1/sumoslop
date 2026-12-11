//go:build integration

package auth_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"sumoslop/api/internal/auth"
	"sumoslop/api/internal/store"
)

func authRegister(email string) auth.RegisterInput {
	return auth.RegisterInput{Email: email, Name: "Test", Password: "password123"}
}

func setSuspended(t *testing.T, pool *store.Pool, id uuid.UUID, suspended bool) error {
	t.Helper()
	status := "active"
	if suspended {
		status = "suspended"
	}
	ctx := context.Background()
	return pool.InTx(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE users SET status = $2 WHERE id = $1`, id, status)
		return err
	})
}
