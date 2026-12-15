package handlers_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"sumoslop/api/internal/auth"
	"sumoslop/api/internal/config"
	"sumoslop/api/internal/httpapi/handlers"
	"sumoslop/api/internal/httpapi/middleware"
	"sumoslop/api/internal/user"
)

type fakeAuth struct{}

var fixedUser = user.User{
	ID:    uuid.MustParse("11111111-1111-1111-1111-111111111111"),
	Email: "a@b.c", Name: "A", Role: user.RoleUser, Status: user.StatusActive,
	CreatedAt: time.Now(), UpdatedAt: time.Now(),
}

func (fakeAuth) Register(ctx context.Context, in auth.RegisterInput) (*auth.Session, error) {
	return &auth.Session{RawToken: "tok", User: fixedUser, ExpiresAt: time.Now().Add(time.Hour)}, nil
}
func (fakeAuth) Login(ctx context.Context, email, password string) (*auth.Session, error) {
	return &auth.Session{RawToken: "tok", User: fixedUser, ExpiresAt: time.Now().Add(time.Hour)}, nil
}
func (fakeAuth) Logout(ctx context.Context, raw string) error { return nil }
func (fakeAuth) SessionByToken(ctx context.Context, raw string) (*auth.Session, error) {
	return &auth.Session{RawToken: raw, User: fixedUser, ExpiresAt: time.Now().Add(time.Hour)}, nil
}

type memCounter struct{ n map[string]int64 }

func (m *memCounter) Incr(ctx context.Context, key string, ttl time.Duration) (int64, error) {
	if m.n == nil {
		m.n = map[string]int64{}
	}
	m.n[key]++
	return m.n[key], nil
}

func newAuthServer(t *testing.T) (*memCounter, http.Handler) {
	t.Helper()
	return newAuthServerWithConfig(t, config.Config{SessionCookie: "sumoslop_session"})
}

func newAuthServerWithConfig(t *testing.T, cfg config.Config) (*memCounter, http.Handler) {
	t.Helper()
	counter := &memCounter{}
	h := handlers.NewAuth(fakeAuth{}, cfg, middleware.NewLimiter(counter))
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/auth/login", h.Login)
	mux.HandleFunc("POST /api/v1/auth/register", h.Register)
	mux.HandleFunc("POST /api/v1/auth/logout", h.Logout)
	mux.HandleFunc("GET /api/v1/auth/session", h.Session)
	return counter, mux
}

func TestLoginSetsHttpOnlyCookie(t *testing.T) {
	_, srv := newAuthServer(t)
	body := `{"email":"a@b.c","password":"password123"}`
	req := httptest.NewRequest("POST", "/api/v1/auth/login", strings.NewReader(body))
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body)
	}
	cookies := rec.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatal("no cookie")
	}
	c := cookies[0]
	if !c.HttpOnly || c.SameSite != http.SameSiteLaxMode || c.Path != "/" {
		t.Fatalf("cookie=%+v", c)
	}
	if !strings.Contains(rec.Body.String(), `"plan":"free"`) {
		t.Fatalf("body=%s", rec.Body)
	}
}

func TestLoginCookieNoneWhenConfigured(t *testing.T) {
	_, srv := newAuthServerWithConfig(t, config.Config{
		SessionCookie:   "sumoslop_session",
		AppEnv:          "production",
		SessionSameSite: "none",
	})
	body := `{"email":"a@b.c","password":"password123"}`
	req := httptest.NewRequest("POST", "/api/v1/auth/login", strings.NewReader(body))
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body)
	}
	c := rec.Result().Cookies()[0]
	if c.SameSite != http.SameSiteNoneMode || !c.Secure || !c.HttpOnly {
		t.Fatalf("cookie=%+v", c)
	}
}

func TestSessionWithoutCookieIs401(t *testing.T) {
	_, srv := newAuthServer(t)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest("GET", "/api/v1/auth/session", nil))
	if rec.Code != 401 {
		t.Fatalf("code=%d", rec.Code)
	}
}

func TestRateLimitBlocksSixthLogin(t *testing.T) {
	_, srv := newAuthServer(t)
	body := `{"email":"a@b.c","password":"password123"}`
	var last int
	for i := 0; i < 6; i++ {
		req := httptest.NewRequest("POST", "/api/v1/auth/login", strings.NewReader(body))
		req.RemoteAddr = "203.0.113.7:5555"
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		last = rec.Code
	}
	if last != 429 {
		t.Fatalf("sixth login code=%d", last)
	}
}

func TestLogoutClearsCookie(t *testing.T) {
	_, srv := newAuthServer(t)
	req := httptest.NewRequest("POST", "/api/v1/auth/logout", nil)
	req.AddCookie(&http.Cookie{Name: "sumoslop_session", Value: "tok"})
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("code=%d", rec.Code)
	}
	c := rec.Result().Cookies()[0]
	if c.MaxAge != -1 {
		t.Fatalf("cookie not cleared: %+v", c)
	}
}
