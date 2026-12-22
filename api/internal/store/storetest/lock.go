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
		`TRUNCATE users, sessions, wallets, ledger_entries, topups, payment_events, audit_logs, products, ai_usage, ai_api_keys, ai_attachments, ai_models, containers, container_templates RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("truncate: %v", err)
	}
}

// SeedContainerTemplates restores the pinned template rows from migration 000005.
func SeedContainerTemplates(t *testing.T, pool *store.Pool) {
	t.Helper()
	_, err := pool.Exec(context.Background(), `
		INSERT INTO container_templates (
			id, display_name, description, image, container_port, command,
			default_cpu_millis, default_memory_mb, is_active
		) VALUES
			('nginx', 'Nginx Web Server', 'Web server Nginx ringan untuk situs statis dan reverse proxy.',
			 'nginx:1.27-alpine', 80, '[]'::jsonb, 250, 128, true),
			('redis', 'Redis Cache', 'Cache in-memory Redis untuk aplikasi.',
			 'redis:7-alpine', 6379, '[]'::jsonb, 250, 128, true),
			('worker', 'Alpine Worker', 'Container worker Alpine yang berjalan di background tanpa port.',
			 'alpine:3.20', NULL, '["sh","-c","while true; do sleep 3600; done"]'::jsonb, 250, 128, true)
		ON CONFLICT (id) DO NOTHING`)
	if err != nil {
		t.Fatalf("seed container templates: %v", err)
	}
}
