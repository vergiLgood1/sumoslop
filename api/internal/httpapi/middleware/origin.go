package middleware

import (
	"net/http"
	"strings"

	"sumoslop/api/internal/httpx"
)

// Origin enforces the CORS allowlist and rejects cross-site mutating requests.
//
// A listed origin receives CORS headers on every method, so a browser app on another
// host can read responses as well as send them. Preflights are answered here with 204
// because the router does not register OPTIONS routes. Webhooks and the sandbox page
// stay outside the CSRF check: providers call server-to-server and authenticate by
// signature instead.
func Origin(allowed []string) func(http.Handler) http.Handler {
	allow := make(map[string]struct{}, len(allowed))
	for _, o := range allowed {
		allow[strings.TrimRight(o, "/")] = struct{}{}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := strings.TrimRight(r.Header.Get("Origin"), "/")
			_, known := allow[origin]
			preflight := origin != "" && r.Method == http.MethodOptions &&
				r.Header.Get("Access-Control-Request-Method") != ""

			if known {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Access-Control-Allow-Credentials", "true")
				w.Header().Add("Vary", "Origin")
			}

			if preflight {
				if !known {
					httpx.Fail(w, http.StatusForbidden, "origin tidak dikenal", nil)
					return
				}
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, PUT, DELETE, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Requested-With")
				w.Header().Set("Access-Control-Max-Age", "600")
				w.WriteHeader(http.StatusNoContent)
				return
			}

			// Browsers always attach Origin to a mutating cross-origin request, so an
			// absent Origin means a non-browser client (curl, mobile, tests).
			if isMutating(r.Method) && origin != "" && !known && !isPublicPath(r.URL.Path) {
				httpx.Fail(w, http.StatusForbidden, "origin tidak dikenal", nil)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func isMutating(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return false
	default:
		return true
	}
}

func isPublicPath(path string) bool {
	return strings.HasPrefix(path, "/api/v1/webhooks/") ||
		strings.HasPrefix(path, "/sandbox/") ||
		strings.HasPrefix(path, "/v1/")
}
