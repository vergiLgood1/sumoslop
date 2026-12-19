# Container Deployment (Docker Engine) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Ship P1 Container Deployment: template catalog, real Docker containers created through the Docker Engine API over the Unix socket, start/stop/restart/delete lifecycle, CPU/memory limits, ownership isolation, quota, audit events, lazy status reconciliation, and four console pages.

**Architecture:** New domain package `api/internal/container` wraps PostgreSQL persistence and a narrow `Runtime` interface. A Docker SDK adapter implements `Runtime` against `/var/run/docker.sock` (or `DOCKER_HOST`); unit tests use fake runtimes, integration tests use PostgreSQL plus fake runtimes, and an optional `docker` build-tag test talks to a real daemon. Console handlers live under `/api/v1` with the existing session cookie and envelope; React pages use the existing TanStack Query and UI component patterns.

**Tech Stack:** Go 1.27, chi v5, pgx v5, PostgreSQL 18, Docker Go SDK (`github.com/docker/docker/client`), React 19, Vite, TypeScript, TanStack Query, Base UI Select/Dialog/AlertDialog, Tailwind 4, Vitest, Docker Engine.

**Spec:** `docs/superpowers/specs/2026-12-19-container-deployment-design.md`

## Global Constraints

- Code and comments are English; user-facing errors and UI copy are Indonesian.
- Console JSON uses the envelope `{ success, time, total?, data }`; wire keys are `snake_case`; timestamps are UTC RFC3339.
- All console container routes require the existing session cookie. A resource owned by another user returns `404`.
- Template input is allowlisted from `container_templates` only. The client never supplies image, command, env, volume, network, labels, or host port; it only picks a template and CPU/memory within limits.
- Resource limits: `cpu_millis` 250–2000, `memory_mb` 128–2048, `PidsLimit=128`, `MemorySwap=Memory`, `Privileged=false`, `SecurityOpt=[\"no-new-privileges\"]`, no host bind mounts, no Docker socket mount inside workload containers, no `AutoRemove`.
- Container names are `sumoslop-<deployment uuid>`. Labels: `sumoslop.managed=true`, `sumoslop.deployment_id=<uuid>`, `sumoslop.user_id=<uuid>`.
- Docker raw errors are logged internally only; never persisted in DB or returned to clients. Client errors use safe codes listed in the spec.
- Startup must not fail when the Docker socket is missing; container endpoints return `503 runtime_unavailable`.
- Status reconciliation is lazy on list/detail reads; console polls every 5 seconds. No background container reconciler in P1.
- No container billing/debit in P1. Audit events: `container.created`, `container.started`, `container.stopped`, `container.restarted`, `container.deleted`.
- Commit on `main` after each green task. Do not push or deploy.

## Review Focus

- Docker daemon becomes unreachable mid-lifecycle: create must clean up its row/container, delete must keep the row, and list/detail must return stored statuses instead of failing the whole page. Pinned in Tasks 3, 4, and 5.
- Two lifecycle requests hit the same deployment concurrently: PostgreSQL advisory lock per deployment serialises them so stop/start cannot interleave. Pinned in Task 4.
- Concurrent creates by the same user hit quota or duplicate-name constraints: user row lock in the create transaction plus unique constraint must yield `container_limit_reached` / `name_taken` without extra rows. Pinned in Task 3.
- Runtime create/start/inspect fails after a container was partially created: best-effort remove runs, the `creating` row is deleted, and the caller gets `502`/`503` with no ghost row. Pinned in Task 3.
- API crashes while a `creating` row is in flight: reads mark rows older than 2 minutes as `failed`/`create_interrupted`, and the user can delete them. Pinned in Task 5.
- Bad resource/name/template input or a template with no port: validation returns `422` with field messages, and `access_url` is `null` when there is no port or host port. Pinned in Tasks 1 and 6.

---

## File Structure

```
api/
├── migrations/000005_container_deployment.{up,down}.sql
├── .env.example
├── docker-compose.yml
├── openapi.yaml
├── cmd/server/main.go
└── internal/
    ├── config/{config.go,config_test.go}
    ├── container/
    │   ├── types.go, validate.go, validate_test.go
    │   ├── runtime.go, docker_runtime.go, docker_runtime_test.go
    │   ├── docker_runtime_docker_test.go
    │   ├── store.go, service.go, lifecycle.go, reconcile.go
    │   └── *_integration_test.go
    ├── store/storetest/lock.go
    └── httpapi/
        ├── router.go, router_test.go
        └── handlers/{container.go,container_test.go}
web/src/
├── components/icons.tsx
├── config/nav-config.ts
├── hooks/use-nav.test.tsx
├── routes/{router.tsx,routes.test.tsx}
├── routes/pages/containers/{deployments,new,templates,detail}.tsx
├── routes/pages/containers/*.test.tsx
└── features/containers/
    ├── api/{types,service,queries}.ts + tests
    └── components/{container-status-badge,deployment-actions,deployment-table,template-grid,create-deployment-form,deployment-detail}.tsx + tests
docs/{api.md,deploy.md,sumopod-features.md}
README.md
render.yaml
```

---

### Task 1: Migration, config, domain types, and validation

**Files:**
- Create: `api/migrations/000005_container_deployment.up.sql`, `api/migrations/000005_container_deployment.down.sql`
- Create: `api/internal/container/types.go`, `api/internal/container/validate.go`, `api/internal/container/validate_test.go`
- Modify: `api/internal/config/config.go`, `api/internal/config/config_test.go`, `api/.env.example`

**Interfaces:**
- Produces config fields: `ContainerBindHost string`, `ContainerPublicHost string`, `ContainerMaxPerUser int`.
- Produces constants:
  - Status: `StatusCreating="creating"`, `StatusRunning="running"`, `StatusStopped="stopped"`, `StatusFailed="failed"`.
  - Failure codes: `FailureRuntimeUnavailable="runtime_unavailable"`, `FailureCreateFailed="create_failed"`, `FailureStartFailed="start_failed"`, `FailureStopFailed="stop_failed"`, `FailureRestartFailed="restart_failed"`, `FailureRuntimeMissing="runtime_missing"`, `FailureContainerExited="container_exited"`, `FailureCreateInterrupted="create_interrupted"`.
- Produces errors: `ErrNotFound`, `ErrNameTaken`, `ErrLimitReached`, `ErrContainerUnavailable`, `ErrRuntimeUnavailable`, `ErrRuntimeMissing`, `ErrRuntimeError`, `ErrTemplateNotFound`.
- Produces `Template`, `Deployment`, `CreateInput`, `CreateParams`, `ValidationError`.
- Produces `ValidateCreate(in CreateInput, tpl Template) (CreateParams, error)` and `(Deployment) AccessURL(publicHost string) *string`.

- [x] **Step 1: Write failing validation and config tests**

In `api/internal/container/validate_test.go` (package `container`) test:
- Valid name `web-saya`, min 3 chars `abc`, max 40 chars accepted; rejects `ab`, 41 chars, uppercase `Web`, leading/trailing `-`, underscore, space, empty.
- Missing template ID rejected with field `template_id`.
- CPU nil uses `tpl.DefaultCPUMillis`; memory nil uses `tpl.DefaultMemoryMB`.
- CPU 250 and 2000 accepted; 249 and 2001 rejected with field `cpu_millis`.
- Memory 128 and 2048 accepted; 127 and 2049 rejected with field `memory_mb`.
- `Deployment.AccessURL("localhost")` returns `http://localhost:18080` when container and host port exist; returns `nil` when either is nil/zero.

In `api/internal/config/config_test.go` add:
- Defaults `ContainerBindHost=127.0.0.1`, `ContainerPublicHost=localhost`, `ContainerMaxPerUser=3`.
- Overrides from `CONTAINER_BIND_HOST`, `CONTAINER_PUBLIC_HOST`, `CONTAINER_MAX_PER_USER`.
- `CONTAINER_MAX_PER_USER=0`, `-1`, `abc` rejected; `1` accepted.

