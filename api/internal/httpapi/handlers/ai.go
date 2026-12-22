package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"sumoslop/api/internal/ai"
	"sumoslop/api/internal/httpapi/middleware"
	"sumoslop/api/internal/httpx"
)

// AIService is the console-facing AI domain surface.
type AIService interface {
	ListActiveModels(ctx context.Context) ([]ai.Model, error)
	ListKeys(ctx context.Context, userID uuid.UUID) ([]ai.APIKey, error)
	CreateKey(ctx context.Context, userID uuid.UUID, name string) (ai.APIKeyWithRaw, error)
	RotateKey(ctx context.Context, userID, keyID uuid.UUID) (ai.APIKeyWithRaw, error)
	RevokeKey(ctx context.Context, userID, keyID uuid.UUID) (ai.APIKey, error)
	ListUsage(ctx context.Context, userID uuid.UUID, page, limit int) ([]ai.Usage, int, error)
	PlaygroundChat(ctx context.Context, userID uuid.UUID, input ai.ChatInput) (ai.ChatResult, error)
	UploadAttachment(ctx context.Context, userID uuid.UUID, filename string, data []byte) (ai.Attachment, error)
	DeleteAttachment(ctx context.Context, userID, attachmentID uuid.UUID) error
}

// AI bundles the console AI Marketplace handlers.
type AI struct {
	svc       AIService
	limiter   *middleware.Limiter
	rateLimit int
}

// NewAI builds the console AI handler set.
func NewAI(svc AIService) *AI { return &AI{svc: svc} }

// WithRateLimit attaches the per-user playground limiter. Limit <= 0 disables it.
func (h *AI) WithRateLimit(limiter *middleware.Limiter, limit int) *AI {
	h.limiter = limiter
	h.rateLimit = limit
	return h
}

func writeAIError(w http.ResponseWriter, err error) {
	var ve *ai.ValidationError
	if errors.As(err, &ve) {
		fields := make(map[string]string, len(ve.Fields)+1)
		for k, v := range ve.Fields {
			fields[k] = v
		}
		fields["code"] = ve.Code
		httpx.Fail(w, http.StatusUnprocessableEntity, ve.Error(), fields)
		return
	}
	switch {
	case errors.Is(err, ai.ErrInvalidUsage):
		httpx.WriteError(w, httpx.BadGateway("pemakaian token dari provider tidak valid"))
	case errors.Is(err, ai.ErrContextLength):
		httpx.Fail(w, http.StatusUnprocessableEntity, "prompt melebihi batas context model",
			map[string]string{"code": ai.CodeContextLength})
	case errors.Is(err, ai.ErrInsufficientBalance):
		httpx.WriteError(w, httpx.PaymentRequired(""))
	case errors.Is(err, ai.ErrIdempotencyReused):
		httpx.WriteError(w, httpx.Conflict("Idempotency-Key sudah pernah digunakan"))
	case errors.Is(err, ai.ErrModelNotFound), errors.Is(err, ai.ErrNotFound):
		httpx.WriteError(w, httpx.NotFound())
	case errors.Is(err, ai.ErrKeyRevoked):
		httpx.WriteError(w, httpx.Conflict("API key sudah dicabut"))
	case errors.Is(err, ai.ErrUnauthorized):
		httpx.WriteError(w, httpx.Unauthorized())
	case errors.Is(err, ai.ErrUpstream):
		httpx.WriteError(w, httpx.BadGateway(""))
	default:
		httpx.WriteError(w, err)
	}
}

func apiKeyJSON(k ai.APIKey) map[string]any {
	return map[string]any{
		"id":           k.ID,
		"name":         k.Name,
		"key_hint":     k.KeyHint,
		"status":       k.Status(),
		"created_at":   k.CreatedAt,
		"last_used_at": k.LastUsedAt,
		"revoked_at":   k.RevokedAt,
	}
}

func apiKeyWithRawJSON(k ai.APIKeyWithRaw) map[string]any {
	out := apiKeyJSON(k.APIKey)
	out["key"] = k.Raw
	return out
}

func usageJSON(u ai.Usage) map[string]any {
	return map[string]any{
		"id":                u.ID,
		"model_id":          u.ModelID,
		"channel":           u.Channel,
		"api_key_id":        u.APIKeyID,
		"status":            u.Status,
		"prompt_tokens":     u.PromptTokens,
		"completion_tokens": u.CompletionTokens,
		"total_tokens":      u.TotalTokens(),
		"cost":              u.Cost,
		"failure_code":      u.FailureCode,
		"created_at":        u.CreatedAt,
		"completed_at":      u.CompletedAt,
	}
}

