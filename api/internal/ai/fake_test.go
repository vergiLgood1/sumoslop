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

func TestFakeProviderCountsImagesAsPromptTokens(t *testing.T) {
	p := NewFakeProvider()
	high := "high"
	base := ChatRequest{
		Messages:        []ChatMessage{{Role: "user", Content: "halo"}},
		ModelSpec:       Model{ContextWindow: 1000, MaxOutputTokens: 100},
		ReasoningEffort: &high,
	}
	one := base
	one.Images = []ImagePart{{MimeType: "image/png", Data: []byte("a")}}
	r1, err := p.Chat(context.Background(), one)
	if err != nil {
		t.Fatal(err)
	}
	r1Again, err := p.Chat(context.Background(), one)
	if err != nil {
		t.Fatal(err)
	}
	if r1 != r1Again {
		t.Fatalf("non-deterministic: %+v vs %+v", r1, r1Again)
	}
	if r1.PromptTokens != 1+ImagePromptTokens {
		t.Fatalf("one image prompt tokens=%d want %d", r1.PromptTokens, 1+ImagePromptTokens)
	}
	two := base
	two.ReasoningEffort = nil
	two.Images = []ImagePart{{MimeType: "image/png", Data: []byte("a")}, {MimeType: "image/png", Data: []byte("b")}}
	r2, err := p.Chat(context.Background(), two)
	if err != nil {
		t.Fatal(err)
	}
	if r2.PromptTokens != 1+2*ImagePromptTokens {
		t.Fatalf("two image prompt tokens=%d want %d", r2.PromptTokens, 1+2*ImagePromptTokens)
	}
	if r2.Content != r1.Content || r2.CompletionTokens != r1.CompletionTokens {
		t.Fatalf("content changed with images/mode: one=%+v two=%+v", r1, r2)
	}
}

func TestFakeProviderImageCountsTowardContextLength(t *testing.T) {
	p := NewFakeProvider()
	_, err := p.Chat(context.Background(), ChatRequest{
		Messages:  []ChatMessage{{Role: "user", Content: "satu dua tiga"}},
		Images:    []ImagePart{{MimeType: "image/png", Data: []byte("a")}},
		ModelSpec: Model{ContextWindow: 3 + ImagePromptTokens - 1, MaxOutputTokens: 10},
	})
	if !errors.Is(err, ErrContextLength) {
		t.Fatalf("err=%v", err)
	}
	if _, err := p.Chat(context.Background(), ChatRequest{
		Messages:  []ChatMessage{{Role: "user", Content: "satu dua tiga"}},
		Images:    []ImagePart{{MimeType: "image/png", Data: []byte("a")}},
		ModelSpec: Model{ContextWindow: 3 + ImagePromptTokens, MaxOutputTokens: 10},
	}); err != nil {
		t.Fatalf("boundary err=%v", err)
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
