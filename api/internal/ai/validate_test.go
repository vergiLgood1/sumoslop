package ai

import (
	"errors"
	"testing"
)

func validModelForTest() Model {
	return Model{
		ID:              "gpt-4o-mini",
		ContextWindow:   128000,
		MaxOutputTokens: 16384,
		IsActive:        true,
	}
}

func TestValidateChatInputAcceptsValid(t *testing.T) {
	in := ChatInput{
		Model:    "gpt-4o-mini",
		Messages: []ChatMessage{{Role: "user", Content: "halo"}},
	}
	if err := ValidateChatInput(validModelForTest(), in); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestValidateChatInputRejectsInvalidFields(t *testing.T) {
	maxZero := 0
	maxTooBig := 16385
	one := 1.0
	tempHigh := 2.1
	tempNegative := -0.1
	topHigh := 1.1
	topLow := -0.1
	streamTrue := true
	streamFalse := false

	cases := []struct {
		name string
		in   ChatInput
		code string
	}{
		{"missing model", ChatInput{Messages: []ChatMessage{{Role: "user", Content: "x"}}}, CodeInvalidRequest},
		{"no messages", ChatInput{Model: "gpt-4o-mini"}, CodeInvalidRequest},
		{"too many messages", ChatInput{Model: "gpt-4o-mini", Messages: make([]ChatMessage, 101)}, CodeInvalidRequest},
		{"empty content", ChatInput{Model: "gpt-4o-mini", Messages: []ChatMessage{{Role: "user", Content: ""}}}, CodeInvalidRequest},
		{"bad role", ChatInput{Model: "gpt-4o-mini", Messages: []ChatMessage{{Role: "tool", Content: "x"}}}, CodeInvalidRequest},
		{"max zero", ChatInput{Model: "gpt-4o-mini", Messages: []ChatMessage{{Role: "user", Content: "x"}}, MaxTokens: &maxZero}, CodeInvalidRequest},
		{"max too big", ChatInput{Model: "gpt-4o-mini", Messages: []ChatMessage{{Role: "user", Content: "x"}}, MaxTokens: &maxTooBig}, CodeInvalidRequest},
		{"temperature high", ChatInput{Model: "gpt-4o-mini", Messages: []ChatMessage{{Role: "user", Content: "x"}}, Temperature: &tempHigh}, CodeInvalidRequest},
		{"temperature negative", ChatInput{Model: "gpt-4o-mini", Messages: []ChatMessage{{Role: "user", Content: "x"}}, Temperature: &tempNegative}, CodeInvalidRequest},
		{"top_p high", ChatInput{Model: "gpt-4o-mini", Messages: []ChatMessage{{Role: "user", Content: "x"}}, TopP: &topHigh}, CodeInvalidRequest},
		{"top_p low", ChatInput{Model: "gpt-4o-mini", Messages: []ChatMessage{{Role: "user", Content: "x"}}, TopP: &topLow}, CodeInvalidRequest},
		{"stream true", ChatInput{Model: "gpt-4o-mini", Messages: []ChatMessage{{Role: "user", Content: "x"}}, Stream: &streamTrue}, CodeUnsupportedParameter},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateChatInput(validModelForTest(), tc.in)
			if err == nil {
				t.Fatal("expected error")
			}
			var ve *ValidationError
			if !errors.As(err, &ve) {
				t.Fatalf("error type %T", err)
			}
			if ve.Code != tc.code {
				t.Fatalf("code=%q want %q", ve.Code, tc.code)
			}
			if len(ve.Fields) == 0 {
				t.Fatal("expected fields")
			}
		})
	}

	// Boundaries and stream false are valid.
	ok := ChatInput{
		Model:       "gpt-4o-mini",
		Messages:    []ChatMessage{{Role: "system", Content: "s"}, {Role: "user", Content: "x"}, {Role: "assistant", Content: "y"}},
		MaxTokens:   &maxZero,
		Temperature: &one,
		TopP:        &one,
		Stream:      &streamFalse,
	}
	*ok.MaxTokens = 16384
	if err := ValidateChatInput(validModelForTest(), ok); err != nil {
		t.Fatalf("boundary request rejected: %v", err)
	}
}

