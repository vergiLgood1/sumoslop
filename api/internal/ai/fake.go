package ai

import (
	"context"
	"fmt"
	"strings"
)

// FakeProvider is a deterministic offline provider for tests and local demos.
type FakeProvider struct{}

// NewFakeProvider returns the offline provider.
func NewFakeProvider() *FakeProvider { return &FakeProvider{} }

func wordFields(s string) []string { return strings.Fields(s) }

// Chat replies deterministically using words from the last user message.
func (p *FakeProvider) Chat(ctx context.Context, req ChatRequest) (ChatResponse, error) {
	select {
	case <-ctx.Done():
		return ChatResponse{}, fmt.Errorf("%w: %v", ErrUpstream, ctx.Err())
	default:
	}

	promptTokens := len(req.Images) * ImagePromptTokens
	lastUser := ""
	for _, m := range req.Messages {
		promptTokens += len(wordFields(m.Content))
		if m.Role == "user" {
			lastUser = strings.TrimSpace(m.Content)
		}
	}
	if promptTokens > req.ModelSpec.ContextWindow {
		return ChatResponse{}, ErrContextLength
	}

	words := wordFields("Balasan palsu: " + lastUser)
	limit := 0
	if req.MaxTokens != nil {
		limit = *req.MaxTokens
	}
	if req.ModelSpec.MaxOutputTokens > 0 && (limit == 0 || req.ModelSpec.MaxOutputTokens < limit) {
		limit = req.ModelSpec.MaxOutputTokens
	}
	if limit <= 0 {
		limit = 1
	}
	finishReason := "stop"
	if len(words) > limit {
		words = words[:limit]
		finishReason = "length"
	}
	content := strings.Join(words, " ")
	return ChatResponse{
		Content:          content,
		FinishReason:     finishReason,
		PromptTokens:     promptTokens,
		CompletionTokens: len(words),
	}, nil
}
