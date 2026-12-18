# AI Marketplace Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Ship P1 AI Marketplace: model catalog and IDR pricing, scoped API keys, session-authenticated playground, OpenAI-compatible non-streaming gateway at `/v1`, and usage tracking billed against the existing IDR wallet with pending holds, settlement, and expiry sweeping.

**Architecture:** Add `api/internal/ai` as the domain package shared by console handlers and the root-level OpenAI gateway. Billing holds live in `ai_usage` rows; available balance is `wallets.balance` minus active pending holds. `fake` and `sumopod` implement one upstream `Provider` interface. Console endpoints stay under `/api/v1/ai` with the Sumoslop envelope; `/v1/models` and `/v1/chat/completions` use Bearer API keys and OpenAI wire shapes. Four console pages join a new `AI Marketplace` nav group.

**Tech Stack:** Go 1.27, chi v5, pgx v5, PostgreSQL 18, Redis/Valkey limiter, standard `net/http` and `crypto/rand`; React 19, Vite, TypeScript, TanStack Query, Base UI dialogs, Tailwind 4, Vitest.

**Spec:** `docs/superpowers/specs/2026-12-18-ai-marketplace-design.md`

## Global Constraints

- Wire JSON is `snake_case`; money is integer IDR; timestamps are UTC RFC3339.
- `/api/v1/*` responses use `{ success, time, total?, data }`; `/v1/*` responses use OpenAI shapes and no envelope.
- Code and comments are English; user-facing errors and UI copy are Indonesian.
- Raw `sk-...` API keys are returned once on create/rotate, stored only as SHA-256 in `bytea`, and never logged or audited.
- Prompts, messages, completions, API keys, and `Authorization` headers are never stored in usage rows or logged.
- Pricing, holds, and debits are computed server-side from `ai_models` rows. Gateway is non-streaming.
- Reserve and settle run under one wallet lock protocol; request cancellation must not skip settlement.
- Commit on `main` after each green task. Do not deploy.

---

## File Structure

```
api/
├── migrations/000004_ai_marketplace.{up,down}.sql
├── internal/config/{config.go,config_test.go}
├── internal/httpx/{errors.go,errors_test.go}
├── internal/ai/
│   ├── types.go, cost.go, validate.go
│   ├── store.go, keys.go, service.go, billing.go, sweeper.go
│   ├── provider.go, fake.go, sumopod.go
│   └── *_test.go
├── internal/httpapi/
│   ├── router.go
│   ├── handlers/{ai.go,gateway.go,*_test.go}
│   └── middleware/{origin.go,origin_test.go}
├── internal/dashboard/{service.go,service_test.go}
├── internal/store/{dashboard.go,storetest/reset.go}
└── cmd/server/main.go
web/src/
├── features/ai/{api,components}/
├── routes/pages/ai/
├── routes/{router.tsx,pages/ai/*.tsx}
├── config/nav-config.ts
└── features/overview/{utils.ts,api/service.ts,components/sales.tsx}
```

---

### Task 1: Migration, seed, config, and reset

**Files:**
- Create: `api/migrations/000004_ai_marketplace.up.sql`, `api/migrations/000004_ai_marketplace.down.sql`
- Modify: `api/internal/config/config.go`, `api/internal/config/config_test.go`, `api/internal/store/storetest/reset.go`, `api/.env.example`, `render.yaml`

**Interfaces:**
- Produces config fields: `AIProvider string`, `SumopodAIAPIKey string`, `SumopodAIBaseURL string`, `AIRateLimitPerMinute int`.
- Produces tables `ai_models`, `ai_api_keys`, `ai_usage` exactly as spec section 4, plus three seeded models.

- [x] **Step 1: Write failing config tests**

In `api/internal/config/config_test.go` add table cases covering: default `AIProvider=fake`, default base URL `https://ai.sumopod.com/v1` trimmed, invalid provider rejected, `sumopod` without `SUMOPOD_AI_API_KEY` rejected, `sumopod` production with `http://` base rejected, `AI_RATE_LIMIT_PER_MINUTE=-1` rejected, `0` accepted, non-integer rejected. Use existing env test helper pattern.

- [x] **Step 2: Run config tests to verify failure**

Run: `cd api && go test ./internal/config -v`
Expected: FAIL on missing fields/validation.

- [x] **Step 3: Add migration files**

`000004_ai_marketplace.up.sql` creates the three tables with checks from spec section 4, indexes `(user_id, created_at DESC)`, `ai_usage_pending_idx`, unique `ai_usage_idempotency_idx`, and inserts the three seed rows with `ON CONFLICT (id) DO NOTHING`.

