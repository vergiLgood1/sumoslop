package httpapi_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"sumoslop/api/internal/ai"
	"sumoslop/api/internal/httpapi"
	"sumoslop/api/internal/httpapi/handlers"
)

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