func completionPayload(res ai.ChatResult, includeCost bool) map[string]any {
	created := res.Created.UTC().Unix()
	out := map[string]any{
		"id":      "chatcmpl-" + res.ID.String(),
		"object":  "chat.completion",
		"created": created,
		"model":   res.Model,
		"choices": []map[string]any{{
			"index": 0,
			"message": map[string]any{
				"role":    "assistant",
				"content": res.Content,
			},
			"finish_reason": res.FinishReason,
		}},
		"usage": map[string]any{
			"prompt_tokens":     res.PromptTokens,
			"completion_tokens": res.CompletionTokens,
			"total_tokens":      res.PromptTokens + res.CompletionTokens,
		},
	}
	if includeCost {
		out["cost"] = res.Cost
	}
	return out
}

func decodeChatInput(w http.ResponseWriter, r *http.Request) (ai.ChatInput, error) {
	var in ai.ChatInput
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if err := dec.Decode(&in); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return ai.ChatInput{}, httpx.BadRequest("body terlalu besar")
		}
		var typeErr *json.UnmarshalTypeError
		if errors.As(err, &typeErr) {
			field := typeErr.Field
			if field == "" {
				field = "body"
			}
			return ai.ChatInput{}, &ai.ValidationError{
				Code: ai.CodeInvalidRequest, Message: "data tidak valid",
				Fields: map[string]string{field: "tipe tidak valid"},
			}
		}
		return ai.ChatInput{}, httpx.BadRequest("body tidak valid")
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return ai.ChatInput{}, httpx.BadRequest("body tidak valid")
	}
	return in, nil
}

func requestKeyID(r *http.Request) (uuid.UUID, error) {
	raw := chi.URLParam(r, "id")
	if raw == "" {
		raw = r.PathValue("id")
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil, httpx.NotFound()
	}
	return id, nil
}

// Models lists active models with IDR pricing.
func (h *AI) Models(w http.ResponseWriter, r *http.Request) {
	models, err := h.svc.ListActiveModels(r.Context())
	if err != nil {
		writeAIError(w, err)
		return
	}
	if models == nil {
		models = []ai.Model{}
	}
	httpx.OK(w, models)
}

// ListKeys lists the caller's API keys without raw values.
func (h *AI) ListKeys(w http.ResponseWriter, r *http.Request) {
	u, ok := middleware.UserFrom(r.Context())
	if !ok {
		httpx.WriteError(w, httpx.Unauthorized())
		return
	}
	keys, err := h.svc.ListKeys(r.Context(), u.ID)
	if err != nil {
		writeAIError(w, err)
		return
	}
	items := make([]map[string]any, 0, len(keys))
	for _, k := range keys {
		items = append(items, apiKeyJSON(k))
	}
	httpx.OK(w, items)
}

// CreateKey creates an API key and returns its raw value once.
func (h *AI) CreateKey(w http.ResponseWriter, r *http.Request) {
	u, ok := middleware.UserFrom(r.Context())
	if !ok {
		httpx.WriteError(w, httpx.Unauthorized())
		return
	}
	var in struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&in); err != nil {
		httpx.WriteError(w, httpx.BadRequest("body tidak valid"))
		return
	}
	key, err := h.svc.CreateKey(r.Context(), u.ID, in.Name)
	if err != nil {
		writeAIError(w, err)
		return
	}
	httpx.Created(w, apiKeyWithRawJSON(key))
}

// RotateKey rotates an active key and returns the new raw value once.
func (h *AI) RotateKey(w http.ResponseWriter, r *http.Request) {
	u, ok := middleware.UserFrom(r.Context())
	if !ok {
		httpx.WriteError(w, httpx.Unauthorized())
		return
	}
	id, err := requestKeyID(r)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	key, err := h.svc.RotateKey(r.Context(), u.ID, id)
	if err != nil {
		writeAIError(w, err)
		return
	}
	httpx.OK(w, apiKeyWithRawJSON(key))
}

// RevokeKey revokes a key and returns its closed record.
func (h *AI) RevokeKey(w http.ResponseWriter, r *http.Request) {
	u, ok := middleware.UserFrom(r.Context())
	if !ok {
		httpx.WriteError(w, httpx.Unauthorized())
		return
	}
	id, err := requestKeyID(r)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	key, err := h.svc.RevokeKey(r.Context(), u.ID, id)
	if err != nil {
		writeAIError(w, err)
		return
	}
	httpx.OK(w, apiKeyJSON(key))
}

