package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"sumoslop/api/internal/ai"
	"sumoslop/api/internal/httpapi/middleware"
	"sumoslop/api/internal/httpx"
)

// GatewayService is the OpenAI-compatible gateway's domain surface.
type GatewayService interface {
	AuthenticateKey(ctx context.Context, raw string) (ai.APIKey, error)
	ListActiveModels(ctx context.Context) ([]ai.Model, error)
	GatewayChat(ctx context.Context, key ai.APIKey, input ai.ChatInput, idempotencyKey string) (ai.ChatResult, error)
}

// Gateway serves /v1/models and /v1/chat/completions with Bearer API keys.
type Gateway struct {
	svc       GatewayService
	limiter   *middleware.Limiter
	rateLimit int
}

// NewGateway builds the gateway handler set.
func NewGateway(svc GatewayService, limiter *middleware.Limiter, rateLimit int) *Gateway {
	return &Gateway{svc: svc, limiter: limiter, rateLimit: rateLimit}
}

func writeGatewayJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeGatewayError(w http.ResponseWriter, status int, typ, code, message string) {
	writeGatewayJSON(w, status, map[string]any{
		"error": map[string]any{
			"message": message,
			"type":    typ,
			"param":   nil,
			"code":    code,
		},
	})
}

func gatewayInternalError(w http.ResponseWriter) {
	writeGatewayError(w, http.StatusInternalServerError, "server_error", "internal_error", "terjadi kesalahan pada server")
}

func bearerToken(r *http.Request) (string, bool) {
	header := r.Header.Get("Authorization")
	if header == "" || !strings.HasPrefix(header, "Bearer ") {
		return "", false
	}
	raw := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
	if raw == "" {
		return "", false
	}
	return raw, true
}

func (h *Gateway) authorize(w http.ResponseWriter, r *http.Request) (ai.APIKey, bool) {
	raw, ok := bearerToken(r)
	if !ok {
		writeGatewayError(w, http.StatusUnauthorized, "authentication_error", "invalid_api_key", "API key tidak valid")
		return ai.APIKey{}, false
	}
	key, err := h.svc.AuthenticateKey(r.Context(), raw)
	if err != nil {
		if errors.Is(err, ai.ErrUnauthorized) {
			writeGatewayError(w, http.StatusUnauthorized, "authentication_error", "invalid_api_key", "API key tidak valid")
		} else {
			gatewayInternalError(w)
		}
		return ai.APIKey{}, false
	}
	if h.limiter != nil && h.rateLimit > 0 {
		allowed, retry := h.limiter.Allow(r.Context(), "ai:gateway:"+key.ID.String(), h.rateLimit, time.Minute)
		if !allowed {
			w.Header().Set("Retry-After", strconv.Itoa(retry))
			writeGatewayError(w, http.StatusTooManyRequests, "rate_limit_error", "rate_limit_exceeded", "terlalu banyak permintaan")
			return ai.APIKey{}, false
		}
	}
	return key, true
}

// Models serves GET /v1/models.
func (h *Gateway) Models(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.authorize(w, r); !ok {
		return
	}
	models, err := h.svc.ListActiveModels(r.Context())
	if err != nil {
		gatewayInternalError(w)
		return
	}
	data := make([]map[string]any, 0, len(models))
	for _, m := range models {
		data = append(data, map[string]any{
			"id":       m.ID,
			"object":   "model",
			"created":  m.CreatedAt.UTC().Unix(),
			"owned_by": "sumoslop",
		})
	}
	writeGatewayJSON(w, http.StatusOK, map[string]any{"object": "list", "data": data})
}

func gatewayErrorFor(w http.ResponseWriter, err error) {
	var ve *ai.ValidationError
	if errors.As(err, &ve) {
		message := ve.Message
		if message == "" {
			message = "data tidak valid"
		}
		writeGatewayError(w, http.StatusBadRequest, "invalid_request_error", ve.Code, message)
		return
	}
	var apiErr *httpx.Error
	if errors.As(err, &apiErr) {
		writeGatewayError(w, http.StatusBadRequest, "invalid_request_error", ai.CodeInvalidRequest, apiErr.Message)
		return
	}
	switch {
	case errors.Is(err, ai.ErrModelNotFound):
		writeGatewayError(w, http.StatusNotFound, "invalid_request_error", ai.CodeModelNotFound, "model tidak ditemukan")
	case errors.Is(err, ai.ErrInsufficientBalance):
		writeGatewayError(w, http.StatusPaymentRequired, "insufficient_quota", ai.CodeInsufficientBalance, "saldo tidak mencukupi")
	case errors.Is(err, ai.ErrIdempotencyReused):
		writeGatewayError(w, http.StatusConflict, "invalid_request_error", ai.CodeIdempotencyReused, "Idempotency-Key sudah pernah digunakan")
	case errors.Is(err, ai.ErrContextLength):
		writeGatewayError(w, http.StatusBadRequest, "invalid_request_error", ai.CodeContextLength, "prompt melebihi batas context model")
	case errors.Is(err, ai.ErrInvalidUsage):
		writeGatewayError(w, http.StatusBadGateway, "upstream_error", "upstream_error", "provider AI mengembalikan usage tidak valid")
	case errors.Is(err, ai.ErrUpstream):
		writeGatewayError(w, http.StatusBadGateway, "upstream_error", "upstream_error", "provider AI gagal merespons")
	case errors.Is(err, ai.ErrUnauthorized):
		writeGatewayError(w, http.StatusUnauthorized, "authentication_error", "invalid_api_key", "API key tidak valid")
	default:
		gatewayInternalError(w)
	}
}

// Chat serves POST /v1/chat/completions.
func (h *Gateway) Chat(w http.ResponseWriter, r *http.Request) {
	key, ok := h.authorize(w, r)
	if !ok {
		return
	}
	in, err := decodeChatInput(w, r)
	if err != nil {
		gatewayErrorFor(w, err)
		return
	}
	res, err := h.svc.GatewayChat(r.Context(), key, in, r.Header.Get("Idempotency-Key"))
	if err != nil {
		gatewayErrorFor(w, err)
		return
	}
	writeGatewayJSON(w, http.StatusOK, completionPayload(res, false))
}
