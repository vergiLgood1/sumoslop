package payment_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"sumoslop/api/internal/payment"
)

func TestSumopodCreateTopupSendsExpectedRequest(t *testing.T) {
	topupID := uuid.New()
	userID := uuid.New()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v1/payments" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("X-Api-Key"); got != "key" {
			t.Errorf("api key = %q", got)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode body: %v", err)
		}
		if body["order_id"] != topupID.String() {
			t.Errorf("order_id = %v", body["order_id"])
		}
		if body["amount"] != float64(50000) {
			t.Errorf("amount = %v", body["amount"])
		}
		if body["currency"] != "IDR" {
			t.Errorf("currency = %v", body["currency"])
		}
		if body["payment_method_type_code"] != "QRIS" {
			t.Errorf("method = %v", body["payment_method_type_code"])
		}
		if body["success_return_url"] != "https://app.example/done" {
			t.Errorf("success url = %v", body["success_return_url"])
		}
		if body["cancel_return_url"] != "https://app.example/cancel" {
			t.Errorf("cancel url = %v", body["cancel_return_url"])
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"payment_link_url":"https://pay.example/x","payment_code":"QR1"}`))
	}))
	defer srv.Close()

	p := payment.NewSumopod(payment.SumopodConfig{
		APIKey: "key", BaseURL: srv.URL,
		SuccessURL: "https://app.example/done", CancelURL: "https://app.example/cancel",
	})
	res, err := p.CreateTopup(context.Background(), payment.CreateTopupInput{
		TopupID: topupID, UserID: userID, Amount: 50000, Currency: "IDR",
		ExpiresAt: time.Now().Add(30 * time.Minute),
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.ProviderRef != topupID.String() || res.PaymentURL != "https://pay.example/x" {
		t.Fatalf("result = %+v", res)
	}
	if p.Name() != "sumopod" {
		t.Fatalf("name = %q", p.Name())
	}
}

func TestSumopodCreateTopupOmitsEmptyReturnURLs(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		for _, key := range []string{"success_return_url", "cancel_return_url"} {
			if _, ok := body[key]; ok {
				t.Errorf("%s should be omitted", key)
			}
		}
		_, _ = w.Write([]byte(`{"payment_link_url":"https://pay.example/x"}`))
	}))
	defer srv.Close()
	p := payment.NewSumopod(payment.SumopodConfig{APIKey: "key", BaseURL: srv.URL})
	if _, err := p.CreateTopup(context.Background(), payment.CreateTopupInput{
		TopupID: uuid.New(), Amount: 50000, Currency: "IDR",
	}); err != nil {
		t.Fatal(err)
	}
}

func TestSumopodCreateTopupRejectsUnsafePaymentLink(t *testing.T) {
	for _, link := range []string{"javascript:alert(1)", "data:text/html,hi", "https://", "/relative"} {
		t.Run(link, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_ = json.NewEncoder(w).Encode(map[string]string{"payment_link_url": link})
			}))
			defer srv.Close()
			p := payment.NewSumopod(payment.SumopodConfig{APIKey: "key", BaseURL: srv.URL})
			if _, err := p.CreateTopup(context.Background(), payment.CreateTopupInput{
				TopupID: uuid.New(), Amount: 50000, Currency: "IDR",
			}); err == nil {
				t.Fatalf("expected error for link %q", link)
			}
		})
	}
}

func TestSumopodCreateTopupErrors(t *testing.T) {
	cases := []struct {
		name   string
		status int
		body   string
	}{
		{"server error", http.StatusInternalServerError, `{"error":"boom"}`},
		{"invalid json", http.StatusOK, `{`},
		{"missing link", http.StatusOK, `{"payment_code":"QR1"}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()
			p := payment.NewSumopod(payment.SumopodConfig{APIKey: "key", BaseURL: srv.URL})
			if _, err := p.CreateTopup(context.Background(), payment.CreateTopupInput{
				TopupID: uuid.New(), Amount: 50000, Currency: "IDR",
			}); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func svixHeaders(secret, body string, ts time.Time) http.Header {
	id := "msg_1"
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(id + "." + strconv.FormatInt(ts.Unix(), 10) + "." + body))
	sig := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	h := http.Header{}
	h.Set("svix-id", id)
	h.Set("svix-timestamp", strconv.FormatInt(ts.Unix(), 10))
	h.Set("svix-signature", "v1,"+sig)
	return h
}