`000004_ai_marketplace.down.sql` drops in order: `ai_usage`, `ai_api_keys`, `ai_models`.

- [x] **Step 4: Implement config and env**

Add `AIProvider` via `env("AI_PROVIDER", "fake")`. Validate just like `PAYMENT_PROVIDER`: provider is `fake` or `sumopod`; when `sumopod`, trim key required, parse `SUMOPOD_AI_BASE_URL` default `https://ai.sumopod.com/v1` (trim trailing `/`), require HTTPS in production. Parse `AI_RATE_LIMIT_PER_MINUTE` default `60` with `strconv.Atoi`, reject negative/non-integer. Add all four vars to `api/.env.example` and set `AI_PROVIDER=fake` in `render.yaml`.

- [x] **Step 5: Update storetest reset**

Append `ai_usage, ai_api_keys, ai_models` to `Reset` TRUNCATE list. Reseed models where integration tests depend on them? Tests run migrations once; truncate empties them. Add helper `storetest.SeedAIModels(t, pool)` or re-run seed SQL in reset. Simpler: `Reset` truncates `ai_usage, ai_api_keys` only and uses `DELETE FROM ai_models` then re-inserts seed rows; or tests insert fixture models explicitly. Choose explicit fixture helper in `ai` integration tests; leave reset truncating all three.

- [x] **Step 6: Run tests and commit**

Run: `cd api && go test ./internal/config -v`
Commit: `feat(ai): add marketplace schema and AI provider config`

---

### Task 2: AI domain types, cost formula, validation, catalog store

**Files:**
- Create: `api/internal/ai/types.go`, `api/internal/ai/cost.go`, `api/internal/ai/validate.go`, `api/internal/ai/store.go`
- Create tests: `cost_test.go`, `validate_test.go`

**Interfaces:**
- Produces `ai.Model`, `ai.Usage`, `ai.APIKey`, `ai.Status`.
- Produces `ai.Cost(tokens int64, pricePer1M int64) int64`: `(tokens*pricePer1M + 999999) / 1000000`.
- Produces `ai.ChatInput` and validation errors classified with `httpx.Validation`.

- [x] **Step 1: Write failing unit tests**

`cost_test.go`: zero tokens = 0; 1 token at 2000 = 1 (ceil); 1000 input + 500 output on gpt-4o-mini = 6; negative/overflow guard returns validation or clamps. `validate_test.go`: valid request; missing model; zero messages; >100 messages; empty content; unsupported role; non-string content; `max_tokens` 0 or > model max; temperature outside 0..2; top_p outside 0..1; `stream: true` produces code `unsupported_parameter`; `stream: false` accepted. Also test API key name trim/length.

- [x] **Step 2: Run tests to verify failure**

Run: `cd api && go test ./internal/ai -v`
Expected: FAIL compile.

- [x] **Step 3: Implement types and pure helpers**

Define public structs with JSON tags for console/OpenAI shapes, `Model`, `APIKey`, `Usage`, `ChatMessage`, `ChatInput`, `ChatResult`, `Provider` interface and sentinel errors `ErrUpstream`, `ErrContextLength`, `ErrInsufficientBalance`, `ErrIdempotencyReused`, `ErrModelNotFound`, `ErrKeyRevoked`.

Implement `Cost`, `UsageCost(model, promptTokens, completionTokens)`, `ReserveCost(model, maxTokens *int)`, validation returning `*httpx.Error` (`KindValidation` for playground, gateway maps fields to 400 codes), and key naming validation.

- [x] **Step 4: Implement catalog store**

In `store.go` add methods on `*Service`/store helpers using `store.DBTX`:
- `ListActiveModels(ctx)` ordered by `id`.
- `GetActiveModel(ctx, id)` returns `ErrModelNotFound`.

Define store SQL in same package using `github.com/jackc/pgx/v5`; timestamps scanned UTC via existing pool config. Also add `ListAPIKeys`, `CreateAPIKey`, `RotateAPIKey`, `RevokeAPIKey`, `GetActiveKeyByHash`, `ListUsage`, `InsertUsage`, etc. in later tasks.

- [x] **Step 5: Run tests and commit**

Run: `cd api && go test ./internal/ai -v`
Commit: `feat(ai): add domain types, pricing, validation, and model catalog`

---

### Task 3: API key generation, storage, lifecycle, and audit

**Files:**
- Modify: `api/internal/ai/keys.go`, `api/internal/ai/store.go`
- Create: `api/internal/ai/keys_test.go`, `api/internal/ai/keys_integration_test.go`

