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
	Product        *handlers.Product
	Dashboard      *handlers.Dashboard
	Users          *handlers.Users
	AI             *handlers.AI
	Gateway        *handlers.Gateway
	Container      *handlers.Container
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

	if deps.Gateway != nil {
		r.Get("/v1/models", deps.Gateway.Models)
		r.Post("/v1/chat/completions", deps.Gateway.Chat)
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
			if deps.Product != nil {
				r.Get("/products", deps.Product.List)
				r.Get("/products/{id}", deps.Product.Get)
			}
			if deps.Dashboard != nil {
				r.Get("/dashboard/summary", deps.Dashboard.Summary)
			}
			if deps.AI != nil {
				r.Get("/ai/models", deps.AI.Models)
				r.Get("/ai/keys", deps.AI.ListKeys)
				r.Post("/ai/keys", deps.AI.CreateKey)
				r.Post("/ai/keys/{id}/rotate", deps.AI.RotateKey)
				r.Delete("/ai/keys/{id}", deps.AI.RevokeKey)
				r.Get("/ai/usage", deps.AI.Usage)
				r.Post("/ai/attachments", deps.AI.UploadAttachment)
				r.Delete("/ai/attachments/{id}", deps.AI.DeleteAttachment)
				r.Post("/ai/playground/chat", deps.AI.Playground)
			}
			if deps.Container != nil {
				r.Get("/container-templates", deps.Container.ListTemplates)
				r.Get("/containers", deps.Container.List)
				r.Post("/containers", deps.Container.Create)
				r.Get("/containers/{id}", deps.Container.Get)
				r.Post("/containers/{id}/start", deps.Container.Start)
				r.Post("/containers/{id}/stop", deps.Container.Stop)
				r.Post("/containers/{id}/restart", deps.Container.Restart)
				r.Delete("/containers/{id}", deps.Container.Delete)
			}

			if deps.Product != nil || deps.Users != nil {
				r.Group(func(r chi.Router) {
					r.Use(middleware.RequireAdmin(deps.Session, deps.CookieName))
					if deps.Product != nil {
						r.Post("/products", deps.Product.Create)
						r.Patch("/products/{id}", deps.Product.Update)
						r.Put("/products/{id}", deps.Product.Update)
						r.Delete("/products/{id}", deps.Product.Delete)
					}
					if deps.Users != nil {
						r.Get("/users", deps.Users.List)
						r.Patch("/users/{id}", deps.Users.Patch)
					}
				})
			}
		})
	})

	return r
}
