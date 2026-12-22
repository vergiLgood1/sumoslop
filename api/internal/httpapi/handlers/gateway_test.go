package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"sumoslop/api/internal/ai"
	"sumoslop/api/internal/httpapi/handlers"
	"sumoslop/api/internal/httpapi/middleware"
)

type fakeGatewayService struct {
	key        ai.APIKey
	models     []ai.Model
	result     ai.ChatResult
	chatErr    error
	calls      int
	lastRawKey string
	lastKey    ai.APIKey
	lastInput  ai.ChatInput
	lastIdem   string
}

func (f *fakeGatewayService) AuthenticateKey(ctx context.Context, raw string) (ai.APIKey, error) {
	f.lastRawKey = raw
	if raw != "sk-test-valid" {
		return ai.APIKey{}, ai.ErrUnauthorized
	}
	return f.key, nil
}
func (f *fakeGatewayService) ListActiveModels(ctx context.Context) ([]ai.Model, error) {
	return f.models, nil
}
func (f *fakeGatewayService) GatewayChat(ctx context.Context, key ai.APIKey, input ai.ChatInput, idem string) (ai.ChatResult, error) {
	f.calls++
	f.lastKey = key
	f.lastInput = input
	f.lastIdem = idem
	return f.result, f.chatErr
}

func gatewayFixture() *fakeGatewayService {
	return &fakeGatewayService{
		key: ai.APIKey{ID: uuid.MustParse("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"), UserID: fixedUser.ID, Name: "prod"},
		models: []ai.Model{{
			ID: "gpt-4o-mini", DisplayName: "GPT-4o mini", UpstreamModel: "gpt-4o-mini",
			ContextWindow: 128000, MaxOutputTokens: 16384,
			CreatedAt: time.Unix(1766000000, 0).UTC(), IsActive: true,
		}},
		result: ai.ChatResult{
			ID:      uuid.MustParse("dddddddd-dddd-dddd-dddd-dddddddddddd"),
			Created: time.Unix(1766000000, 0).UTC(), Model: "gpt-4o-mini",
			Content: "halo juga", FinishReason: "stop", PromptTokens: 100, CompletionTokens: 50,
		},
	}
}

func newGatewayServer(fake *fakeGatewayService, limit int) http.Handler {
	g := handlers.NewGateway(fake, middleware.NewLimiter(&memCounter{}), limit)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/models", g.Models)
	mux.HandleFunc("POST /v1/chat/completions", g.Chat)
	return mux
}

func gatewayRequest(method, path, token, body string) *http.Request {
	var req *http.Request
	if body == "" {
		req = httptest.NewRequest(method, path, nil)
	} else {
		req = httptest.NewRequest(method, path, strings.NewReader(body))
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return req
}

func TestGatewayModelsShape(t *testing.T) {
	rec := httptest.NewRecorder()
	newGatewayServer(gatewayFixture(), 0).ServeHTTP(rec, gatewayRequest("GET", "/v1/models", "sk-test-valid", ""))
	if rec.Code != 200 {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body)
	}
	body := decodeBody(t, rec)
	if body["object"] != "list" {
		t.Fatalf("body=%s", rec.Body)
	}
	if _, enveloped := body["success"]; enveloped {
		t.Fatalf("gateway must not use envelope: %s", rec.Body)
	}
	item := body["data"].([]any)[0].(map[string]any)
	if item["id"] != "gpt-4o-mini" || item["object"] != "model" ||
		item["created"].(float64) != 1766000000 || item["owned_by"] != "sumoslop" {
		t.Fatalf("item=%v", item)
	}
}

