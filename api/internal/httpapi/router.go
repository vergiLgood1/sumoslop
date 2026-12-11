package httpapi

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"sumoslop/api/internal/httpapi/handlers"
)

// Deps carries the collaborators the router needs.
type Deps struct {
	Health func() error
}

// NewRouter wires every route the API exposes.
func NewRouter(deps Deps) http.Handler {
	r := chi.NewRouter()
	r.Get("/healthz", handlers.Health(deps.Health).ServeHTTP)
	r.Get("/readyz", handlers.Health(deps.Health).ServeHTTP)
	return r
}
