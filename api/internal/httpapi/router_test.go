package httpapi_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"sumoslop/api/internal/ai"
	"sumoslop/api/internal/auth"
	"sumoslop/api/internal/config"
	"sumoslop/api/internal/container"
	"sumoslop/api/internal/httpapi"
	"sumoslop/api/internal/httpapi/handlers"
	"sumoslop/api/internal/user"
)

type routerSession struct{}

func (routerSession) SessionByToken(ctx context.Context, raw string) (*auth.Session, error) {
	return &auth.Session{
		RawToken: raw,
		User: user.User{
			ID:    uuid.MustParse("11111111-1111-1111-1111-111111111111"),
			Email: "a@b.c", Name: "A", Role: user.RoleUser, Status: user.StatusActive,
			CreatedAt: time.Now(), UpdatedAt: time.Now(),
		},
		ExpiresAt: time.Now().Add(time.Hour),
	}, nil
}

type routerContainerService struct{}

func (routerContainerService) ListTemplates(ctx context.Context) ([]container.Template, error) {
	port := 80
	return []container.Template{{
		ID: "nginx", DisplayName: "Nginx Web Server", Description: "web",
		Image: "nginx:1.27-alpine", ContainerPort: &port,
		DefaultCPUMillis: 250, DefaultMemoryMB: 128, IsActive: true,
	}}, nil
}
func (routerContainerService) List(ctx context.Context, userID uuid.UUID) ([]container.Deployment, error) {
	return []container.Deployment{}, nil
}
func (routerContainerService) Get(ctx context.Context, userID, id uuid.UUID) (container.Deployment, error) {
	return container.Deployment{}, container.ErrNotFound
}
func (routerContainerService) Create(ctx context.Context, userID uuid.UUID, in container.CreateInput) (container.Deployment, error) {
	return container.Deployment{}, nil
}
func (routerContainerService) Start(ctx context.Context, userID, id uuid.UUID) (container.Deployment, error) {
	return container.Deployment{}, nil
}
func (routerContainerService) Stop(ctx context.Context, userID, id uuid.UUID) (container.Deployment, error) {
	return container.Deployment{}, nil
}
func (routerContainerService) Restart(ctx context.Context, userID, id uuid.UUID) (container.Deployment, error) {
	return container.Deployment{}, nil
}
func (routerContainerService) Delete(ctx context.Context, userID, id uuid.UUID) error {
	return nil
}

type routerGateway struct{}

func (routerGateway) AuthenticateKey(ctx context.Context, raw string) (ai.APIKey, error) {
	return ai.APIKey{}, ai.ErrUnauthorized
}
func (routerGateway) ListActiveModels(ctx context.Context) ([]ai.Model, error) {
	return []ai.Model{}, nil
}
func (routerGateway) GatewayChat(ctx context.Context, key ai.APIKey, input ai.ChatInput, idem string) (ai.ChatResult, error) {
	return ai.ChatResult{}, nil
}

func TestRouterExposesGatewayOutsideOriginCSRF(t *testing.T) {
	r := httpapi.NewRouter(httpapi.Deps{
		Gateway:        handlers.NewGateway(routerGateway{}, nil, 0),
		AllowedOrigins: []string{"http://localhost:5173"},
	})
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(`{}`))
	req.Header.Set("Origin", "http://evil.test")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body)
	}
	if !strings.Contains(rec.Body.String(), `"invalid_api_key"`) {
		t.Fatalf("body=%s", rec.Body)
	}
}

func TestRouterMountsContainerRoutesBehindAuth(t *testing.T) {
	r := httpapi.NewRouter(httpapi.Deps{
		AllowedOrigins: []string{"http://localhost:5173"},
		Auth:           handlers.NewAuth(nil, config.Config{}, nil),
		Session:        routerSession{},
		CookieName:     "sumoslop_session",
		Container:      handlers.NewContainer(routerContainerService{}, "localhost"),
	})

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/container-templates", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("no cookie code=%d body=%s", rec.Code, rec.Body)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/container-templates", nil)
	req.AddCookie(&http.Cookie{Name: "sumoslop_session", Value: "tok"})
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"id":"nginx"`) {
		t.Fatalf("templates code=%d body=%s", rec.Code, rec.Body)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/v1/containers", nil)
	req.AddCookie(&http.Cookie{Name: "sumoslop_session", Value: "tok"})
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"data":[]`) {
		t.Fatalf("containers code=%d body=%s", rec.Code, rec.Body)
	}

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/containers", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("containers no cookie code=%d body=%s", rec.Code, rec.Body)
	}
}