- [x] **Step 2: Run tests to verify failure**

Run: `cd api && go test ./internal/config ./internal/container -v`
Expected: FAIL because fields and container package do not exist.

- [x] **Step 3: Create migration files**

`000005_container_deployment.up.sql`:
- Create `container_templates` with columns/types/checks from spec section 5.1.
- Insert three pinned templates with `ON CONFLICT (id) DO NOTHING`:
  - `nginx` / `Nginx Web Server` / `nginx:1.27-alpine` / port `80` / command `[]` / 250 / 128.
  - `redis` / `Redis Cache` / `redis:7-alpine` / port `6379` / command `[]` / 250 / 128.
  - `worker` / `Alpine Worker` / `alpine:3.20` / port NULL / command `["sh","-c","while true; do sleep 3600; done"]` / 250 / 128.
- Create `containers` with columns/types/checks from spec section 5.2, unique `(user_id, name)`, unique `container_id`, index `(user_id, created_at DESC)`, FK user cascade and template reference.
- `000005_container_deployment.down.sql` drops `containers` then `container_templates`.

- [x] **Step 4: Implement config**

Add fields to `Config`. Parse:
- `CONTAINER_BIND_HOST` default `127.0.0.1`.
- `CONTAINER_PUBLIC_HOST` default `localhost`.
- `CONTAINER_MAX_PER_USER` default `3`; parse integer and reject `< 1` or non-integer.
- Trim spaces on bind/public host and reject empty values after trim.
Add to `api/.env.example`:
```
DOCKER_HOST=unix:///var/run/docker.sock
CONTAINER_BIND_HOST=127.0.0.1
CONTAINER_PUBLIC_HOST=localhost
CONTAINER_MAX_PER_USER=3
```

- [x] **Step 5: Implement domain types and validation**

`types.go`:
```go
type Template struct {
    ID               string
    DisplayName      string
    Description      string
    Image            string
    ContainerPort    *int
    Command          []string
    DefaultCPUMillis int
    DefaultMemoryMB  int
    IsActive         bool
}

type Deployment struct {
    ID                  uuid.UUID
    UserID              uuid.UUID
    TemplateID          string
    TemplateDisplayName string
    Image               string
    Name                string
    ContainerID         *string
    Status              string
    FailureCode         *string
    CPUMillis           int
    MemoryMB            int
    ContainerPort       *int
    HostPort            *int
    CreatedAt           time.Time
    UpdatedAt           time.Time
    StartedAt           *time.Time
    StoppedAt           *time.Time
}

type CreateInput struct {
    Name       string
    TemplateID string
    CPUMillis  *int
    MemoryMB   *int
}

type CreateParams struct {
    Name      string
    CPUMillis int
    MemoryMB  int
}

type ValidationError struct {
    Fields map[string]string
}

func (e *ValidationError) Error() string { return "data tidak valid" }
```

Use regex `^[a-z0-9][a-z0-9-]{1,38}[a-z0-9]$` for names. `ValidateCreate` returns `*ValidationError` with Indonesian field messages (`nama 3-40 karakter, lowercase, angka, atau tanda hubung`, `template wajib dipilih`, `cpu_millis harus 250 sampai 2000`, `memory_mb harus 128 sampai 2048`).

- [x] **Step 6: Run tests and commit**

Run: `cd api && go test ./internal/config ./internal/container -v`
Expected: PASS.
Commit: `feat(containers): add schema, config, and domain validation`

---

### Task 2: Runtime interface and Docker Engine adapter

**Files:**
- Create: `api/internal/container/runtime.go`, `docker_runtime.go`, `docker_runtime_test.go`, `docker_runtime_docker_test.go`
- Modify: `api/go.mod`, `api/go.sum` (via `go get` / `go mod tidy`)

**Interfaces:**
- Produces:
```go
type CreateSpec struct {
    Name          string
    Image         string
    Command       []string
    CPUMillis     int
    MemoryMB      int
    ContainerPort *int
    DeploymentID  uuid.UUID
    UserID        uuid.UUID
}

type RuntimeInfo struct {
    Running   bool
    Status    string
    ExitCode  int
    OOMKilled bool
    HostPort  int
}

type Runtime interface {
    EnsureImage(ctx context.Context, image string) error
    Create(ctx context.Context, spec CreateSpec) (string, error)
    Start(ctx context.Context, containerID string) error
    Stop(ctx context.Context, containerID string, timeout time.Duration) error
    Restart(ctx context.Context, containerID string, timeout time.Duration) error
    Remove(ctx context.Context, containerID string) error
    Inspect(ctx context.Context, containerID string) (RuntimeInfo, error)
}
```
- Produces `NewDockerRuntime(bindHost string) (*DockerRuntime, error)` and `UnavailableRuntime` implementing `Runtime` by returning `ErrRuntimeUnavailable`.
- Produces helper names used by tests: `containerName(deploymentID uuid.UUID) string`, `hostConfigForSpec(spec CreateSpec, bindHost string) *dockertypes.HostConfig`, `runtimeInfoFromInspect(inspect dockertypes.InspectResponse) RuntimeInfo`, `firstHostPort(ports nat.PortMap) int`.

- [x] **Step 1: Add Docker SDK dependency and write failing unit tests**

Run: `cd api && go get github.com/docker/docker@v28.5.2 && go mod tidy` (alias Docker imports as `dockerclient`, `dockertypes`, `dockerimage`, `errdefs` where needed; `nat.PortMap` comes from `github.com/docker/go-connections/nat`, added transitively by `go mod tidy`).

In `docker_runtime_test.go` test:
- `containerName` equals `sumoslop-<uuid>`.
- `hostConfigForSpec` sets `NanoCPUs = int64(cpu)*1_000_000`, `Memory = int64(mem)*1024*1024`, `MemorySwap == Memory`, `PidsLimit != nil && *PidsLimit == 128`, `Privileged == false`, `SecurityOpt` contains `no-new-privileges`, `AutoRemove == false`, no `Binds` and no `Mounts`.
- Port binding for `ContainerPort=80` uses `80/tcp` with host IP `127.0.0.1` and empty host port; nil container port leaves `PortBindings` empty.
- `runtimeInfoFromInspect` maps running, exit code, `OOMKilled`, and `Status`.
- `firstHostPort` returns the host port from `80/tcp` and `0` for empty/no binding.
- Error normalization maps not-found to `ErrRuntimeMissing`, daemon-unavailable/connection errors to `ErrRuntimeUnavailable`, and other errors to `ErrRuntimeError`.

- [x] **Step 2: Run tests to verify failure**

Run: `cd api && go test ./internal/container -run 'Test(Runtime|HostConfig|ContainerName|FirstHostPort)' -v`
Expected: FAIL because runtime types and functions are missing.

- [x] **Step 3: Implement `runtime.go`**

Define interface/types/sentinels. Implement `UnavailableRuntime` methods all returning `ErrRuntimeUnavailable`.

- [x] **Step 4: Implement Docker adapter**

`NewDockerRuntime` uses `dockerclient.NewClientWithOpts(dockerclient.FromEnv, dockerclient.WithAPIVersionNegotiation())`. If client construction fails, return error for main to log and fall back to `UnavailableRuntime`.

Adapter behavior:
- `EnsureImage`: inspect image; if not found, pull and drain response stream, then inspect again to verify. Normalize errors.
- `Create`: call `ContainerCreate` with `container.Config{Image: spec.Image, Cmd: spec.Command, Labels: {
  "sumoslop.managed":"true",
  "sumoslop.deployment_id":spec.DeploymentID.String(),
  "sumoslop.user_id":spec.UserID.String(),
}}` and `hostConfigForSpec(spec, r.bindHost)`. Return returned ID.
- `Start`: `ContainerStart`.
- `Stop`: convert timeout to seconds passed in `container.StopOptions{Timeout: &secs}`.
- `Restart`: `ContainerRestart` with same timeout option.
- `Remove`: `ContainerRemove` with `container.RemoveOptions{Force: true}`.
- `Inspect`: `ContainerInspect`, map via `runtimeInfoFromInspect`. Ensure `HostPort` is filled by `firstHostPort(inspect.NetworkSettings.Ports)`.
- Normalize all errors through one helper using Docker `errdefs`; preserve internal cause for logs only.

