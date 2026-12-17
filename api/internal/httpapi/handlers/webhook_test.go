package handlers_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"sumoslop/api/internal/httpapi/handlers"
	"sumoslop/api/internal/httpx"
	"sumoslop/api/internal/payment"
)

type fakeWebhook struct {
	replayed bool
	called   bool
	err      error
}

func (f *fakeWebhook) HandleWebhook(ctx context.Context, ev payment.Event) (bool, error) {
	f.called = true
	return f.replayed, f.err
}

func newWebhookServer(t *testing.T) (*fakeWebhook, payment.Signature, http.Handler) {
	t.Helper()
	fake := &fakeWebhook{}
	sig := payment.Signature{Secret: "secret"}
	h := handlers.NewWebhook(fake, payment.NewSandbox("http://localhost:8080/sandbox", sig))

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/webhooks/payments", h.Payments)
	return fake, sig, mux
}

func signedRequest(body string, sig payment.Signature) *http.Request {
	req := httptest.NewRequest("POST", "/api/v1/webhooks/payments", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Sumoslop-Signature", sig.Sign([]byte(body), time.Now()))
	return req
}

const webhookBody = `{"event_id":"evt_1","provider_ref":"sbx_1","amount":50000,"status":"paid","occurred_at":"2026-01-01T00:00:00Z"}`

func TestWebhookRejectsBadSignature(t *testing.T) {
	fake, _, srv := newWebhookServer(t)
	req := httptest.NewRequest("POST", "/api/v1/webhooks/payments", strings.NewReader(webhookBody))
	req.Header.Set("X-Sumoslop-Signature", "t=1,v1=deadbeef")
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != 401 {
		t.Fatalf("code=%d", rec.Code)
	}
	if fake.called {
		t.Fatal("handler processed an unsigned event")
	}
}

func TestWebhookAcceptsSignedEvent(t *testing.T) {
	fake, sig, srv := newWebhookServer(t)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, signedRequest(webhookBody, sig))

	if rec.Code != 200 {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body)
	}
	if !fake.called {
		t.Fatal("handler did not process the event")
	}
	if !strings.Contains(rec.Body.String(), `"replayed":false`) {
		t.Fatalf("body=%s", rec.Body)
	}
}

func TestWebhookMissingSignatureIs401(t *testing.T) {
	_, _, srv := newWebhookServer(t)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest("POST", "/api/v1/webhooks/payments", strings.NewReader(webhookBody)))
	if rec.Code != 401 {
		t.Fatalf("code=%d", rec.Code)
	}
}

func TestWebhookMapsDomainErrors(t *testing.T) {
	fake := &fakeWebhook{err: httpx.NotFound()}
	provider := payment.NewSandbox("http://localhost:8080/sandbox", payment.Signature{Secret: "secret"})
	h := handlers.NewWebhook(fake, provider)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/webhooks/payments", h.Payments)
	req := signedRequest(webhookBody, payment.Signature{Secret: "secret"})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body)
	}
}

func TestWebhookMalformedPayloadIs400(t *testing.T) {
	_, sig, srv := newWebhookServer(t)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, signedRequest("{", sig))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body)
	}
}

func TestWebhookMapsConflict(t *testing.T) {
	fake := &fakeWebhook{err: httpx.Conflict("nominal pembayaran tidak sesuai")}
	provider := payment.NewSandbox("http://localhost:8080/sandbox", payment.Signature{Secret: "secret"})
	h := handlers.NewWebhook(fake, provider)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/webhooks/payments", h.Payments)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, signedRequest(webhookBody, payment.Signature{Secret: "secret"}))
	if rec.Code != http.StatusConflict {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body)
	}
}

func TestWebhookTamperedBodyIs401(t *testing.T) {
	_, sig, srv := newWebhookServer(t)
	req := signedRequest(webhookBody, sig)
	body := strings.Replace(webhookBody, "50000", "90000", 1)
	req = httptest.NewRequest("POST", "/api/v1/webhooks/payments", strings.NewReader(body))
	req.Header.Set("X-Sumoslop-Signature", sig.Sign([]byte(webhookBody), time.Now()))
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != 401 {
		t.Fatalf("code=%d", rec.Code)
	}
}