**Interfaces:**
- Produces `GenerateAPIKey() (raw, hint string, hash []byte)` with `sk-` + 32 random bytes base64url unpadded, hint `raw[:7] + "..." + raw[len(raw)-4:]`.
- Produces `CreateKey(ctx, userID, name) (APIKeyWithRaw, error)`, `ListKeys(ctx, userID) ([]APIKey, error)`, `RotateKey(ctx, userID, keyID) (APIKeyWithRaw, error)`, `RevokeKey(ctx, userID, keyID) (APIKey, error)`, `AuthenticateKey(ctx, raw) (APIKey, error)`.
- Audit actions: `ai_key.created`, `ai_key.rotated`, `ai_key.revoked`, target key UUID, never raw.

- [x] **Step 1: Write failing unit/integration tests**

Unit: raw prefix/length/entropy shape, hint masks middle, SHA-256 matches. Integration: create/list hides raw; rotate changes hint/hash and old hash no longer authenticates; rotate revoked -> `409`; revoke idempotent and returns status `revoked`; another user's key -> `404`; revoked key auth -> 401; suspended user auth -> 401; audit rows exist without raw key substring.

- [x] **Step 2: Run to verify failure**

Run: `cd api && docker compose up -d postgres valkey --wait && make migrate-up && go test -tags=integration ./internal/ai -run 'TestKey' -v`
Expected: FAIL compile.

- [x] **Step 3: Implement key lifecycle**

Use `store.Pool.InTx` where mutation and audit must be atomic. Ownership predicates include `user_id = $1`; missing/foreign key returns `ErrNotFound` -> 404. Revoke sets `revoked_at = COALESCE(revoked_at, now())` and updates `updated_at`. Rotate only when `revoked_at IS NULL`; otherwise `ErrKeyRevoked`. Authenticate does SHA-256 lookup joined to users with `suspended_at IS NULL` and `revoked_at IS NULL`, updates `last_used_at = now()` best-effort (or on reservation as spec says; keep auth read-only and set on reserve).

- [x] **Step 4: Run tests and commit**

Run full AI package integration tests.
Commit: `feat(ai): add scoped API key lifecycle and audit events`

---

### Task 4: Wallet billing holds, settlement, failure, and sweeper

**Files:**
- Modify: `api/internal/ai/store.go`, `api/internal/ai/billing.go`
- Modify: `api/internal/store/wallet.go` if an available-balance helper is needed
- Create: `api/internal/ai/billing_integration_test.go`, `api/internal/ai/sweeper.go`, `api/internal/ai/sweeper_test.go`

**Interfaces:**
- Produces `Reserve(ctx, ReserveInput) (Usage, error)`: locks wallet `FOR UPDATE`, expires stale pending rows for user, checks `balance - activeHolds >= reservedCost`, inserts pending usage (and sets key `last_used_at` when channel `api`), maps unique idempotency conflict to `ErrIdempotencyReused`.
- Produces `Settle(ctx, usageID, promptTokens, completionTokens, model) (Usage, error)` and `Fail(ctx, usageID, code) error`; both use a fresh `context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)` at service layer and lock wallet then usage `FOR UPDATE`.
- Produces `AvailableBalance(ctx, userID) (int64, string, error)` = balance minus active pending holds.
- Produces `RunSweeper(ctx, interval)` marking pending older than 5m failed/`hold_expired`.

- [x] **Step 1: Write failing integration tests**

Cover: insufficient balance leaves no usage row and returns `ErrInsufficientBalance`; concurrent reserves cannot overdraw; successful settle debits once, writes one ledger entry `kind='usage'`, `ref_type='ai_usage'`, `ref_id=usage.ID`, marks succeeded; zero cost writes no ledger; failure releases hold without ledger; expired pending hold excluded from available balance and lazily marked `hold_expired`; settle token above model bounds fails `invalid_usage` with no debit; duplicate settle is safe (no double debit); idempotency replay maps conflict and leaves first row; sweeper marks old pending failed; available balance query matches in `ai_usage` and wallet.

- [x] **Step 2: Run to verify failure**

Run: `cd api && go test -tags=integration ./internal/ai -run 'TestBilling|TestSweeper' -v`
Expected: FAIL.

- [x] **Step 3: Implement billing transactions**

Follow spec 5.1–5.5. Never call `store.CreditWallet` for reserve (no ledger). For settle, update wallet balance and insert ledger in same tx. Use `now()` from database for expiry checks (`created_at <= now() - interval '5 minutes'`). Guard string failure codes against fixed set.

- [x] **Step 4: Implement sweeper**

`func (s *Service) SweepExpired(ctx) (int64, error)` executes idempotent UPDATE across all users. `StartSweeper(ctx, *slog.Logger, interval)` runs once then ticker; stop on ctx cancel. Test with fake clock/SQL threshold by inserting old row.