func TestGatewayChatShapeAndHeaders(t *testing.T) {
	fake := gatewayFixture()
	req := gatewayRequest("POST", "/v1/chat/completions", "sk-test-valid",
		`{"model":"gpt-4o-mini","messages":[{"role":"user","content":"halo"}],"temperature":0.5}`)
	req.Header.Set("Idempotency-Key", " retry-1 ")
	rec := httptest.NewRecorder()
	newGatewayServer(fake, 0).ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body)
	}
	body := decodeBody(t, rec)
	if body["id"] != "chatcmpl-dddddddd-dddd-dddd-dddd-dddddddddddd" || body["object"] != "chat.completion" ||
		body["model"] != "gpt-4o-mini" || body["created"].(float64) != 1766000000 {
		t.Fatalf("body=%s", rec.Body)
	}
	if _, hasCost := body["cost"]; hasCost {
		t.Fatalf("gateway response must not include cost: %s", rec.Body)
	}
	choices := body["choices"].([]any)
	msg := choices[0].(map[string]any)["message"].(map[string]any)
	if msg["role"] != "assistant" || msg["content"] != "halo juga" {
		t.Fatalf("choices=%v", choices)
	}
	usage := body["usage"].(map[string]any)
	if usage["prompt_tokens"].(float64) != 100 || usage["completion_tokens"].(float64) != 50 ||
		usage["total_tokens"].(float64) != 150 {
		t.Fatalf("usage=%v", usage)
	}
	if fake.lastRawKey != "sk-test-valid" || fake.lastKey.ID != fake.key.ID ||
		fake.lastInput.Temperature == nil || *fake.lastInput.Temperature != 0.5 || fake.lastIdem != " retry-1 " {
		t.Fatalf("svc args raw=%q key=%+v input=%+v idem=%q", fake.lastRawKey, fake.lastKey, fake.lastInput, fake.lastIdem)
	}
}

func TestGatewayAuthErrors(t *testing.T) {
	srv := newGatewayServer(gatewayFixture(), 0)
	for _, tc := range []struct {
		name, header string
	}{
		{"missing", ""},
		{"basic", "Basic abc"},
		{"empty bearer", "Bearer   "},
		{"wrong key", "Bearer sk-wrong"},
		{"cookie only", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := gatewayRequest("GET", "/v1/models", "", "")
			if tc.header != "" {
				req.Header.Set("Authorization", tc.header)
			}
			if tc.name == "cookie only" {
				req.AddCookie(&http.Cookie{Name: "sumoslop_session", Value: "tok"})
			}
			rec := httptest.NewRecorder()
			srv.ServeHTTP(rec, req)
			if rec.Code != 401 {
				t.Fatalf("code=%d body=%s", rec.Code, rec.Body)
			}
			errBody := decodeBody(t, rec)["error"].(map[string]any)
			if errBody["type"] != "authentication_error" || errBody["code"] != "invalid_api_key" || errBody["param"] != nil {
				t.Fatalf("error=%v", errBody)
			}
		})
	}
}

func TestGatewayErrorMappings(t *testing.T) {
	cases := []struct {
		name   string
		err    error
		status int
		typ    string
		code   string
	}{
		{"model not found", ai.ErrModelNotFound, 404, "invalid_request_error", "model_not_found"},
		{"insufficient", ai.ErrInsufficientBalance, 402, "insufficient_quota", "insufficient_balance"},
		{"idempotency", ai.ErrIdempotencyReused, 409, "invalid_request_error", "idempotency_key_reused"},
		{"context", ai.ErrContextLength, 400, "invalid_request_error", "context_length_exceeded"},
		{"upstream", ai.ErrUpstream, 502, "upstream_error", "upstream_error"},
		{"invalid usage", ai.ErrInvalidUsage, 502, "upstream_error", "upstream_error"},
		{"stream", &ai.ValidationError{Code: ai.CodeUnsupportedParameter, Message: "streaming tidak didukung", Fields: map[string]string{"stream": "streaming tidak didukung"}}, 400, "invalid_request_error", "unsupported_parameter"},
		{"attachments unsupported", &ai.ValidationError{Code: ai.CodeUnsupportedParameter, Message: "lampiran tidak didukung di gateway", Fields: map[string]string{"attachments": "lampiran tidak didukung di gateway"}}, 400, "invalid_request_error", "unsupported_parameter"},
		{"invalid field", &ai.ValidationError{Code: ai.CodeInvalidRequest, Message: "data tidak valid", Fields: map[string]string{"max_tokens": "di luar batas"}}, 400, "invalid_request_error", "invalid_request"},
		{"internal leak", errors.New("secret db detail"), 500, "server_error", "internal_error"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fake := gatewayFixture()
			fake.chatErr = tc.err
			rec := httptest.NewRecorder()
			newGatewayServer(fake, 0).ServeHTTP(rec,
				gatewayRequest("POST", "/v1/chat/completions", "sk-test-valid",
					`{"model":"gpt-4o-mini","messages":[{"role":"user","content":"halo"}]}`))
			if rec.Code != tc.status {
				t.Fatalf("code=%d want %d body=%s", rec.Code, tc.status, rec.Body)
			}
			errBody := decodeBody(t, rec)["error"].(map[string]any)
			if errBody["type"] != tc.typ || errBody["code"] != tc.code || errBody["param"] != nil {
				t.Fatalf("error=%v", errBody)
			}
			if tc.status == 500 && strings.Contains(rec.Body.String(), "secret") {
				t.Fatalf("internal error leaked: %s", rec.Body)
			}
		})
	}
}

