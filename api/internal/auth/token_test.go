package auth_test

import (
	"bytes"
	"testing"

	"sumoslop/api/internal/auth"
)

func TestTokenHashDiffersFromRaw(t *testing.T) {
	raw, hash, err := auth.NewToken()
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) == 0 || bytes.Equal(hash, []byte(raw)) {
		t.Fatal("bad token")
	}
	if got := auth.HashToken(raw); !bytes.Equal(got, hash) {
		t.Fatal("hash mismatch")
	}
}

func TestTokensAreUnique(t *testing.T) {
	a, _, _ := auth.NewToken()
	b, _, _ := auth.NewToken()
	if a == b {
		t.Fatal("duplicate tokens")
	}
}