- [x] **Step 5: Run tests and commit**

Commit: `feat(ai): add wallet holds, settlement, and expiry sweeper`

---

### Task 5: Fake and Sumopod upstream providers

**Files:**
- Create: `api/internal/ai/provider.go`, `fake.go`, `fake_test.go`, `sumopod.go`, `sumopod_test.go`
- Modify: `api/internal/config/config.go` only if provider construction needs config fields already added in Task 1.

**Interfaces:**
- Produces `type Provider interface { Chat(ctx context.Context, req ChatRequest) (ChatResponse, error) }`.
- Produces `NewFakeProvider()` and `NewSumopodProvider(SumopodConfig{APIKey, BaseURL string, Client *http.Client})`.
- `SumopodConfig.Client` nil defaults to `&http.Client{Timeout: 60*time.Second}`.

- [x] **Step 1: Write failing fake tests**

Assert deterministic reply derived from last user message; token counts deterministic word-based; `MaxTokens` truncates reply and completion tokens; prompt tokens above model `ContextWindow` returns `ErrContextLength`; no network. Keep fake reply Indonesian or neutral.

- [x] **Step 2: Write failing Sumopod tests with `httptest.Server`**

Assert: path `/v1/chat/completions`; `Authorization: Bearer key`; body has upstream model, messages, optional `max_tokens`, `temperature`, `top_p`; no extra fields; valid 2xx JSON yields content/finish/usage; non-2xx -> `ErrUpstream`; HTTP 400 with `error.code=context_length_exceeded` -> `ErrContextLength`; timeout -> `ErrUpstream`; malformed JSON -> `ErrUpstream`; missing choice/content/usage or negative usage -> `ErrUpstream`; no key/body leak in error text.

- [x] **Step 3: Run tests to verify failure**

Run: `cd api && go test ./internal/ai -run 'TestFake|TestSumopod' -v`
Expected: FAIL compile.

- [x] **Step 4: Implement providers**

Fake: count prompt words from concatenated messages, completion words from reply; respect max tokens by word truncation. Sumopod: build request with `json.Marshal`, set headers, limit response read to 1 MiB, decode strict enough to validate. Never log request/response bodies. Wrap all errors with `%w` sentinel but generic text.

- [x] **Step 5: Run tests and commit**

Commit: `feat(ai): add fake and Sumopod upstream providers`

---

### Task 6: Chat orchestration, idempotency, and cancellation-safe settlement

**Files:**
- Modify: `api/internal/ai/service.go`, `store.go`
- Create: `api/internal/ai/service.go`, `service_integration_test.go`

**Interfaces:**
- Produces `type Service struct` with `NewService(pool *store.Pool, provider Provider, auditor *audit.Service) *Service`.
- Produces `Chat(ctx, ChatRequestInput) (ChatResult, error)` where input includes `UserID`, `APIKeyID *uuid.UUID`, `Channel`, `IdempotencyKey string`, model id, messages, optional max tokens/temperature/top_p.
- Produces `PlaygroundChat(ctx, userID, ChatInput)` and `GatewayChat(ctx, key, ChatInput, idempotencyKey)` wrappers.
- Produces `ChatResult` with completion content, finish reason, usage tokens, `Cost int64`, `UsageID uuid.UUID`.

- [x] **Step 1: Write failing integration tests**

Use fake provider. Cases: success reserves then settles, debits wallet, writes usage succeeded; insufficient balance returns `ErrInsufficientBalance` before provider call; provider error settles failed and no debit; context-length error returns `ErrContextLength` and no debit; idempotency replay returns `ErrIdempotencyReused` and provider call count stays one; canceled request context still settles usage after provider success (provider returns after cancel); response model id is public id; no prompt/completion stored (query columns only); playground channel has nil API key and `api` channel records key ID.

- [x] **Step 2: Run to verify failure**

Run: `cd api && go test -tags=integration ./internal/ai -run 'TestChat' -v`
Expected: FAIL.

- [x] **Step 3: Implement orchestration**

Sequence: load active model -> validate input -> compute reserve -> `Reserve` -> call provider with `context.WithTimeout(ctx, 60s)` using upstream model -> on success validate returned tokens against model bounds -> call `Settle` with `context.WithoutCancel` + 10s timeout -> return. On provider/validation failure call `Fail` with same fresh context. Never call settle if reserve failed. Do not store prompt/completion. Map errors to sentinels; preserve `ErrContextLength` and `ErrInsufficientBalance`.

- [x] **Step 4: Run tests and commit**

Commit: `feat(ai): orchestrate chat requests with billing and idempotency`

---

### Task 7: Console AI handlers for models, keys, and usage

