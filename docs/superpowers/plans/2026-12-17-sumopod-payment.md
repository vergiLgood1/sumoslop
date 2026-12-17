# Sumopod Payment Adapter Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement the Sumopod Managed Payment provider so `PAYMENT_PROVIDER=sumopod` creates real QRIS payments, verifies Svix or token webhooks, and settles paid, failed, and expired top-ups without crediting twice.

**Architecture:** Extend the existing `payment.Provider` seam with provider-owned webhook verification, persist `payment_url` returned by hosted providers, and teach the top-up service the full pending/paid/failed/expired lifecycle. The Sumopod client stays a focused `sumopod.go` file with a fake-server test suite. Sandbox stays the default provider.

**Tech Stack:** Go 1.27, chi v5, pgx v5, PostgreSQL 18, golang-migrate, standard `net/http` and `crypto/hmac`.

**Spec:** `docs/superpowers/specs/2026-12-17-sumopod-payment-design.md`

## Global Constraints

- Wire JSON always `snake_case`; money is integer IDR; money actions stay transactional.
- `order_id` sent to Sumopod is the top-up UUID; stored `provider_ref` equals that `order_id`.
- Provider errors never log or return API keys, webhook secrets, or raw provider bodies.
- Webhook signature failures return 401; malformed payloads return 400; domain errors keep 404/409 mapping.
- Only `paid` events credit the wallet; `failed` and `expired` close the top-up without credit.
- Existing sandbox flow and `POST /api/v1/webhooks/payments` path must keep working.
- Code and comments in English; user-facing errors in Indonesian.

## Review Focus

- A `payment.failed` or `payment.expired` webhook arrives for a pending top-up. Expected: status closes, balance unchanged. Test: `TestWebhookFailedAndExpiredDoNotCredit` (Task 4).
- The same Sumopod event is delivered twice. Expected: one credit, replay is idempotent. Test: `TestSumopodTopupEndToEnd` (Task 5).
- Signed webhook has a stale timestamp or wrong signature, or wrong `X-Webhook-Token`. Expected: 401, handler never processes it. Tests: `TestSumopodVerifyWebhookSvix` and `TestWebhookRejectsBadSignature` (Tasks 2 and 3).
- Hosted provider omits `payment_link_url` or returns non-2xx. Expected: error, no top-up row committed. Tests: `TestSumopodCreateTopupErrors` and `TestCreateTopupRollsBackWhenProviderFails` (Tasks 1 and 3).
- Sumopod webhook reports a different amount than the top-up. Expected: top-up failed, no credit, 409 returned. Test: `TestWebhookAmountMismatchRejectsAndDoesNotCredit` (Task 4).

---

## File Structure

```
api/
├── cmd/server/main.go                         # provider factory
├── internal/config/config.go                  # Sumopod env + validation
├── internal/config/config_test.go
├── internal/httpapi/handlers/webhook.go       # verify via provider, map domain errors
├── internal/httpapi/handlers/webhook_test.go
├── internal/payment/provider.go               # VerifyWebhook on Provider
├── internal/payment/sandbox.go                # sandbox VerifyWebhook
├── internal/payment/sumopod.go                # new provider
├── internal/payment/sumopod_test.go
├── internal/payment/service.go                # persist payment_url, status lifecycle
├── internal/payment/webhook.go                # status switch
├── internal/payment/webhook_test.go
├── internal/payment/service_test.go
├── internal/store/topups.go                   # payment_url, MarkTopupExpired
└── migrations/000003_topup_payment_url.{up,down}.sql
```

---

### Task 1: Persist payment_url and expose expired state

**Files:**
- Create: `api/migrations/000003_topup_payment_url.up.sql`, `api/migrations/000003_topup_payment_url.down.sql`
- Modify: `api/internal/store/topups.go`, `api/internal/payment/service.go`, `api/internal/payment/service_test.go`

**Interfaces:**
- Produces: `store.AttachProviderRef(ctx, db, id, ref, paymentURL string) error`, `store.MarkTopupExpired(ctx, db, id) error`, `store.TopupRow.PaymentURL *string`.
- Consumes: existing `store.InsertTopup`, `store.GetTopupByID`.

- [ ] **Step 1: Write the failing tests**

Add to `api/internal/payment/service_test.go`:

