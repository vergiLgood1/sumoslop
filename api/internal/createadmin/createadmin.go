// Package createadmin creates the first administrator account, or promotes an existing
// account to admin. It is idempotent, so it is safe to run on every deploy.
package createadmin

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"sumoslop/api/internal/auth"
	"sumoslop/api/internal/store"
	"sumoslop/api/internal/user"
)

const minAdminPasswordLen = 12

// Deps carries what Run needs, so tests can supply their own pool.
type Deps struct {
	Pool *store.Pool
}

// Run creates or promotes an admin. It reports whether a new account was created.
func Run(ctx context.Context, deps Deps, email, password, name string) (bool, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	name = strings.TrimSpace(name)
	if email == "" {
		return false, errors.New("email wajib diisi")
	}
	if len(password) < minAdminPasswordLen {
		return false, fmt.Errorf("password admin minimal %d karakter", minAdminPasswordLen)
	}
	if name == "" {
		name = "Admin"
	}

	existing, err := store.GetUserByEmail(ctx, deps.Pool, email)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return false, err
	}

	if err == nil {
		role := user.RoleAdmin
		_, err := store.UpdateRoleStatus(ctx, deps.Pool, existing.ID, &role, nil)
		if err != nil {
			return false, err
		}
		if err := store.InsertAudit(ctx, deps.Pool, store.AuditEntry{
			ActorID: &existing.ID, Action: "admin.bootstrap", Target: existing.ID.String(),
			Meta: map[string]any{"promoted": true},
		}); err != nil {
			return false, err
		}
		return false, nil
	}

	hash, err := auth.HashPassword(password)
	if err != nil {
		return false, err
	}

	err = deps.Pool.InTx(ctx, func(tx pgx.Tx) error {
		created, err := store.CreateUser(ctx, tx, store.CreateUserInput{
			Email: email, Name: name, PasswordHash: hash, Role: user.RoleAdmin,
		})
		if err != nil {
			return err
		}
		if err := store.CreateWalletForUser(ctx, tx, created.ID); err != nil {
			return err
		}
		return store.InsertAudit(ctx, tx, store.AuditEntry{
			ActorID: &created.ID, Action: "admin.bootstrap", Target: created.ID.String(),
			Meta: map[string]any{"promoted": false},
		})
	})
	if err != nil {
		return false, err
	}
	return true, nil
}
