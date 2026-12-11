package handlers

import (
	"net/http/httptest"
	"testing"
)

func TestHealthzReturnsOK(t *testing.T) {
	h := Health(func() error { return nil })
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/healthz", nil))
	if rec.Code != 200 {
		t.Fatalf("code = %d", rec.Code)
	}
}
