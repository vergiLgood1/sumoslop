package ai

import (
	"crypto/sha256"
	"strings"
	"testing"
)

func TestGenerateAPIKeyShape(t *testing.T) {
	raw, hint, hash, err := GenerateAPIKey()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(raw, "sk-") || len(raw) != 46 {
		t.Fatalf("raw=%q", raw)
	}
	if hint != raw[:7]+"..."+raw[len(raw)-4:] {
		t.Fatalf("hint=%q raw=%q", hint, raw)
	}
	if strings.Contains(hint, raw[7:len(raw)-4]) {
		t.Fatalf("hint leaks key: %q", hint)
	}
	want := sha256.Sum256([]byte(raw))
	if string(hash) != string(want[:]) {
		t.Fatal("hash mismatch")
	}
	raw2, _, _, err := GenerateAPIKey()
	if err != nil {
		t.Fatal(err)
	}
	if raw2 == raw {
		t.Fatal("keys repeated")
	}
}
