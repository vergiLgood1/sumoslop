package ai

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestSumopodProviderSendsValidRequestAndParsesResponse(t *testing.T) {
	var gotPath, gotAuth, gotContentType string
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		gotContentType = r.Header.Get("Content-Type")
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Errorf("decode: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{
			"choices":[{"message":{"role":"assistant","content":"halo balik"},"finish_reason":"stop"}],
			"usage":{"prompt_tokens":12,"completion_tokens":7,"total_tokens":19}
		}`)
	}))
	defer srv.Close()

	p := NewSumopodProvider(SumopodConfig{APIKey: "secret-key", BaseURL: srv.URL + "/v1/"})
	maxTokens := 50
	temp := 0.5
	resp, err := p.Chat(context.Background(), ChatRequest{
		Model:       "upstream-model",
		Messages:    []ChatMessage{{Role: "user", Content: "halo"}},
		MaxTokens:   &maxTokens,
		Temperature: &temp,
		ModelSpec:   Model{ContextWindow: 100, MaxOutputTokens: 100},
	})
	if err != nil {
		t.Fatal(err)
	}
	if gotPath != "/v1/chat/completions" || gotAuth != "Bearer secret-key" || gotContentType != "application/json" {
		t.Fatalf("path=%q auth=%q ct=%q", gotPath, gotAuth, gotContentType)
	}
	if gotBody["model"] != "upstream-model" || gotBody["max_tokens"].(float64) != 50 || gotBody["temperature"].(float64) != 0.5 {
		t.Fatalf("body=%v", gotBody)
	}
	for _, unsupported := range []string{"stream", "n", "user", "stream_options"} {
		if _, ok := gotBody[unsupported]; ok {
			t.Fatalf("unexpected body field %q", unsupported)
		}
	}
	if resp.Content != "halo balik" || resp.FinishReason != "stop" || resp.PromptTokens != 12 || resp.CompletionTokens != 7 {
		t.Fatalf("resp=%+v", resp)
	}
}

func TestSumopodProviderOmitsUnsetOptionalFields(t *testing.T) {
	var body map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&body)
		_, _ = io.WriteString(w, `{"choices":[{"message":{"content":"ok"},"finish_reason":"stop"}],"usage":{"prompt_tokens":1,"completion_tokens":2}}`)
	}))
	defer srv.Close()
	p := NewSumopodProvider(SumopodConfig{APIKey: "k", BaseURL: srv.URL})
	_, err := p.Chat(context.Background(), ChatRequest{
		Model: "m", Messages: []ChatMessage{{Role: "user", Content: "x"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"max_tokens", "temperature", "top_p", "stream", "reasoning_effort"} {
		if _, ok := body[field]; ok {
			t.Fatalf("field %q should be omitted", field)
		}
	}
	msg := body["messages"].([]any)[0].(map[string]any)
	if _, ok := msg["content"].(string); !ok {
		t.Fatalf("text-only message content should stay a string: %v", msg["content"])
	}
}

func TestSumopodProviderSendsReasoningEffortAndImageParts(t *testing.T) {
	var body struct {
		ReasoningEffort *string `json:"reasoning_effort"`
		Messages        []struct {
			Role    string          `json:"role"`
			Content json.RawMessage `json:"content"`
		} `json:"messages"`
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode: %v", err)
		}
		_, _ = io.WriteString(w, `{"choices":[{"message":{"content":"ok"},"finish_reason":"stop"}],"usage":{"prompt_tokens":10,"completion_tokens":2}}`)
	}))
	defer srv.Close()

	p := NewSumopodProvider(SumopodConfig{APIKey: "k", BaseURL: srv.URL})
	high := "high"
	img := []byte("png-bytes")
	resp, err := p.Chat(context.Background(), ChatRequest{
		Model:           "upstream-model",
		Messages:        []ChatMessage{{Role: "system", Content: "aturan"}, {Role: "user", Content: "lihat"}},
		ReasoningEffort: &high,
		Images:          []ImagePart{{MimeType: "image/png", Data: img}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Content != "ok" {
		t.Fatalf("resp=%+v", resp)
	}
	if body.ReasoningEffort == nil || *body.ReasoningEffort != "high" {
		t.Fatalf("reasoning_effort=%v", body.ReasoningEffort)
	}
	var system string
	if err := json.Unmarshal(body.Messages[0].Content, &system); err != nil || system != "aturan" {
		t.Fatalf("system content=%s err=%v", body.Messages[0].Content, err)
	}
	var parts []struct {
		Type     string `json:"type"`
		Text     string `json:"text"`
		ImageURL struct {
			URL string `json:"url"`
		} `json:"image_url"`
	}
	if err := json.Unmarshal(body.Messages[1].Content, &parts); err != nil {
		t.Fatalf("user content parts: %v raw=%s", err, body.Messages[1].Content)
	}
	if len(parts) != 2 {
		t.Fatalf("parts=%+v", parts)
	}
	if parts[0].Type != "text" || parts[0].Text != "lihat" {
		t.Fatalf("text part=%+v", parts[0])
	}
	wantURL := "data:image/png;base64," + base64.StdEncoding.EncodeToString(img)
	if parts[1].Type != "image_url" || parts[1].ImageURL.URL != wantURL {
		t.Fatalf("image part=%+v want url=%q", parts[1], wantURL)
	}
}

func TestSumopodProviderMapsContextLengthError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = io.WriteString(w, `{"error":{"code":"context_length_exceeded","message":"prompt too long"}}`)
	}))
	defer srv.Close()
	p := NewSumopodProvider(SumopodConfig{APIKey: "k", BaseURL: srv.URL})
	_, err := p.Chat(context.Background(), ChatRequest{Model: "m", Messages: []ChatMessage{{Role: "user", Content: "x"}}})
	if !errors.Is(err, ErrContextLength) {
		t.Fatalf("err=%v", err)
	}
}

func TestSumopodProviderErrorsAreOpaque(t *testing.T) {
	cases := []struct {
		name   string
		status int
		body   string
	}{
		{"non-2xx", http.StatusInternalServerError, `{"secret":"sk-leak"}`},
		{"400 other", http.StatusBadRequest, `{"error":{"code":"invalid_model"}}`},
		{"malformed json", http.StatusOK, `{not-json`},
		{"trailing json", http.StatusOK, `{"choices":[]} {"extra":1}`},
		{"missing choices", http.StatusOK, `{"choices":[],"usage":{"prompt_tokens":1,"completion_tokens":1}}`},
		{"missing content", http.StatusOK, `{"choices":[{"message":{}}],"usage":{"prompt_tokens":1,"completion_tokens":1}}`},
		{"missing usage", http.StatusOK, `{"choices":[{"message":{"content":"x"}}]}`},
		{"missing tokens", http.StatusOK, `{"choices":[{"message":{"content":"x"}}],"usage":{"prompt_tokens":1}}`},
		{"negative tokens", http.StatusOK, `{"choices":[{"message":{"content":"x"}}],"usage":{"prompt_tokens":-1,"completion_tokens":1}}`},
		{"fractional tokens", http.StatusOK, `{"choices":[{"message":{"content":"x"}}],"usage":{"prompt_tokens":1.5,"completion_tokens":1}}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.body)
			}))
			defer srv.Close()
			p := NewSumopodProvider(SumopodConfig{APIKey: "sk-secret-key", BaseURL: srv.URL})
			_, err := p.Chat(context.Background(), ChatRequest{
				Model: "m", Messages: []ChatMessage{{Role: "user", Content: "rahasia prompt"}},
			})
			if !errors.Is(err, ErrUpstream) {
				t.Fatalf("err=%v", err)
			}
			if strings.Contains(err.Error(), "sk-secret-key") || strings.Contains(err.Error(), "rahasia prompt") || strings.Contains(err.Error(), "sk-leak") {
				t.Fatalf("error leaked sensitive data: %q", err.Error())
			}
		})
	}
}

func TestSumopodProviderTimeoutIsUpstreamError(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	defer func() {
		close(release)
		srv.Close()
	}()
	p := NewSumopodProvider(SumopodConfig{
		APIKey: "k", BaseURL: srv.URL,
		Client: &http.Client{Timeout: 20 * time.Millisecond},
	})
	_, err := p.Chat(context.Background(), ChatRequest{Model: "m", Messages: []ChatMessage{{Role: "user", Content: "x"}}})
	if !errors.Is(err, ErrUpstream) {
		t.Fatalf("err=%v", err)
	}
}
