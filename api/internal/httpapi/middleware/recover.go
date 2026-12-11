package middleware

import (
	"log/slog"
	"net/http"
	"runtime/debug"

	"sumoslop/api/internal/httpx"
)

// Recover converts a panic into a 500 envelope and logs the stack with its request id.
func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				slog.Error("panic", "request_id", RequestIDFrom(r.Context()), "panic", rec,
					"stack", string(debug.Stack()))
				httpx.Fail(w, http.StatusInternalServerError, "terjadi kesalahan pada server", nil)
			}
		}()
		next.ServeHTTP(w, r)
	})
}
