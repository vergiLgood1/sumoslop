package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const maxUpstreamBody = 1 << 20

// SumopodConfig configures the Sumopod AI upstream adapter.
type SumopodConfig struct {
	APIKey  string
	BaseURL string
	Client  *http.Client
}

// SumopodProvider forwards requests to a Sumopod-compatible /chat/completions API.
type SumopodProvider struct {
	apiKey  string
	baseURL string
	client  *http.Client
}

// NewSumopodProvider builds the upstream adapter.
func NewSumopodProvider(cfg SumopodConfig) *SumopodProvider {
	client := cfg.Client
	if client == nil {
		client = &http.Client{Timeout: 60 * time.Second}
	}
	return &SumopodProvider{
		apiKey:  cfg.APIKey,
		baseURL: strings.TrimRight(cfg.BaseURL, "/"),
		client:  client,
	}
}

type sumopodRequest struct {
	Model       string        `json:"model"`
	Messages    []ChatMessage `json:"messages"`
	MaxTokens   *int          `json:"max_tokens,omitempty"`
	Temperature *float64      `json:"temperature,omitempty"`
	TopP        *float64      `json:"top_p,omitempty"`
}

type sumopodErrorEnvelope struct {
	Error struct {
		Code string `json:"code"`
	} `json:"error"`
}

type sumopodResponse struct {
	Choices []struct {
		Message struct {
			Content *string `json:"content"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Usage *struct {
		PromptTokens     *int `json:"prompt_tokens"`
		CompletionTokens *int `json:"completion_tokens"`
	} `json:"usage"`
}

func readLimited(r io.Reader) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(r, maxUpstreamBody+1))
	if err != nil {
		return nil, err
	}
	if len(b) > maxUpstreamBody {
		return nil, fmt.Errorf("body too large")
	}
	return b, nil
}

func decodeSingleJSON(body []byte, dst any) error {
	dec := json.NewDecoder(bytes.NewReader(body))
	if err := dec.Decode(dst); err != nil {
		return err
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return fmt.Errorf("trailing json")
	}
	return nil
}

// Chat sends one non-streaming request and validates the upstream response.
func (p *SumopodProvider) Chat(ctx context.Context, req ChatRequest) (ChatResponse, error) {
	payload, err := json.Marshal(sumopodRequest{
		Model:       req.Model,
		Messages:    req.Messages,
		MaxTokens:   req.MaxTokens,
		Temperature: req.Temperature,
		TopP:        req.TopP,
	})
	if err != nil {
		return ChatResponse{}, fmt.Errorf("%w: encode request", ErrUpstream)
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost,
		p.baseURL+"/chat/completions", bytes.NewReader(payload))
	if err != nil {
		return ChatResponse{}, fmt.Errorf("%w: build request", ErrUpstream)
	}
	httpReq.Header.Set("Authorization", "Bearer "+p.apiKey)
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return ChatResponse{}, fmt.Errorf("%w: upstream unavailable", ErrUpstream)
	}
	defer resp.Body.Close()

	body, err := readLimited(resp.Body)
	if err != nil {
		return ChatResponse{}, fmt.Errorf("%w: read response", ErrUpstream)
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		if resp.StatusCode == http.StatusBadRequest {
			var env sumopodErrorEnvelope
			if decodeSingleJSON(body, &env) == nil && env.Error.Code == CodeContextLength {
				return ChatResponse{}, ErrContextLength
			}
		}
		return ChatResponse{}, fmt.Errorf("%w: upstream status %d", ErrUpstream, resp.StatusCode)
	}

	var parsed sumopodResponse
	if err := decodeSingleJSON(body, &parsed); err != nil {
		return ChatResponse{}, fmt.Errorf("%w: invalid json", ErrUpstream)
	}
	if len(parsed.Choices) == 0 || parsed.Choices[0].Message.Content == nil ||
		parsed.Usage == nil || parsed.Usage.PromptTokens == nil || parsed.Usage.CompletionTokens == nil {
		return ChatResponse{}, fmt.Errorf("%w: incomplete response", ErrUpstream)
	}
	promptTokens := *parsed.Usage.PromptTokens
	completionTokens := *parsed.Usage.CompletionTokens
	if promptTokens < 0 || completionTokens < 0 {
		return ChatResponse{}, fmt.Errorf("%w: invalid usage", ErrUpstream)
	}
	finishReason := parsed.Choices[0].FinishReason
	if finishReason == "" {
		finishReason = "stop"
	}
	return ChatResponse{
		Content:          *parsed.Choices[0].Message.Content,
		FinishReason:     finishReason,
		PromptTokens:     promptTokens,
		CompletionTokens: completionTokens,
	}, nil
}