**Files:**
- Create: `api/internal/httpapi/handlers/ai.go`, `ai_test.go`
- Modify: `api/internal/httpapi/router.go` after handler exists (Task 9 wires routes)

**Interfaces:**
- Produces `handlers.NewAI(svc AIService)` with `Models`, `ListKeys`, `CreateKey`, `RotateKey`, `RevokeKey`, `Usage`, `Playground`.
- Handler service interface mirrors `ai.Service` methods and returns domain structs.
- Wire JSON exactly spec section 7, `snake_case`, envelope via `httpx.OK`/`Created`/`List`.

- [x] **Step 1: Write failing handler tests**

Use fake AI service. Assert: models envelope and prices; key create returns raw once and 201; list excludes raw; rotate 200 with new raw; revoke 200 status revoked; foreign key 404; usage list pagination and total; unauthenticated 401; invalid name 422; playground success includes `cost`; playground 402, 404, 422, 429, 502 mapping.

- [x] **Step 2: Run to verify failure**

Run: `cd api && go test ./internal/httpapi/handlers -run TestAI -v`
Expected: FAIL compile.

- [x] **Step 3: Implement handlers and JSON mappers**

Use `middleware.UserFrom`. Parse UUID path param with `chi.URLParam`; invalid UUID -> 404. Parse body with `json.Decoder` + `http.MaxBytesReader` 1 MiB. For playground, decode `ai.ChatInput`; validation errors are `422`; context length maps to `422` with field/code `context_length_exceeded`; insufficient balance -> `402` after adding kind in Task 8. Key create/rotate only raw field on those responses.

- [x] **Step 4: Run tests and commit**

Commit: `feat(ai): add console handlers for models, keys, and usage`

---

### Task 8: Gateway handlers, OpenAI wire format, router, CSRF exemption, rate limits

**Files:**
- Create: `api/internal/httpapi/handlers/gateway.go`, `gateway_test.go`
- Modify: `api/internal/httpx/errors.go`, `errors_test.go`, `api/internal/httpapi/router.go`, `api/internal/httpapi/middleware/origin.go`, `origin_test.go`, `api/internal/httpapi/middleware/ratelimit.go` if needed.

**Interfaces:**
- Produces `handlers.NewGateway(svc GatewayService, limiter *middleware.Limiter, limit int)`.
- Gateway service interface: `AuthenticateKey(ctx, raw) (ai.APIKey, error)`, `Models(ctx)`, `GatewayChat(ctx, key, input, idempotencyKey)`.
- Router adds `GET /v1/models`, `POST /v1/chat/completions` before `/api/v1` group; console routes `GET /api/v1/ai/models`, `/api/v1/ai/keys`, `POST /api/v1/ai/keys`, `POST /api/v1/ai/keys/{id}/rotate`, `DELETE /api/v1/ai/keys/{id}`, `GET /api/v1/ai/usage`, `POST /api/v1/ai/playground/chat`.
- Adds `httpx.KindPaymentRequired`, `httpx.PaymentRequired(msg)` mapping to 402.

- [x] **Step 1: Write failing gateway/handler tests**

Assert OpenAI shapes and no envelope for models/chat; missing/malformed Bearer -> 401 `invalid_api_key`; cookie-only -> 401; valid key -> 200; unknown/inactive model -> 404 `model_not_found`; `stream:true` -> 400 `unsupported_parameter`; malformed JSON -> 400 `invalid_request`; body >1 MiB -> 400; context length -> 400 `context_length_exceeded`; insufficient balance -> 402; idempotency reuse -> 409; upstream -> 502; rate limit -> 429 with `Retry-After`; response `model` is public id; `usage.total_tokens` sum; `created` Unix seconds. Origin tests: POST `/v1/chat/completions` with foreign Origin passes; `/api/v1` still rejects.

- [x] **Step 2: Run to verify failure**

Run: `cd api && go test ./internal/httpapi/... -run 'TestGateway|TestOrigin' -v`
Expected: FAIL.

- [x] **Step 3: Implement OpenAI mapping and auth**

`gatewayError(w, status, typ, code, msg)` writes `{"error":{"message","type","param":null,"code"}}`. Bearer parser requires exactly one token, prefix `Bearer ` case-insensitive? Use standard case-sensitive `Bearer `. Empty key -> 401. Do not leak raw key. Gateway rate limit key uses API key ID; middleware needs key in context or perform limit inside handler after auth. Simpler: inside gateway handler call `limiter.Allow(ctx, "ai:key:"+key.ID, limit, time.Minute)`, write OpenAI 429. Playground rate limit inside handler after auth with user ID and envelope 429. Add `/v1/` exemption in `middleware.Origin` alongside webhooks/sandbox.

