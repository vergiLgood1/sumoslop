//go:build integration

package auth_test

import (
	"context"
	"testing"

	"sumoslop/api/internal/user"
)

func TestSuspendedUserSessionRejected(t *testing.T) {
	svc, pool := newTestService(t)
	ctx := context.Background()

	session, err := svc.Register(ctx, authRegister("suspend@b.c"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SessionByToken(ctx, session.RawToken); err != nil {
		t.Fatalf("session invalid before suspension: %v", err)
	}

	if err := setSuspended(t, pool, session.User.ID, true); err != nil {
		t.Fatal(err)
	}

	if _, err := svc.SessionByToken(ctx, session.RawToken); err == nil {
		t.Fatal("suspended user's session still resolves")
	}

	var n int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM sessions WHERE user_id = $1`, session.User.ID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("sessions survived suspension: %d", n)
	}

	if _, err := svc.Login(ctx, "suspend@b.c", "password123"); err == nil {
		t.Fatal("suspended user could log in")
	}
}

func TestSuspendedUserLoginIsUniform(t *testing.T) {
	svc, pool := newTestService(t)
	ctx := context.Background()

	session, err := svc.Register(ctx, authRegister("uniform@b.c"))
	if err != nil {
		t.Fatal(err)
	}
	if err := setSuspended(t, pool, session.User.ID, true); err != nil {
		t.Fatal(err)
	}

	_, errSuspended := svc.Login(ctx, "uniform@b.c", "password123")
	_, errMissing := svc.Login(ctx, "ghost@b.c", "password123")
	if errSuspended == nil || errMissing == nil {
		t.Fatal("expected errors")
	}
	if errSuspended.Error() != errMissing.Error() {
		t.Fatalf("message leak: %q vs %q", errSuspended, errMissing)
	}
}

var _ = user.StatusSuspended