```go
type fixedURLProvider struct{}

func (fixedURLProvider) CreateTopup(ctx context.Context, in payment.CreateTopupInput) (payment.TopupResult, error) {
	return payment.TopupResult{ProviderRef: "ext_1", PaymentURL: "https://pay.example/ext_1"}, nil
}
func (fixedURLProvider) VerifyWebhook(r *http.Request, body []byte) error { return nil }
func (fixedURLProvider) ParseWebhook(r *http.Request) (payment.Event, error) { return payment.Event{}, nil }
func (fixedURLProvider) Name() string { return "sumopod" }

func TestCreateTopupPersistsPaymentURL(t *testing.T) {
	pool, _, _, userID := newPaymentFixture(t)
	svc := payment.NewService(pool, fixedURLProvider{}, "sumopod")
	topup, err := svc.CreateTopup(context.Background(), userID, 50000)
	if err != nil {
		t.Fatal(err)
	}
	got, err := svc.GetTopup(context.Background(), userID, topup.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.PaymentURL != "https://pay.example/ext_1" || got.ProviderRef != "ext_1" {
		t.Fatalf("got=%+v", got)
	}
}
```

Update `failingProvider` in the same file with `VerifyWebhook` stub. Also update any other `Test*Provider` fixtures implementing `payment.Provider`.

- [ ] **Step 2: Run test to verify it fails**

Run: `cd api && docker compose up -d postgres valkey --wait && make migrate-up && go test -tags=integration ./internal/payment -run TestCreateTopupPersistsPaymentURL -v`
Expected: compile failure on missing `VerifyWebhook`/`payment_url` persistence.

- [ ] **Step 3: Implement migration, store, and service**

`000003_topup_payment_url.up.sql`:

```sql
ALTER TABLE topups ADD COLUMN payment_url text;
```

Down:

```sql
ALTER TABLE topups ALTER COLUMN payment_url DROP DEFAULT;
ALTER TABLE topups DROP COLUMN IF EXISTS payment_url;
```

In `store/topups.go`: add `PaymentURL *string` after `ProviderRef` in `TopupRow`; add `payment_url` to `topupColumns` after `provider_ref` and scan it in `scanTopup`; change `AttachProviderRef` to `UPDATE topups SET provider_ref = $2, payment_url = $3 WHERE id = $1`; add:

```go
func MarkTopupExpired(ctx context.Context, db DBTX, id uuid.UUID) error {
	_, err := db.Exec(ctx, `UPDATE topups SET status = 'expired' WHERE id = $1`, id)
	return err
}
```

In `payment/service.go`: `CreateTopup` passes `res.PaymentURL` to `AttachProviderRef`. In `toTopup`, use stored `row.PaymentURL` when non-nil and non-empty, otherwise the existing `URLBuilder` fallback.

- [ ] **Step 4: Run tests to verify they pass**

Run: `cd api && make migrate-up && go test -tags=integration ./internal/payment -v`
Expected: PASS, including existing top-up tests.

- [ ] **Step 5: Commit**

```bash
git add api/migrations api/internal/store/topups.go api/internal/payment/service.go api/internal/payment/service_test.go
git commit -m "feat(payment): persist hosted payment URLs and add expired state"
```

---

### Task 2: Add provider-owned webhook verification

**Files:**
- Modify: `api/internal/payment/provider.go`, `api/internal/payment/sandbox.go`, `api/internal/httpapi/handlers/webhook.go`, `api/internal/httpapi/handlers/webhook_test.go`, `api/internal/payment/service_test.go`

**Interfaces:**
- Produces: `Provider.VerifyWebhook(r *http.Request, body []byte) error`; `handlers.NewWebhook(svc WebhookService, provider payment.Provider) *Webhook`.
- Consumes: `payment.ErrBadSignature`.

- [ ] **Step 1: Write/update failing tests**

Update `webhook_test.go` helper to call `handlers.NewWebhook(fake, provider)` with a sandbox provider whose signature secret is `"secret"`. Keep all existing 401/200 tests. Add:

```go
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
```

Change `fakeWebhook` to hold `err error` and return it from `HandleWebhook`. Set `provider` in test file accordingly.

- [ ] **Step 2: Run tests to verify they fail**

Run: `cd api && go test ./internal/httpapi/handlers -run TestWebhook -v`
Expected: compile failure on `fakeWebhook.err`/new constructor signature.

- [ ] **Step 3: Implement verification seam and handler mapping**

In `provider.go` add `VerifyWebhook(r *http.Request, body []byte) error` to `Provider`.

In `sandbox.go` implement:

```go
func (s *Sandbox) VerifyWebhook(r *http.Request, body []byte) error {
	return s.sig.Verify(r.Header.Get("X-Sumoslop-Signature"), body, time.Now())
}
```