- [x] **Step 4: Wire router**

Extend `Deps` with `AI *handlers.AI`, `Gateway *handlers.Gateway`; mount conditionally. Keep `/v1` outside `/api/v1` and outside cookie auth middleware. Ensure `GET /v1/models` uses same Bearer auth.

- [x] **Step 5: Run tests and commit**

Commit: `feat(ai): expose OpenAI-compatible gateway and console routes`

---

### Task 9: Available balance in wallet/dashboard, ledger usage label, main wiring

**Files:**
- Modify: `api/internal/store/dashboard.go`, `api/internal/dashboard/service.go`, `dashboard/service_test.go`
- Modify: `api/internal/wallet/service.go` if balance must use available balance
- Modify: `api/cmd/server/main.go`
- Modify: `api/internal/httpapi/handlers/dashboard_test.go` if exists or add assertions in service test.

**Interfaces:**
- `store.DashboardSummary` balance becomes `wallets.balance - COALESCE(active holds,0)`.
- `wallet.Service.Balance` uses `store.GetAvailableBalance` or a new `ai` query. Avoid import cycle: put `GetAvailableBalance` in `store` as SQL helper; `wallet` calls it. `ai.AvailableBalance` can call same store helper.
- Main constructs `ai.NewService(pool, provider, auditSvc)`; starts `go aiSvc.StartSweeper(ctx, slog.Default(), time.Minute)`; wires handlers and gateway.

- [x] **Step 1: Write failing tests**

Integration: wallet balance and dashboard summary both subtract pending holds; succeeded usage reduces balance; failed/expired hold does not; ledger transaction kind `usage` appears and amount negative. Handler test asserts 402 kind maps to 402 envelope. Main compile test via `go build`.

- [x] **Step 2: Run to verify failure**

Run: `cd api && go test -tags=integration ./internal/dashboard ./internal/wallet -v`
Expected: FAIL.

- [x] **Step 3: Implement available balance SQL and wiring**

Add `store.GetAvailableBalance(ctx, db, userID) (int64,string,error)` with one query joining wallet and summing pending rows newer than 5 minutes; missing wallet -> `ErrNotFound`. Update dashboard query same expression. Wire provider factory: `fake` default, `sumopod` uses config. Construct gateway limiter limit from config. Start sweeper with root context (not request). Ensure server still builds with nil AI deps in tests.

- [x] **Step 4: Run full backend tests and commit**

Run: `cd api && go test ./... && go test -tags=integration ./... && go vet ./...`
Commit: `feat(ai): wire available balance, sweeper, and AI services`

---

### Task 10: Frontend AI API layer and types

**Files:**
- Create: `web/src/features/ai/api/{types.ts,service.ts,queries.ts,service.test.ts,queries.test.ts}`
- Modify: `web/src/lib/api-client.ts` only if needed (no gateway changes).

**Interfaces:**
- Types: `AIModel`, `APIKeyRecord`, `APIKeyWithRaw`, `AIUsage`, `ChatInput`, `ChatResult`.
- `aiService`: `getModels()`, `getKeys()`, `createKey(name)`, `rotateKey(id)`, `revokeKey(id)`, `getUsage({page,limit})`, `playgroundChat(input)`.
- Query keys under `['ai', ...]`; mutations invalidate keys/usage/wallet where appropriate.

- [x] **Step 1: Write failing tests**

Service tests assert URLs, methods, bodies, envelope parsing, raw key only on create/rotate, usage pagination params, error mapping. Query tests assert query keys and invalidation of `['ai','keys']`, `['ai','usage']`, and wallet query after chat/key mutations.

- [x] **Step 2: Run to verify failure**

Run: `cd web && bun run test -- src/features/ai`
Expected: FAIL.

- [x] **Step 3: Implement API layer**

Follow `products`/`users` feature patterns. Use `apiClient` for console envelope. For playground `POST /api/v1/ai/playground/chat`, return `data`. Format cost with existing `formatIDR`. Do not add a direct `/v1` client.

- [x] **Step 4: Run tests and commit**

Commit: `feat(web): add AI marketplace API layer`

---

### Task 11: Models and API Keys pages

**Files:**
- Create: `web/src/routes/pages/ai/models.tsx`, `api-keys.tsx`
- Create: `web/src/features/ai/components/{model-table.tsx,api-key-table.tsx,create-key-dialog.tsx,raw-key-dialog.tsx}`
- Create component tests.

**Interfaces:**
- Models page shows name, description, context window, max output, input/output price per 1M IDR, active badge. Loading/empty/error states.
- API Keys page create form/dialog, list with hint/status/last used, rotate and revoke confirmations, raw key dialog once with copy + warning.

