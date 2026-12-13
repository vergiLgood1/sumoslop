# Sumoslop

A working recreation of Sumopod — a cloud infrastructure console with an AI
marketplace — built as an internship technical assessment.

Two halves:

- `api/` — Go service: sessions, wallet, top-ups, catalogue, admin, audit, signed
  payment webhook. PostgreSQL + Redis.
- `web/` — React + Vite console that consumes the API. Ported from the original
  Next.js template and rewired to this backend.

The point is not to copy the visuals. It is to ship the same product surface on a
backend that actually enforces the rules: no client-side auth, no trusting the
browser with money, no secrets in the bundle.

## Status

| Area | State |
| ---- | ----- |
| Backend P0 (auth, wallet, top-ups, catalogue, admin, webhook) | Done, tested |
| OpenAPI contract | Done — [`api/openapi.yaml`](api/openapi.yaml) |
| Frontend port | Done — [`docs/reference-inventory.md`](docs/reference-inventory.md) records what was ported, adapted or dropped |

## Stack

| Layer | Choice | Why |
| ----- | ------ | --- |
| API | Go 1.27, chi, pgx | Small surface, explicit SQL, no ORM surprises |
| Database | PostgreSQL 18 | Money needs real constraints and transactions |
| Cache / limiter | Valkey 9 (Redis protocol) | Rate limits without a second datastore |
| Frontend | React + Vite + TypeScript + Tailwind | Matches the template, drops Next.js |
| Packaging | Docker Compose, multi-stage Dockerfile | One command to run everything |
| Deploy target | Cloudflare Pages (web), container host (api) | Per the brief |

## Layout

```
api/
  cmd/server/           HTTP server entrypoint
  cmd/createadmin/      admin bootstrap CLI
  internal/auth/        register, login, sessions, password hashing
  internal/user/        accounts, profiles, admin mutations
  internal/wallet/      balance and ledger
  internal/payment/     top-ups, providers, webhook, sandbox page
  internal/product/     catalogue CRUD and filtering
  internal/dashboard/   overview aggregates
  internal/audit/       audit log writer
  internal/store/       pgx pool, SQL, transactions, test fixtures
  internal/httpapi/     router, handlers, middleware
  internal/httpx/       envelope, error kinds, pagination
  migrations/           SQL migrations
  openapi.yaml          full API contract
web/                    React console (see web/README.md)
docs/api.md             API guide with curl flow
docs/superpowers/       design specs and implementation plans
```

## Quick start

Requirements: Go 1.27+, Docker, Node 20+ (for `web/`).

```bash
cd api
docker compose up -d postgres valkey
make migrate-up
make run
```

Verify:

```bash
curl -s localhost:8080/readyz
```

Create the first admin:

```bash
cd api
DATABASE_URL='postgres://sumoslop:sumoslop@localhost:5432/sumoslop?sslmode=disable' \
  go run ./cmd/createadmin -email boss@example.com -password 'minimal-12-karakter' -name Boss
```

Then follow the curl flow in [`docs/api.md`](docs/api.md): register → top up →
pay in the sandbox → webhook → balance.

Frontend:

```bash
cd web
npm install
npm run dev     # expects the API on http://localhost:8080
```

Whole stack in containers:

```bash
cd api && docker compose up -d --build
```

## Tests

```bash
cd api
go vet ./...
go test ./...                  # unit
go test -tags integration ./... -race   # needs the database up
```

Integration tests share one Postgres. Each one takes an advisory lock and
truncates the tables it owns, so packages can run in parallel without racing.

What the suite actually pins down, beyond "it returns 200":

- webhook credits exactly once, including concurrent duplicate deliveries
- an amount mismatch fails the top-up and never credits
- a suspended account's existing session stops working, and its session rows are
  gone
- an admin cannot suspend themselves or demote the last admin
- login is uniform for unknown email, wrong password, and suspended account
- mutations from a foreign `Origin` are rejected
- catalogue search, sort, filter, and paging behave, and product writes are admin
  only
- timestamps scan as UTC, so the JSON contract is host-independent

## Security notes

Decisions worth knowing about, all enforced server-side:

- Passwords: argon2id, `m=19456, t=2, p=1` (OWASP baseline), never logged.
- Sessions: 32 random bytes, stored as a SHA-256 hash, `HttpOnly`, `SameSite=Lax`,
  `Secure` in production. Password change revokes other sessions; suspension
  revokes all.
- CSRF: `Origin` allowlist on mutations plus `SameSite=Lax`. A missing `Origin`
  means a non-browser client and is allowed; a present unknown one is `403`.
- Enumeration: login failures are identical across unknown email, wrong password,
  and suspended account. Another user's resource is `404`, never `403`.
- Money: the browser never sets the price of a credit. Only a signed webhook
  changes a balance, idempotent per event id, in one transaction with the ledger
  write.
- Webhook: HMAC-SHA256 over `<timestamp>.<raw body>`, 5-minute window,
  constant-time compare. The raw body is read before the signature check so the
  bytes verified are the bytes parsed.
- Rate limits: register 3/min per IP, login 5/min per IP+email, via Redis.
- Audit log: login failures, password changes, role changes, suspensions, top-up
  payments, rejected webhooks.
- Boot fails fast if a production deploy still has the default webhook secret.

## Known gaps

- The Sumopod payment adapter is a stub. The real provider API was unavailable, so
  the interface is implemented and documented instead of guessed; the sandbox
  provider exercises the exact same webhook path. See
  [`docs/api.md`](docs/api.md#known-gaps).
- No refunds, withdrawals, or real subscription plans yet. `plan` is fixed to
  `free` and `organization` is a synthetic personal org.
- `adminUser.phone` is always empty; there is no phone column yet.
- Single-tenant: no organization membership, invitations, or roles below `admin`.
