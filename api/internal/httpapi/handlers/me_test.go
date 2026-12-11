package handlers_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	"sumoslop/api/internal/config"
	"sumoslop/api/internal/httpapi/handlers"
	"sumoslop/api/internal/httpapi/middleware"
	"sumoslop/api/internal/user"
)

type fakeUsers struct {
	lastUpdate user.UpdateInput
}

func (f *fakeUsers) Get(ctx context.Context, id uuid.UUID) (user.User, error) {
	return fixedUser, nil
}

func (f *fakeUsers) UpdateProfile(ctx context.Context, id uuid.UUID, in user.UpdateInput) (user.User, error) {
	f.lastUpdate = in
	updated := fixedUser
	if in.Name != nil {
		updated.Name = *in.Name
	}
	return updated, nil
}

type fakePassword struct{ called bool }

func (f *fakePassword) ChangePassword(ctx context.Context, id uuid.UUID, oldPass, newPass, current string) error {
	f.called = true
	return nil
}

func newMeServer(t *testing.T) (*fakeUsers, *fakePassword, http.Handler) {
	t.Helper()
	users := &fakeUsers{}
	passwords := &fakePassword{}
	h := handlers.NewMe(users, passwords, "sumoslop_session")

	mux := http.NewServeMux()
	mux.Handle("GET /api/v1/me", middleware.RequireAuth(fakeAuth{}, "sumoslop_session")(http.HandlerFunc(h.Get)))
	mux.Handle("PATCH /api/v1/me", middleware.RequireAuth(fakeAuth{}, "sumoslop_session")(http.HandlerFunc(h.Patch)))
	mux.Handle("POST /api/v1/me/password", middleware.RequireAuth(fakeAuth{}, "sumoslop_session")(http.HandlerFunc(h.ChangePassword)))
	return users, passwords, mux
}

func authedRequest(method, path, body string) *http.Request {
	var req *http.Request
	if body == "" {
		req = httptest.NewRequest(method, path, nil)
	} else {
		req = httptest.NewRequest(method, path, strings.NewReader(body))
	}
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: "sumoslop_session", Value: "tok"})
	return req
}

func TestPatchMeUpdatesName(t *testing.T) {
	users, _, srv := newMeServer(t)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, authedRequest("PATCH", "/api/v1/me", `{"name":"Baru"}`))
	if rec.Code != 200 {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body)
	}
	if !strings.Contains(rec.Body.String(), `"name":"Baru"`) {
		t.Fatalf("body=%s", rec.Body)
	}
	if users.lastUpdate.Name == nil || *users.lastUpdate.Name != "Baru" {
		t.Fatalf("update input=%+v", users.lastUpdate)
	}
}

func TestPatchMeRejectsForeignUserIDField(t *testing.T) {
	users, _, srv := newMeServer(t)
	rec := httptest.NewRecorder()
	foreign := uuid.MustParse("22222222-2222-2222-2222-222222222222").String()
	srv.ServeHTTP(rec, authedRequest("PATCH", "/api/v1/me", `{"id":"`+foreign+`","name":"Baru"}`))
	if rec.Code != 200 {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body)
	}
	if strings.Contains(rec.Body.String(), foreign) {
		t.Fatalf("foreign id leaked into response: %s", rec.Body)
	}
	if users.lastUpdate.Name == nil || *users.lastUpdate.Name != "Baru" {
		t.Fatalf("update input=%+v", users.lastUpdate)
	}
}

func TestPatchMeWithoutSessionIs401(t *testing.T) {
	_, _, srv := newMeServer(t)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("PATCH", "/api/v1/me", strings.NewReader(`{"name":"X"}`))
	srv.ServeHTTP(rec, req)
	if rec.Code != 401 {
		t.Fatalf("code=%d", rec.Code)
	}
}

func TestChangePasswordReturns204(t *testing.T) {
	_, passwords, srv := newMeServer(t)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, authedRequest("POST", "/api/v1/me/password",
		`{"old_password":"password123","new_password":"newpassword123"}`))
	if rec.Code != 204 {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body)
	}
	if !passwords.called {
		t.Fatal("password service not called")
	}
}

var _ = config.Config{}
