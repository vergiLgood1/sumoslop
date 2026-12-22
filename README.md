# Sumoslop

A fullstack recreation of the Sumopod cloud console, built as an internship technical assessment. The React console covers the template's product surface; the Go API implements the rules that matter: sessions, wallet, signed top-ups, catalogue, admin controls and audit logs. Auth and money never depend on browser state.

**Scope:** the P0 flows run end to end against PostgreSQL and Valkey. The P1 AI
Marketplace runs end to end against the wallet and a fake upstream provider by
default; the Sumopod AI adapter is implemented and tested against a local fake HTTP
server. The P1 Container Deployment feature runs real Docker containers through the
Docker Engine API; it requires a reachable Docker daemon and returns
`503 runtime_unavailable` where none exists (Render free). Template-only demo pages
outside the assessment scope (user-to-user chat, Kanban, legacy scripted AI chat,
forms, galleries, workspaces, notifications and org-plan demo) are removed. The local
sandbox payment provider is the default. The Sumopod Managed
Payment adapter is implemented and tested against a fake Sumopod server; it has not
run against hosted Sumopod yet because no API key was available.

## Contents

- [Architecture](#architecture)
- [Repository layout](#repository-layout)
- [Getting started](#getting-started)
- [Deployment](#deployment)
- [API contract](#api-contract)
- [Verification](#verification)
- [Security design](#security-design)
- [Feature coverage](#feature-coverage)
- [Known gaps](#known-gaps)
- [Reference material](#reference-material)

## Architecture

| Layer | Choice | Reason |
| ----- | ------ | ------ |
| Console | React 19, Vite 7, TypeScript, Tailwind 4 | Keeps the template's component patterns, drops Next.js and Clerk |
| API | Go 1.27, chi, pgx | Small surface, explicit SQL, transactions without ORM surprises |
| Database | PostgreSQL 18 | Money constraints, row locks and idempotency keys |
| Cache / rate limits | Valkey 9 (Redis protocol) | One small datastore for login and registration limits |
| Contract | OpenAPI 3.1 in `api/openapi.yaml` | Single source of truth for handlers and frontend types |
| Packaging | Docker Compose, multi-stage `api/Dockerfile` and `web/Dockerfile` | One command to run the stack |
| Deployment | `render.yaml` Blueprint, static console on Render or Cloudflare Pages | Console and API deploy from the same repository; see [`docs/deploy.md`](docs/deploy.md) |

Request path for a browser mutation:

```text
React console (HttpOnly cookie)
  -> POST /api/v1/...  (Origin and CORS allowlist, SameSite cookie)
  -> chi middleware    (session lookup, role check)
  -> service           (validation, transaction)
  -> PostgreSQL / Valkey
  -> { success, time, total?, data } envelope
```

The console reads the session with `GET /api/v1/auth/session` on boot. Every request uses `credentials: 'include'`, and a single 401 response triggers one session refresh before redirecting to sign-in.

## Repository layout

```text
api/
  cmd/server/         HTTP server entrypoint
  cmd/createadmin/    admin bootstrap CLI
  internal/auth/      registration, login, sessions, password hashing
  internal/user/      profiles, admin mutations
  internal/wallet/    balance and ledger
  internal/payment/   top-ups, providers, webhook, sandbox page
  internal/container/ templates, Docker runtime adapter, lifecycle, reconcile
  internal/product/   catalogue CRUD, filtering, sorting
  internal/dashboard/ overview aggregates
  internal/audit/     audit log writer
  internal/store/     pgx pool, SQL, transactions, test fixtures
  internal/httpapi/   router, handlers, middleware
  internal/httpx/     response envelope, error kinds, pagination
  migrations/         SQL migrations
  openapi.yaml        API contract
web/
  src/features/       API clients and feature UI
  src/routes/         router, layouts, pages
  src/components/     shared UI from the template
  Dockerfile          static build served by nginx, with an /api proxy
docs/
  api.md              API guide, curl flow, webhook contract
  deploy.md           Render Blueprint runbook and Cloudflare Pages variant
  reference-inventory.md
  superpowers/        design specs and implementation plans
render.yaml           Render Blueprint: API, database, cache, static console
PROJECT_BRIEF.md      original assessment brief
```

## Getting started

### Requirements

- Go 1.27.4 or newer
- Docker with Compose
- Bun 1.4 or newer for the console (`bun.lock` is the only lockfile)

### Run locally

Start the data services, migrate, then run the API:

```bash
cd api
docker compose up -d postgres valkey
make migrate-up
make run
```

The API listens on `http://localhost:8080`. Check it with:

```bash
curl -s localhost:8080/healthz
```

Create the first admin:

```bash
cd api
DATABASE_URL='postgres://sumoslop:sumoslop@localhost:5432/sumoslop?sslmode=disable' \
  go run ./cmd/createadmin \
  -email boss@example.com -password 'minimal-12-karakter' -name Boss
```

In a second terminal, start the console:

```bash
cd web
bun install
bun run dev
```

Open `http://localhost:5173`. Vite proxies `/api` and `/sandbox` to `DEV_PROXY_TARGET`, which defaults to `http://localhost:8080`. See `web/.env.example` for the two supported variables.

### Run the whole stack in containers

```bash
cd api && docker compose up -d --build
```

This runs migrations and starts PostgreSQL, Valkey and the API. The API image also runs `migrate up` on start, so a plain `docker run` against a fresh database works without the Compose migrate service. The console has a separate image in `web/Dockerfile`: nginx serves the built bundle and proxies `/api` and `/sandbox` to an `api:8080` upstream, so it expects to run on the same Docker network as the API.

## Deployment

The repository ships a Render Blueprint at [`render.yaml`](render.yaml). It provisions the API container, PostgreSQL 18, Key Value and the static console, and runs migrations from the container entrypoint because Render's pre-deploy command is a paid feature.

### Try the AI Marketplace locally

`AI_PROVIDER=fake` is the default, so no upstream key is needed. Sign in to the
console and open **AI Marketplace** in the sidebar: **Models** lists the seeded
catalogue and IDR prices, **API Keys** creates/rotates/revokes `sk-...` keys (the raw
key is shown once), **Playground** bills a chat reply to the wallet and shows tokens
and cost, and **Usage** lists every request. The Playground composer accepts AI modes
(Auto, Tanpa berpikir, Low, Medium, High) and temporary attachments up to 3 files per
message, 5 MB each, with a 15-minute TTL: text/code, text-based PDFs, and images for
vision-enabled models. Scanned/textless PDFs are rejected. Gateway calls use the raw key:

```bash
RAW='sk-...'   # shown once when the key is created
curl -s localhost:8080/v1/chat/completions \
  -H "Authorization: Bearer $RAW" \
  -H 'Content-Type: application/json' \
  -d '{"model":"mimo-v2.6-flash:free","messages":[{"role":"user","content":"halo"}]}'
```

To use the hosted TokenHarbor OpenAI-compatible upstream instead, set
`AI_PROVIDER=sumopod`, `SUMOPOD_AI_API_KEY`, and
`SUMOPOD_AI_BASE_URL=https://tokenharbor.ai/v1`. The seeded catalogue exposes
`mimo-v2.6-flash:free` and `deepseek-v4.1-flash:free`. Put the key in `api/.env` or
the process environment; never in `web/` or a `VITE_*` variable. The adapter is tested
against a local fake OpenAI-compatible server, not live TokenHarbor.

### Try container deployments locally

Local Compose mounts `/var/run/docker.sock` into the API container. Export the socket's
group id first so the API process can reach Docker:

```bash
export DOCKER_GID=$(stat -c '%g' /var/run/docker.sock)
cd api && docker compose up -d --build
```

Sign in to the console and open **Container > Deployments** or **Templates**. The
seeded templates are `nginx` (HTTP on port 80), `redis` (port 6379) and `worker`
(Alpine sleep loop, no port). Create a deployment and the API pulls the image, starts
a hardened container, publishes an ephemeral host port on `127.0.0.1`, and returns an
`access_url` built from `CONTAINER_PUBLIC_HOST` (default `localhost`). Start, stop,
restart and delete act on the real container; reads reconcile status with Docker.
Limits are 250–2000 mCPU, 128–2048 MB memory, and 3 deployments per user by default.
Compose and env details are in [`docs/deploy.md`](docs/deploy.md#container-deployments-and-docker).
Render's free tier has no Docker daemon, so container endpoints there return
`503 runtime_unavailable` while the rest of the API works.

The full runbook, including environment variables, smoke tests, free tier caveats and a Cloudflare Pages variant for the console, is in [`docs/deploy.md`](docs/deploy.md). Two settings are easy to get wrong:

- `ALLOWED_ORIGINS` must list the exact console origin, with scheme and no trailing slash.
- When the console and API are on different hosts, `SESSION_SAMESITE=none` is required, because the browser otherwise drops the session cookie on cross-site calls.

The first admin is created by `BOOTSTRAP_ADMIN_EMAIL` and `BOOTSTRAP_ADMIN_PASSWORD` on startup, or locally by `cmd/createadmin`. On Render this avoids shell access entirely.

## API contract

Every `/api/v1` response uses the same outer shape:

```json
{
  "success": true,
  "time": "2026-12-15T08:00:00Z",
  "total": 24,
  "data": []
}
```

`total` appears on list endpoints only. Errors use `success: false` with `message` and an optional field-level `errors` map. Money is an integer number of rupiah; timestamps are UTC RFC 3339. Field names on the wire are `snake_case`.

The machine-readable contract is [`api/openapi.yaml`](api/openapi.yaml). The guided walkthrough, including registration, a sandbox payment, the signed webhook and the resulting balance, is in [`docs/api.md`](docs/api.md).

## Verification

```bash
cd api
make lint                                   # go vet ./...
make test                                   # unit tests
docker compose up -d postgres valkey
make migrate-up                             # integration tests need the schema
make test-integration                       # integration tests with -race

cd ../web
bun run typecheck
bun run test
bun run build
```

The integration suite pins down behavior that a status-code check would miss:

- a webhook credits the wallet exactly once, including concurrent duplicate deliveries
- an amount mismatch fails the top-up and never credits
- suspension invalidates existing sessions and removes their rows
- an admin cannot suspend themselves or demote the last admin
- unknown email, wrong password and suspended account produce the same login response
- a foreign `Origin` is rejected on mutations
- catalogue search, sort, filter and paging behave, and writes are admin only
- timestamps scan as UTC, so the contract does not depend on the host timezone

The console suite covers auth boot and 401 handling, route rendering, API mapping, and the main list and mutation flows.

GitHub Actions runs the same checks on every push to `main` and every pull request, in [`.github/workflows/ci.yml`](.github/workflows/ci.yml). The API job lints, runs unit tests, starts PostgreSQL and Valkey, applies migrations, runs the integration suite, then builds the Docker image and waits for `/healthz` from a container booted with production settings. The web job typechecks, tests and builds with Bun 1.4.5.

## Security design

- Passwords use argon2id with OWASP baseline parameters and are never logged.
- Sessions are 32 random bytes stored as a SHA-256 hash in PostgreSQL. The cookie is `HttpOnly` and `Secure` in production; `SameSite` defaults to `Lax` and is set to `None` only when the console runs on another host. Password change revokes other sessions; suspension revokes all.
- CSRF relies on an `Origin` allowlist plus the cookie's `SameSite` policy. A missing `Origin` means a non-browser client and is allowed; a present unknown origin gets `403`. Listed origins receive CORS headers on reads and an explicit answer to preflights, so a console on another host can call the API without weakening the mutation check.
- Another user's resource returns `404`, never `403`, so existence cannot be probed.
- Only a signed webhook credits a balance. Processing is idempotent per event id and happens in one transaction with the ledger write.
- Webhook verification belongs to the provider. Sandbox uses HMAC-SHA256 over `<timestamp>.<raw body>`; Sumopod uses Svix signatures over `<id>.<timestamp>.<raw body>` or a constant-time `X-Webhook-Token` comparison. Sandbox and Svix use a five-minute timestamp window; token mode carries no timestamp. The raw body is read before verification, so the verified bytes are the parsed bytes.
- Registration is limited to 3 requests per minute per IP and login to 5 per minute per IP and email, via Valkey. When the TCP peer is a loopback or private address, the client IP is read from the last `X-Forwarded-For` entry, so a platform proxy does not collapse every caller into one bucket.
- Audit entries cover login failures, password changes, role changes, suspensions, top-up payments and rejected webhooks.
- Production startup fails fast if the default sandbox webhook secret is still configured, or if Sumopod is selected without an API key and webhook credential.

## Feature coverage

| Area | Status | Notes |
| ---- | ------ | ----- |
| Authentication and sessions | Implemented | Register, login, logout, session boot, password change |
| Dashboard overview | Implemented | Real aggregates from the summary and ledger endpoints |
| Wallet and top-ups | Implemented | Balance, ledger, sandbox and Sumopod providers, signed webhooks, failed and expired statuses |
| Catalogue | Implemented | Authenticated list and filter; writes restricted to admins |
| Admin users | Implemented | Role and status changes with self and last-admin guards |
| Settings and profile | Implemented | Profile and password forms backed by `/me` |
| AI Marketplace and gateway | Implemented | Model catalogue and IDR pricing, API keys (create/rotate/revoke, one-time raw key), playground with temp attachments (text/PDF/image, 3 files, 5 MB, 15-min TTL) and AI modes, OpenAI-compatible non-streaming `/v1`, usage log, wallet holds and settlement; fake upstream default, TokenHarbor/Sumopod adapter tested against a fake server |
| Overview ledger `usage` entries | Implemented | AI debits use `kind=usage` and the `Pemakaian` label; wallet and summary return available balance minus active holds |
| Container Deployment | Implemented | Seeded allowlisted templates, real Docker containers via Engine API (`DOCKER_HOST`/Unix socket), create/start/stop/restart/delete, status reconcile, CPU/memory limits and per-user quota, console list/create/detail/templates; needs a Docker host, returns `503 runtime_unavailable` on Render free |
| Out-of-scope template demos | Removed | User-to-user chat, Kanban, legacy AI chat, forms, galleries, workspaces, notifications and Exclusive routes deleted; remaining non-demo sidebar entries are disabled placeholders |

## Known gaps

- The OpenAI-compatible AI adapter (`AI_PROVIDER=sumopod`) is verified against a local
  fake HTTP server, not live TokenHarbor or Sumopod. The default `AI_PROVIDER=fake`
  needs no credentials and exercises the full billing and gateway flow locally.
  Streaming SSE, tools/function calling, OCR for scanned PDFs, embeddings, per-key
  credit limits,
  model restrictions, and admin model CRUD are not implemented. Prompts and completions
  are not stored; temporary attachments expire after 15 minutes. See
  [`docs/api.md#ai-marketplace-and-gateway`](docs/api.md#ai-marketplace-and-gateway).
- The Sumopod payment adapter is verified against a local fake provider server, not the hosted Sumopod sandbox or live mode. Creating a payment, Svix and token verification, and the three webhook statuses are covered by tests, but a real Sumopod API key has not been exercised yet. See [`docs/api.md#known-gaps`](docs/api.md#known-gaps).
- No refunds, withdrawals or real subscription plans. `plan` is fixed to `free` and `organization` is a synthetic personal organization.
- `adminUser.phone` is always empty; there is no phone column yet.
- Single tenant: no organization membership, invitations or roles below `admin`.
- Deployment has no post-deploy smoke test. CI verifies the image locally and Render waits for those checks, but nothing probes the live URL after a deploy. The manual checks are in [`docs/deploy.md`](docs/deploy.md).
- The Blueprint targets Render's free tier. That tier sleeps on idle and its PostgreSQL expires after 30 days, which is fine for a review window and not for long-lived hosting.
- Render's free tier has no Docker daemon. Container deployment endpoints return
  `503 runtime_unavailable` there; the API stays healthy and the rest of the console
  works. Real container deployments require a host or VPS with Docker, and the Compose
  socket mount gives that API process host-level Docker control. See
  [`docs/deploy.md#container-deployments-and-docker`](docs/deploy.md#container-deployments-and-docker).

## Reference material

- [`PROJECT_BRIEF.md`](PROJECT_BRIEF.md): original assessment brief and scope.
- [`docs/reference-inventory.md`](docs/reference-inventory.md): what was ported, adapted or dropped from the template.
- [`docs/api.md`](docs/api.md): envelope, auth flow, webhook contract and curl examples.
- [`docs/superpowers/specs`](docs/superpowers/specs) and [`docs/superpowers/plans`](docs/superpowers/plans): design and implementation record.
- [`web/README.md`](web/README.md): console scripts and local environment.
