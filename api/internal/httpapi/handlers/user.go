package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"sumoslop/api/internal/httpapi/middleware"
	"sumoslop/api/internal/httpx"
	"sumoslop/api/internal/user"
)

// UserAdminService is the admin user surface the handlers need.
type UserAdminService interface {
	List(ctx context.Context, p user.ListParams) (user.Page, error)
	UpdateAdmin(ctx context.Context, actorID, targetID uuid.UUID, role *user.Role, status *user.Status) (user.User, error)
}

// Users serves admin user management.
type Users struct {
	svc UserAdminService
}

// NewUsers builds the admin user handler set.
func NewUsers(svc UserAdminService) *Users { return &Users{svc: svc} }

func adminUserJSON(u user.User) map[string]any {
	first, last := splitName(u.Name)
	return map[string]any{
		"id":         u.ID,
		"first_name": first,
		"last_name":  last,
		"email":      u.Email,
		"phone":      "",
		"status":     string(u.Status),
		"role":       string(u.Role),
		"image_url":  u.ImageURL,
		"created_at": u.CreatedAt,
		"updated_at": u.UpdatedAt,
	}
}

func splitName(name string) (string, string) {
	name = strings.TrimSpace(name)
	if i := strings.Index(name, " "); i >= 0 {
		return name[:i], strings.TrimSpace(name[i+1:])
	}
	return name, ""
}

// List returns a filtered page of accounts.
func (h *Users) List(w http.ResponseWriter, r *http.Request) {
	page, limit, err := httpx.Pagination(r)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	q := r.URL.Query()
	res, err := h.svc.List(r.Context(), user.ListParams{
		Page: page, Limit: limit,
		Roles: splitCSV(q.Get("roles")), Search: q.Get("search"), Sort: q.Get("sort"),
	})
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	items := make([]map[string]any, 0, len(res.Items))
	for _, u := range res.Items {
		items = append(items, adminUserJSON(u))
	}
	httpx.List(w, items, res.Total)
}

// Patch updates role and/or status for one account.
func (h *Users) Patch(w http.ResponseWriter, r *http.Request) {
	actor, ok := middleware.UserFrom(r.Context())
	if !ok {
		httpx.WriteError(w, httpx.Unauthorized())
		return
	}
	raw := chi.URLParam(r, "id")
	if raw == "" {
		raw = r.PathValue("id")
	}
	targetID, err := uuid.Parse(raw)
	if err != nil {
		httpx.WriteError(w, httpx.NotFound())
		return
	}

	var body struct {
		Role   *user.Role   `json:"role"`
		Status *user.Status `json:"status"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		httpx.WriteError(w, httpx.BadRequest("body tidak valid"))
		return
	}
	if body.Role == nil && body.Status == nil {
		httpx.WriteError(w, httpx.Validation(map[string]string{"role": "isi role atau status"}))
		return
	}

	updated, err := h.svc.UpdateAdmin(r.Context(), actor.ID, targetID, body.Role, body.Status)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.OK(w, adminUserJSON(updated))
}
