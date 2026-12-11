//go:build integration

package user_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"sumoslop/api/internal/auth"
	"sumoslop/api/internal/config"
	"sumoslop/api/internal/httpx"
	"sumoslop/api/internal/store"
	"sumoslop/api/internal/store/storetest"
	"sumoslop/api/internal/user"
)

func newAdminFixture(t *testing.T) (*store.Pool, *user.Service, *auth.Service, uuid.UUID) {
	t.Helper()
	pool := storetest.Open(t)
	storetest.Lock(t, pool)
	storetest.Reset(t, pool)

	cfg := config.Config{SessionTTL: time.Hour}
	authSvc := auth.NewService(pool, cfg)
	admin, err := authSvc.Register(context.Background(), auth.RegisterInput{
		Email: "admin@b.c", Name: "Admin Boss", Password: "password123",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := pool.InTx(context.Background(), func(tx pgx.Tx) error {
		_, err := tx.Exec(context.Background(), `UPDATE users SET role = 'admin' WHERE id = $1`, admin.User.ID)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return pool, user.NewService(pool), authSvc, admin.User.ID
}

func TestListUsersFiltersAndPaging(t *testing.T) {
	_, svc, authSvc, _ := newAdminFixture(t)
	ctx := context.Background()

	if _, err := authSvc.Register(ctx, auth.RegisterInput{Email: "siti@b.c", Name: "Siti Aminah", Password: "password123"}); err != nil {
		t.Fatal(err)
	}
	if _, err := authSvc.Register(ctx, auth.RegisterInput{Email: "budi@b.c", Name: "Budi", Password: "password123"}); err != nil {
		t.Fatal(err)
	}

	page, err := svc.List(ctx, user.ListParams{Page: 1, Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 3 {
		t.Fatalf("total=%d", page.Total)
	}

	page, err = svc.List(ctx, user.ListParams{Page: 1, Limit: 10, Search: "siti"})
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 1 || page.Items[0].Name != "Siti Aminah" {
		t.Fatalf("search=%+v", page)
	}

	page, err = svc.List(ctx, user.ListParams{Page: 1, Limit: 10, Roles: []string{"admin"}})
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 1 || page.Items[0].Role != user.RoleAdmin {
		t.Fatalf("roles=%+v", page)
	}

	page, err = svc.List(ctx, user.ListParams{Page: 2, Limit: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 1 {
		t.Fatalf("page2=%d", len(page.Items))
	}
}

func TestSuspendUserDropsSessions(t *testing.T) {
	pool, svc, authSvc, adminID := newAdminFixture(t)
	ctx := context.Background()

	target, err := authSvc.Register(ctx, auth.RegisterInput{Email: "target@b.c", Name: "Target", Password: "password123"})
	if err != nil {
		t.Fatal(err)
	}

	suspended := user.StatusSuspended
	updated, err := svc.UpdateAdmin(ctx, adminID, target.User.ID, nil, &suspended)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != user.StatusSuspended {
		t.Fatalf("status=%s", updated.Status)
	}

	var n int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM sessions WHERE user_id = $1`, target.User.ID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("sessions=%d", n)
	}
	if _, err := authSvc.SessionByToken(ctx, target.RawToken); err == nil {
		t.Fatal("suspended session still resolves")
	}
}

func TestSuspendingSelfIsRejected(t *testing.T) {
	_, svc, _, adminID := newAdminFixture(t)
	suspended := user.StatusSuspended
	_, err := svc.UpdateAdmin(context.Background(), adminID, adminID, nil, &suspended)
	if err == nil {
		t.Fatal("admin suspended itself")
	}
	apiErr, ok := err.(*httpx.Error)
	if !ok || apiErr.Kind != httpx.KindConflict {
		t.Fatalf("err=%v", err)
	}
}

func TestDemotingLastAdminIsRejected(t *testing.T) {
	_, svc, _, adminID := newAdminFixture(t)
	role := user.RoleUser
	_, err := svc.UpdateAdmin(context.Background(), adminID, adminID, &role, nil)
	if err == nil {
		t.Fatal("last admin demoted")
	}
	apiErr, ok := err.(*httpx.Error)
	if !ok || apiErr.Kind != httpx.KindConflict {
		t.Fatalf("err=%v", err)
	}
}

func TestPromotingUserWritesAudit(t *testing.T) {
	pool, svc, authSvc, adminID := newAdminFixture(t)
	ctx := context.Background()

	target, err := authSvc.Register(ctx, auth.RegisterInput{Email: "promote@b.c", Name: "Promote", Password: "password123"})
	if err != nil {
		t.Fatal(err)
	}
	role := user.RoleAdmin
	if _, err := svc.UpdateAdmin(ctx, adminID, target.User.ID, &role, nil); err != nil {
		t.Fatal(err)
	}

	var action string
	if err := pool.QueryRow(ctx, `SELECT action FROM audit_logs ORDER BY id DESC LIMIT 1`).Scan(&action); err != nil {
		t.Fatal(err)
	}
	if action != "user.role_changed" {
		t.Fatalf("action=%s", action)
	}
}

func TestUpdateAdminRejectsUnknownRoleValue(t *testing.T) {
	_, svc, _, adminID := newAdminFixture(t)
	bogus := user.Role("superuser")
	_, err := svc.UpdateAdmin(context.Background(), adminID, adminID, &bogus, nil)
	if err == nil {
		t.Fatal("invalid role accepted")
	}
}