- [x] **Step 5: Add optional real-daemon test**

In `docker_runtime_docker_test.go` add `//go:build docker`. Skip unless `DOCKER_TEST=1`. Using `NewDockerRuntime("127.0.0.1")` and unique `uuid.New()`:
- `EnsureImage("alpine:3.20")`, `Create` with command `["sh","-c","sleep 30"]`, `Start`, `Inspect` running true, `Stop` 5s, `Inspect` running false, `Restart` 5s, `Inspect` running true, `Remove`, then `Inspect` returns `ErrRuntimeMissing`.

- [x] **Step 6: Run tests and commit**

Run: `cd api && go test ./internal/container -v`
Expected: PASS (real-daemon test skipped without `-tags=docker`).
Optional: `cd api && DOCKER_TEST=1 go test -tags=docker ./internal/container -run TestDockerRuntimeRealDaemon -v`
Commit: `feat(containers): add Docker Engine runtime adapter`

---

### Task 3: Catalog, create orchestration, quota, and reset helper

**Files:**
- Create: `api/internal/container/store.go`, `api/internal/container/service.go`
- Create: `api/internal/container/service_integration_test.go`
- Modify: `api/internal/store/storetest/lock.go`

**Interfaces:**
- Produces `NewService(pool *store.Pool, runtime Runtime, maxPerUser int) *Service`.
- Produces methods:
  - `ListTemplates(ctx context.Context) ([]Template, error)`
  - `Create(ctx context.Context, userID uuid.UUID, in CreateInput) (Deployment, error)`
- Internal store helpers: `getActiveTemplate`, `listDeployments`, `getDeploymentForUser`, `deploymentColumns`, `scanDeployment`.
- `storetest.Reset` truncates `containers, container_templates` too; add `storetest.SeedContainerTemplates(t, pool)` which inserts the three templates from migration SQL with `ON CONFLICT (id) DO NOTHING`.

- [x] **Step 1: Write failing integration tests**

Add build tag `//go:build integration` to `service_integration_test.go`. Use `storetest.Open`, `storetest.Lock`, `storetest.Reset`, then `storetest.SeedContainerTemplates`. Create two users with wallets using existing store helpers. Add a `fakeRuntime` implementing `Runtime` with call recording, injectable errors, and optional cleanup recording.

Tests:
- `TestListTemplatesActiveSeeded`: returns three templates with nginx/redis/worker values; inactive template not returned after updating `is_active=false`.
- `TestCreateDeploymentSuccess`: create nginx with name `web-saya`, nil CPU/memory; runtime calls order `EnsureImage, Create, Start, Inspect`; row status `running`, `container_id` stored, host port from inspect, default CPU 250/memory 128, template display/image joined, audit has one `container.created` with target deployment ID and no raw runtime detail.
- `TestCreateRuntimeFailureCleansUp`: fail at `Start` after `Create` returned `abc`; assert `Remove("abc")` called and no row remains; error is `ErrRuntimeUnavailable` when fake returns that, otherwise `ErrRuntimeError`.
- `TestCreateQuotaAndConcurrent`: `maxPerUser=1`, first create succeeds; second returns `ErrLimitReached`. With two concurrent creates against a fresh user and a blocking fake runtime, exactly one succeeds and one returns `ErrLimitReached`.
- `TestCreateNameUniquePerUser`: duplicate name for same user returns `ErrNameTaken`; same name for another user succeeds.
- `TestCreateValidationAndTemplate`: invalid name/resource returns `*ValidationError` with field; missing/inactive template returns `*ValidationError` with field `template_id`; explicit CPU 500/memory 256 stored.
- `TestCreateAuditNoRawRuntimeError`: fake returns an error containing secret text; assert error is safe sentinel and audit/meta/DB row do not contain that text.

- [x] **Step 2: Run tests to verify failure**

Start local dependencies if needed: `cd api && docker compose up -d postgres valkey --wait && migrate -path migrations -database "$DATABASE_URL" up` (or existing local migrate flow).
Run: `cd api && go test -tags=integration ./internal/container -run TestListTemplates\|TestCreate -v`
Expected: FAIL compile.

- [x] **Step 3: Update storetest helper**

In `api/internal/store/storetest/lock.go` add `containers, container_templates` to the `TRUNCATE` list. Add `SeedContainerTemplates(t *testing.T, pool *store.Pool)` that executes the same three `INSERT ... ON CONFLICT (id) DO NOTHING` rows as the up migration.

- [x] **Step 4: Implement store helpers**

`store.go` SQL:
- `getActiveTemplate`: `SELECT id, display_name, description, image, container_port, command, default_cpu_millis, default_memory_mb, is_active FROM container_templates WHERE id=$1 AND is_active=true`; scan `command` jsonb into `[]string` (default empty slice), scan pointer ints/times safely.
- `ListTemplates`: same columns where active ordered by id.
- `deploymentColumns`: select container columns plus joined template `display_name` and `image`:
  `c.id, c.user_id, c.template_id, t.display_name, t.image, c.name, c.container_id, c.status, c.failure_code, c.cpu_millis, c.memory_mb, c.container_port, c.host_port, c.created_at, c.updated_at, c.started_at, c.stopped_at FROM containers c JOIN container_templates t ON t.id = c.template_id`.
- `getDeploymentForUser` filters `c.id=$1 AND c.user_id=$2`; no rows -> `ErrNotFound`.
- `listDeployments` filters user ordered `created_at DESC, id DESC`.
- `scanDeployment(row)` handles nullable fields with `pgtype` or pointer-friendly scanning matching existing store patterns.

- [x] **Step 5: Implement `ListTemplates` and `Create`**

`ListTemplates` returns empty slice not nil.

`Create`:
1. Look up active template; on `ErrTemplateNotFound` return `&ValidationError{Fields: map[string]string{"template_id":"template tidak ditemukan atau tidak aktif"}}`.
2. `params, err := ValidateCreate(in, tpl)`.
3. Generate `id := uuid.New()`.
4. In `pool.InTx`:
   - `SELECT id FROM users WHERE id=$1 FOR UPDATE` (no row -> `ErrNotFound`).
   - Count `containers` where `user_id=$1`; `>= s.maxPerUser` -> `ErrLimitReached`.
   - Insert `containers` with `id, user_id, template_id, name, status='creating', cpu_millis, memory_mb, container_port=tpl.ContainerPort`. Map PostgreSQL unique violation `containers_user_id_name_key` to `ErrNameTaken`.
5. Runtime operation uses `opCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Minute)`:
   - `EnsureImage(tpl.Image)`
   - `Create(CreateSpec{Name: "sumoslop-"+id.String(), Image: tpl.Image, Command: tpl.Command, CPUMillis: params.CPUMillis, MemoryMB: params.MemoryMB, ContainerPort: tpl.ContainerPort, DeploymentID: id, UserID: userID})`
   - `Start(containerID)`
   - `Inspect(containerID)` to read `HostPort`.
6. On any runtime error: if `containerID != ""`, best-effort `Remove` with fresh 10s timeout ignoring cleanup error; delete the row by `id` (ignore delete error after logging? return runtime error); map `ErrRuntimeUnavailable` as-is, otherwise return `ErrRuntimeError`; log raw error via `slog` without returning it.
7. On success in `pool.InTx`: update row `status='running', container_id=$2, host_port=$3, started_at=now(), updated_at=now(), failure_code=NULL`; insert audit `store.AuditEntry{ActorID:&userID, Action:"container.created", Target:id.String()}`. If DB update fails, best-effort remove container and return error.
8. Return deployment loaded via `getDeploymentForUser` (or constructed from template + row values).

