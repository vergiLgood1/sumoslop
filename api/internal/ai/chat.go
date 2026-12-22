package ai

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

// ChatRequestInput carries the authenticated caller and normalized chat payload.
type ChatRequestInput struct {
	UserID         uuid.UUID
	APIKeyID       *uuid.UUID
	Channel        string
	IdempotencyKey *string
	Input          ChatInput
}

// NormalizeIdempotencyKey trims an optional gateway idempotency key and validates its length.
func NormalizeIdempotencyKey(raw string) (*string, error) {
	key := strings.TrimSpace(raw)
	if key == "" {
		return nil, nil
	}
	if len(key) > 128 {
		return nil, validation(CodeInvalidRequest, "Idempotency-Key", "Idempotency-Key maksimal 128 karakter")
	}
	return &key, nil
}

// Chat validates the request, reserves a hold, calls the provider, and settles billing.
func (s *Service) Chat(ctx context.Context, in ChatRequestInput) (ChatResult, error) {
	if in.Channel == ChannelAPI && len(in.Input.Attachments) > 0 {
		return ChatResult{}, &ValidationError{
			Code:    CodeUnsupportedParameter,
			Message: "lampiran tidak didukung di gateway",
			Fields:  map[string]string{"attachments": "lampiran tidak didukung di gateway"},
		}
	}
	if strings.TrimSpace(in.Input.Model) == "" {
		return ChatResult{}, validation(CodeInvalidRequest, "model", "model wajib diisi")
	}
	model, err := GetActiveModel(ctx, s.pool, in.Input.Model)
	if err != nil {
		return ChatResult{}, err
	}
	if err := ValidateChatInput(model, in.Input); err != nil {
		return ChatResult{}, err
	}
	attachments, err := s.resolveAttachments(ctx, in.UserID, in.Input.Attachments)
	if err != nil {
		return ChatResult{}, err
	}
	if len(attachments) > 0 {
		hasImage := false
		for _, a := range attachments {
			if a.Kind == AttachmentKindImage {
				hasImage = true
				break
			}
		}
		if hasImage && !model.SupportsVision {
			return ChatResult{}, &ValidationError{
				Code:    CodeUnsupportedParameter,
				Message: "model tidak mendukung lampiran gambar",
				Fields:  map[string]string{"attachments": "model tidak mendukung lampiran gambar"},
			}
		}
	}
	messages, images := applyAttachments(in.Input.Messages, attachments)
	if s.provider == nil {
		return ChatResult{}, fmt.Errorf("ai provider not configured")
	}

	reservedCost := ReserveCost(model, in.Input.MaxTokens)
	usage, err := s.Reserve(ctx, ReserveInput{
		UserID:         in.UserID,
		APIKeyID:       in.APIKeyID,
		ModelID:        model.ID,
		Channel:        in.Channel,
		ReservedCost:   reservedCost,
		IdempotencyKey: in.IdempotencyKey,
	})
	if err != nil {
		return ChatResult{}, err
	}

	upCtx, upCancel := context.WithTimeout(ctx, UpstreamTimeout)
	resp, providerErr := s.provider.Chat(upCtx, ChatRequest{
		Model:           model.UpstreamModel,
		Messages:        messages,
		MaxTokens:       in.Input.MaxTokens,
		Temperature:     in.Input.Temperature,
		TopP:            in.Input.TopP,
		ModelSpec:       model,
		ReasoningEffort: in.Input.ReasoningEffort,
		Images:          images,
	})
	upCancel()

	settleCtx, settleCancel := context.WithTimeout(context.WithoutCancel(ctx), SettlementTimeout)
	defer settleCancel()

	if providerErr != nil {
		code := FailureUpstream
		returnErr := fmt.Errorf("%w: upstream call failed", ErrUpstream)
		if errors.Is(providerErr, ErrContextLength) {
			code = FailureContextLength
			returnErr = ErrContextLength
		}
		if failErr := s.Fail(settleCtx, in.UserID, usage.ID, code); failErr != nil {
			return ChatResult{}, failErr
		}
		return ChatResult{}, returnErr
	}

	settled, err := s.Settle(settleCtx, in.UserID, usage.ID,
		resp.PromptTokens, resp.CompletionTokens, in.Input.MaxTokens)
	if err != nil {
		if errors.Is(err, ErrInvalidUsage) {
			return ChatResult{}, fmt.Errorf("%w: invalid usage", ErrUpstream)
		}
		return ChatResult{}, err
	}
	return ChatResult{
		ID:               settled.ID,
		Created:          settled.CreatedAt.UTC(),
		Model:            model.ID,
		Content:          resp.Content,
		FinishReason:     resp.FinishReason,
		PromptTokens:     settled.PromptTokens,
		CompletionTokens: settled.CompletionTokens,
		Cost:             settled.Cost,
	}, nil
}

// PlaygroundChat runs a session-authenticated playground completion.
func (s *Service) PlaygroundChat(ctx context.Context, userID uuid.UUID, input ChatInput) (ChatResult, error) {
	return s.Chat(ctx, ChatRequestInput{
		UserID: userID, Channel: ChannelPlayground, Input: input,
	})
}

// GatewayChat runs an API-key-authenticated gateway completion.
func (s *Service) GatewayChat(ctx context.Context, key APIKey, input ChatInput, idempotencyKey string) (ChatResult, error) {
	idem, err := NormalizeIdempotencyKey(idempotencyKey)
	if err != nil {
		return ChatResult{}, err
	}
	keyID := key.ID
	return s.Chat(ctx, ChatRequestInput{
		UserID: key.UserID, APIKeyID: &keyID, Channel: ChannelAPI,
		IdempotencyKey: idem, Input: input,
	})
}
