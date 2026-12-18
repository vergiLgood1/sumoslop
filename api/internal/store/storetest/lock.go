//go:build integration

// Package storetest provides helpers shared by integration tests in other packages.
package storetest

import (
	"context"
	"os"
	"testing"

	"sumoslop/api/internal/store"
)

const fixtureLockKey int64 = 764321

// Open connects using DATABASE_URL or the compose default and closes the pool on cleanup.
func Open(t *testing.T) *store.Pool {
	t.Helper()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		url = "postgres://sumoslop:sumoslop@localhost:5432/sumoslop?sslmode=disable"
	}
	pool, err := store.Open(context.Background(), url)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

// Lock serialises fixtures across test packages that run in parallel and share one database.
func Lock(t *testing.T, pool *store.Pool) {
	t.Helper()
	ctx := context.Background()
	conn, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatalf("acquire: %v", err)
	}
	if _, err := conn.Exec(ctx, "SELECT pg_advisory_lock($1)", fixtureLockKey); err != nil {
		conn.Release()
		t.Fatalf("lock: %v", err)
	}
	t.Cleanup(func() {
		_, _ = conn.Exec(context.Background(), "SELECT pg_advisory_unlock($1)", fixtureLockKey)
		conn.Release()
	})
}

// Reset empties every application table.
func Reset(t *testing.T, pool *store.Pool) {
	t.Helper()
	if _, err := pool.Exec(context.Background(),
		`TRUNCATE users, sessions, wallets, ledger_entries, topups, payment_events, audit_logs, products, ai_usage, ai_api_keys, ai_models RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("truncate: %v", err)
	}
}