If `maxPerUser <= 0` default to 3 defensively.

- [x] **Step 6: Run tests and commit**

Run: `cd api && go test -tags=integration ./internal/container -run TestListTemplates\|TestCreate -v`
Expected: PASS.
Commit: `feat(containers): add catalog, create orchestration, and quota`

---

### Task 4: Start, stop, restart, delete, and per-deployment lock

**Files:**
- Create: `api/internal/container/lifecycle.go`, `api/internal/container/lifecycle_integration_test.go`

**Interfaces:**
- Produces service methods:
  - `Start(ctx context.Context, userID, id uuid.UUID) (Deployment, error)`
  - `Stop(ctx context.Context, userID, id uuid.UUID) (Deployment, error)`
  - `Restart(ctx context.Context, userID, id uuid.UUID) (Deployment, error)`
  - `Delete(ctx context.Context, userID, id uuid.UUID) error`
- Internal helper `withDeploymentLock(ctx context.Context, id uuid.UUID, fn func(context.Context) error) error` using a dedicated pool connection and session-level `pg_advisory_lock($1)` / `pg_advisory_unlock($1)` keyed by `binary.BigEndian.Uint64(id[:8])`; unlock with a fresh 2s background context so cancellation cannot leak the lock.
- Failure mapping helper updates DB `status='failed'`, safe `failure_code`, `updated_at=now()` and returns:
  - `ErrRuntimeMissing` -> status failed/`runtime_missing`, return `ErrContainerUnavailable`.
  - `ErrRuntimeUnavailable` -> status failed/`runtime_unavailable`, return `ErrRuntimeUnavailable`.
  - other -> status failed with action code (`start_failed`/`stop_failed`/`restart_failed`), return `ErrRuntimeError`.

- [x] **Step 1: Write failing integration tests**

Reuse `fakeRuntime`; add helpers to seed a deployment row directly with chosen status/container_id. Tests:
- `TestStartStopRestartIdempotentAndAudit`: stopped row with container id -> Start calls runtime once, status running, `started_at` set, `stopped_at` nil, audit `container.started`; second Start returns same running row without extra runtime call; Stop calls runtime once, status stopped, `stopped_at` set, audit `container.stopped`; second Stop no extra call; Restart calls runtime once, status running, clears failure/stopped, audit `container.restarted`.
- `TestStartMissingContainer`: runtime `Start` returns `ErrRuntimeMissing` -> row `failed`/`runtime_missing`, error `ErrContainerUnavailable`; row with nil `container_id` also marks failed/runtime_missing and returns `ErrContainerUnavailable`.
- `TestRuntimeUnavailablePersistsFailureAndKeepsDeleteRow`: Stop with `ErrRuntimeUnavailable` -> row `failed`/`runtime_unavailable`, error `ErrRuntimeUnavailable`; Delete with `ErrRuntimeUnavailable` -> row still exists, error `ErrRuntimeUnavailable`. Restart with generic error -> row `failed`/`restart_failed`, error `ErrRuntimeError`.
- `TestDeleteRemovesRuntimeAndRow`: runtime Remove called with stored container id, row deleted, audit `container.deleted`; Delete when runtime says `ErrRuntimeMissing` still deletes row and audits; Delete unknown/foreign id returns `ErrNotFound`.
- `TestLifecycleOwnership`: other user Start/Stop/Restart/Delete returns `ErrNotFound` and fake runtime not called.
- `TestLifecycleSerialisesSameDeployment`: fake Start blocks on a channel; launch Start then concurrent Stop; assert Stop's runtime call does not begin until Start is released, then both finish in serialized order.

- [x] **Step 2: Run tests to verify failure**

Run: `cd api && go test -tags=integration ./internal/container -run Test(Start|Stop|Restart|Delete|Lifecycle) -v`
Expected: FAIL compile.

- [x] **Step 3: Implement lock and lifecycle**

All actions acquire `withDeploymentLock` around load + runtime + update. Use `context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)` for runtime/DB mutation after lock; stop/restart pass `10*time.Second` to runtime methods. Always return the refreshed deployment from DB after mutation.

- `Start`: load by user; if `status == running` return as-is (no runtime call, no audit). If `container_id == nil` or status failed without container id -> mark failed/runtime_missing (best-effort) and return `ErrContainerUnavailable`. Call runtime.Start; map failure. On success update status running, `started_at=now()`, `stopped_at=NULL`, `failure_code=NULL`, `updated_at=now()`, audit `container.started`; all in one transaction.
- `Stop`: load; if status stopped return as-is. If container_id nil -> return `ErrContainerUnavailable`. Call runtime.Stop; map failure. On success update status stopped, `stopped_at=now()`, `failure_code=NULL`, `updated_at=now()`, audit `container.stopped` in one tx.
- `Restart`: load; require container_id else mark failed/runtime_missing and return `ErrContainerUnavailable`. Call runtime.Restart; map failure. On success update status running, `started_at=now()`, `stopped_at=NULL`, `failure_code=NULL`, `updated_at=now()`, audit `container.restarted` in one tx.
- `Delete`: load; if container_id != nil call runtime.Remove. Treat `ErrRuntimeMissing` as already removed; on `ErrRuntimeUnavailable` or other error return mapped error and keep row. On success in one tx `DELETE FROM containers WHERE id=$1 AND user_id=$2` and insert audit `container.deleted` target id.

- [x] **Step 4: Run tests and commit**

Run: `cd api && go test -tags=integration ./internal/container -run Test(Start|Stop|Restart|Delete|Lifecycle) -v`
Expected: PASS.
Commit: `feat(containers): add start stop restart and delete lifecycle`

---

### Task 5: Reconciliation, stale creates, list and detail reads

**Files:**
- Create: `api/internal/container/reconcile.go`, `reconcile_test.go`, `reconcile_integration_test.go`
- Modify: `api/internal/container/service.go` (add `List`/`Get` or put in new `read.go`; keep one responsibility: `read.go` is acceptable if preferred)

**Interfaces:**
- Produces:
  - `List(ctx context.Context, userID uuid.UUID) ([]Deployment, error)`
  - `Get(ctx context.Context, userID, id uuid.UUID) (Deployment, error)`
- Internal pure helper `reconcileOutcome(info RuntimeInfo) (status string, failureCode *string)`.
- Stale threshold: `creating` rows with `created_at < now() - interval '2 minutes'` become `failed`/`create_interrupted`.

- [x] **Step 1: Write failing unit and integration tests**

`reconcile_test.go` (package `container`):
- Running true/status running -> `running`, nil failure.
- Status restarting -> `running`, nil failure.
- Status created/exited/paused with exit 0 and OOM false -> `stopped`, nil failure.
- Exit non-zero (e.g. 1 or 137) -> `failed`, `container_exited`.
- OOMKilled true -> `failed`, `container_exited`.

`reconcile_integration_test.go`:
- `TestGetReconcilesRuntimeStatus`: seed running deployment with container id; fake Inspect returns exit 1 -> Get returns `failed`/`container_exited` and DB updated.
- `TestGetReconcilesMissingContainer`: Inspect returns `ErrRuntimeMissing` -> status `failed`/`runtime_missing`.
- `TestListKeepsStoredStatusWhenRuntimeUnavailable`: seed two deployments; fake Inspect always `ErrRuntimeUnavailable`; List succeeds, returns both stored statuses unchanged, and fake Inspect was not called for every row after the first unavailable result (break after first unavailable).
- `TestStaleCreatingMarkedFailedOnRead`: insert `creating` row with `created_at = now() - interval '3 minutes'` and another fresh `creating`; List marks old one `failed`/`create_interrupted`, fresh stays `creating`; Get on stale row also returns failed; failed stale row can be deleted.
- `TestListAndGetOwnership`: other user List returns empty; other user Get returns `ErrNotFound`.

