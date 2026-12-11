package payment_test

import (
	"testing"
	"time"

	"sumoslop/api/internal/payment"
)

func TestSignatureRoundtrip(t *testing.T) {
	s := payment.Signature{Secret: "secret"}
	body := []byte(`{"event_id":"e1"}`)
	now := time.Unix(1700000000, 0)

	h := s.Sign(body, now)
	if err := s.Verify(h, body, now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := s.Verify(h, body, now.Add(6*time.Minute)); err == nil {
		t.Fatal("accepted stale signature")
	}
	if err := s.Verify(h, []byte(`{"event_id":"e2"}`), now); err == nil {
		t.Fatal("accepted tampered body")
	}
	if err := s.Verify("garbage", body, now); err == nil {
		t.Fatal("accepted malformed header")
	}
}

func TestSignatureRejectsWrongSecret(t *testing.T) {
	body := []byte(`{"event_id":"e1"}`)
	now := time.Now()
	h := payment.Signature{Secret: "a"}.Sign(body, now)
	if err := (payment.Signature{Secret: "b"}).Verify(h, body, now); err == nil {
		t.Fatal("accepted signature from another secret")
	}
}

func TestSignatureToleratesClockSkewWithinWindow(t *testing.T) {
	body := []byte(`{"x":1}`)
	s := payment.Signature{Secret: "s"}
	now := time.Unix(1700000000, 0)
	h := s.Sign(body, now)
	if err := s.Verify(h, body, now.Add(-4*time.Minute)); err != nil {
		t.Fatalf("future-dated header rejected: %v", err)
	}
}