In `handlers/webhook.go`: remove `sig` and `now` fields; read body once as before; call `h.provider.VerifyWebhook(r, raw)`; on `errors.Is(err, payment.ErrBadSignature)` return 401 with `"signature tidak valid"`; other verify errors 400; restore body and call `ParseWebhook`; on `HandleWebhook` error, if `errors.As(err, &apiErr)` for `*httpx.Error`, call `httpx.WriteError(w, err)` and return, else log and return 500 `"webhook gagal diproses"`.

- [ ] **Step 4: Run tests to verify they pass**

Run: `cd api && go test ./internal/httpapi/handlers ./internal/payment -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add api/internal/payment/provider.go api/internal/payment/sandbox.go api/internal/httpapi/handlers/webhook.go api/internal/httpapi/handlers/webhook_test.go api/internal/payment/service_test.go
git commit -m "refactor(payment): verify webhooks inside the provider"
```

---

### Task 3: Build Sumopod provider

**Files:**
- Create: `api/internal/payment/sumopod.go`, `api/internal/payment/sumopod_test.go`

**Interfaces:**
- Produces: `payment.SumopodConfig{APIKey, BaseURL, WebhookSecret, WebhookToken, SuccessURL, CancelURL string}`, `payment.NewSumopod(cfg SumopodConfig) *Sumopod`, methods `Name() string`, `CreateTopup(ctx, CreateTopupInput) (TopupResult, error)`, `VerifyWebhook(*http.Request, []byte) error`, `ParseWebhook(*http.Request) (Event, error)`.
- Consumes: `CreateTopupInput`, `TopupResult`, `Event`, `ErrBadSignature`.

- [ ] **Step 1: Write failing unit tests**

Create `sumopod_test.go` (`package payment_test`) with fake `httptest.Server` covering:

