package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"

	"sumoslop/api/internal/auth"
	"sumoslop/api/internal/config"
	"sumoslop/api/internal/httpx"
	"sumoslop/api/internal/httpapi/middleware"
	"sumoslop/api/internal/user"
)

// AuthService is the slice of the auth service the handlers need.
type AuthService interface {
	Register(ctx context.Context, in auth.RegisterInput) (*auth.Session, error)
	Login(ctx context.Context, email, password string) (*auth.Session, error)
	Logout(ctx context.Context, rawToken string) error
	SessionByToken(ctx context.Context, rawToken string) (*auth.Session, error)
}

// Auth bundles the authentication handlers.
type Auth struct {
	svc     AuthService
	cfg     config.Config
	limiter *middleware.Limiter
}

// NewAuth builds the auth handler set.
func NewAuth(svc AuthService, cfg config.Config, limiter *middleware.Limiter) *Auth {
	return &Auth{svc: svc, cfg: cfg, limiter: limiter}
}

type sessionPayload struct {
	user.User
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	Role      string    `json:"role"`
	Status    string    `json:"status"`
	ImageURL  *string   `json:"image_url"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type sessionEnvelope struct {
	User         sessionPayload `json:"user"`
	Plan         string         `json:"plan"`
	Permissions  []string       `json:"permissions"`
	Organization orgPayload     `json:"organization"`
}

type orgPayload struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

func toEnvelope(u user.User) sessionEnvelope {
	perms := []string{}
	if u.Role == user.RoleAdmin {
		perms = append(perms, "admin:all")
	}
	return sessionEnvelope{
		User: sessionPayload{
			ID: u.ID, Email: u.Email, Name: u.Name, Role: string(u.Role),
			Status: string(u.Status), ImageURL: u.ImageURL,
			CreatedAt: u.CreatedAt, UpdatedAt: u.UpdatedAt,
		},
		Plan:        "free",
		Permissions: perms,
		Organization: orgPayload{
			ID: "personal-" + u.ID.String(), Name: "Personal", Slug: "personal",
		},
	}
}

// Register creates an account and starts a session.
func (h *Auth) Register(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email    string `json:"email"`
		Name     string `json:"name"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&in); err != nil {
		httpx.WriteError(w, httpx.BadRequest("body tidak valid"))
		return
	}

	if ok, retry := h.limiter.Allow(r.Context(), "rl:register:"+middleware.ClientIP(r), 3, time.Minute); !ok {
		w.Header().Set("Retry-After", itoa(retry))
		httpx.WriteError(w, httpx.TooMany())
		return
	}

	session, err := h.svc.Register(r.Context(), auth.RegisterInput{Email: in.Email, Name: in.Name, Password: in.Password})
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	h.setCookie(w, session)
	httpx.OK(w, toEnvelope(session.User))
}

// Login verifies credentials and starts a session.
func (h *Auth) Login(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&in); err != nil {
		httpx.WriteError(w, httpx.BadRequest("body tidak valid"))
		return
	}

	key := "rl:login:" + middleware.ClientIP(r) + ":" + in.Email
	if ok, retry := h.limiter.Allow(r.Context(), key, 5, time.Minute); !ok {
		w.Header().Set("Retry-After", itoa(retry))
		httpx.WriteError(w, httpx.TooMany())
		return
	}

	session, err := h.svc.Login(r.Context(), in.Email, in.Password)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	h.setCookie(w, session)
	httpx.OK(w, toEnvelope(session.User))
}

// Logout clears the session and the cookie.
func (h *Auth) Logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(h.cfg.SessionCookie); err == nil {
		_ = h.svc.Logout(r.Context(), c.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name:     h.cfg.SessionCookie,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   h.cfg.AppEnv == "production",
		SameSite: http.SameSiteLaxMode,
	})
	httpx.OK(w, map[string]bool{"signed_out": true})
}

// Session reports the current user or 401.
func (h *Auth) Session(w http.ResponseWriter, r *http.Request) {
	c, err := r.Cookie(h.cfg.SessionCookie)
	if err != nil || c.Value == "" {
		httpx.WriteError(w, httpx.Unauthorized())
		return
	}
	session, err := h.svc.SessionByToken(r.Context(), c.Value)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.OK(w, toEnvelope(session.User))
}

func (h *Auth) setCookie(w http.ResponseWriter, s *auth.Session) {
	http.SetCookie(w, &http.Cookie{
		Name:     h.cfg.SessionCookie,
		Value:    s.RawToken,
		Path:     "/",
		Expires:  s.ExpiresAt,
		HttpOnly: true,
		Secure:   h.cfg.AppEnv == "production",
		SameSite: http.SameSiteLaxMode,
	})
}

func itoa(n int) string {
	if n <= 0 {
		n = 60
	}
	return strconv.Itoa(n)
}
