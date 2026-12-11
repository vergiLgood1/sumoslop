package httpapi

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"sumoslop/api/internal/httpapi/handlers"
	"sumoslop/api/internal/httpapi/middleware"
	"sumoslop/api/internal/payment"
)

// Deps carries the collaborators the router needs.
type Deps struct {
	Health         func() error
	AllowedOrigins []string
	Auth           *handlers.Auth
	Session        middleware.SessionReader
	CookieName     string
	Limiter        *middleware.Limiter
	Me             *handlers.Me
	Wallet         *handlers.Wallet
	Payment        *handlers.Payment
	Sandbox        *payment.SandboxPage
	Webhook        *handlers.Webhook
}

// NewRouter wires every route the API exposes.
func NewRouter(deps Deps) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(middleware.Recover)
	r.Use(middleware.Origin(deps.AllowedOrigins))

	if deps.Webhook != nil {
		r.Post("/api/v1/webhooks/payments", deps.Webhook.Payments)
	}

	if deps.Sandbox != nil {
		r.Get("/sandbox/pay/*", deps.Sandbox.Pay)
		r.Post("/sandbox/pay/*", deps.Sandbox.Complete)
	}

	r.Get("/healthz", handlers.Health(deps.Health).ServeHTTP)
	r.Get("/readyz", handlers.Health(deps.Health).ServeHTTP)

	r.Route("/api/v1", func(r chi.Router) {
		if deps.Auth == nil {
			return
		}
		r.Route("/auth", func(r chi.Router) {
			r.Post("/register", deps.Auth.Register)
			r.Post("/login", deps.Auth.Login)
			r.Post("/logout", deps.Auth.Logout)
			r.Get("/session", deps.Auth.Session)
		})

		r.Group(func(r chi.Router) {
			r.Use(middleware.RequireAuth(deps.Session, deps.CookieName))
			if deps.Me != nil {
				r.Get("/me", deps.Me.Get)
				r.Patch("/me", deps.Me.Patch)
				r.Post("/me/password", deps.Me.ChangePassword)
			}
			if deps.Wallet != nil {
				r.Get("/wallet", deps.Wallet.Balance)
				r.Get("/wallet/transactions", deps.Wallet.Transactions)
			}
			if deps.Payment != nil {
				r.Post("/topups", deps.Payment.Create)
				r.Get("/topups/{id}", deps.Payment.Get)
			}
		})
	})

	return r
}
