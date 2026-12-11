package payment_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"sumoslop/api/internal/httpx"
	"sumoslop/api/internal/payment"
)

type fakeLookup struct {
	topup payment.Topup
	err   error
}

func (f *fakeLookup) TopupByProviderRef(ctx context.Context, ref string) (payment.Topup, error) {
	if f.err != nil {
		return payment.Topup{}, f.err
	}
	return f.topup, nil
}

func TestSandboxPayRendersForm(t *testing.T) {
	lookup := &fakeLookup{topup: payment.Topup{Amount: 50000, Status: "pending"}}
	page := payment.NewSandboxPage(lookup, payment.NewSandbox("http://x", payment.Signature{Secret: "s"}),
		payment.Signature{Secret: "s"}, "http://target.test/webhook")

	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/sandbox/pay/sbx_1", nil)
	page.Pay(rec, req)

	if rec.Code != 200 {
		t.Fatalf("code=%d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Fatalf("content-type=%s", ct)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "/sandbox/pay/sbx_1/complete") || !strings.Contains(body, "50000") {
		t.Fatalf("body=%s", body)
	}
}

func TestSandboxPayUnknownRefIs404(t *testing.T) {
	lookup := &fakeLookup{err: httpx.NotFound()}
	page := payment.NewSandboxPage(lookup, payment.NewSandbox("http://x", payment.Signature{Secret: "s"}),
		payment.Signature{Secret: "s"}, "http://target.test/webhook")

	rec := httptest.NewRecorder()
	page.Pay(rec, httptest.NewRequest("GET", "/sandbox/pay/nope", nil))
	if rec.Code != 404 {
		t.Fatalf("code=%d", rec.Code)
	}
}

func TestSandboxCompleteDeliversSignedWebhook(t *testing.T) {
	var gotSig string
	var gotBody string
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotSig = r.Header.Get("X-Sumoslop-Signature")
		raw, _ := io.ReadAll(r.Body)
		gotBody = string(raw)
		w.WriteHeader(200)
	}))
	defer target.Close()

	lookup := &fakeLookup{topup: payment.Topup{Amount: 75000, Status: "pending", ProviderRef: "sbx_2"}}
	sig := payment.Signature{Secret: "secret"}
	page := payment.NewSandboxPage(lookup, payment.NewSandbox("http://x", sig), sig, target.URL)

	rec := httptest.NewRecorder()
	page.Complete(rec, httptest.NewRequest("POST", "/sandbox/pay/sbx_2/complete", nil))

	if rec.Code != 200 {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body)
	}
	if !strings.Contains(rec.Body.String(), "dibayar") {
		t.Fatalf("body=%s", rec.Body)
	}
	if gotBody == "" || !strings.Contains(gotBody, `"provider_ref":"sbx_2"`) || !strings.Contains(gotBody, `"amount":75000`) {
		t.Fatalf("webhook body=%s", gotBody)
	}
	if gotSig == "" {
		t.Fatal("webhook not signed")
	}
	if err := sig.Verify(gotSig, []byte(gotBody), time.Now()); err != nil {
		t.Fatalf("signature invalid: %v", err)
	}
}

func TestSandboxCompleteOnPaidTopupIsNoop(t *testing.T) {
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("webhook should not be delivered")
	}))
	defer target.Close()

	lookup := &fakeLookup{topup: payment.Topup{Amount: 75000, Status: "paid", ProviderRef: "sbx_3"}}
	sig := payment.Signature{Secret: "secret"}
	page := payment.NewSandboxPage(lookup, payment.NewSandbox("http://x", sig), sig, target.URL)

	rec := httptest.NewRecorder()
	page.Complete(rec, httptest.NewRequest("POST", "/sandbox/pay/sbx_3/complete", nil))
	if rec.Code != 200 {
		t.Fatalf("code=%d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "paid") {
		t.Fatalf("body=%s", rec.Body)
	}
}