func TestSumopodVerifyWebhookSvix(t *testing.T) {
	rawSecret := "test-secret"
	encoded := base64.StdEncoding.EncodeToString([]byte(rawSecret))
	p := payment.NewSumopod(payment.SumopodConfig{WebhookSecret: "whsec_" + encoded})
	body := `{"order_id":"o1","amount":50000,"status":"completed"}`
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))

	valid := svixHeaders(rawSecret, body, time.Now())
	for k, v := range valid {
		req.Header[k] = v
	}
	if err := p.VerifyWebhook(req, []byte(body)); err != nil {
		t.Fatalf("valid signature rejected: %v", err)
	}

	multi := valid.Clone()
	multi.Set("svix-signature", "v1,bad "+valid.Get("svix-signature"))
	req.Header = multi
	if err := p.VerifyWebhook(req, []byte(body)); err != nil {
		t.Fatalf("multi signature rejected: %v", err)
	}

	wrong := svixHeaders("other-secret", body, time.Now())
	req.Header = wrong
	if err := p.VerifyWebhook(req, []byte(body)); !errors.Is(err, payment.ErrBadSignature) {
		t.Fatalf("wrong secret err = %v", err)
	}

	stale := svixHeaders(rawSecret, body, time.Now().Add(-10*time.Minute))
	req.Header = stale
	if err := p.VerifyWebhook(req, []byte(body)); !errors.Is(err, payment.ErrBadSignature) {
		t.Fatalf("stale timestamp err = %v", err)
	}

	req.Header = http.Header{}
	if err := p.VerifyWebhook(req, []byte(body)); !errors.Is(err, payment.ErrBadSignature) {
		t.Fatalf("missing headers err = %v", err)
	}
}

func TestSumopodVerifyWebhookToken(t *testing.T) {
	p := payment.NewSumopod(payment.SumopodConfig{WebhookToken: "whtok_abc"})
	body := []byte(`{}`)

	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(string(body)))
	req.Header.Set("X-Webhook-Token", "whtok_abc")
	if err := p.VerifyWebhook(req, body); err != nil {
		t.Fatalf("valid token rejected: %v", err)
	}

	req.Header.Set("X-Webhook-Token", "whtok_wrong")
	if err := p.VerifyWebhook(req, body); !errors.Is(err, payment.ErrBadSignature) {
		t.Fatalf("wrong token err = %v", err)
	}

	req.Header.Del("X-Webhook-Token")
	if err := p.VerifyWebhook(req, body); !errors.Is(err, payment.ErrBadSignature) {
		t.Fatalf("missing token err = %v", err)
	}
}

func TestSumopodVerifyWebhookAcceptsEitherCredential(t *testing.T) {
	secret := "either-secret"
	encoded := base64.StdEncoding.EncodeToString([]byte(secret))
	p := payment.NewSumopod(payment.SumopodConfig{
		WebhookSecret: "whsec_" + encoded,
		WebhookToken:  "whtok_abc",
	})
	body := `{"order_id":"o1","amount":50000,"status":"completed"}`

	tokenOnly := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	tokenOnly.Header.Set("X-Webhook-Token", "whtok_abc")
	tokenOnly.Header.Set("svix-signature", "v1,bad")
	if err := p.VerifyWebhook(tokenOnly, []byte(body)); err != nil {
		t.Fatalf("valid token rejected when svix invalid: %v", err)
	}

	svixOnly := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	for k, v := range svixHeaders(secret, body, time.Now()) {
		svixOnly.Header[k] = v
	}
	svixOnly.Header.Set("X-Webhook-Token", "whtok_wrong")
	if err := p.VerifyWebhook(svixOnly, []byte(body)); err != nil {
		t.Fatalf("valid svix rejected when token invalid: %v", err)
	}

	neither := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	neither.Header.Set("X-Webhook-Token", "whtok_wrong")
	neither.Header = svixHeaders("other", body, time.Now())
	if err := p.VerifyWebhook(neither, []byte(body)); !errors.Is(err, payment.ErrBadSignature) {
		t.Fatalf("both bad err = %v", err)
	}
}

