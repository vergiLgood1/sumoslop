package payment

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	sumopodDefaultBaseURL = "https://api-pay-sandbox.sumopod.com"
	sumopodSignatureSkew  = 5 * time.Minute
)

// SumopodConfig carries the credentials and URLs for the Managed Payment provider.
type SumopodConfig struct {
	APIKey        string
	BaseURL       string
	WebhookSecret string
	WebhookToken  string
	SuccessURL    string
	CancelURL     string
}

// Sumopod talks to Sumopod Managed Payment over HTTP.
type Sumopod struct {
	apiKey        string
	baseURL       string
	webhookSecret string
	webhookToken  string
	successURL    string
	cancelURL     string
	client        *http.Client
	now           func() time.Time
}

// NewSumopod builds the provider with a bounded HTTP client.
func NewSumopod(cfg SumopodConfig) *Sumopod {
	base := strings.TrimRight(cfg.BaseURL, "/")
	if base == "" {
		base = sumopodDefaultBaseURL
	}
	return &Sumopod{
		apiKey:        cfg.APIKey,
		baseURL:       base,
		webhookSecret: cfg.WebhookSecret,
		webhookToken:  cfg.WebhookToken,
		successURL:    cfg.SuccessURL,
		cancelURL:     cfg.CancelURL,
		client:        &http.Client{Timeout: 10 * time.Second},
		now:           time.Now,
	}
}

// Name identifies the provider in storage.
func (s *Sumopod) Name() string { return "sumopod" }

type sumopodCreateRequest struct {
	OrderID               string `json:"order_id"`
	Amount                int64  `json:"amount"`
	Currency              string `json:"currency"`
	PaymentMethodTypeCode string `json:"payment_method_type_code"`
	SuccessReturnURL      string `json:"success_return_url,omitempty"`
	CancelReturnURL       string `json:"cancel_return_url,omitempty"`
}

type sumopodCreateResponse struct {
	PaymentLinkURL string `json:"payment_link_url"`
}

// CreateTopup asks Sumopod for a QRIS payment link.
func (s *Sumopod) CreateTopup(ctx context.Context, in CreateTopupInput) (TopupResult, error) {
	currency := in.Currency
	if currency == "" {
		currency = "IDR"
	}
	payload := sumopodCreateRequest{
		OrderID:               in.TopupID.String(),
		Amount:                in.Amount,
		Currency:              currency,
		PaymentMethodTypeCode: "QRIS",
		SuccessReturnURL:      s.successURL,
		CancelReturnURL:       s.cancelURL,
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return TopupResult{}, fmt.Errorf("encode payment: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.baseURL+"/api/v1/payments", bytes.NewReader(raw))
	if err != nil {
		return TopupResult{}, fmt.Errorf("build payment request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Api-Key", s.apiKey)

	res, err := s.client.Do(req)
	if err != nil {
		return TopupResult{}, fmt.Errorf("call payment provider: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode >= 300 {
		_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 1<<20))
		return TopupResult{}, fmt.Errorf("payment provider returned %d", res.StatusCode)
	}

	var out sumopodCreateResponse
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&out); err != nil {
		return TopupResult{}, fmt.Errorf("decode payment response: %w", err)
	}
	link := strings.TrimSpace(out.PaymentLinkURL)
	if link == "" {
		return TopupResult{}, fmt.Errorf("payment provider returned no payment link")
	}
	u, err := url.Parse(link)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return TopupResult{}, fmt.Errorf("payment provider returned an invalid payment link")
	}
	return TopupResult{ProviderRef: in.TopupID.String(), PaymentURL: link}, nil
}

// VerifyWebhook accepts a matching X-Webhook-Token or a valid Svix signature.
func (s *Sumopod) VerifyWebhook(r *http.Request, body []byte) error {
	if s.webhookToken != "" {
		got := r.Header.Get("X-Webhook-Token")
		if subtle.ConstantTimeCompare([]byte(got), []byte(s.webhookToken)) == 1 {
			return nil
		}
	}
	if s.webhookSecret != "" {
		if verifySvix(s.webhookSecret, r.Header, body, s.now()) == nil {
			return nil
		}
	}
	return ErrBadSignature
}

func verifySvix(secret string, h http.Header, body []byte, now time.Time) error {
	id := h.Get("svix-id")
	tsRaw := h.Get("svix-timestamp")
	sigHeader := h.Get("svix-signature")
	if id == "" || tsRaw == "" || sigHeader == "" {
		return ErrBadSignature
	}
	ts, err := strconv.ParseInt(tsRaw, 10, 64)
	if err != nil {
		return ErrBadSignature
	}
	if skew := now.Sub(time.Unix(ts, 0)); skew < -sumopodSignatureSkew || skew > sumopodSignatureSkew {
		return ErrBadSignature
	}
	key, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(secret, "whsec_"))
	if err != nil {
		return ErrBadSignature
	}
	mac := hmac.New(sha256.New, key)
	fmt.Fprintf(mac, "%s.%s.", id, tsRaw)
	mac.Write(body)
	expected := mac.Sum(nil)

	for _, part := range strings.Fields(sigHeader) {
		scheme, value, ok := strings.Cut(part, ",")
		if !ok || scheme != "v1" {
			continue
		}
		got, err := base64.StdEncoding.DecodeString(value)
		if err != nil {
			continue
		}
		if hmac.Equal(got, expected) {
			return nil
		}
	}
	return ErrBadSignature
}