- [x] **Step 2: Run tests to verify failure**

Run: `cd api && go test ./internal/container -run TestReconcileOutcome -v && go test -tags=integration ./internal/container -run 'Test(GetReconciles|ListKeeps|StaleCreating|ListAndGetOwnership)' -v`
Expected: FAIL compile.

- [x] **Step 3: Implement reconciliation**

In `reconcile.go`:
- `markStaleCreating(ctx, userID, maybeID)` executes:
  `UPDATE containers SET status='failed', failure_code='create_interrupted', updated_at=now() WHERE user_id=$1 AND status='creating' AND created_at < now() - interval '2 minutes'` (add `AND id=$2` variant for Get).
- `reconcileOutcome` mapping tests exactly as above; check `OOMKilled` or `ExitCode != 0` first -> `failed`/`container_exited`; then `Status == "restarting"` or (`Running` and `Status != "paused"`) -> `running`; otherwise -> `stopped`.
- `reconcileOne(ctx, userID, d *Deployment) error`:
  - if `d.ContainerID == nil` return nil.
  - use `ictx, cancel := context.WithTimeout(ctx, 5*time.Second)`; call `runtime.Inspect`.
  - `ErrRuntimeUnavailable`: return sentinel to stop further inspection in List; no DB mutation.
  - `ErrRuntimeMissing`: update `status='failed', failure_code='runtime_missing', stopped_at=COALESCE(stopped_at, now()), updated_at=now()`.
  - other error: leave row unchanged and continue (no status mutation).
  - success: compute outcome; also update `host_port` when `info.HostPort > 0`; when outcome running set `started_at=COALESCE(started_at, now())`, `stopped_at=NULL`; when stopped/failed set `stopped_at=COALESCE(stopped_at, now())`. Update only when status/failure/hostport/timestamps change; no audit event.
  - reload/update in-memory `Deployment` fields for response.
- `List`: `markStaleCreating`; load all for user; iterate reconcileOne, break on runtime unavailable, continue on other errors; return rows.
- `Get`: `markStaleCreating` for id; load for user (`ErrNotFound`); reconcileOne; reload row (or apply fields) and return; if runtime unavailable return stored row.
- List returns empty slice not nil.

- [x] **Step 4: Run tests and commit**

Run: `cd api && go test ./internal/container -run TestReconcileOutcome -v && go test -tags=integration ./internal/container -run 'Test(GetReconciles|ListKeeps|StaleCreating|ListAndGetOwnership)' -v`
Expected: PASS.
Commit: `feat(containers): reconcile runtime status and stale creates`

---

### Task 6: HTTP handlers, router, main wiring, and Compose socket

**Files:**
- Create: `api/internal/httpapi/handlers/container.go`, `container_test.go`
- Modify: `api/internal/httpapi/router.go`, `api/internal/httpapi/router_test.go`, `api/cmd/server/main.go`, `api/docker-compose.yml`

**Interfaces:**
- Produces `ContainerService` interface:
```go
type ContainerService interface {
    ListTemplates(ctx context.Context) ([]container.Template, error)
    List(ctx context.Context, userID uuid.UUID) ([]container.Deployment, error)
    Get(ctx context.Context, userID, id uuid.UUID) (container.Deployment, error)
    Create(ctx context.Context, userID uuid.UUID, in container.CreateInput) (container.Deployment, error)
    Start(ctx context.Context, userID, id uuid.UUID) (container.Deployment, error)
    Stop(ctx context.Context, userID, id uuid.UUID) (container.Deployment, error)
    Restart(ctx context.Context, userID, id uuid.UUID) (container.Deployment, error)
    Delete(ctx context.Context, userID, id uuid.UUID) error
}
```
- Produces `handlers.NewContainer(svc ContainerService, publicHost string) *Container` with methods `ListTemplates`, `List`, `Get`, `Create`, `Start`, `Stop`, `Restart`, `Delete`.
- Router `Deps` gains `Container *handlers.Container`.
- Audit actions already produced by service; handler tests verify response shapes/codes.

- [x] **Step 1: Write failing handler tests**

In `container_test.go` (package `handlers_test`) reuse `fakeAuth`, `fixedUser`, `authedRequest`, `decodeBody`. Add fake container service recording inputs and returning fixtures. Build mux with `middleware.RequireAuth(fakeAuth{}, "sumoslop_session")` for all routes.

Tests:
- `TestContainerTemplatesEnvelope`: `GET /api/v1/container-templates` returns success envelope with array fields `id`, `display_name`, `description`, `image`, `container_port`, `default_cpu_millis`, `default_memory_mb`, `is_active`.
- `TestContainerListShapeAndAccessURL`: deployment with port/host port has `access_url: "http://localhost:18080"`; deployment with nil host port has `access_url: null`; empty list returns `[]`.
- `TestContainerCreatePassesBodyAndValidation`: POST body `{"name":"web-saya","template_id":"nginx","cpu_millis":500,"memory_mb":256}` passes input and returns `201` deployment; validation error returns `422` with field messages; malformed JSON returns `400`; oversized body returns `400`.
- `TestContainerErrorMapping`: table checks:
  - `ErrNameTaken` -> `409`, `errors.code=name_taken`.
  - `ErrLimitReached` -> `409`, `errors.code=container_limit_reached`.
  - `ErrContainerUnavailable` -> `409`, `errors.code=container_unavailable`.
  - `ErrRuntimeUnavailable` -> `503`, `errors.code=runtime_unavailable`.
  - `ErrRuntimeError` -> `502`, `errors.code=runtime_error`.
  - `ErrNotFound` -> `404`.
- `TestContainerLifecycleRoutes`: invalid UUID path returns `404`; start/stop/restart call service and return `200` with deployment; delete returns `200` `{"id":"...","deleted":true}`.
- `TestContainerRoutesRequireSession`: each of the 8 routes without cookie returns `401`.

- [x] **Step 2: Run tests to verify failure**

Run: `cd api && go test ./internal/httpapi/handlers -run TestContainer -v`
Expected: FAIL compile.

- [x] **Step 3: Implement handler**

`container.go`:
- `decodeCreateInput` with `http.MaxBytesReader(w,r.Body,1<<20)`, JSON decode into struct `{Name string; TemplateID string; CPUMillis *int; MemoryMB *int}`, ensure trailing decode is `io.EOF`; errors -> `httpx.BadRequest("body tidak valid")`.
- `requestID` parse chi `id` param; invalid -> `httpx.NotFound()`.
- JSON maps:
  - Template: `id, display_name, description, image, container_port, default_cpu_millis, default_memory_mb, is_active`.
  - Deployment: `id, name, template_id, template_display_name, image, status, failure_code, cpu_millis, memory_mb, container_port, host_port, access_url, created_at, updated_at, started_at, stopped_at`.
- Error mapping:
  - `*container.ValidationError` -> `httpx.Fail(w, 422, "data tidak valid", fields)`.
  - `ErrNameTaken` -> `409`, message `nama container sudah dipakai`, errors `{"code":"name_taken"}`.
  - `ErrLimitReached` -> `409`, message `batas jumlah container tercapai`, errors `{"code":"container_limit_reached"}`.
  - `ErrContainerUnavailable` -> `409`, message `container tidak tersedia di runtime`, errors `{"code":"container_unavailable"}`.
  - `ErrRuntimeUnavailable` -> `503`, message `runtime container tidak tersedia`, errors `{"code":"runtime_unavailable"}`.
  - `ErrRuntimeError` -> `502`, message `operasi container gagal di runtime`, errors `{"code":"runtime_error"}`.
  - `ErrNotFound` -> `httpx.WriteError(w, httpx.NotFound())`.
  - default -> `httpx.WriteError(w, err)` (500).