```go
func TestSumopodCreateTopupSendsExpectedRequest(t *testing.T) {
	// server asserts POST /api/v1/payments, X-Api-Key "key", JSON fields
	// order_id == in.TopupID.String(), amount 50000, currency "IDR",
	// payment_method_type_code "QRIS", success_return_url/cancel_return_url
	// and responds 200 {"payment_link_url":"https://pay.example/x","payment_code":"QR1"}.
	// Expect ProviderRef == topup ID string and PaymentURL == link.
}

func TestSumopodCreateTopupErrors(t *testing.T) {
	// table: 500 response, 200 invalid JSON, 200 missing payment_link_url.
	// Expect non-nil error and no panic.
}

func TestSumopodVerifyWebhookSvix(t *testing.T) {
	// Build ts/id/body; sign id+"."+ts+"."+body with HMAC-SHA256 using base64-decoded
	// whsec_ secret; expect nil for one v1 signature and for multi-signature header;
	// expect ErrBadSignature for wrong signature, missing headers, and timestamp 10m old.
}

func TestSumopodVerifyWebhookToken(t *testing.T) {
	// Expect nil when X-Webhook-Token matches configured token, ErrBadSignature for wrong/missing.
}

func TestSumopodParseWebhook(t *testing.T) {
	// Flat body: {"payment_id":"p1","order_id":"o1","amount":50000,"status":"completed"}
	// with svix-id "msg_1" -> Event{ID:"msg_1", ProviderRef:"o1", Amount:50000, Status:"paid"}.
	// Nested data body for failed and expired maps statuses.
	// Without svix-id and event_id/id, Event.ID starts with "sha256:" and is stable for same body.
	// Missing order_id returns error.
}
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `cd api && go test ./internal/payment -run TestSumopod -v`
Expected: compile failure, `NewSumopod` undefined.

- [ ] **Step 3: Implement `sumopod.go`**

Implement:
- `Sumopod` holds config, `baseURL` trimmed right `/`, `client *http.Client{Timeout: 10 * time.Second}`, `now func() time.Time` default `time.Now`.
- `Name()` returns `"sumopod"`.
- `CreateTopup` builds body with `order_id`, `amount`, `currency` (default IDR if empty), `payment_method_type_code: "QRIS"`, and optional redirect URLs with `omitempty`. Sets `Content-Type` and `X-Api-Key`. Reads up to 1 MiB response. Non-2xx returns error with status only. Decode `payment_link_url`; empty link is an error. Return `TopupResult{ProviderRef: in.TopupID.String(), PaymentURL: link}`.
- `VerifyWebhook`: try token when `WebhookToken != ""` using `subtle.ConstantTimeCompare`; try Svix when `WebhookSecret != ""`; return nil if either matches, else `ErrBadSignature`. Svix: require `svix-id`, `svix-timestamp`, `svix-signature`; parse timestamp integer; reject if absolute skew > 5 minutes; strip `whsec_`, base64 decode; HMAC-SHA256 over `id + "." + ts + "." + body`; accept any space-separated `v1,<base64>` that matches constant time.
- `ParseWebhook`: read body up to 1 MiB; decode flat fields plus optional `data` object; resolve order_id, amount, status/type from top-level then data; map `completed|paid|success|payment.completed` -> `paid`, `failed|payment.failed` -> `failed`, `expired|payment.expired` -> `expired`, else error; require order_id and non-empty mapped status; event id from `svix-id` header, then payload `event_id`/`id`, then `"sha256:" + hex(sha256(body))`; occurred_at from `paid_at`/`created_at` or now; Raw is body.

- [ ] **Step 4: Run tests to verify they pass**

Run: `cd api && go test ./internal/payment -run TestSumopod -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add api/internal/payment/sumopod.go api/internal/payment/sumopod_test.go
git commit -m "feat(payment): add Sumopod Managed Payment provider"
```

---

### Task 4: Handle failed and expired webhook statuses

**Files:**
- Modify: `api/internal/payment/webhook.go`, `api/internal/payment/webhook_test.go`

**Interfaces:**
- Consumes: `store.MarkTopupFailed`, `store.MarkTopupExpired`, `Event.Status`.

- [ ] **Step 1: Write failing integration test**

Add to `webhook_test.go`:

```go
func TestWebhookFailedAndExpiredDoNotCredit(t *testing.T) {
	pool, svc, _, userID := newPaymentFixture(t)
	ctx := context.Background()
	for _, tc := range []struct{ event, want string }{
		{"evt_failed", "failed"}, {"evt_expired", "expired"},
	} {
		topup, err := svc.CreateTopup(ctx, userID, 50000)
		if err != nil { t.Fatal(err) }
		replayed, err := svc.HandleWebhook(ctx, payment.Event{
			ID: tc.event, ProviderRef: topup.ProviderRef, Amount: 50000,
			Status: tc.want, OccurredAt: time.Now(),
		})
		if err != nil || replayed { t.Fatalf("status=%s replayed=%v err=%v", tc.want, replayed, err) }
		var status string
		if err := pool.QueryRow(ctx, `SELECT status FROM topups WHERE id = $1`, topup.ID).Scan(&status); err != nil { t.Fatal(err) }
		if status != tc.want { t.Fatalf("got %q want %q", status, tc.want) }
	}
	var balance int64
	if err := pool.QueryRow(ctx, `SELECT balance FROM wallets WHERE user_id = $1`, userID).Scan(&balance); err != nil { t.Fatal(err) }
	if balance != 0 { t.Fatalf("balance=%d", balance) }
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd api && make migrate-up && go test -tags=integration ./internal/payment -run TestWebhookFailedAndExpiredDoNotCredit -v`
Expected: FAIL because current code credits or leaves status pending.

- [ ] **Step 3: Implement status switch**

In `HandleWebhook`, after loading locked top-up and checking `topup.Status != "pending"`, branch on `ev.Status`:
- `"paid"`: existing amount check, mark paid, credit wallet, audit `payment.webhook_received`, mark event processed, log.
- `"failed"`: `store.MarkTopupFailed`; audit `payment.webhook_received` with meta `event_id` and `status: "failed"`; mark event processed.
- `"expired"`: `store.MarkTopupExpired`; audit same with status `"expired"`; mark event processed.
- default: return `httpx.BadRequest("status pembayaran tidak dikenal")` (transaction rolls back).

- [ ] **Step 4: Run all payment integration tests**

Run: `cd api && go test -tags=integration ./internal/payment -v`
Expected: PASS, including amount mismatch and concurrent duplicate tests.

- [ ] **Step 5: Commit**

```bash
git add api/internal/payment/webhook.go api/internal/payment/webhook_test.go
git commit -m "feat(payment): settle failed and expired top-up webhooks"
```

---

### Task 5: Wire config, provider factory, docs, and end-to-end test

**Files:**
- Modify: `api/internal/config/config.go`, `api/internal/config/config_test.go`, `api/cmd/server/main.go`, `api/internal/payment/service_test.go`, `api/.env.example`, `docs/api.md`, `docs/deploy.md`, `docs/sumopod-features.md`, `README.md`

**Interfaces:**
- Produces config fields `SumopodAPIKey`, `SumopodBaseURL`, `SumopodWebhookSecret`, `SumopodWebhookToken`, `SumopodSuccessURL`, `SumopodCancelURL`.
- Consumes: Task 1 migration/store, Task 2 handler constructor, Task 3 `NewSumopod`, Task 4 status handling.

- [ ] **Step 1: Write failing config tests**

Add to `config_test.go`:
- default `SumopodBaseURL` equals `https://api-pay-sandbox.sumopod.com`.
- unknown `PAYMENT_PROVIDER` rejected.
- sumopod without API key rejected.
- sumopod without webhook secret and token rejected.
- sumopod with API key + `SUMOPOD_PAYMENT_WEBHOOK_TOKEN` accepted in production without `PAYMENT_WEBHOOK_SECRET` (with `ALLOWED_ORIGINS` set).
- invalid `SUMOPOD_PAYMENT_BASE_URL` (not absolute http/https) rejected.

- [ ] **Step 2: Run tests to verify they fail**

Run: `cd api && go test ./internal/config -v`
Expected: compile/field failures and missing validation failures.

- [ ] **Step 3: Implement config and factory**

In `config.go`: add fields, load env:
- `SUMOPOD_PAYMENT_API_KEY`
- `SUMOPOD_PAYMENT_BASE_URL` default `https://api-pay-sandbox.sumopod.com`
- `SUMOPOD_PAYMENT_WEBHOOK_SECRET`, `SUMOPOD_PAYMENT_WEBHOOK_TOKEN`
- `SUMOPOD_PAYMENT_SUCCESS_URL`, `SUMOPOD_PAYMENT_CANCEL_URL`
Validate provider is `sandbox|sumopod`; sumopod requires API key, valid http/https base URL, and at least one webhook credential. Require production `PAYMENT_WEBHOOK_SECRET` only when provider is sandbox.

In `main.go`: create provider by switch:
- `sumopod`: `payment.NewSumopod(payment.SumopodConfig{APIKey: cfg.SumopodAPIKey, BaseURL: cfg.SumopodBaseURL, WebhookSecret: cfg.SumopodWebhookSecret, WebhookToken: cfg.SumopodWebhookToken, SuccessURL: cfg.SumopodSuccessURL, CancelURL: cfg.SumopodCancelURL})`
- default sandbox: existing `payment.NewSandbox`.
Then `paymentSvc := payment.NewService(pool, paymentProvider, cfg.PaymentProvider)`. Create `sandboxPage` only when provider is sandbox. Pass `Webhook: handlers.NewWebhook(paymentSvc, paymentProvider)` and nil-safe `Sandbox: sandboxPage`.

- [ ] **Step 4: Add Sumopod end-to-end integration test**

Add to `api/internal/payment/webhook_test.go` (or a new `sumopod_integration_test.go` with `//go:build integration`): start fake Sumopod server returning `{"payment_link_url":"https://pay.example/x"}`, build `payment.NewSumopod` pointing at it with API key and `whsec_` secret, create top-up, then post a `payment.completed` webhook through `handlers.NewWebhook(svc, provider)` signed with Svix headers. Assert 200, wallet balance credited once, second identical request returns `"replayed":true` and balance unchanged.

- [ ] **Step 5: Update docs and env example**

- `api/.env.example`: add the six Sumopod variables with sandbox base URL and empty secrets.
- `docs/api.md`: update config table, remove stub note, document Sumopod webhook fields/verification/statuses and `payment_url` persistence.
- `docs/deploy.md`: add Sumopod env rows and note sandbox default vs live host/key.
- `docs/sumopod-features.md`: update Sumoslop mapping rows from stub to implemented, noting verified against fake server not live Sumopod.
- `README.md`: update payment feature and known gaps honestly.

- [ ] **Step 6: Run full verification**

Run:
```bash
cd api && go vet ./... && go test ./... && make migrate-up && go test -tags=integration ./... && migrate -version || true
cd ../web && bun run typecheck && bun run test && bun run build
```
Expected: all passing; migration version 3 applied. Also run `cd api && make migrate-down` once? Do not drop the integration DB unless re-migrating; if run, follow with `make migrate-up` and integration tests.

- [ ] **Step 7: Commit**

```bash
git add api/internal/config api/cmd/server/main.go api/internal/payment api/.env.example docs README.md docs/superpowers/specs docs/superpowers/plans
git commit -m "feat(payment): wire Sumopod provider config and document setup"
```