func TestGatewayMalformedAndOversizedBodies(t *testing.T) {
	srv := newGatewayServer(gatewayFixture(), 0)
	for _, body := range []string{`{"model":`, `{"model":"m","messages":[{"role":"user","content":[1]}]}`, `[]`} {
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, gatewayRequest("POST", "/v1/chat/completions", "sk-test-valid", body))
		if rec.Code != 400 {
			t.Fatalf("body=%q code=%d body=%s", body, rec.Code, rec.Body)
		}
		errBody := decodeBody(t, rec)["error"].(map[string]any)
		if errBody["code"] != "invalid_request" {
			t.Fatalf("error=%v", errBody)
		}
	}

	large := `{"model":"gpt-4o-mini","messages":[{"role":"user","content":"` + strings.Repeat("a", 1<<20+10) + `"}]}`
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, gatewayRequest("POST", "/v1/chat/completions", "sk-test-valid", large))
	if rec.Code != 400 {
		t.Fatalf("oversized code=%d body=%s", rec.Code, rec.Body)
	}
	if strings.Contains(rec.Body.String(), strings.Repeat("a", 20)) {
		t.Fatal("oversized body reflected")
	}
}

func TestGatewayRateLimit(t *testing.T) {
	fake := gatewayFixture()
	srv := newGatewayServer(fake, 1)
	body := `{"model":"gpt-4o-mini","messages":[{"role":"user","content":"halo"}]}`
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, gatewayRequest("POST", "/v1/chat/completions", "sk-test-valid", body))
	if rec.Code != 200 {
		t.Fatalf("first code=%d body=%s", rec.Code, rec.Body)
	}
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, gatewayRequest("POST", "/v1/chat/completions", "sk-test-valid", body))
	if rec.Code != 429 || rec.Header().Get("Retry-After") == "" {
		t.Fatalf("second code=%d retry=%q body=%s", rec.Code, rec.Header().Get("Retry-After"), rec.Body)
	}
	errBody := decodeBody(t, rec)["error"].(map[string]any)
	if errBody["type"] != "rate_limit_error" || errBody["code"] != "rate_limit_exceeded" {
		t.Fatalf("error=%v", errBody)
	}
	if fake.calls != 1 {
		t.Fatalf("calls=%d", fake.calls)
	}
}

func TestGatewayChatInvalidIdempotencyLength(t *testing.T) {
	fake := gatewayFixture()
	fake.chatErr = &ai.ValidationError{Code: ai.CodeInvalidRequest, Fields: map[string]string{"Idempotency-Key": "terlalu panjang"}}
	req := gatewayRequest("POST", "/v1/chat/completions", "sk-test-valid",
		`{"model":"gpt-4o-mini","messages":[{"role":"user","content":"halo"}]}`)
	req.Header.Set("Idempotency-Key", strings.Repeat("x", 129))
	rec := httptest.NewRecorder()
	newGatewayServer(fake, 0).ServeHTTP(rec, req)
	if rec.Code != 400 {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body)
	}
	var compact bytes.Buffer
	if err := json.Compact(&compact, rec.Body.Bytes()); err != nil {
		t.Fatal(err)
	}
}