- Success: templates list and deployments list use `httpx.OK` with array (not paginated; no `total`); create `httpx.Created`; lifecycle `httpx.OK`; delete `httpx.OK(map[string]any{"id": id.String(), "deleted": true})`.

- [x] **Step 4: Add router routes and main wiring**

`router.go`:
- Add `Container *handlers.Container` to `Deps`.
- Inside authenticated group (after AI routes), wire when `deps.Container != nil`:
  - `GET /container-templates`
  - `GET /containers`
  - `POST /containers`
  - `GET /containers/{id}`
  - `POST /containers/{id}/start`
  - `POST /containers/{id}/stop`
  - `POST /containers/{id}/restart`
  - `DELETE /containers/{id}`

`main.go`:
```go
runtime, err := container.NewDockerRuntime(cfg.ContainerBindHost)
var containerRuntime container.Runtime
if err != nil {
    slog.Warn("container runtime unavailable", "err", err)
    containerRuntime = container.UnavailableRuntime{}
} else {
    containerRuntime = runtime
}
containerSvc := container.NewService(pool, containerRuntime, cfg.ContainerMaxPerUser)
```
Pass `Container: handlers.NewContainer(containerSvc, cfg.ContainerPublicHost)` in `httpapi.Deps`. Startup must not `os.Exit` because of Docker.

Add router test in `router_test.go`: fake session reader returning `fixedUser`-style admin, fake container service returning templates; assert `/api/v1/container-templates` is `401` without cookie and `200` with cookie, and `/api/v1/containers` is mounted.

`api/docker-compose.yml` `api` service:
- Add `volumes: ["/var/run/docker.sock:/var/run/docker.sock"]`.
- Add `group_add: ["${DOCKER_GID:-999}"]`.
- Add env `CONTAINER_BIND_HOST: 127.0.0.1`, `CONTAINER_PUBLIC_HOST: localhost`, `CONTAINER_MAX_PER_USER: 3`.

- [x] **Step 5: Run tests and commit**

Run: `cd api && go test ./internal/httpapi/... -v`
Expected: PASS.
Commit: `feat(containers): expose console API and wire runtime`

---

### Task 7: Frontend API layer

**Files:**
- Create: `web/src/features/containers/api/types.ts`, `service.ts`, `queries.ts`, `service.test.ts`, `queries.test.ts`

**Interfaces:**
- Types: `ContainerTemplate`, `ContainerStatus = 'creating'|'running'|'stopped'|'failed'`, `ContainerDeployment`, `ContainerCreateInput { name; template_id; cpu_millis?; memory_mb? }`, `ContainerDeleteResult { id; deleted }`.
- Methods:
  - `containerService.getTemplates(): Promise<ContainerTemplate[]>`
  - `getDeployments(): Promise<ContainerDeployment[]>`
  - `getDeployment(id): Promise<ContainerDeployment>`
  - `createDeployment(input): Promise<ContainerDeployment>`
  - `startDeployment(id)`, `stopDeployment(id)`, `restartDeployment(id)`: `Promise<ContainerDeployment>`
  - `deleteDeployment(id): Promise<ContainerDeleteResult>`
- Query options:
  - `containerQueries.templates()` -> key `['container-templates']`
  - `containerQueries.deployments()` -> key `['containers']`, `refetchInterval: 5000`
  - `containerQueries.deployment(id)` -> key `['containers', id]`, `enabled: Boolean(id)`, `refetchInterval: 5000`
- Mutation options `containerMutations.create/start/stop/restart/delete` invalidating `['containers']` (and `['containers', id]` for detail mutations). Create invalidates list; delete invalidates list and detail.

- [x] **Step 1: Write failing service and query tests**

`service.test.ts`: mock global fetch with envelope responses; assert `credentials: 'include'` and methods/paths/body:
- GET `/container-templates`, GET `/containers`, GET `/containers/:id`.
- POST `/containers` JSON body; POST `/containers/:id/start|stop|restart`; DELETE `/containers/:id`.
- Returns `envelope.data` and delete result.

`queries.test.ts`:
- Keys/refetchInterval/enabled as above.
- Mutations call service with variables and invalidate expected keys through a `QueryClient` / `MutationObserver` or by invoking mutation `onSuccess` with a mock context; follow existing `web/src/features/ai/api/queries.test.ts` pattern.

- [x] **Step 2: Run tests to verify failure**

Run: `cd web && bun run test src/features/containers`
Expected: FAIL because files do not exist.

- [x] **Step 3: Implement types, service, and queries**

Implement wire types with snake_case fields exactly matching handler response. Use `apiClient` from `@/lib/api-client`. Use `mutationOptions`/`queryOptions` and invalidate helper; no optimistic updates.

- [x] **Step 4: Run tests and commit**

Run: `cd web && bun run test src/features/containers`
Expected: PASS.
Commit: `feat(web): add container deployment API layer`

---

### Task 8: Status badge, deployment actions, and deployment table

**Files:**
- Create: `web/src/features/containers/components/container-status-badge.tsx`, `deployment-actions.tsx`, `deployment-table.tsx` and corresponding `.test.tsx` files

**Interfaces:**
- Produces `ContainerStatusBadge({ status, failureCode? })` with labels `Membuat`, `Berjalan`, `Berhenti`, `Gagal` and Indonesian failure labels from spec.
- Produces `DeploymentActions` props `{ deployment, pendingAction?: 'start'|'stop'|'restart'|'delete'|null, onStart, onStop, onRestart, onDelete }`.
- Produces `DeploymentTable` props `{ items, isLoading?, isError?, pending?: { id: string; action: 'start'|'stop'|'restart'|'delete' } | null, onStart(id), onStop(id), onRestart(id), onDelete(id) }`.

- [x] **Step 1: Write failing component tests**

`container-status-badge.test.tsx`: each status renders its Indonesian label; failure label renders for `context` examples like `runtime_unavailable` -> `Runtime tidak tersedia`, `container_exited` -> `Container berhenti`.

`deployment-table.test.tsx`:
- Renders name link to `/dashboard/containers/c1`, template/display image, status, resource `250 mCPU / 128 MB`, and access URL anchor when present; renders `-` / no link when `access_url` null.
- Running row shows Hentikan/Restart/Hapus; stopped row shows Mulai/Restart/Hapus; failed row shows Mulai/Hapus; creating row shows no lifecycle buttons. Buttons have accessible names including deployment name.
- Delete opens AlertDialog; cancel does not call `onDelete`; confirm calls `onDelete(id)`.
- Action buttons call callbacks; pending row disables actions.
- Loading shows skeleton without data; error shows `Gagal memuat container`; empty shows `Belum ada container`.

- [x] **Step 2: Run tests to verify failure**

Run: `cd web && bun run test src/features/containers/components`
Expected: FAIL compile.

- [x] **Step 3: Implement components**

Use existing `Badge`, `Button`, `Skeleton`, `Table`, `AlertDialog`, `Icons`, and `Link` from `react-router`. Keep table compact with horizontal overflow. `DeploymentActions` owns delete confirmation state and resets on close. Use `aria-label` with deployment name for row actions so tests and screen readers distinguish rows.

- [x] **Step 4: Run tests and commit**

Run: `cd web && bun run test src/features/containers/components`
Expected: PASS.
Commit: `feat(web): add deployment status and lifecycle table`

---

### Task 9: Template grid and create deployment form

**Files:**
- Create: `web/src/features/containers/components/template-grid.tsx`, `create-deployment-form.tsx` and `.test.tsx` files

**Interfaces:**
- Produces `TemplateGrid` props `{ templates, isLoading?, isError? }`.
- Produces `CreateDeploymentForm` props:
```ts
{
  templates: ContainerTemplate[];
  defaultTemplateId?: string | null;
  onSubmit: (input: ContainerCreateInput) => void;
  isPending?: boolean;
  error?: string | null;
  fieldErrors?: Record<string, string>;
}
```

- [x] **Step 1: Write failing component tests**

