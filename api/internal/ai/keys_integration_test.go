//go:build integration

package ai_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"

	"sumoslop/api/internal/ai"
	"sumoslop/api/internal/audit"
	"sumoslop/api/internal/store"
	"sumoslop/api/internal/store/storetest"
	"sumoslop/api/internal/user"
)

func newKeyFixture(t *testing.T) (*ai.Service, *store.Pool, uuid.UUID) {
	t.Helper()
	pool := storetest.Open(t)
	storetest.Lock(t, pool)
	storetest.Reset(t, pool)
	ctx := context.Background()
	u, err := store.CreateUser(ctx, pool, store.CreateUserInput{
		Email: "ai@example.com", Name: "AI User", PasswordHash: "x",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.CreateWalletForUser(ctx, pool, u.ID); err != nil {
		t.Fatal(err)
	}
	return ai.NewService(pool, nil, audit.NewService(pool)), pool, u.ID
}

func TestKeyLifecycle(t *testing.T) {
	svc, pool, userID := newKeyFixture(t)
	ctx := context.Background()
	other, err := store.CreateUser(ctx, pool, store.CreateUserInput{
		Email: "other@example.com", Name: "Other", PasswordHash: "x",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.CreateWalletForUser(ctx, pool, other.ID); err != nil {
		t.Fatal(err)
	}

	created, err := svc.CreateKey(ctx, userID, "  produksi  ")
	if err != nil {
		t.Fatal(err)
	}
	if created.Name != "produksi" || created.Raw == "" || created.Status() != "active" {
		t.Fatalf("created=%+v", created)
	}
	if !strings.HasPrefix(created.Raw, "sk-") {
		t.Fatalf("raw=%q", created.Raw)
	}

	keys, err := svc.ListKeys(ctx, userID)
	if err != nil {
		t.Fatal(err)
	}
	if len(keys) != 1 || keys[0].ID != created.ID {
		t.Fatalf("keys=%+v", keys)
	}

	auth, err := svc.AuthenticateKey(ctx, created.Raw)
	if err != nil || auth.ID != created.ID || auth.UserID != userID {
		t.Fatalf("auth=%+v err=%v", auth, err)
	}

	if _, err := svc.RotateKey(ctx, other.ID, created.ID); !errors.Is(err, ai.ErrNotFound) {
		t.Fatalf("foreign rotate err=%v", err)
	}
	if _, err := svc.RevokeKey(ctx, other.ID, created.ID); !errors.Is(err, ai.ErrNotFound) {
		t.Fatalf("foreign revoke err=%v", err)
	}

	rotated, err := svc.RotateKey(ctx, userID, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if rotated.Raw == created.Raw || rotated.KeyHint == created.KeyHint {
		t.Fatal("rotate reused key material")
	}
	if _, err := svc.AuthenticateKey(ctx, created.Raw); !errors.Is(err, ai.ErrUnauthorized) {
		t.Fatalf("old key still authenticated: %v", err)
	}
	if _, err := svc.AuthenticateKey(ctx, rotated.Raw); err != nil {
		t.Fatalf("new key rejected: %v", err)
	}

	revoked, err := svc.RevokeKey(ctx, userID, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if revoked.Status() != "revoked" {
		t.Fatalf("status=%q", revoked.Status())
	}
	again, err := svc.RevokeKey(ctx, userID, created.ID)
	if err != nil || again.Status() != "revoked" {
		t.Fatalf("idempotent revoke again=%+v err=%v", again, err)
	}
	if _, err := svc.AuthenticateKey(ctx, rotated.Raw); !errors.Is(err, ai.ErrUnauthorized) {
		t.Fatalf("revoked key authenticated: %v", err)
	}
	if _, err := svc.RotateKey(ctx, userID, created.ID); !errors.Is(err, ai.ErrKeyRevoked) {
		t.Fatalf("rotate revoked err=%v", err)
	}

	var auditCount int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_logs
		WHERE action IN ('ai_key.created','ai_key.rotated','ai_key.revoked')`).Scan(&auditCount); err != nil {
		t.Fatal(err)
	}
	if auditCount != 4 {
		t.Fatalf("audit count=%d", auditCount)
	}
	var leaked int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_logs
		WHERE action LIKE 'ai_key.%' AND (
			COALESCE(target,'') LIKE '%'||$1||'%' OR COALESCE(meta::text,'') LIKE '%'||$1||'%'
		)`, rotated.Raw).Scan(&leaked); err != nil {
		t.Fatal(err)
	}
	if leaked != 0 {
		t.Fatal("raw key leaked to audit")
	}
}

func TestKeyRejectsSuspendedUserAndInvalidName(t *testing.T) {
	svc, pool, userID := newKeyFixture(t)
	ctx := context.Background()
	if _, err := svc.CreateKey(ctx, userID, "   "); err == nil {
		t.Fatal("empty name accepted")
	}
	if _, err := svc.CreateKey(ctx, userID, strings.Repeat("a", 65)); err == nil {
		t.Fatal("long name accepted")
	}
	created, err := svc.CreateKey(ctx, userID, "prod")
	if err != nil {
		t.Fatal(err)
	}
	suspended := user.StatusSuspended
	if _, err := store.UpdateRoleStatus(ctx, pool, userID, nil, &suspended); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AuthenticateKey(ctx, created.Raw); !errors.Is(err, ai.ErrUnauthorized) {
		t.Fatalf("suspended user key authenticated: %v", err)
	}
}
