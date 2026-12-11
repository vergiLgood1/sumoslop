//go:build integration

package auth_test

import (
	"context"
	"os"
	"testing"
	"time"

	"sumoslop/api/internal/auth"
	"sumoslop/api/internal/config"
	"sumoslop/api/internal/httpx"
	"sumoslop/api/internal/store"
	"sumoslop/api/internal/user"
)

func newTestService(t *testing.T) (*auth.Service, *store.Pool) {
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
	if _, err := pool.Exec(context.Background(), `TRUNCATE users, sessions, wallets, ledger_entries, topups, payment_events, audit_logs, products RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("truncate: %v", err)
	}
	cfg := config.Config{SessionTTL: time.Hour}
	return auth.NewService(pool, cfg), pool
}

func TestRegisterThenLogin(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	s1, err := svc.Register(ctx, auth.RegisterInput{Email: "a@b.c", Name: "A", Password: "password123"})
	if err != nil {
		t.Fatal(err)
	}
	if s1.User.Role != user.RoleUser {
		t.Fatalf("role=%s", s1.User.Role)
	}
	if s1.RawToken == "" {
		t.Fatal("empty token")
	}

	s2, err := svc.Login(ctx, "a@b.c", "password123")
	if err != nil {
		t.Fatal(err)
	}
	if s2.RawToken == s1.RawToken {
		t.Fatal("token not rotated on login")
	}
}

func TestLoginWrongPasswordIsUniform(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	if _, err := svc.Register(ctx, auth.RegisterInput{Email: "a@b.c", Name: "A", Password: "password123"}); err != nil {
		t.Fatal(err)
	}

	_, err1 := svc.Login(ctx, "a@b.c", "nope")
	_, err2 := svc.Login(ctx, "missing@b.c", "nope")
	if err1 == nil || err2 == nil {
		t.Fatal("expected errors")
	}
	if err1.Error() != err2.Error() {
		t.Fatalf("message leak: %q vs %q", err1, err2)
	}
}

func TestRegisterRejectsDuplicateEmail(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	if _, err := svc.Register(ctx, auth.RegisterInput{Email: "a@b.c", Name: "A", Password: "password123"}); err != nil {
		t.Fatal(err)
	}
	_, err := svc.Register(ctx, auth.RegisterInput{Email: "A@B.C", Name: "B", Password: "password123"})
	if err == nil {
		t.Fatal("expected conflict")
	}
	var apiErr *httpx.Error
	if !asErr(err, &apiErr) || apiErr.Kind != httpx.KindConflict {
		t.Fatalf("err = %v", err)
	}
}

func TestSessionByToken(t *testing.T) {
	svc, pool := newTestService(t)
	ctx := context.Background()
	s, err := svc.Register(ctx, auth.RegisterInput{Email: "a@b.c", Name: "A", Password: "password123"})
	if err != nil {
		t.Fatal(err)
	}

	got, err := svc.SessionByToken(ctx, s.RawToken)
	if err != nil {
		t.Fatal(err)
	}
	if got.User.Email != "a@b.c" {
		t.Fatalf("email=%s", got.User.Email)
	}

	if err := svc.Logout(ctx, s.RawToken); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SessionByToken(ctx, s.RawToken); err == nil {
		t.Fatal("session survived logout")
	}
	_ = pool
}

func TestChangePasswordDropsOtherSessions(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	first, err := svc.Register(ctx, auth.RegisterInput{Email: "a@b.c", Name: "A", Password: "password123"})
	if err != nil {
		t.Fatal(err)
	}
	second, err := svc.Login(ctx, "a@b.c", "password123")
	if err != nil {
		t.Fatal(err)
	}

	if err := svc.ChangePassword(ctx, second.User.ID, "password123", "newpassword123", second.RawToken); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SessionByToken(ctx, first.RawToken); err == nil {
		t.Fatal("old session survived password change")
	}
	if _, err := svc.SessionByToken(ctx, second.RawToken); err != nil {
		t.Fatalf("current session dropped: %v", err)
	}
	if _, err := svc.Login(ctx, "a@b.c", "newpassword123"); err != nil {
		t.Fatalf("new password rejected: %v", err)
	}
}

func asErr(err error, target **httpx.Error) bool {
	for err != nil {
		if e, ok := err.(*httpx.Error); ok {
			*target = e
			return true
		}
		u, ok := err.(interface{ Unwrap() error })
		if !ok {
			return false
		}
		err = u.Unwrap()
	}
	return false
}