`template-grid.test.tsx`: renders nginx, redis, worker cards with description, image text, port (`Port 80/TCP` or `Tanpa port`), default resources, and Deploy link URL `/dashboard/containers/new?template=redis`; loading skeletons; error text; empty state `Belum ada template container aktif.`

`create-deployment-form.test.tsx`:
- Preselects `defaultTemplateId` when present, otherwise first template; CPU/memory selects default to selected template values.
- Changing template resets CPU/memory to that template defaults.
- Submitting `web-saya` sends `{ name: 'web-saya', template_id: 'nginx', cpu_millis: 250, memory_mb: 128 }`.
- Selecting CPU 500 and memory 256 sends those values.
- Invalid name shows local error `Nama 3-40 karakter` and does not call `onSubmit`.
- Server `error` alert renders; `fieldErrors.name` and `fieldErrors.template_id` render next to fields.
- Pending disables submit; empty templates disables submit and shows empty helper.

- [x] **Step 2: Run tests to verify failure**

Run: `cd web && bun run test src/features/containers/components`
Expected: FAIL compile.

- [x] **Step 3: Implement grid and form**

Use `Card` components for template cards and `Select` primitives for template/CPU/memory. CPU options `250, 500, 1000, 2000`; memory options `128, 256, 512, 1024, 2048`; include the selected template's defaults if they fall outside the preset list (defensive). Use `LoadingButton` and `Alert`/`AlertDescription`. All labels and errors Indonesian.

- [x] **Step 4: Run tests and commit**

Run: `cd web && bun run test src/features/containers/components`
Expected: PASS.
Commit: `feat(web): add container template grid and deploy form`

---

### Task 10: Deployments, new, templates pages, routes, and navigation

**Files:**
- Create: `web/src/routes/pages/containers/deployments.tsx`, `new.tsx`, `templates.tsx` and `.test.tsx` files
- Modify: `web/src/components/icons.tsx`, `web/src/config/nav-config.ts`, `web/src/routes/router.tsx`, `web/src/routes/routes.test.tsx`, `web/src/hooks/use-nav.test.tsx`

**Interfaces:**
- Nav group label `Container` with items:
  - `Deployments` -> `/dashboard/containers` (icon `'box'`)
  - `Templates` -> `/dashboard/containers/templates` (icon `'box'`)
- Routes (lazy): `/dashboard/containers` (`DeploymentsPage`), `/dashboard/containers/new` (`ContainerNewPage`), `/dashboard/containers/templates` (`ContainerTemplatesPage`). Detail route is added in Task 11.

- [x] **Step 1: Write failing page/nav/route tests**

Page tests (mock fetch, QueryClient retry false, MemoryRouter):
- `deployments.test.tsx`: fetch returns two deployments; heading `Container` and rows render; clicking Mulai on stopped row sends `POST /containers/:id/start`; clicking delete confirm sends `DELETE`; errors show toast/error state. Header has link to `/dashboard/containers/new`.
- `new.test.tsx`: render with `?template=redis` and route table including a placeholder detail route; form prefilled redis; submit sends POST body and navigates to `/dashboard/containers/:id` placeholder; server 422 field error appears.
- `templates.test.tsx`: fetch returns templates; heading `Template Container`; Deploy link points to new page with template query.
- `use-nav.test.tsx`: regular user sees Container group with the two items/URLs; existing groups remain.
- `routes.test.tsx`: add `/dashboard/containers`, `/dashboard/containers/new`, `/dashboard/containers/templates` to ROUTES and PORTED_CONTENT headings `Container`, `Deploy Container`, `Template Container`.

- [x] **Step 2: Run tests to verify failure**

Run: `cd web && bun run test src/routes/pages/containers src/hooks/use-nav.test.tsx src/routes/routes.test.tsx`
Expected: FAIL compile.

- [x] **Step 3: Add icon and navigation**

Add `box: IconBox` to `Icons` in `icons.tsx` (IconBox is already imported). Insert `Container` group in `nav-config.ts` before `Elements` or after `AI Marketplace`; no access restriction.

- [x] **Step 4: Implement three pages**

- `DeploymentsPage`: `useQuery(containerQueries.deployments())`; mutations for start/stop/restart/delete with toast success/error (`ApiError.message` fallback Indonesian); compute pending `{id, action}` from mutation variables; `PageContainer` title `Container`, description `Kelola container dari template aktif. Status diperbarui otomatis setiap 5 detik.`, header action Button/Link `Deploy container` with `<Icons.add />`; render `DeploymentTable`.
- `ContainerNewPage`: read `useSearchParams().get('template')`; templates query; create mutation; onSuccess toast `Container berhasil dibuat`, navigate `/dashboard/containers/${created.id}`; onError toast; render `PageContainer` title `Deploy Container` and `CreateDeploymentForm` with templates, `defaultTemplateId`, pending/error/fieldErrors from `ApiError`.
- `ContainerTemplatesPage`: templates query; `PageContainer` title `Template Container`, description `Pilih template yang akan dijalankan sebagai container.`; `TemplateGrid`.

- [x] **Step 5: Add lazy routes and tests**

In `router.tsx` add the three lazy routes adjacent to AI routes. Add ROUTES/PORTED_CONTENT entries in `routes.test.tsx`. Note pages will fetch and fail in route smoke tests; headings must still render on error state.

- [x] **Step 6: Run tests and commit**

Run: `cd web && bun run test src/routes/pages/containers src/hooks/use-nav.test.tsx src/routes/routes.test.tsx`
Expected: PASS.
Commit: `feat(web): add container pages, routes, and navigation`

---

### Task 11: Deployment detail component, page, and route

**Files:**
- Create: `web/src/features/containers/components/deployment-detail.tsx`, `.test.tsx`
- Create: `web/src/routes/pages/containers/detail.tsx`, `detail.test.tsx`
- Modify: `web/src/routes/router.tsx`, `web/src/routes/routes.test.tsx`

**Interfaces:**
- Produces `DeploymentDetail` props `{ deployment, pendingAction?, onStart, onStop, onRestart, onDelete }`.
- Route `/dashboard/containers/:id` lazy `ContainerDetailPage`.

- [x] **Step 1: Write failing tests**

`deployment-detail.test.tsx`:
- Renders name, template/image, status badge, `250 mCPU / 128 MB`, host port/access URL as external link when present, null access text when absent, formatted timestamps, and failure label for failed status.
- Lifecycle action callbacks fire; delete uses AlertDialog.

`detail.test.tsx`:
- Mock fetch for GET `/containers/c1`; page renders detail and a back link to `/dashboard/containers`.
- Clicking Hentikan sends POST `/containers/c1/stop` and refetches updated deployment status.
- Clicking Hapus confirm sends DELETE `/containers/c1` and navigates to list route placeholder.
- 404 query error shows `Container tidak ditemukan` / error state and back link.

`routes.test.tsx`: add `/dashboard/containers/c1` to ROUTES; add PORTED_CONTENT heading `Detail Container`.

- [x] **Step 2: Run tests to verify failure**

Run: `cd web && bun run test src/features/containers/components/deployment-detail.test.tsx src/routes/pages/containers/detail.test.tsx src/routes/routes.test.tsx`
Expected: FAIL compile.

- [x] **Step 3: Implement detail component**

Use `Card`, `CardHeader`, `CardContent`, `Separator`, `Button`/`Link`, `ContainerStatusBadge`, `DeploymentActions`, `formatDateTime`. Show sections: status/failure, template/image, resource/port/access URL, timestamps (`Dibuat`, `Diperbarui`, `Mulai`, `Berhenti` with `-` when nil). Access URL link uses `target='_blank' rel='noreferrer'`.

- [x] **Step 4: Implement detail page and route**

