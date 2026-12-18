package ai

import (
	"math"
	"strings"
	"unicode/utf8"
)

func validation(code, field, message string) *ValidationError {
	return &ValidationError{Code: code, Message: "data tidak valid", Fields: map[string]string{field: message}}
}

// ValidateChatInput checks a chat request against the selected model's limits.
func ValidateChatInput(m Model, in ChatInput) error {
	if strings.TrimSpace(in.Model) == "" {
		return validation(CodeInvalidRequest, "model", "model wajib diisi")
	}
	if len(in.Messages) < 1 || len(in.Messages) > 100 {
		return validation(CodeInvalidRequest, "messages", "messages harus berisi 1 sampai 100 item")
	}
	for i, msg := range in.Messages {
		switch msg.Role {
		case "system", "user", "assistant":
		default:
			return validation(CodeInvalidRequest, "messages", "role pesan tidak didukung")
		}
		if strings.TrimSpace(msg.Content) == "" {
			return &ValidationError{
				Code:    CodeInvalidRequest,
				Message: "data tidak valid",
				Fields:  map[string]string{"messages": "content pesan tidak boleh kosong"},
			}
		}
		_ = i
	}
	if in.MaxTokens != nil {
		if *in.MaxTokens < 1 || *in.MaxTokens > m.MaxOutputTokens {
			return validation(CodeInvalidRequest, "max_tokens", "max_tokens di luar batas model")
		}
	}
	if in.Temperature != nil {
		if math.IsNaN(*in.Temperature) || *in.Temperature < 0 || *in.Temperature > 2 {
			return validation(CodeInvalidRequest, "temperature", "temperature harus 0 sampai 2")
		}
	}
	if in.TopP != nil {
		if math.IsNaN(*in.TopP) || *in.TopP < 0 || *in.TopP > 1 {
			return validation(CodeInvalidRequest, "top_p", "top_p harus 0 sampai 1")
		}
	}
	if in.Stream != nil && *in.Stream {
		return &ValidationError{
			Code:    CodeUnsupportedParameter,
			Message: "streaming tidak didukung",
			Fields:  map[string]string{"stream": "streaming tidak didukung"},
		}
	}
	return nil
}

// ValidateKeyName trims and validates an API key display name.
func ValidateKeyName(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	n := utf8.RuneCountInString(name)
	if n < 1 || n > 64 {
		return "", validation(CodeInvalidRequest, "name", "nama harus 1 sampai 64 karakter")
	}
	return name, nil
}
