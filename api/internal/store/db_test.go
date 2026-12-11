//go:build integration

package store_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"sumoslop/api/internal/store"

	"github.com/jackc/pgx/v5"
)

func testPool(t *testing.T) *store.Pool {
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

func TestMigrationsCreateExpectedTables(t *testing.T) {
	pool := testPool(t)
	for _, table := range []string{"users", "sessions", "wallets", "ledger_entries", "topups", "payment_events", "products", "audit_logs"} {
		var n int
		if err := pool.QueryRow(context.Background(),
			"SELECT count(*) FROM information_schema.tables WHERE table_schema='public' AND table_name=$1", table).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 1 {
			t.Fatalf("missing table %s", table)
		}
	}
}

func TestInTxRollsBackOnError(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	sentinel := errors.New("rollback")
	err := pool.InTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "INSERT INTO audit_logs(action) VALUES('rollback-probe')"); err != nil {
			return err
		}
		return sentinel
	})
	if !errors.Is(err, sentinel) {
		t.Fatalf("err = %v", err)
	}
	var n int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM audit_logs WHERE action='rollback-probe'").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("rollback failed, rows = %d", n)
	}
}

func TestTimestampsScanAsUTC(t *testing.T) {
	pool := testPool(t)
	var now time.Time
	if err := pool.QueryRow(context.Background(), `SELECT now()`).Scan(&now); err != nil {
		t.Fatal(err)
	}
	if now.Location() != time.UTC {
		t.Fatalf("scan location=%s, want UTC so the JSON contract stays stable", now.Location())
	}
}
