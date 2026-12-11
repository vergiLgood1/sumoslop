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

			origin := strings.TrimRight(r.Header.Get("Origin"), "/")
			if origin == "" {
				httpx.Fail(w, http.StatusForbidden, "origin tidak dikenal", nil)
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
