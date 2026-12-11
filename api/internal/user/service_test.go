//go:build integration

package user_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"sumoslop/api/internal/auth"
	"sumoslop/api/internal/config"
	"sumoslop/api/internal/httpx"
	"sumoslop/api/internal/store/storetest"
	"sumoslop/api/internal/user"
)

func newUserFixture(t *testing.T) (*user.Service, *auth.Service, uuid.UUID) {
	t.Helper()
	pool := storetest.Open(t)
	storetest.Lock(t, pool)
	storetest.Reset(t, pool)

	authSvc := auth.NewService(pool, config.Config{SessionTTL: time.Hour})
	s, err := authSvc.Register(context.Background(), auth.RegisterInput{
		Email: "a@b.c", Name: "Awal", Password: "password123",
	})
	if err != nil {
		t.Fatal(err)
	}
	return user.NewService(pool), authSvc, s.User.ID
}

func TestUpdateProfilePersistsName(t *testing.T) {
	svc, _, id := newUserFixture(t)
	name := "Baru"
	updated, err := svc.UpdateProfile(context.Background(), id, user.UpdateInput{Name: &name})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != "Baru" {
		t.Fatalf("name=%s", updated.Name)
	}
	got, err := svc.Get(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "Baru" {
		t.Fatalf("persisted name=%s", got.Name)
	}
}

func TestUpdateProfileRejectsEmptyName(t *testing.T) {
	svc, _, id := newUserFixture(t)
	empty := ""
	_, err := svc.UpdateProfile(context.Background(), id, user.UpdateInput{Name: &empty})
	if err == nil {
		t.Fatal("expected validation error")
	}
	apiErr, ok := err.(*httpx.Error)
	if !ok || apiErr.Fields["name"] == "" {
		t.Fatalf("err=%v", err)
	}
}

func TestUpdateProfileRejectsNonHTTPImageURL(t *testing.T) {
	svc, _, id := newUserFixture(t)
	bad := "javascript:alert(1)"
	_, err := svc.UpdateProfile(context.Background(), id, user.UpdateInput{ImageURL: &bad})
	if err == nil {
		t.Fatal("expected validation error")
	}
	apiErr, ok := err.(*httpx.Error)
	if !ok || apiErr.Fields["image_url"] == "" {
		t.Fatalf("err=%v", err)
	}
}
