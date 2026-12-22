package ai

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

const (
	ChannelPlayground = "playground"
	ChannelAPI        = "api"

	StatusPending   = "pending"
	StatusSucceeded = "succeeded"
	StatusFailed    = "failed"

	CodeInvalidRequest       = "invalid_request"
	CodeUnsupportedParameter = "unsupported_parameter"
	CodeContextLength        = "context_length_exceeded"
	CodeInsufficientBalance  = "insufficient_balance"
	CodeIdempotencyReused    = "idempotency_key_reused"
	CodeModelNotFound        = "model_not_found"

	FailureUpstream            = "upstream_error"
	FailureInvalidUsage        = "invalid_usage"
	FailureContextLength       = "context_length_exceeded"
	FailureHoldExpired         = "hold_expired"
	FailureInsufficientBalance = "insufficient_balance"
)

var (
	ErrUpstream            = errors.New("upstream error")
	ErrContextLength       = errors.New("context length exceeded")
	ErrInsufficientBalance = errors.New("insufficient balance")
	ErrIdempotencyReused   = errors.New("idempotency key reused")
	ErrModelNotFound       = errors.New("model not found")
	ErrKeyRevoked          = errors.New("api key revoked")
	ErrInvalidUsage        = errors.New("invalid upstream usage")
	ErrNotFound            = errors.New("not found")
	ErrUnauthorized        = errors.New("unauthorized")
)

// ValidationError describes invalid chat input mapped to 400 or 422 by the transport.
type ValidationError struct {
	Code    string
	Message string
	Fields  map[string]string
}

func (e *ValidationError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return "data tidak valid"
}

// Model is a public catalog entry with IDR pricing per million tokens.
type Model struct {
	ID               string    `json:"id"`
	DisplayName      string    `json:"display_name"`
	Description      string    `json:"description"`
	UpstreamModel    string    `json:"-"`
	ContextWindow    int       `json:"context_window"`
	MaxOutputTokens  int       `json:"max_output_tokens"`
	InputPricePer1M  int64     `json:"input_price_per_1m"`
	OutputPricePer1M int64     `json:"output_price_per_1m"`
	Currency         string    `json:"currency"`
	SupportsVision   bool      `json:"supports_vision"`
	IsActive         bool      `json:"is_active"`
	CreatedAt        time.Time `json:"-"`
}

// APIKey is the safe representation of a stored key. Raw keys are never stored.
type APIKey struct {
	ID         uuid.UUID
	UserID     uuid.UUID
	Name       string
	KeyHint    string
	LastUsedAt *time.Time
	RevokedAt  *time.Time
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// Status returns active or revoked based on revoked_at.
func (k APIKey) Status() string {
	if k.RevokedAt == nil {
		return "active"
	}
	return "revoked"
}

// APIKeyWithRaw carries a newly generated raw key exactly once.
type APIKeyWithRaw struct {
	APIKey
	Raw string
}

// Usage is one gateway or playground request and its billing state.
type Usage struct {
	ID               uuid.UUID
	UserID           uuid.UUID
	APIKeyID         *uuid.UUID
	ModelID          string
	Channel          string
	Status           string
	ReservedCost     int64
	Cost             int64
	PromptTokens     int
	CompletionTokens int
	FailureCode      *string
	IdempotencyKey   *string
	CreatedAt        time.Time
	CompletedAt      *time.Time
}

// TotalTokens sums prompt and completion tokens.
func (u Usage) TotalTokens() int { return u.PromptTokens + u.CompletionTokens }

// Attachment is a temporary uploaded file owned by one user.
type Attachment struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	Filename    string
	MimeType    string
	Kind        string
	SizeBytes   int
	Content     []byte
	TextContent string
	CreatedAt   time.Time
	ExpiresAt   time.Time
}

// ImagePart is raw image data forwarded to a vision-capable provider.
type ImagePart struct {
	MimeType string
	Data     []byte
}

// ChatMessage is a text-only chat message.
type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ChatInput is the transport-level chat request shared by both channels.
type ChatInput struct {
	Model           string        `json:"model"`
	Messages        []ChatMessage `json:"messages"`
	MaxTokens       *int          `json:"max_tokens,omitempty"`
	Temperature     *float64      `json:"temperature,omitempty"`
	TopP            *float64      `json:"top_p,omitempty"`
	Stream          *bool         `json:"stream,omitempty"`
	Attachments     []string      `json:"attachments,omitempty"`
	ReasoningEffort *string       `json:"reasoning_effort,omitempty"`
}

// ChatRequest is the provider-facing request with upstream model identifiers.
type ChatRequest struct {
	Model           string
	Messages        []ChatMessage
	MaxTokens       *int
	Temperature     *float64
	TopP            *float64
	ModelSpec       Model
	ReasoningEffort *string
	Images          []ImagePart
}

// ChatResponse is the validated response returned by a provider.
type ChatResponse struct {
	Content          string
	FinishReason     string
	PromptTokens     int
	CompletionTokens int
}

// ChatResult is the settled response returned by the domain service.
type ChatResult struct {
	ID               uuid.UUID
	Created          time.Time
	Model            string
	Content          string
	FinishReason     string
	PromptTokens     int
	CompletionTokens int
	Cost             int64
}

// Provider forwards a chat request to an upstream model.
type Provider interface {
	Chat(ctx context.Context, req ChatRequest) (ChatResponse, error)
}
