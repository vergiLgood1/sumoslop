//go:build integration

package createadmin_test

import (
	"context"
	"testing"

	"sumoslop/api/internal/createadmin"
	"sumoslop/api/internal/store/storetest"
)

func newDeps(t *testing.T) createadmin.Deps {
	t.Helper()
	pool := storetest.Open(t)
	storetest.Lock(t, pool)
	storetest.Reset(t, pool)
	return createadmin.Deps{Pool: pool}
}

func TestCreateAdminIsIdempotent(t *testing.T) {
	deps := newDeps(t)
	ctx := context.Background()

	created, err := createadmin.Run(ctx, deps, "boss@b.c", "password12345", "Boss")
	if err != nil || !created {
		t.Fatalf("created=%v err=%v", created, err)
	}
	created, err = createadmin.Run(ctx, deps, "boss@b.c", "password12345", "Boss")
	if err != nil || created {
		t.Fatalf("second run: created=%v err=%v", created, err)
	}

	var role string
	var count int
	if err := deps.Pool.QueryRow(ctx, `SELECT count(*) FROM users WHERE email = 'boss@b.c'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("user rows=%d", count)
	}
	if err := deps.Pool.QueryRow(ctx, `SELECT role FROM users WHERE email = 'boss@b.c'`).Scan(&role); err != nil {
		t.Fatal(err)
	}
	if role != "admin" {
		t.Fatalf("role=%s", role)
	}

	var wallets int
	if err := deps.Pool.QueryRow(ctx, `SELECT count(*) FROM wallets`).Scan(&wallets); err != nil {
		t.Fatal(err)
	}
	if wallets != 1 {
		t.Fatalf("wallets=%d", wallets)
	}
}

func TestCreateAdminPromotesExistingUser(t *testing.T) {
	deps := newDeps(t)
	ctx := context.Background()

	if _, err := createadmin.Run(ctx, deps, "boss@b.c", "password12345", "Boss"); err != nil {
		t.Fatal(err)
	}
	if _, err := deps.Pool.Exec(ctx, `UPDATE users SET role = 'user' WHERE email = 'boss@b.c'`); err != nil {
		t.Fatal(err)
	}
	created, err := createadmin.Run(ctx, deps, "boss@b.c", "password12345", "Boss")
	if err != nil || created {
		t.Fatalf("created=%v err=%v", created, err)
	}
	var role string
	if err := deps.Pool.QueryRow(ctx, `SELECT role FROM users WHERE email = 'boss@b.c'`).Scan(&role); err != nil {
		t.Fatal(err)
	}
	if role != "admin" {
		t.Fatalf("role=%s", role)
	}
}

func TestCreateAdminRejectsShortPassword(t *testing.T) {
	deps := newDeps(t)
	if _, err := createadmin.Run(context.Background(), deps, "boss@b.c", "short", "Boss"); err == nil {
		t.Fatal("short password accepted")
	}
}

func TestCreateAdminWritesAudit(t *testing.T) {
	deps := newDeps(t)
	ctx := context.Background()
	if _, err := createadmin.Run(ctx, deps, "boss@b.c", "password12345", "Boss"); err != nil {
		t.Fatal(err)
	}
	var action string
	if err := deps.Pool.QueryRow(ctx, `SELECT action FROM audit_logs ORDER BY id DESC LIMIT 1`).Scan(&action); err != nil {
		t.Fatal(err)
	}
	if action != "admin.bootstrap" {
		t.Fatalf("action=%s", action)
	}
}