`ContainerDetailPage`: `const { id } = useParams()`; `useQuery(containerQueries.deployment(id ?? ''))`; mutations with toast; delete onSuccess navigates `/dashboard/containers`; lifecycle mutations return updated data and rely on query invalidation. `PageContainer` with header action/back link `Kembali` to `/dashboard/containers`; title `Detail Container` (or deployment name when loaded) still exposes heading `Detail Container` for route test (e.g., page title fixed `Detail Container`, deployment name inside card). Show skeleton while loading, error message `Container tidak ditemukan` if error, detail card when data. Wire route before `*`.

- [x] **Step 5: Run tests and commit**

Run: `cd web && bun run test src/features/containers src/routes/pages/containers src/routes/routes.test.tsx`
Expected: PASS.
Commit: `feat(web): add container deployment detail page`

---

### Task 12: Documentation, OpenAPI, deploy notes, and end-to-end verification

**Files:**
- Modify: `api/openapi.yaml`, `docs/api.md`, `docs/deploy.md`, `docs/sumopod-features.md`, `README.md`, `render.yaml`

**Interfaces:**
- Documents all container endpoints, schemas, env vars, socket setup, and `503` behavior on Render.

- [x] **Step 1: Update OpenAPI and docs**

`api/openapi.yaml`:
- Add tag `containers` (`Container Deployment`).
- Add paths:
  - `GET /api/v1/container-templates`
  - `GET /api/v1/containers`
  - `POST /api/v1/containers`
  - `GET /api/v1/containers/{id}`
  - `POST /api/v1/containers/{id}/start`
  - `POST /api/v1/containers/{id}/stop`
  - `POST /api/v1/containers/{id}/restart`
  - `DELETE /api/v1/containers/{id}`
- Add schemas `ContainerTemplate`, `ContainerDeployment`, `ContainerCreateRequest`, `ContainerDeleteResponse` with exact snake_case fields, nullable fields (`container_port`, `host_port`, `failure_code`, `access_url`, `started_at`, `stopped_at`), and error response codes `401/404/409/422/502/503`.

`docs/api.md`: add Container Deployment section with env config, template/resource rules, status/failure codes, curl flow (register/login cookie jar -> list templates -> create -> list/get -> start/stop/restart -> delete), socket/DOCKER_HOST note, and Render `503` note.

`docs/deploy.md`: explain Docker daemon requirement; Compose mounts `/var/run/docker.sock` and uses `group_add: ["${DOCKER_GID:-999}"]`; how to read host socket GID `stat -c '%g' /var/run/docker.sock` and set `DOCKER_GID`; Render free has no Docker daemon so container endpoints return `503 runtime_unavailable` while the rest of the API works; real container deploy requires a host/VPS with Docker.

`docs/sumopod-features.md` and `README.md`: mark P1 Container Deployment implemented with actual features and note Render limitation. `render.yaml`: keep deployment without Docker socket; add a brief comment that page endpoints require Docker daemon and return `503` on Render free.

- [x] **Step 2: Run full backend checks**

Run:
```bash
cd api
gofmt -l .
go test ./...
go vet ./...
go test -tags=integration ./...
```
Expected: no gofmt output; unit, integration, vet all PASS.
Note: integration `storetest.Reset` truncates `ai_models` and `container_templates` in the local dev DB. Before manual smoke on that DB, either recreate a fresh volume (`docker compose down -v`) or reseed both catalogs from migration seed SQL.

- [x] **Step 3: Run full frontend checks**

Run:
```bash
cd web
bun run test
bun run typecheck
bun run build
```
Expected: all tests pass, typecheck clean, build succeeds.

- [x] **Step 4: Real Docker smoke test**

Run on a machine with Docker daemon:
```bash
cd api
export DOCKER_GID=$(stat -c '%g' /var/run/docker.sock)
docker compose up -d postgres valkey --wait
# Run migrations with existing local flow, then start API with socket mounted:
docker compose up -d --build api
```
Manual/curl smoke:
1. Register/login a user and keep cookie jar.
2. `GET /api/v1/container-templates` returns nginx/redis/worker.
3. `POST /api/v1/containers` `{"name":"web-saya","template_id":"nginx","cpu_millis":500,"memory_mb":256}` returns `201` `running` with `host_port` and `access_url`.
4. Open `access_url` (e.g. `http://localhost:<host_port>`) and confirm default Nginx page responds.
5. `POST /api/v1/containers/{id}/stop` -> `stopped`; `start` -> `running`; `restart` -> `running`; `GET`/list reflect status and polling updates.
6. Register a second user and confirm `GET /api/v1/containers/{id}` and actions return `404`.
7. `DELETE /api/v1/containers/{id}` returns `{"id":"...","deleted":true}`; `docker ps -a --filter label=sumoslop.managed=true` shows no leftover container.
8. Verify invalid name/resources return `422`, duplicate name/quota return `409`, and stopping the Docker daemon makes container endpoints return `503 runtime_unavailable` (other API routes still work).

Optional adapter real-daemon test:
```bash
cd api && DOCKER_TEST=1 go test -tags=docker ./internal/container -run TestDockerRuntimeRealDaemon -v
```

- [x] **Step 5: Commit docs and mark plan complete**

Update this plan's checkboxes to `[x]` and add a short verification note with exact commands/results (and note if real Docker smoke was blocked locally).
Commit: `docs(containers): document runtime, API, and deploy setup`

## Verification note

Executed 2026-12-19 on local Linux with Docker daemon reachable at `/var/run/docker.sock`.

- Backend: `gofmt -l .` no output; `go test ./...`, `go vet ./...`, and
  `go test -tags=integration ./...` all PASS.
- Frontend: `bun run test` 47 files / 233 tests passed; `bun run typecheck` clean;
  `bun run build` succeeded.
- Real Docker smoke (API on `:18080`, real daemon): templates returned nginx, redis,
  worker; creating `web-saya` (nginx, 500 mCPU / 256 MB) returned `201` with `running`,
  `host_port`, and `access_url` whose default Nginx page returned HTTP 200. Stop, get,
  start, restart reflected expected status and timestamps. Worker deployment had no
  port and `access_url: null`. Invalid input returned `422`; duplicate name returned
  `409 name_taken`; fourth deployment for one user returned `409 container_limit_reached`.
  Second user received `404` on get/stop/start/restart/delete. Delete removed all rows
  and `docker ps -a --filter label=sumoslop.managed=true` showed zero containers.
- Runtime-unavailable smoke (API with `DOCKER_HOST=unix:///tmp/opencode/nonexistent.sock`):
  create returned `503 runtime_unavailable`; templates, session, wallet, and empty list
  remained `200`. This surfaced that Docker v28 wraps connection failures in
  `client.errConnectionFailed`; `normalizeRuntimeError` was fixed to classify
  `client.IsErrConnectionFailed` as `ErrRuntimeUnavailable`, with a unit test.
- Optional `DOCKER_TEST=1 go test -tags=docker ./internal/container -run TestDockerRuntimeRealDaemon -v`
  passed.
- Integration tests truncate `ai_models` and `container_templates` in the local dev DB;
  both catalogs were reseeded from migration seed SQL before the manual smoke.

### Post-review hardening

A fresh-context final review found and the implementation fixed:

- Create now holds the per-deployment advisory lock across runtime work and finalize,
  re-checks the row inside the lock, persists `container_id` immediately after runtime
  create, and checks `RowsAffected` on finalize so a racing delete cannot leave an
  untracked running container or bypass quota.
- `Start`/`Stop` verify runtime state with `Inspect` before trusting stored
  `running`/`stopped` status for idempotent returns.
- Docker context deadline/cancel errors map to `runtime_error`, not
  `runtime_unavailable`.
- Lifecycle operations reuse the lock connection for reads/transactions instead of
  acquiring a second pooled connection, avoiding pool starvation under concurrency.
- Regression tests cover create/delete serialization, early `container_id`
  persistence, stale status reconciliation, and context error mapping.

Re-ran backend unit/integration/vet, frontend test/typecheck/build, real Docker smoke,
and `503 runtime_unavailable` smoke after these fixes; all passed.