func TestValidateChatInputAttachmentAndReasoningRules(t *testing.T) {
	attA := "11111111-1111-1111-1111-111111111111"
	attB := "22222222-2222-2222-2222-222222222222"
	low := "low"
	invalid := "extreme"
	empty := ""

	valid := ChatInput{
		Model:           "gpt-4o-mini",
		Messages:        []ChatMessage{{Role: "user", Content: "halo"}},
		Attachments:     []string{attA, attB},
		ReasoningEffort: &low,
	}
	if err := ValidateChatInput(validModelForTest(), valid); err != nil {
		t.Fatalf("valid attachments/reasoning rejected: %v", err)
	}

	blankWithAttachment := ChatInput{
		Model:       "gpt-4o-mini",
		Messages:    []ChatMessage{{Role: "user", Content: "   "}},
		Attachments: []string{attA},
	}
	if err := ValidateChatInput(validModelForTest(), blankWithAttachment); err != nil {
		t.Fatalf("blank content with attachment rejected: %v", err)
	}

	cases := []struct {
		name  string
		in    ChatInput
		field string
	}{
		{"blank without attachments", ChatInput{Model: "gpt-4o-mini", Messages: []ChatMessage{{Role: "user", Content: " "}}}, "messages"},
		{"four attachments", ChatInput{Model: "gpt-4o-mini", Messages: []ChatMessage{{Role: "user", Content: "x"}}, Attachments: []string{attA, attB, attA, "33333333-3333-3333-3333-333333333333"}}, "attachments"},
		{"invalid uuid", ChatInput{Model: "gpt-4o-mini", Messages: []ChatMessage{{Role: "user", Content: "x"}}, Attachments: []string{"nope"}}, "attachments"},
		{"duplicate uuid", ChatInput{Model: "gpt-4o-mini", Messages: []ChatMessage{{Role: "user", Content: "x"}}, Attachments: []string{attA, attA}}, "attachments"},
		{"final message assistant", ChatInput{Model: "gpt-4o-mini", Messages: []ChatMessage{{Role: "user", Content: "x"}, {Role: "assistant", Content: "y"}}, Attachments: []string{attA}}, "attachments"},
		{"invalid reasoning", ChatInput{Model: "gpt-4o-mini", Messages: []ChatMessage{{Role: "user", Content: "x"}}, ReasoningEffort: &invalid}, "reasoning_effort"},
		{"empty reasoning", ChatInput{Model: "gpt-4o-mini", Messages: []ChatMessage{{Role: "user", Content: "x"}}, ReasoningEffort: &empty}, "reasoning_effort"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateChatInput(validModelForTest(), tc.in)
			if err == nil {
				t.Fatal("expected error")
			}
			var ve *ValidationError
			if !errors.As(err, &ve) {
				t.Fatalf("error type %T", err)
			}
			if ve.Code != CodeInvalidRequest {
				t.Fatalf("code=%q", ve.Code)
			}
			if ve.Fields[tc.field] == "" {
				t.Fatalf("missing field %q in %v", tc.field, ve.Fields)
			}
		})
	}

	for _, mode := range []string{"none", "low", "medium", "high"} {
		mode := mode
		in := ChatInput{
			Model:           "gpt-4o-mini",
			Messages:        []ChatMessage{{Role: "user", Content: "x"}},
			ReasoningEffort: &mode,
		}
		if err := ValidateChatInput(validModelForTest(), in); err != nil {
			t.Fatalf("mode %q rejected: %v", mode, err)
		}
	}
}

func TestNormalizeIdempotencyKey(t *testing.T) {
	key, err := NormalizeIdempotencyKey("  retry-1  ")
	if err != nil || key == nil || *key != "retry-1" {
		t.Fatalf("key=%v err=%v", key, err)
	}
	key, err = NormalizeIdempotencyKey("   ")
	if err != nil || key != nil {
		t.Fatalf("blank key=%v err=%v", key, err)
	}
	if _, err := NormalizeIdempotencyKey(string(make([]byte, 129))); err == nil {
		t.Fatal("long key accepted")
	}
}

func TestValidateKeyName(t *testing.T) {
	if _, err := ValidateKeyName("   "); err == nil {
		t.Fatal("empty name should fail")
	}
	if _, err := ValidateKeyName("01234567890123456789012345678901234567890123456789012345678901234"); err == nil {
		t.Fatal("65-char name should fail")
	}
	name, err := ValidateKeyName("  produksi  ")
	if err != nil || name != "produksi" {
		t.Fatalf("name=%q err=%v", name, err)
	}
}
