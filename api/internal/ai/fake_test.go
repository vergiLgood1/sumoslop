package ai

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestFakeProviderDeterministicReplyAndTokens(t *testing.T) {
	p := NewFakeProvider()
	req := ChatRequest{
		Messages: []ChatMessage{
			{Role: "system", Content: "aturan singkat"},
			{Role: "user", Content: "halo dunia"},
		},
		ModelSpec: Model{ContextWindow: 100, MaxOutputTokens: 100},
	}
	r1, err := p.Chat(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	r2, err := p.Chat(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if r1 != r2 {
		t.Fatalf("non-deterministic: %+v vs %+v", r1, r2)
	}
	if !strings.Contains(r1.Content, "halo dunia") {
		t.Fatalf("content=%q", r1.Content)
	}
	// prompt words: 2 + 2 = 4; reply "Balasan palsu: halo dunia" = 4 words.
	if r1.PromptTokens != 4 || r1.CompletionTokens != 4 || r1.FinishReason != "stop" {
		t.Fatalf("response=%+v", r1)
	}
}

func TestFakeProviderHonoursMaxTokens(t *testing.T) {
	p := NewFakeProvider()
	max := 2
	resp, err := p.Chat(context.Background(), ChatRequest{
		Messages:  []ChatMessage{{Role: "user", Content: "satu dua tiga empat"}},
		MaxTokens: &max,
		ModelSpec: Model{ContextWindow: 100, MaxOutputTokens: 100},
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.CompletionTokens != 2 || resp.FinishReason != "length" {
		t.Fatalf("resp=%+v", resp)
	}
	if len(strings.Fields(resp.Content)) != 2 {
		t.Fatalf("content=%q", resp.Content)
	}
}

func TestFakeProviderContextLength(t *testing.T) {
	p := NewFakeProvider()
	_, err := p.Chat(context.Background(), ChatRequest{
		Messages:  []ChatMessage{{Role: "user", Content: "satu dua tiga"}},
		ModelSpec: Model{ContextWindow: 2, MaxOutputTokens: 10},
	})
	if !errors.Is(err, ErrContextLength) {
		t.Fatalf("err=%v", err)
	}
}
