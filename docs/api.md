# Sumoslop API guide

The API is a Go service backed by PostgreSQL and Redis (Valkey). It serves the
Sumoslop console: accounts, wallet, top-ups, the product catalogue, an admin
surface, and the payment webhook.

Machine-readable contract: [`api/openapi.yaml`](../api/openapi.yaml).

- [Response envelope](#response-envelope)
- [Authentication](#authentication)
- [Errors](#errors)
- [Configuration](#configuration)
- [Running locally](#running-locally)
- [First admin](#first-admin)
- [The full flow in curl](#the-full-flow-in-curl)
- [AI Marketplace and gateway](#ai-marketplace-and-gateway)
- [Container Deployment](#container-deployment)
- [Webhook contract](#webhook-contract)
- [Payment providers](#payment-providers)
- [Known gaps](#known-gaps)

## Response envelope

Every `/api/v1` response is JSON with the same outer shape:

```json
{
  "success": true,
  "time": "2026-12-11T11:38:05Z",
  "total": 24,
  "data": []
}
```

| Field     | Present when        | Meaning                                              |
| --------- | ------------------- | ---------------------------------------------------- |
| `success` | always              | `false` on any error.                                |
| `time`    | always              | Server time, RFC 3339, always UTC.                   |
| `total`   | list endpoints only | Total rows matching the filter, not the page size.   |
| `data`    | success responses   | Resource, page array, or a small status object.      |
| `message` | errors              | Human-readable Indonesian message.                   |
| `errors`  | validation errors   | `{ "field": "message" }`.                            |

`/healthz` and `/readyz` deliberately skip the envelope and return
`{"status":"ok"}` so probes stay trivial to parse.

All timestamps on the wire are UTC. Money is an integer in the smallest currency
unit (IDR rupiah, no decimals).

## Authentication

Sessions are cookie-based. Login and register set an opaque token:

```
Set-Cookie: sumoslop_session=<32 random bytes, hex>; Path=/; HttpOnly; SameSite=Lax
```

`Secure` is added when `APP_ENV=production`. `SameSite` follows `SESSION_SAMESITE`,
which defaults to `lax` and accepts `strict` or `none`. Use `none` when the console
runs on a different host than the API, the deployment described in
[`docs/deploy.md`](deploy.md). The database stores only a SHA-256 hash of the token,
so a database dump cannot be replayed as a session.

There is no bearer token and no token in the response body. A browser sends the
cookie automatically; curl needs a cookie jar (`-c` to save, `-b` to send).

Session rules:

- Default lifetime 168h (`SESSION_TTL`).
- Logout deletes the row and clears the cookie.
- Changing the password revokes every other session of that account.
- Suspending an account deletes its sessions, and any in-flight request carrying
  a suspended user's session is rejected with `401`.

### CSRF

Mutating requests (`POST`, `PATCH`, `PUT`, `DELETE`) are checked against
`ALLOWED_ORIGINS`. A request whose `Origin` header is present and not allowlisted
gets `403`. A request with no `Origin` at all is allowed, because browsers always
attach `Origin` to cross-origin mutating requests, so a missing header means a
non-browser client. Combined with the cookie's `SameSite` policy this blocks drive-by
form posts without breaking CLI clients.

Reads from a listed origin receive `Access-Control-Allow-Origin` and
`Access-Control-Allow-Credentials`, and preflights are answered with `204` before the
router runs, so a console on another host can use the API with a cookie session.

The webhook and `/sandbox/*` paths are exempt: providers and the sandbox page call
them server-to-server and authenticate by signature instead.

## Errors

| Status | When                                                              |
| ------ | ----------------------------------------------------------------- |
| `400`  | Malformed JSON, bad `page`/`limit`.                               |
| `401`  | No session, expired session, revoked session, bad credentials.    |
| `403`  | Signed in but not allowed, or a foreign `Origin` on a mutation.   |
| `404`  | Missing row, or a row owned by another account.                   |
| `409`  | Duplicate email, self-suspend, last-admin demotion, amount mismatch, duplicate container name, container quota reached, container unavailable. |
| `422`  | Field-level validation. `errors` lists the offending fields.      |
| `429`  | Rate limit. Honour `Retry-After`.                                 |
| `500`  | Unexpected failure. Message is always generic.                    |
| `502`  | Docker runtime operation failed (`errors.code=runtime_error`).    |
| `503`  | Docker runtime unavailable (`errors.code=runtime_unavailable`), or readiness failed. |

Two deliberate choices:

- A resource owned by another account is `404`, never `403`. The API does not
  confirm that someone else's top-up exists.
- Unknown email, wrong password, and suspended account all return the identical
  `401` body, so login cannot be used to enumerate accounts.

## Configuration

Read from the environment at boot. Boot fails fast when a required value is
missing.

| Variable                | Default                                          | Notes                                             |
| ----------------------- | ------------------------------------------------ | ------------------------------------------------- |
| `APP_ENV`               | `development`                                    | `production` turns on `Secure` cookies and demands a real sandbox webhook secret when the sandbox provider is active. |
| `HTTP_ADDR`             | `:8080`, else `:$PORT`                            | Explicit listen address wins over the platform port. |
| `DATABASE_URL`          | —                                                | **Required.** `postgres://user:pass@host:5432/db?sslmode=disable`. |
| `REDIS_URL`             | `redis://localhost:6379/0`                       | Used by the rate limiter.                         |
| `SESSION_COOKIE`        | `sumoslop_session`                               | Cookie name.                                      |
| `SESSION_TTL`           | `168h`                                           | Any `time.ParseDuration` value.                   |
| `SESSION_SAMESITE`      | `lax`                                            | `lax`, `strict` or `none`. `none` requires `APP_ENV=production`. |
| `ALLOWED_ORIGINS`       | `http://localhost:5173`                          | Comma-separated CSRF/CORS allowlist. **Required** when `APP_ENV=production`. |
| `PAYMENT_PROVIDER`      | `sandbox`                                        | `sandbox` or `sumopod`.                           |
| `PAYMENT_WEBHOOK_SECRET`| `dev-secret-change-me`                           | Sandbox HMAC secret. **Required** and non-default in production when `PAYMENT_PROVIDER=sandbox`. |
| `SUMOPOD_PAYMENT_API_KEY` | —                                              | **Required** for `sumopod`. Sent as `X-Api-Key`.  |
| `SUMOPOD_PAYMENT_BASE_URL` | `https://api-pay-sandbox.sumopod.com`         | Must be absolute `http` or `https`; `https` is required when `APP_ENV=production`. Live host is `https://api-pay.sumopod.com`. |
| `SUMOPOD_PAYMENT_WEBHOOK_SECRET` | —                                       | `whsec_...` signing secret for Svix verification; must be valid base64 after the prefix. |
| `SUMOPOD_PAYMENT_WEBHOOK_TOKEN` | —                                         | `whtok_...` token for `X-Webhook-Token` verification. |
| `SUMOPOD_PAYMENT_SUCCESS_URL` | —                                            | Optional per-payment `success_return_url`.        |
| `SUMOPOD_PAYMENT_CANCEL_URL` | —                                             | Optional per-payment `cancel_return_url`.         |
| `PUBLIC_BASE_URL`       | `RENDER_EXTERNAL_URL` when present               | Public origin used to derive the two URLs below.   |
| `SANDBOX_BASE_URL`      | `PUBLIC_BASE_URL` plus `/sandbox`                | Base for generated sandbox payment URLs.          |
| `WEBHOOK_TARGET`        | `PUBLIC_BASE_URL` plus `/api/v1/webhooks/payments` | Where the sandbox page posts its callback.      |
| `BOOTSTRAP_ADMIN_EMAIL` | —                                                | Optional startup admin. Requires the password below. |
| `BOOTSTRAP_ADMIN_PASSWORD` | —                                             | Minimum 12 characters. Set both or neither.       |
| `AI_PROVIDER`           | `fake`                                           | `fake` or `sumopod`.                               |
| `SUMOPOD_AI_API_KEY`    | —                                                | **Required** for `AI_PROVIDER=sumopod`. Sent to the upstream model provider. |
| `SUMOPOD_AI_BASE_URL`   | `https://ai.sumopod.com/v1`                      | Upstream base URL, for example `https://tokenharbor.ai/v1`. Must be absolute `http` or `https`; `https` is required when `APP_ENV=production`. `POST {base}/chat/completions` must be OpenAI-compatible. |
| `AI_RATE_LIMIT_PER_MINUTE` | `60`                                          | Requests per minute per API key and per playground user. `0` disables limiting. |
| `DOCKER_HOST`           | `unix:///var/run/docker.sock`                     | Docker Engine endpoint for container deployments. A remote TLS daemon is not supported. |
| `CONTAINER_BIND_HOST`   | `127.0.0.1`                                       | Host IP used when publishing a container port. Use `0.0.0.0` only when containers must be reachable from outside the host. |
| `CONTAINER_PUBLIC_HOST` | `localhost`                                       | Host shown in the deployment `access_url` response. |
| `CONTAINER_MAX_PER_USER`| `3`                                               | Maximum deployments per user. Must be an integer of at least 1. |

## Running locally

```bash
cd api
docker compose up -d postgres valkey    # infrastructure only
make migrate-up                          # applies api/migrations
make run                                 # or: go run ./cmd/server
```

`docker compose up -d` also brings up `migrate` and `api`, so the whole stack can
run in containers:

```bash
cd api && docker compose up -d --build
curl -s localhost:8080/readyz
```

Tests:

```bash
cd api
make test              # unit tests
make test-integration  # unit + integration, with -race, needs the database
```

Integration tests share one database. Each one takes a Postgres advisory lock and
truncates the tables it owns, so `./...` can run packages in parallel safely.

## First admin

There is no self-service admin promotion. Bootstrap one:

```bash
cd api
DATABASE_URL='postgres://sumoslop:sumoslop@localhost:5432/sumoslop?sslmode=disable' \
  go run ./cmd/createadmin \
  -email boss@example.com \
  -password 'minimal-12-karakter' \
  -name 'Boss'
```

The command is idempotent. If the email already exists it promotes that account to
`admin` and leaves the password alone; it never creates a duplicate. Minimum admin
password length is 12 (registration only requires 8). Each run writes an
`admin.bootstrap` audit entry.

## The full flow in curl

Register, then start a top-up:

```bash
cd /tmp
BASE=http://localhost:8080

# 1. Register. The cookie jar keeps the session.
curl -s -c jar.txt -X POST "$BASE/api/v1/auth/register" \
  -H 'Content-Type: application/json' \
  -d '{"email":"siti@example.com","name":"Siti Aminah","password":"password123"}'

# 2. Current session (this is what the SPA calls on boot).
curl -s -b jar.txt "$BASE/api/v1/auth/session"

# 3. Start a 50 000 IDR top-up. Response carries payment_url.
curl -s -b jar.txt -X POST "$BASE/api/v1/topups" \
  -H 'Content-Type: application/json' \
  -d '{"amount":50000}' | tee topup.json
```

Open `payment_url` in a browser and press the pay button, or drive the sandbox
from the shell:

```bash
REF=$(python3 -c "import json;print(json.load(open('topup.json'))['data']['provider_ref'])")
curl -s -X POST "$BASE/sandbox/pay/$REF" -o /dev/null -w '%{http_code}\n'
```

Then confirm the money moved exactly once:

```bash
curl -s -b jar.txt "$BASE/api/v1/wallet"                 # {"amount":50000,"currency":"IDR"}
curl -s -b jar.txt "$BASE/api/v1/wallet/transactions"    # one topup entry
curl -s -b jar.txt "$BASE/api/v1/dashboard/summary"
```

Catalogue reads are open to any session; writes need an admin:

```bash
curl -s -b jar.txt "$BASE/api/v1/products?search=lampu&sort=-price&page=1&limit=10"

curl -s -b jar.txt -X POST "$BASE/api/v1/products" \
  -H 'Content-Type: application/json' \
  -d '{"name":"Lampu Meja","description":"kayu, 40 cm","category":"rumah","price":150000,"photo_url":"https://cdn.example.com/lampu.png"}'
```

Admin user management:

```bash
curl -s -b jar.txt "$BASE/api/v1/users?roles=user&search=siti&page=1&limit=10"
curl -s -b jar.txt -X PATCH "$BASE/api/v1/users/<uuid>" \
  -H 'Content-Type: application/json' -d '{"status":"suspended"}'
```

## AI Marketplace and gateway

The console endpoints live under `/api/v1/ai/*` and use the session cookie and the
standard envelope. The OpenAI-compatible gateway lives under `/v1/*` and uses
`Authorization: Bearer sk-...` instead. Responses from `/v1/*` are OpenAI-shaped and
do not use the envelope.

Create an API key through the console route or the curl flow below. The raw `sk-...`
value is returned only once on create and rotate. The server stores only its
SHA-256 hash and shows a hint such as `sk-AbCd...wxyz` afterwards. Console endpoints
use the cookie jar (`-b jar.txt`); the gateway uses the raw key as a Bearer token.

```bash
# Create a key (save data.key once)
curl -s -b jar.txt -X POST "$BASE/api/v1/ai/keys" \
  -H 'Content-Type: application/json' \
  -d '{"name":"produksi"}' | tee key.json
RAW=$(python3 -c "import json;print(json.load(open('key.json'))['data']['key'])")

# List models, then call the OpenAI-compatible gateway
curl -s "$BASE/v1/models" -H "Authorization: Bearer $RAW"
curl -s "$BASE/v1/chat/completions" \
  -H "Authorization: Bearer $RAW" \
  -H 'Content-Type: application/json' \
  -d '{"model":"mimo-v2.6-flash:free","messages":[{"role":"user","content":"halo"}]}'

# Retry-safe gateway call: reuse an Idempotency-Key returns 409 without calling upstream
curl -s "$BASE/v1/chat/completions" \
  -H "Authorization: Bearer $RAW" \
  -H 'Idempotency-Key: req-001' \
  -H 'Content-Type: application/json' \
  -d '{"model":"mimo-v2.6-flash:free","messages":[{"role":"user","content":"halo"}]}'

# Playground uses the session cookie and returns cost in the envelope
curl -s -b jar.txt -X POST "$BASE/api/v1/ai/playground/chat" \
  -H 'Content-Type: application/json' \
  -d '{"model":"mimo-v2.6-flash:free","messages":[{"role":"user","content":"halo"}]}'

# Temporary playground attachment (text/code, text-based PDF, or image)
curl -s -b jar.txt -X POST "$BASE/api/v1/ai/attachments" \
  -F 'file=@catatan.txt'
# Then reference the returned id from the last user message and delete when done
curl -s -b jar.txt -X POST "$BASE/api/v1/ai/playground/chat" \
  -H 'Content-Type: application/json' \
  -d '{"model":"mimo-v2.6-flash:free","messages":[{"role":"user","content":"ringkas"}],"attachments":["<attachment-id>"],"reasoning_effort":"high"}'
curl -s -b jar.txt -X DELETE "$BASE/api/v1/ai/attachments/<attachment-id>"

# Usage log and key lifecycle
curl -s -b jar.txt "$BASE/api/v1/ai/usage?page=1&limit=10"
curl -s -b jar.txt -X POST "$BASE/api/v1/ai/keys/<uuid>/rotate"
curl -s -b jar.txt -X DELETE "$BASE/api/v1/ai/keys/<uuid>"
```

Billing rules:

- Prices come from `ai_models` in IDR per 1,000,000 tokens. Each token component is
  rounded up separately: `cost = ceil(prompt_tokens * input_price_per_1m / 1e6) +
  ceil(completion_tokens * output_price_per_1m / 1e6)`. Zero tokens cost zero.
- Before the upstream call, the service reserves a hold in `ai_usage` (`pending`)
  using the model context window plus `max_tokens` when supplied, otherwise the
  model's `max_output_tokens`. The hold does not debit the wallet.
- `GET /api/v1/wallet` and `GET /api/v1/dashboard/summary` both return the available
  balance: wallet balance minus active pending holds. Pending holds older than 5
  minutes are expired lazily and by a background sweeper.
- After a valid upstream response, settlement debits the actual cost once, writes a
  `usage` ledger entry when cost is positive, and marks the row `succeeded`. Failure,
  context overflow, or invalid usage releases the hold without a charge.
- Optional `Idempotency-Key` is scoped to the caller and stored on the usage row.
  Reuse returns `409` and never calls upstream or charges. Because prompts and
  completions are not stored, a repeat does not replay the old completion.
- Streaming is not supported. `stream: true` is rejected; prompts, messages,
  completions, raw API keys, and `Authorization` headers are never stored or logged.
- Playground chat accepts an optional `reasoning_effort` (`none`, `low`, `medium`,
  `high`; omit for Auto) and forwards it to the provider. The gateway also accepts
  `reasoning_effort` and rejects `attachments` with `unsupported_parameter`.
- Playground-only attachments are temporary: max 3 files per message, max 5 MB per
  file, 15-minute TTL, owner-scoped, deleted on request or by the expiry sweeper.
  Text/code and text-based PDFs are extracted on upload; scanned/textless or broken
  PDFs are rejected with 422. Images are accepted only for vision-enabled models
  (`supports_vision`), stored as bytea, and sent to the provider as OpenAI-compatible
  `image_url` data URIs. Attachment content is never logged or permanently stored.
- Rate limiting is per API key on `/v1/*` and per user on playground, controlled by
  `AI_RATE_LIMIT_PER_MINUTE`.

`AI_PROVIDER=fake` (default) answers locally with deterministic text for tests and
demos. `AI_PROVIDER=sumopod` forwards to `SUMOPOD_AI_BASE_URL` using
`SUMOPOD_AI_API_KEY`. The seed migration exposes `mimo-v2.6-flash:free` and
`deepseek-v4.1-flash:free` for the TokenHarbor base URL
`https://tokenharbor.ai/v1`; older catalog rows stay in the database for usage history
but are inactive.

## Container Deployment

Container deployments are real Docker containers driven through the Docker Engine API
over `DOCKER_HOST` (the default Unix socket is `/var/run/docker.sock`). The API stays
up when the Docker daemon is unavailable; every container endpoint then returns
`503` with `errors.code=runtime_unavailable` while the rest of the API keeps working.

Templates are allowlisted rows in `container_templates`:

| `id` | Display name | Image | Port | Default CPU / memory |
| ---- | ------------ | ----- | ---- | -------------------- |
| `nginx` | Nginx Web Server | `nginx:1.27-alpine` | 80/TCP | 250 mCPU / 128 MB |
| `redis` | Redis Cache | `redis:7-alpine` | 6379/TCP | 250 mCPU / 128 MB |
| `worker` | Alpine Worker | `alpine:3.20` | none | 250 mCPU / 128 MB |

Users choose a template and name (`^[a-z0-9][a-z0-9-]{1,38}[a-z0-9]$`), optionally
overriding `cpu_millis` (250–2000) and `memory_mb` (128–2048). The default per-user
limit is 3 deployments (`CONTAINER_MAX_PER_USER`). Containers run without privileges,
with `no-new-privileges`, `PidsLimit=128`, `MemorySwap=Memory`, no host bind mounts, no
Docker socket inside the workload, and no `AutoRemove`. Published ports bind to
`CONTAINER_BIND_HOST` (loopback by default) on an ephemeral host port; `access_url`
is built from `CONTAINER_PUBLIC_HOST` and that port once `host_port` is known, and is
`null` for templates without a port.

Lifecycle is synchronous: create pulls the image (if needed), creates the container,
starts it, and returns `201`; start, stop and restart return the updated deployment;
delete removes the runtime container and the row. List and detail reads reconcile each
row with Docker so a crashed or removed container becomes `failed` instead of lying
about its status. Status values are `creating`, `running`, `stopped`, and `failed`.
Failure codes are `runtime_unavailable`, `create_failed`, `start_failed`, `stop_failed`,
`restart_failed`, `runtime_missing`, `container_exited`, and `create_interrupted`.
Another account's deployment always returns `404`. Duplicate names return `409`
`errors.code=name_taken`; quota returns `409` with `errors.code=container_limit_reached`.
Names and limits are validated with `422`.

```bash
# List templates
curl -s -b jar.txt "$BASE/api/v1/container-templates"

# Create and start an nginx deployment
curl -s -b jar.txt -X POST "$BASE/api/v1/containers" \
  -H 'Content-Type: application/json' \
  -d '{"name":"web-saya","template_id":"nginx","cpu_millis":500,"memory_mb":256}' | tee deploy.json
ID=$(python3 -c "import json;print(json.load(open('deploy.json'))['data']['id'])")

# List and inspect; status reconciles lazily with Docker
curl -s -b jar.txt "$BASE/api/v1/containers"
curl -s -b jar.txt "$BASE/api/v1/containers/$ID"

# Lifecycle
curl -s -b jar.txt -X POST "$BASE/api/v1/containers/$ID/stop"
curl -s -b jar.txt -X POST "$BASE/api/v1/containers/$ID/start"
curl -s -b jar.txt -X POST "$BASE/api/v1/containers/$ID/restart"

# Delete; response is {"id":"...","deleted":true}
curl -s -b jar.txt -X DELETE "$BASE/api/v1/containers/$ID"
```

On Render's free tier there is no Docker daemon, so container endpoints return
`503 runtime_unavailable`. Real container deployments need a host or VPS where the API
can reach a Docker Engine socket (or `DOCKER_HOST`). See
[`docs/deploy.md`](deploy.md#container-deployments-and-docker).

## Webhook contract

`POST /api/v1/webhooks/payments`

Each provider verifies and normalises its own callback before the service applies
it. Signature failures return `401` and nothing is processed.

**Sandbox**

Body:

```json
{
  "event_id": "evt_01HZ3",
  "provider_ref": "sbx_20432884-e5d8-4af1-82be-2649e7219a51",
  "amount": 50000,
  "status": "paid",
  "occurred_at": "2026-12-11T11:38:27Z"
}
```

Signature header:

```
X-Sumoslop-Signature: t=<unix seconds>,v1=<hex hmac-sha256(secret, "<t>.<raw body>")>
```

Tolerance is 5 minutes either way and comparison is constant-time.

**Sumopod**

Set the Sumopod webhook URL to `https://<api-host>/api/v1/webhooks/payments`.
The payload may be flat or wrapped in `data`. `order_id` is the top-up UUID sent
when the payment was created and resolves to `provider_ref`. Fields used are
`order_id`, `amount`, `status`, `paid_at`, and `created_at`. The event id comes
from `svix-id`, then payload `event_id`, then payload `id` namespaced with the
mapped status, then a SHA-256 hash of the raw body for token-only deliveries.
Status values `completed`, `paid`, `success`, and `payment.completed` map to
`paid`; `failed` and `payment.failed` map to `failed`; `expired` and
`payment.expired` map to `expired`. A type/event field is preferred over a bare
status when both appear. `amount` accepts an integer number or numeric string;
a `paid` event without an amount is rejected with `400` and leaves the top-up
pending.

Verification accepts either configured mechanism:

- Svix: `svix-id`, `svix-timestamp`, and `svix-signature` checked against
  `SUMOPOD_PAYMENT_WEBHOOK_SECRET` (`whsec_...`, HMAC-SHA256 over
  `<id>.<timestamp>.<raw body>`, five-minute tolerance, multiple `v1` signatures
  allowed).
- Token: `X-Webhook-Token` compared constant-time with
  `SUMOPOD_PAYMENT_WEBHOOK_TOKEN` (`whtok_...`).

At least one credential is required when `PAYMENT_PROVIDER=sumopod`. If both are
set, either valid credential is accepted.

Processing rules, in one transaction:

1. Insert the event id into `payment_events`. A conflict means this event was
   already applied: return `200` with `{"replayed":true}` and touch nothing.
2. Lock the top-up by `provider_ref`. Unknown ref → `404`.
3. If the top-up is already `paid`, or is not `pending` and the event is not
   `paid`, mark the event processed and return `200`. A late `paid` event still
   credits a top-up that previously became `failed` or `expired`. Provider
   retries after a successful payment are therefore harmless.
4. `status=paid`: amount mismatch → mark the top-up `failed`, write a
   `payment.webhook_rejected` audit entry, commit, then answer `409`.
5. `status=paid`: mark the top-up `paid`, credit the wallet, write a ledger entry
   and a `payment.webhook_received` audit entry, and commit.
6. `status=failed` or `status=expired`: mark the top-up `failed` or `expired`
   without crediting, write a `payment.webhook_received` audit entry, and commit.
7. Unknown status → `400`, transaction rolled back.

Because the event row and the wallet credit commit together, a crash cannot leave
a credited balance without a recorded event, and a redelivery cannot credit twice.
Concurrent duplicate deliveries are covered by
`TestConcurrentDuplicateWebhookCreditsOnce`.

## Payment providers

`PAYMENT_PROVIDER=sandbox` (default) uses a local provider that mimics a hosted
payment page:

- `POST /api/v1/topups` returns a `payment_url` of the form
  `/sandbox/pay/sbx_<uuid>`.
- `GET /sandbox/pay/<ref>` renders a minimal HTML page with the amount and a pay
  button.
- The pay button posts back to `/api/v1/webhooks/payments` with a correctly signed
  event, so the sandbox exercises the exact same webhook path as production.
- The payment URL is stored on the top-up row. For rows created before the
  migration, it is rebuilt from `provider_ref` as a fallback.

`PAYMENT_PROVIDER=sumopod` selects the Sumopod Managed Payment adapter:

- `POST /api/v1/topups` calls
  `POST {SUMOPOD_PAYMENT_BASE_URL}/api/v1/payments` with `X-Api-Key`, an
  `order_id` equal to the top-up UUID, `amount`, `currency: IDR`,
  `payment_method_type_code: QRIS`, and optional return URLs. The returned
  `payment_link_url` becomes `payment_url` and the top-up UUID becomes
  `provider_ref`.
- Provider failures roll back the pending top-up transaction, so no orphan row is
  left. The API key and provider response body are never logged.
- Switch from sandbox to live by changing the base URL to
  `https://api-pay.sumopod.com` and using the live API key, signing secret, and
  webhook token from the Sumopod dashboard. Sandbox and live credentials are
  separate.

## Known gaps

- **AI upstream not exercised live.** The OpenAI-compatible `sumopod` adapter is
  covered by unit tests against a local fake HTTP server and fake-provider integration
  tests. CI has no upstream credentials, so a hosted TokenHarbor or Sumopod call has
  not been run. Model prices in the seed migration are local demo rates, not live
  TokenHarbor pricing. See `docs/api.md#ai-marketplace-and-gateway`.
- **Sumopod live sandbox not exercised.** The adapter is covered by unit tests
  against a fake HTTP server and an integration test that creates a top-up and
  delivers a Svix-signed `payment.completed` webhook through the real handler.
  No Sumopod API key was available, so a payment against the hosted Sumopod
  sandbox and live host has not been run yet. Merchant wallet, withdrawals, and
  fee reporting are out of scope.
- No refunds or withdrawals yet. The ledger `kind` enum already reserves
  `refund` and `adjustment`.
- `adminUser.phone` is always empty; the users table has no phone column yet.
- `plan` is fixed to `free` and `organization` is a synthetic personal org, until
  real plans and organizations land.
