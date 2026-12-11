package httpapi

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"sumoslop/api/internal/httpapi/handlers"
	"sumoslop/api/internal/httpapi/middleware"
)

// Deps carries the collaborators the router needs.
type Deps struct {
	Health         func() error
	AllowedOrigins []string
}

// NewRouter wires every route the API exposes.
func NewRouter(deps Deps) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(middleware.Recover)
	r.Use(middleware.Origin(deps.AllowedOrigins))
	r.Get("/healthz", handlers.Health(deps.Health).ServeHTTP)
	r.Get("/readyz", handlers.Health(deps.Health).ServeHTTP)
	return r
}