- [x] **Step 1: Write failing component tests**

Assert model price formatting; create key calls mutation and opens raw dialog; raw key not present in list; rotate confirmation then raw dialog; revoke confirmation and status update; copy button uses clipboard; error toast.

- [x] **Step 2: Run to verify failure**

Run: `cd web && bun run test -- src/features/ai src/routes/pages/ai`
Expected: FAIL.

- [x] **Step 3: Implement pages**

Use `PageContainer`, existing `Button`, `Input`, `Dialog`, `Card`, `Table` primitives and `Icons`. Keep Indonesian copy. Use TanStack Query hooks. Ensure dialogs close on success and raw key state cleared on close.

- [x] **Step 4: Run tests and commit**

Commit: `feat(web): add AI models and API keys pages`

---

### Task 12: Playground and Usage pages

**Files:**
- Create: `web/src/routes/pages/ai/playground.tsx`, `usage.tsx`
- Create: `web/src/features/ai/components/{playground-chat.tsx,usage-table.tsx}`
- Create tests.

**Interfaces:**
- Playground: model select, textarea, send, conversation history, per-response tokens/cost, New Chat, clear errors for 402/422/502/429.
- Usage: paginated table with time, model, channel, prompt/completion/total tokens, cost IDR, status.

- [x] **Step 1: Write failing tests**

Assert playground sends history in order, disables send while pending, renders assistant reply + cost, New Chat clears, shows insufficient balance message; usage renders rows, status labels, pagination, empty state.

- [x] **Step 2: Run to verify failure**

Run: `cd web && bun run test -- src/features/ai src/routes/pages/ai`
Expected: FAIL.

- [x] **Step 3: Implement pages**

Keep chat state local. Do not store prompts in URL/localStorage. After success invalidate wallet, usage, and dashboard summary. Use `formatDateTime` and `formatIDR`. Handle long content with `whitespace-pre-wrap` and overflow.

- [x] **Step 4: Run tests and commit**

Commit: `feat(web): add AI playground and usage pages`

---

### Task 13: Nav, routes, overview `usage` support

**Files:**
- Modify: `web/src/config/nav-config.ts`, `web/src/routes/router.tsx`
- Modify: `web/src/features/overview/{utils.ts,api/service.ts,components/sales.tsx}`
- Modify tests: nav, router, overview utils/service.

**Interfaces:**
- Nav group `AI Marketplace` with Models, Playground, API Keys, Usage.
- Lazy routes `/dashboard/ai/models`, `/dashboard/ai/playground`, `/dashboard/ai/api-keys`, `/dashboard/ai/usage`.
- `TransactionKind` includes `usage`; label `Pemakaian`; icon mapping.

- [x] **Step 1: Write failing tests**

Assert nav items/routes resolve; overview maps `usage` to label and icon; no regression for existing nav; route lazy import titles.

- [x] **Step 2: Run to verify failure**

Run: `cd web && bun run test -- src/config src/routes src/features/overview`
Expected: FAIL.

- [x] **Step 3: Implement nav/routes/labels**

Follow existing nav-config icon/group shape and router lazy route pattern. Use a suitable Tabler icon (e.g. `IconSparkles`, `IconKey`, `IconChartBar`, `IconRobot`). Update overview transaction kind union and label/icon switch. Ensure dashboard summary uses available balance from backend without frontend changes.

- [x] **Step 4: Run tests and commit**

Commit: `feat(web): add AI marketplace navigation and usage ledger labels`

---

### Task 14: Documentation, OpenAPI, environment, deploy notes

**Files:**
- Modify: `api/openapi.yaml`, `docs/api.md`, `docs/deploy.md`, `docs/sumopod-features.md`, `README.md`, `api/.env.example`, `render.yaml`

**Interfaces:**
- OpenAPI documents console AI endpoints with envelope schemas and gateway `/v1` endpoints with OpenAI schemas, Bearer auth, 402/409/429/502 errors.
- Docs include curl examples for key create, gateway chat, playground, usage; billing hold/settlement; fake vs Sumopod; known gap.

- [x] **Step 1: Update OpenAPI**

Add tags `AI`, `Gateway`; schemas `AIModel`, `APIKey`, `AIUsage`, `ChatCompletion`, `OpenAIError`; paths under `/api/v1/ai/*` and `/v1/*`; security schemes `cookieAuth` and `bearerAuth`; mark `/v1` as Bearer-only.

- [x] **Step 2: Update docs and README**

