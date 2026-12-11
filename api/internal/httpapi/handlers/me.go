package handlers

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/google/uuid"

	"sumoslop/api/internal/httpapi/middleware"
	"sumoslop/api/internal/httpx"
	"sumoslop/api/internal/user"
)

// UserService is the account surface the handlers need.
type UserService interface {
	Get(ctx context.Context, id uuid.UUID) (user.User, error)
	UpdateProfile(ctx context.Context, id uuid.UUID, in user.UpdateInput) (user.User, error)
}

// PasswordService changes a password for the current session.
type PasswordService interface {
	ChangePassword(ctx context.Context, userID uuid.UUID, oldPass, newPass, currentToken string) error
}

// Me bundles the profile handlers.
type Me struct {
	users    UserService
	password PasswordService
	cookie   string
}

// NewMe builds the profile handler set.
func NewMe(users UserService, password PasswordService, cookieName string) *Me {
	return &Me{users: users, password: password, cookie: cookieName}
}

func userJSON(u user.User) map[string]any {
	return map[string]any{
		"id": u.ID, "email": u.Email, "name": u.Name, "role": string(u.Role),
		"status": string(u.Status), "image_url": u.ImageURL,
		"created_at": u.CreatedAt, "updated_at": u.UpdatedAt,
	}
}

// Get returns the signed-in account.
func (h *Me) Get(w http.ResponseWriter, r *http.Request) {
	u, ok := middleware.UserFrom(r.Context())
	if !ok {
		httpx.WriteError(w, httpx.Unauthorized())
		return
	}
	httpx.OK(w, userJSON(u))
}

// Patch updates name and avatar URL.
func (h *Me) Patch(w http.ResponseWriter, r *http.Request) {
	u, ok := middleware.UserFrom(r.Context())
	if !ok {
		httpx.WriteError(w, httpx.Unauthorized())
		return
	}
	var body struct {
		Name     *string `json:"name"`
		ImageURL *string `json:"image_url"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		httpx.WriteError(w, httpx.BadRequest("body tidak valid"))
		return
	}
	updated, err := h.users.UpdateProfile(r.Context(), u.ID, user.UpdateInput{Name: body.Name, ImageURL: body.ImageURL})
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.OK(w, userJSON(updated))
}

// ChangePassword verifies the old password and stores a new one.
func (h *Me) ChangePassword(w http.ResponseWriter, r *http.Request) {
	u, ok := middleware.UserFrom(r.Context())
	if !ok {
		httpx.WriteError(w, httpx.Unauthorized())
		return
	}
	var body struct {
		OldPassword string `json:"old_password"`
		NewPassword string `json:"new_password"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		httpx.WriteError(w, httpx.BadRequest("body tidak valid"))
		return
	}
	current := ""
	if c, err := r.Cookie(h.cookie); err == nil {
		current = c.Value
	}
	if err := h.password.ChangePassword(r.Context(), u.ID, body.OldPassword, body.NewPassword, current); err != nil {
		httpx.WriteError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
