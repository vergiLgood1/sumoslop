package middleware

import (
	"net/http"
	"strings"

	"sumoslop/api/internal/httpx"
)

// Origin rejects mutating requests whose Origin is not allowlisted. Webhooks are exempt
// because providers call server-to-server and authenticate by signature instead.
func Origin(allowed []string) func(http.Handler) http.Handler {
	allow := make(map[string]struct{}, len(allowed))
	for _, o := range allowed {
		allow[strings.TrimRight(o, "/")] = struct{}{}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodGet || r.Method == http.MethodHead || r.Method == http.MethodOptions {
				next.ServeHTTP(w, r)
				return
			}
			if strings.HasPrefix(r.URL.Path, "/api/v1/webhooks/") || strings.HasPrefix(r.URL.Path, "/sandbox/") {
				next.ServeHTTP(w, r)
				return
			}

			// Browsers always attach Origin to a mutating cross-origin request, so an
			// absent Origin means a non-browser client (curl, mobile, tests). SameSite=Lax
			// already blocks the cross-site cookie case, so only a present-and-unknown
			// Origin is rejected.
			origin := strings.TrimRight(r.Header.Get("Origin"), "/")
			if origin == "" {
				next.ServeHTTP(w, r)
				return
			}
			if _, ok := allow[origin]; !ok {
				httpx.Fail(w, http.StatusForbidden, "origin tidak dikenal", nil)
				return
			}
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			next.ServeHTTP(w, r)
		})
	}
}
