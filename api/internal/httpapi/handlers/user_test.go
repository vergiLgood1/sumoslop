package handlers_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"sumoslop/api/internal/httpapi/handlers"
	"sumoslop/api/internal/httpapi/middleware"
	"sumoslop/api/internal/httpx"
	"sumoslop/api/internal/user"
)

type fakeUsersAdmin struct {
	items      []user.User
	lastPatch  struct{ role, status string }
	patchCount int
}

func (f *fakeUsersAdmin) List(ctx context.Context, p user.ListParams) (user.Page, error) {
	return user.Page{Items: f.items, Total: len(f.items)}, nil
}

func (f *fakeUsersAdmin) UpdateAdmin(ctx context.Context, actorID, targetID uuid.UUID, role *user.Role, status *user.Status) (user.User, error) {
	f.patchCount++
	if role != nil {
		f.lastPatch.role = string(*role)
	}
	if status != nil {
		f.lastPatch.status = string(*status)
	}
	updated := f.items[0]
	updated.ID = targetID
	if role != nil {
		updated.Role = *role
	}
	if status != nil {
		updated.Status = *status
	}
	return updated, nil
}

func newUsersServer(t *testing.T) (*fakeUsersAdmin, http.Handler, http.Handler) {
	t.Helper()
	fake := &fakeUsersAdmin{items: []user.User{{
		ID: uuid.New(), Email: "budi@b.c", Name: "Budi Santoso",
		Role: user.RoleUser, Status: user.StatusActive,
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}}}
	h := handlers.NewUsers(fake)

	adminMux := http.NewServeMux()
	adminGate := middleware.RequireAdmin(fakeAuthAdmin{}, "sumoslop_session")
	adminMux.Handle("GET /api/v1/users", adminGate(http.HandlerFunc(h.List)))
	adminMux.Handle("PATCH /api/v1/users/{id}", adminGate(http.HandlerFunc(h.Patch)))

	nonAdminMux := http.NewServeMux()
	userGate := middleware.RequireAdmin(fakeAuth{}, "sumoslop_session")
	nonAdminMux.Handle("PATCH /api/v1/users/{id}", userGate(http.HandlerFunc(h.Patch)))
	return fake, adminMux, nonAdminMux
}

func TestListUsersSplitsName(t *testing.T) {
	_, adminSrv, _ := newUsersServer(t)
	rec := httptest.NewRecorder()
	adminSrv.ServeHTTP(rec, authedRequest("GET", "/api/v1/users?page=1&limit=10&roles=user&search=budi", ""))
	if rec.Code != 200 {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body)
	}
	body := rec.Body.String()
	if !strings.Contains(body, `"first_name":"Budi"`) || !strings.Contains(body, `"last_name":"Santoso"`) {
		t.Fatalf("body=%s", body)
	}
	if !strings.Contains(body, `"total":1`) {
		t.Fatalf("body=%s", body)
	}
}

func TestPatchUserRoleRequiresAdmin(t *testing.T) {
	fake, _, nonAdminSrv := newUsersServer(t)
	rec := httptest.NewRecorder()
	nonAdminSrv.ServeHTTP(rec, authedRequest("PATCH", "/api/v1/users/"+uuid.NewString(), `{"role":"admin"}`))
	if rec.Code != 403 {
		t.Fatalf("code=%d", rec.Code)
	}
	if fake.patchCount != 0 {
		t.Fatal("non-admin reached the service")
	}
}

func TestPatchUserRoleAsAdmin(t *testing.T) {
	_, adminSrv, _ := newUsersServer(t)
	target := uuid.NewString()
	rec := httptest.NewRecorder()
	adminSrv.ServeHTTP(rec, authedRequest("PATCH", "/api/v1/users/"+target, `{"role":"admin"}`))
	if rec.Code != 200 {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body)
	}
	var body struct {
		Data struct {
			ID   string `json:"id"`
			Role string `json:"role"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Data.ID != target || body.Data.Role != "admin" {
		t.Fatalf("body=%s", rec.Body)
	}
}

func TestPatchUserRejectsEmptyBody(t *testing.T) {
	_, adminSrv, _ := newUsersServer(t)
	rec := httptest.NewRecorder()
	adminSrv.ServeHTTP(rec, authedRequest("PATCH", "/api/v1/users/"+uuid.NewString(), `{}`))
	if rec.Code != 422 {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body)
	}
}

func TestPatchUserConflictMapsTo409(t *testing.T) {
	h := handlers.NewUsers(&conflictUsers{})
	mux := http.NewServeMux()
	mux.Handle("PATCH /api/v1/users/{id}",
		middleware.RequireAdmin(fakeAuthAdmin{}, "sumoslop_session")(http.HandlerFunc(h.Patch)))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, authedRequest("PATCH", "/api/v1/users/"+uuid.NewString(), `{"status":"suspended"}`))
	if rec.Code != 409 {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body)
	}
}

type conflictUsers struct{ fakeUsersAdmin }

func (c *conflictUsers) UpdateAdmin(ctx context.Context, actorID, targetID uuid.UUID, role *user.Role, status *user.Status) (user.User, error) {
	return user.User{}, httpx.Conflict("tidak bisa menonaktifkan akun sendiri")
}

var _ = strings.TrimSpace
