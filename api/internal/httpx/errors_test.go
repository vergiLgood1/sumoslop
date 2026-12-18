package httpx

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWriteErrorUnknownIs500(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteError(rec, errors.New("boom"))
	if rec.Code != 500 {
		t.Fatalf("code=%d", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "boom") {
		t.Fatal("leaked internal error")
	}
}

func TestWriteErrorValidationIs422WithFields(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteError(rec, Validation(map[string]string{"amount": "minimal 10000"}))
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("code=%d", rec.Code)
	}
	var body struct {
		Success bool
		Errors  map[string]string
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Success || body.Errors["amount"] == "" {
		t.Fatalf("body=%s", rec.Body)
	}
}

func TestWriteErrorNotFoundIs404(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteError(rec, NotFound())
	if rec.Code != 404 {
		t.Fatalf("code=%d", rec.Code)
	}
}

func TestWriteErrorPaymentRequiredIs402(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteError(rec, PaymentRequired(""))
	if rec.Code != http.StatusPaymentRequired {
		t.Fatalf("code=%d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "saldo tidak mencukupi") {
		t.Fatalf("body=%s", rec.Body)
	}
}

func TestWriteErrorBadGatewayIs502(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteError(rec, BadGateway(""))
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("code=%d", rec.Code)
	}
}
