package auth_test

import (
	"strings"
	"testing"

	"sumoslop/api/internal/auth"
)

func TestHashVerifyRoundtrip(t *testing.T) {
	h, err := auth.HashPassword("correct horse battery")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(h, "$argon2id$v=19$m=19456,t=2,p=1$") {
		t.Fatalf("hash = %q", h)
	}
	ok, err := auth.VerifyPassword(h, "correct horse battery")
	if err != nil || !ok {
		t.Fatalf("ok=%v err=%v", ok, err)
	}
	bad, err := auth.VerifyPassword(h, "wrong")
	if err != nil {
		t.Fatalf("verify wrong: %v", err)
	}
	if bad {
		t.Fatal("accepted wrong password")
	}
}

func TestHashIsSalted(t *testing.T) {
	a, err := auth.HashPassword("same")
	if err != nil {
		t.Fatal(err)
	}
	b, err := auth.HashPassword("same")
	if err != nil {
		t.Fatal(err)
	}
	if a == b {
		t.Fatal("identical hashes, salt missing")
	}
}

func TestVerifyRejectsMalformed(t *testing.T) {
	if _, err := auth.VerifyPassword("not-a-phc-string", "x"); err == nil {
		t.Fatal("expected error")
	}
}