// Usage lists the caller's AI usage with pagination.
func (h *AI) Usage(w http.ResponseWriter, r *http.Request) {
	u, ok := middleware.UserFrom(r.Context())
	if !ok {
		httpx.WriteError(w, httpx.Unauthorized())
		return
	}
	page, limit, err := httpx.Pagination(r)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	items, total, err := h.svc.ListUsage(r.Context(), u.ID, page, limit)
	if err != nil {
		writeAIError(w, err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		out = append(out, usageJSON(item))
	}
	httpx.List(w, out, total)
}

func attachmentJSON(a ai.Attachment) map[string]any {
	return map[string]any{
		"id":         a.ID,
		"filename":   a.Filename,
		"mime_type":  a.MimeType,
		"kind":       a.Kind,
		"size_bytes": a.SizeBytes,
		"expires_at": a.ExpiresAt,
	}
}

func attachmentFileError(message string) *ai.ValidationError {
	return &ai.ValidationError{
		Code:    ai.CodeInvalidRequest,
		Message: "data tidak valid",
		Fields:  map[string]string{"file": message},
	}
}

// UploadAttachment stores a temporary file for later playground chat messages.
func (h *AI) UploadAttachment(w http.ResponseWriter, r *http.Request) {
	u, ok := middleware.UserFrom(r.Context())
	if !ok {
		httpx.WriteError(w, httpx.Unauthorized())
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, ai.MaxAttachmentBytes+64<<10)
	reader, err := r.MultipartReader()
	if err != nil {
		httpx.WriteError(w, httpx.BadRequest("body multipart tidak valid"))
		return
	}
	for {
		part, err := reader.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			var maxErr *http.MaxBytesError
			if errors.As(err, &maxErr) {
				writeAIError(w, attachmentFileError("ukuran file maksimal 5 MB"))
				return
			}
			httpx.WriteError(w, httpx.BadRequest("body multipart tidak valid"))
			return
		}
		if part.FormName() != "file" {
			part.Close()
			continue
		}
		filename := part.FileName()
		data, readErr := io.ReadAll(io.LimitReader(part, int64(ai.MaxAttachmentBytes)+1))
		part.Close()
		if readErr != nil {
			var maxErr *http.MaxBytesError
			if errors.As(readErr, &maxErr) {
				writeAIError(w, attachmentFileError("ukuran file maksimal 5 MB"))
				return
			}
			httpx.WriteError(w, httpx.BadRequest("body multipart tidak valid"))
			return
		}
		if len(data) > ai.MaxAttachmentBytes {
			writeAIError(w, attachmentFileError("ukuran file maksimal 5 MB"))
			return
		}
		att, err := h.svc.UploadAttachment(r.Context(), u.ID, filename, data)
		if err != nil {
			writeAIError(w, err)
			return
		}
		httpx.Created(w, attachmentJSON(att))
		return
	}
	writeAIError(w, attachmentFileError("file wajib diisi"))
}

// DeleteAttachment removes a temporary file owned by the caller.
func (h *AI) DeleteAttachment(w http.ResponseWriter, r *http.Request) {
	u, ok := middleware.UserFrom(r.Context())
	if !ok {
		httpx.WriteError(w, httpx.Unauthorized())
		return
	}
	id, err := requestKeyID(r)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	if err := h.svc.DeleteAttachment(r.Context(), u.ID, id); err != nil {
		writeAIError(w, err)
		return
	}
	httpx.OK(w, map[string]any{"id": id, "deleted": true})
}

// Playground runs a session-authenticated chat completion.
func (h *AI) Playground(w http.ResponseWriter, r *http.Request) {
	u, ok := middleware.UserFrom(r.Context())
	if !ok {
		httpx.WriteError(w, httpx.Unauthorized())
		return
	}
	if h.limiter != nil && h.rateLimit > 0 {
		allowed, retry := h.limiter.Allow(r.Context(), "ai:playground:"+u.ID.String(), h.rateLimit, time.Minute)
		if !allowed {
			w.Header().Set("Retry-After", strconv.Itoa(retry))
			httpx.WriteError(w, httpx.TooMany())
			return
		}
	}
	in, err := decodeChatInput(w, r)
	if err != nil {
		writeAIError(w, err)
		return
	}
	res, err := h.svc.PlaygroundChat(r.Context(), u.ID, in)
	if err != nil {
		writeAIError(w, err)
		return
	}
	httpx.OK(w, completionPayload(res, true))
}
