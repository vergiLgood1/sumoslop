package httpx

import (
	"errors"
	"net/http"
)

// Kind classifies an API error so the HTTP layer can map it to a status.
type Kind int

const (
	KindBadRequest Kind = iota + 1
	KindUnauthorized
	KindForbidden
	KindNotFound
	KindConflict
	KindValidation
	KindTooMany
	KindPaymentRequired
	KindBadGateway
)

// Error is an error carrying its HTTP classification and optional field messages.
type Error struct {
	Kind    Kind
	Message string
	Fields  map[string]string
	Cause   error
}

func (e *Error) Error() string { return e.Message }
func (e *Error) Unwrap() error { return e.Cause }

// BadRequest reports malformed input.
func BadRequest(msg string) *Error { return &Error{Kind: KindBadRequest, Message: msg} }

// Unauthorized reports a missing or invalid session.
func Unauthorized() *Error {
	return &Error{Kind: KindUnauthorized, Message: "silakan masuk terlebih dahulu"}
}

// Forbidden reports an authenticated user lacking permission.
func Forbidden() *Error { return &Error{Kind: KindForbidden, Message: "tidak punya akses"} }

// NotFound reports a missing or inaccessible resource.
func NotFound() *Error { return &Error{Kind: KindNotFound, Message: "data tidak ditemukan"} }

// Conflict reports a state conflict such as a duplicate email.
func Conflict(msg string) *Error { return &Error{Kind: KindConflict, Message: msg} }

// Validation reports field-level validation failures.
func Validation(fields map[string]string) *Error {
	return &Error{Kind: KindValidation, Message: "data tidak valid", Fields: fields}
}

// TooMany reports a rate limit breach.
func TooMany() *Error { return &Error{Kind: KindTooMany, Message: "terlalu banyak permintaan"} }

// PaymentRequired reports insufficient available balance.
func PaymentRequired(msg string) *Error {
	if msg == "" {
		msg = "saldo tidak mencukupi"
	}
	return &Error{Kind: KindPaymentRequired, Message: msg}
}

// BadGateway reports an invalid or failed upstream response.
func BadGateway(msg string) *Error {
	if msg == "" {
		msg = "provider AI gagal merespons"
	}
	return &Error{Kind: KindBadGateway, Message: msg}
}

// Wrap attaches a cause for logging without changing the client-facing message.
func Wrap(err error, msg string) *Error {
	return &Error{Kind: KindBadRequest, Message: msg, Cause: err}
}

// WriteError maps any error to its envelope representation.
func WriteError(w http.ResponseWriter, err error) {
	var apiErr *Error
	if !errors.As(err, &apiErr) {
		Fail(w, http.StatusInternalServerError, "terjadi kesalahan pada server", nil)
		return
	}
	switch apiErr.Kind {
	case KindBadRequest:
		Fail(w, http.StatusBadRequest, apiErr.Message, apiErr.Fields)
	case KindUnauthorized:
		Fail(w, http.StatusUnauthorized, apiErr.Message, apiErr.Fields)
	case KindForbidden:
		Fail(w, http.StatusForbidden, apiErr.Message, apiErr.Fields)
	case KindNotFound:
		Fail(w, http.StatusNotFound, apiErr.Message, apiErr.Fields)
	case KindConflict:
		Fail(w, http.StatusConflict, apiErr.Message, apiErr.Fields)
	case KindValidation:
		Fail(w, http.StatusUnprocessableEntity, apiErr.Message, apiErr.Fields)
	case KindTooMany:
		Fail(w, http.StatusTooManyRequests, apiErr.Message, apiErr.Fields)
	case KindPaymentRequired:
		Fail(w, http.StatusPaymentRequired, apiErr.Message, apiErr.Fields)
	case KindBadGateway:
		Fail(w, http.StatusBadGateway, apiErr.Message, apiErr.Fields)
	default:
		Fail(w, http.StatusInternalServerError, "terjadi kesalahan pada server", nil)
	}
}