`docs/api.md`: AI config table, endpoints, examples, 402 and hold semantics, idempotency replay behavior, no streaming, no prompt storage. `docs/deploy.md`: Render env for `AI_PROVIDER=fake` and switching to Sumopod with key/base URL. `README.md`: feature coverage AI Marketplace implemented; demo fake instructions; known gap adapter tested against local fake server only. `docs/sumopod-features.md`: implemented vs not implemented AI mapping. `render.yaml` ensure `AI_PROVIDER=fake`.

- [x] **Step 3: Verify docs references and commit**

Run: `cd api && go test ./...` and `cd web && bun run typecheck`
Commit: `docs(ai): document marketplace, gateway, billing, and deploy settings`

---

### Task 15: Final verification and manual smoke notes

**Files:**
- Modify: `docs/superpowers/plans/2026-12-18-ai-marketplace.md` checkboxes only if executing inline; no product code.
- Optional: `docs/manual-test-ai.md` if no existing manual notes file.

- [x] **Step 1: Run backend verification**

Run:
```bash
cd api
go test ./...
go test -tags=integration ./...
go vet ./...
```
Expected: PASS. Integration requires `docker compose up -d postgres valkey --wait` and `make migrate-up`.

- [x] **Step 2: Run frontend verification**

Run:
```bash
cd web
bun run test
bun run typecheck
bun run build
```
Expected: PASS.

- [x] **Step 3: Manual fake-provider smoke**

Run stack with `AI_PROVIDER=fake`. Top up via sandbox, create API key, call:
```bash
curl -s http://localhost:8080/v1/chat/completions \
  -H "Authorization: Bearer sk-..." \
  -H "Content-Type: application/json" \
  -d '{"model":"gpt-4o-mini","messages":[{"role":"user","content":"halo"}]}'
```
Verify wallet balance decreases, ledger shows `Pemakaian`, usage row succeeded, rotate invalidates old key, revoke blocks key. Record results in plan or manual notes.

- [x] **Step 4: Commit any notes and final plan**

Commit: `test(ai): verify marketplace end to end`

---

## Review Focus

- Reserve with insufficient balance: no usage row, no upstream call. Test: `TestBillingReserveInsufficient`.
- Two concurrent reserves near balance limit: one succeeds, one gets 402. Test: `TestBillingConcurrentReserve`.
- Provider succeeds after client cancellation: usage still settles and charges once. Test: `TestChatSettlesAfterContextCancel`.
- Idempotency replay: 409, no second provider call, no second charge. Test: `TestChatIdempotencyReplay`.
- Failed upstream or context length: hold released, no ledger entry. Tests: `TestChatUpstreamFailure`, `TestChatContextLength`.
- Gateway uses OpenAI shapes and Bearer auth; console uses envelope and cookie. Tests: `TestGatewayChat`, `TestGatewayAuth`, `TestOriginSkipsGateway`.
- Available balance excludes pending holds in both wallet and dashboard. Test: `TestAvailableBalanceExcludesHolds`.
- Raw key appears only in create/rotate response and never in list/usage/audit. Tests: `TestKeyLifecycle`, `TestAIHandlersDoNotLeakRawKey`.

## Self-Review Notes

- Spec coverage: catalog, keys, playground, gateway, billing, usage, rate limits, sweeper, docs, frontend, tests all mapped.
- No streaming, tools, multimodal, embeddings, admin model CRUD, or dynamic pricing included.
- Sumopod adapter is tested only against local fake HTTP server; real key verification remains blocked.
- Frontend does not call `/v1`; external OpenAI clients do.
- `Idempotency-Key` duplicate returns 409 and never replays a completion, matching spec.

## Verification Notes

Verified 2026-12-18 on local PostgreSQL/Valkey (`AI_PROVIDER=fake`):

- Backend: `go test ./...`, `go test -tags=integration ./...`, and `go vet ./...` pass.
- Frontend: 35 test files / 173 tests pass; `bun run typecheck` and `bun run build` pass.
- Manual fake-provider smoke through the real server: sandbox top-up credited 50000 IDR; creating an API key returned a one-time `sk-...`; `POST /v1/chat/completions` returned 4 total tokens and charged 2 IDR; wallet dropped 50000 -> 49998; dashboard summary matched available balance; ledger contained a `usage` debit; usage row was `succeeded`; rotating the key made the old key 401 and the new key 200; revoking made the new key 401; usage and ledger responses leaked neither raw keys nor the prompt text.
- Note: integration `storetest.Reset` truncates `ai_models`; after running the integration suite against the local dev database, reseed the three demo models before a manual smoke.
- OpenAPI parses with 27 paths and 26 schemas; `render.yaml` parses and keeps `AI_PROVIDER=fake` with `AI_RATE_LIMIT_PER_MINUTE=60`.