func TestSumopodParseWebhookPreferredTypeAndFlexibleAmount(t *testing.T) {
	p := payment.NewSumopod(payment.SumopodConfig{APIKey: "key", WebhookToken: "whtok_abc"})

	for _, tc := range []struct {
		name   string
		body   string
		status string
		amount int64
		id     string
	}{
		{
			name:   "type outranks unknown status",
			body:   `{"type":"payment.completed","status":"pending","data":{"order_id":"o7","amount":"50000"}}`,
			status: "paid", amount: 50000,
		},
		{
			name:   "integral float amount",
			body:   `{"order_id":"o8","amount":50000.0,"status":"paid"}`,
			status: "paid", amount: 50000,
		},
		{
			name:   "payload id namespaced by status",
			body:   `{"id":"pay_1","order_id":"o9","amount":50000,"status":"paid"}`,
			status: "paid", amount: 50000, id: "pay_1:paid",
		},
		{
			name:   "same payload id different status",
			body:   `{"id":"pay_1","order_id":"o9","amount":50000,"status":"failed"}`,
			status: "failed", amount: 50000, id: "pay_1:failed",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tc.body))
			ev, err := p.ParseWebhook(req)
			if err != nil {
				t.Fatal(err)
			}
			if ev.Status != tc.status || ev.Amount != tc.amount {
				t.Fatalf("event = %+v", ev)
			}
			if tc.id != "" && ev.ID != tc.id {
				t.Fatalf("id = %q want %q", ev.ID, tc.id)
			}
		})
	}

	for _, body := range []string{
		`{"order_id":"o10","status":"paid"}`,
		`{"order_id":"o11","status":"paid","amount":"abc"}`,
		`{"order_id":"o12","status":"paid","amount":12.5}`,
	} {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
		if _, err := p.ParseWebhook(req); err == nil {
			t.Fatalf("expected error for body %s", body)
		}
	}
}

func TestSumopodParseWebhook(t *testing.T) {
	p := payment.NewSumopod(payment.SumopodConfig{APIKey: "key", WebhookToken: "whtok_abc"})

	flat := `{"payment_id":"p1","order_id":"o1","amount":50000,"status":"completed","paid_at":"2026-12-17T10:00:00Z"}`
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(flat))
	req.Header.Set("svix-id", "msg_1")
	ev, err := p.ParseWebhook(req)
	if err != nil {
		t.Fatal(err)
	}
	if ev.ID != "msg_1" || ev.ProviderRef != "o1" || ev.Amount != 50000 || ev.Status != "paid" {
		t.Fatalf("event = %+v", ev)
	}
	if !ev.OccurredAt.Equal(time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)) {
		t.Fatalf("occurred = %v", ev.OccurredAt)
	}
	if string(ev.Raw) != flat {
		t.Fatalf("raw = %s", ev.Raw)
	}

	for _, tc := range []struct {
		body string
		want string
	}{
		{`{"type":"payment.failed","data":{"order_id":"o2","amount":50000,"status":"failed"}}`, "failed"},
		{`{"type":"payment.expired","data":{"order_id":"o3","amount":50000}}`, "expired"},
		{`{"event_id":"evt_x","order_id":"o4","amount":50000,"status":"paid"}`, "paid"},
	} {
		req = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tc.body))
		ev, err := p.ParseWebhook(req)
		if err != nil {
			t.Fatalf("body %s: %v", tc.body, err)
		}
		if ev.Status != tc.want {
			t.Fatalf("body %s: status=%q want %q", tc.body, ev.Status, tc.want)
		}
		if ev.ID == "" || ev.ProviderRef == "" {
			t.Fatalf("body %s: event=%+v", tc.body, ev)
		}
	}

	hashed := `{"order_id":"o5","amount":50000,"status":"completed"}`
	req = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(hashed))
	ev1, err := p.ParseWebhook(req)
	if err != nil {
		t.Fatal(err)
	}
	req = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(hashed))
	ev2, err := p.ParseWebhook(req)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(hashed))
	wantID := "sha256:" + hex.EncodeToString(sum[:])
	if ev1.ID != wantID || ev2.ID != wantID {
		t.Fatalf("ids=%q,%q want %q", ev1.ID, ev2.ID, wantID)
	}

	req = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"amount":50000,"status":"completed"}`))
	if _, err := p.ParseWebhook(req); err == nil {
		t.Fatal("expected error without order_id")
	}
	req = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"order_id":"o6","amount":50000,"status":"weird"}`))
	if _, err := p.ParseWebhook(req); err == nil {
		t.Fatal("expected error for unknown status")
	}
}
