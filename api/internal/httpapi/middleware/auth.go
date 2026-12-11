package middleware

import (
	"context"
	"net/http"

	"sumoslop/api/internal/auth"
	"sumoslop/api/internal/httpx"
	"sumoslop/api/internal/user"
)

// SessionReader resolves a raw session token to its session.
type SessionReader interface {
	SessionByToken(ctx context.Context, rawToken string) (*auth.Session, error)
}

// RequireAuth rejects requests without a valid session cookie.
func RequireAuth(svc SessionReader, cookieName string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c, err := r.Cookie(cookieName)
			if err != nil || c.Value == "" {
				httpx.WriteError(w, httpx.Unauthorized())
				return
			}
			session, err := svc.SessionByToken(r.Context(), c.Value)
			if err != nil {
				httpx.WriteError(w, err)
				return
			}
			ctx := context.WithValue(r.Context(), CtxUser, session.User)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireAdmin requires an authenticated admin.
func RequireAdmin(svc SessionReader, cookieName string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return RequireAuth(svc, cookieName)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			u, ok := UserFrom(r.Context())
			if !ok || u.Role != user.RoleAdmin {
				httpx.WriteError(w, httpx.Forbidden())
				return
			}
			next.ServeHTTP(w, r)
		}))
	}
}

// UserFrom returns the authenticated user stored in the context.
func UserFrom(ctx context.Context) (user.User, bool) {
	u, ok := ctx.Value(CtxUser).(user.User)
	return u, ok
}