type sumopodAmount struct {
	Set   bool
	Value int64
}

func (a *sumopodAmount) UnmarshalJSON(data []byte) error {
	raw := strings.TrimSpace(string(data))
	if raw == "" || raw == "null" {
		return nil
	}
	if strings.HasPrefix(raw, `"`) {
		var s string
		if err := json.Unmarshal(data, &s); err != nil {
			return err
		}
		raw = strings.TrimSpace(s)
	}
	if raw == "" {
		return fmt.Errorf("empty amount")
	}
	if n, err := strconv.ParseInt(raw, 10, 64); err == nil {
		a.Set, a.Value = true, n
		return nil
	}
	f, err := strconv.ParseFloat(raw, 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) || f != math.Trunc(f) {
		return fmt.Errorf("invalid amount %q", raw)
	}
	a.Set, a.Value = true, int64(f)
	return nil
}

type sumopodPayload struct {
	EventID   string          `json:"event_id"`
	ID        string          `json:"id"`
	Type      string          `json:"type"`
	Event     string          `json:"event"`
	EventType string          `json:"event_type"`
	PaymentID string          `json:"payment_id"`
	OrderID   string          `json:"order_id"`
	Amount    sumopodAmount   `json:"amount"`
	Status    string          `json:"status"`
	PaidAt    *time.Time      `json:"paid_at"`
	CreatedAt *time.Time      `json:"created_at"`
	Data      *sumopodPayload `json:"data"`
}

// ParseWebhook reads a Sumopod callback into a normalised event.
func (s *Sumopod) ParseWebhook(r *http.Request) (Event, error) {
	raw, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		return Event{}, fmt.Errorf("read body: %w", err)
	}
	var payload sumopodPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return Event{}, fmt.Errorf("decode event: %w", err)
	}

	nested := payload.Data
	if nested == nil {
		nested = &sumopodPayload{}
	}

	orderID := firstNonEmpty(payload.OrderID, nested.OrderID)
	if orderID == "" {
		return Event{}, fmt.Errorf("missing order_id")
	}

	types := []string{payload.Type, payload.Event, payload.EventType, nested.Type, nested.Event, nested.EventType}
	statuses := []string{payload.Status, nested.Status}
	var status, statusRaw string
	for _, rawStatus := range append(types, statuses...) {
		if rawStatus == "" {
			continue
		}
		if statusRaw == "" {
			statusRaw = rawStatus
		}
		if mapped, err := mapSumopodStatus(rawStatus); err == nil {
			status = mapped
			break
		}
	}
	if status == "" {
		return Event{}, fmt.Errorf("unknown payment status %q", statusRaw)
	}

	eventID := r.Header.Get("svix-id")
	if eventID == "" {
		eventID = firstNonEmpty(payload.EventID, nested.EventID)
	}
	if eventID == "" {
		if payloadID := firstNonEmpty(payload.ID, nested.ID); payloadID != "" {
			eventID = payloadID + ":" + status
		}
	}
	if eventID == "" {
		sum := sha256.Sum256(raw)
		eventID = "sha256:" + hex.EncodeToString(sum[:])
	}

	var amount int64
	amountSet := false
	if payload.Amount.Set {
		amount, amountSet = payload.Amount.Value, true
	} else if nested.Amount.Set {
		amount, amountSet = nested.Amount.Value, true
	}
	if status == "paid" && !amountSet {
		return Event{}, fmt.Errorf("missing amount for paid event")
	}

	occurred := firstTime(payload.PaidAt, nested.PaidAt, payload.CreatedAt, nested.CreatedAt)
	if occurred.IsZero() {
		occurred = s.now().UTC()
	}

	return Event{
		ID:          eventID,
		ProviderRef: orderID,
		Amount:      amount,
		Status:      status,
		OccurredAt:  occurred,
		Raw:         raw,
	}, nil
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

func firstTime(values ...*time.Time) time.Time {
	for _, v := range values {
		if v != nil && !v.IsZero() {
			return *v
		}
	}
	return time.Time{}
}

func mapSumopodStatus(raw string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "completed", "paid", "success", "payment.completed":
		return "paid", nil
	case "failed", "payment.failed":
		return "failed", nil
	case "expired", "payment.expired":
		return "expired", nil
	default:
		return "", fmt.Errorf("unknown payment status %q", raw)
	}
}
