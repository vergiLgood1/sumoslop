# Sumoslop — P1 Container Deployment (Docker Engine)

Tanggal: 2026-12-19
Status: draft (menunggu review dan persetujuan)

## 1. Intent

Menutup P1 Container Deployment di brief: katalog template container, create
deployment, start/stop/restart/delete, status monitoring, dan resource configuration.
Container dijalankan sungguhan lewat Docker Engine di host yang menjalankan API.
Console memakai session cookie dan envelope yang sama dengan fitur lain.

Keputusan pendekatan yang sudah disetujui: **Docker Engine API lewat Go SDK dengan
Unix socket** (`/var/run/docker.sock` atau `DOCKER_HOST`). Tidak memakai subprocess
`docker` CLI, dan tidak menjadikan daemon remote sebagai syarat.

## 2. Scope

**Masuk:**

- Katalog template dari database, di-seed migration. Image allowlist saja.
- Deployment milik user: create, list, detail, start, stop, restart, delete.
- Resource configuration: CPU (mCPU) dan memori (MB) per deployment dalam batas aman.
- Port publish ke host untuk template yang punya port; URL akses ditampilkan.
- Status monitoring: sinkronisasi status dari Docker saat list/detail, polling console.
- Audit event untuk create/start/stop/restart/delete.
- Batas jumlah deployment per user, validasi ownership, cleanup runtime saat gagal.
- Empat halaman console: Deployments, Create, Templates, Detail.
- OpenAPI, docs, `.env.example`, Docker Compose, test backend/frontend, smoke nyata.

**Keluar:**

- Image/command/env/volume/port bebas dari user. User hanya memilih template aktif dan
  resource CPU/memori. Tidak ada CRUD template admin di P1.
- Exec/terminal, live logs streaming, exec healthcheck, custom domain, volume
  persisten, autoscaling, cluster/multi-host, image registry privat.
- Billing/pemotongan wallet untuk container. Brief P1 tidak meminta harga container;
  wallet tetap dipakai untuk AI dan top-up. Billing container bisa ditambah nanti.
- Remote Docker daemon via TLS sebagai fitur resmi. SDK tetap menghormati `DOCKER_HOST`
  bila di-set, tetapi setup TLS/daemon remote di luar scope.
- Resource monitoring P2 (grafik CPU/memori/network time series).
- Deploy container nyata di Render free. Render tidak menyediakan Docker daemon; API
  tetap hidup, endpoint container mengembalikan `503 runtime_unavailable`.

## 3. Pendekatan

**1. Docker Engine API via Go SDK + Unix socket (dipilih).**
API memakai `github.com/docker/docker/client` untuk pull/create/start/stop/restart/
remove/inspect. Akses lewat socket yang di-mount ke container API (atau socket lokal
saat API jalan langsung). Kelebihan: lifecycle lengkap, label kepemilikan, limit
resource, inspect port/status, dan mudah dites dengan interface runtime. Kekurangan:
socket setara akses root di host; dimitigasi dengan allowlist template dan pembatasan
ketat. Cocok untuk demo lokal/VPS yang punya daemon Docker.

**2. Subprocess `docker` CLI.**
Butuh akses socket yang sama, tetapi parsing output rapuh, error handling dan test
lebih susah, serta bergantung binary `docker` di image API. Tidak dipilih.

**3. Remote Docker daemon via TCP/TLS.**
Konfigurasi paling berat (sertifikat, keamanan daemon). Tidak dipilih sebagai syarat,
tetapi SDK tetap bisa memakai `DOCKER_HOST` untuk kebutuhan remote nanti.

## 4. Arsitektur

```text
Console (cookie) -> /api/v1/containers* -> handlers.Container -> container.Service
                                                                    |
                                    PostgreSQL (templates, containers) + audit
                                                                    |
                                                   container.Runtime interface
                                                                    |
                                              Docker adapter (Go SDK) -> Docker Engine
                                                                    |
                                             container nyata: nginx / redis / worker
```

Modul baru `api/internal/container` berisi domain, store, service, validation, runtime
interface, adapter Docker, dan reconciler lazy. Transport di
`api/internal/httpapi/handlers/container.go`; wiring di `cmd/server/main.go` dan
`internal/httpapi/router.go`.

## 5. Data model

Migrasi `000005_container_deployment.up.sql` / `.down.sql`.

### 5.1 `container_templates`

| Kolom | Tipe | Aturan |
| --- | --- | --- |
| `id` | `text` | PK, slug publik. |
| `display_name` | `text` | Not null. |
| `description` | `text` | Not null, default `''`. |
| `image` | `text` | Not null. Image Docker allowlisted. |
| `container_port` | `integer` | Nullable, `> 0`. Port TCP yang di-publish. Null berarti tanpa port. |
| `command` | `jsonb` | Not null, default `'[]'`. Array string command container; kosong berarti default image. |
| `default_cpu_millis` | `integer` | Not null, `>= 250`. |
| `default_memory_mb` | `integer` | Not null, `>= 128`. |
| `is_active` | `boolean` | Not null, default `true`. |
| `created_at`, `updated_at` | `timestamptz` | Not null, default `now()`. |

Seed tiga template aktif (tag image di-pin agar deterministik):

| `id` | `display_name` | Image | Port | Command | Default CPU / Memori |
| --- | --- | --- | --- | --- | --- |
| `nginx` | Nginx Web Server | `nginx:1.27-alpine` | 80 | `[]` | 250 mCPU / 128 MB |
| `redis` | Redis Cache | `redis:7-alpine` | 6379 | `[]` | 250 mCPU / 128 MB |
| `worker` | Alpine Worker | `alpine:3.20` | null | `["sh","-c","while true; do sleep 3600; done"]` | 250 mCPU / 128 MB |

`nginx` dan `redis` bisa diakses lewat port hasil publish; `worker` contoh container
tanpa port.

### 5.2 `containers`

| Kolom | Tipe | Aturan |
| --- | --- | --- |
| `id` | `uuid` | PK, `gen_random_uuid()`. Juga bagian nama container runtime. |
| `user_id` | `uuid` | Not null, references `users(id) ON DELETE CASCADE`. |
| `template_id` | `text` | Not null, references `container_templates(id)`. |
| `name` | `text` | Not null, 3–40 karakter, lowercase alfanumerik dan `-`, unik per user. |
| `container_id` | `text` | Nullable, unique. ID container dari Docker Engine. |
| `status` | `text` | Not null, `IN ('creating','running','stopped','failed')`. |
| `failure_code` | `text` | Nullable. Kode aman, misal `runtime_unavailable`, `create_failed`, `start_failed`, `runtime_missing`, `container_exited`, `create_interrupted`. |
| `cpu_millis` | `integer` | Not null, 250–2000. |
| `memory_mb` | `integer` | Not null, 128–2048. |
| `container_port` | `integer` | Nullable. Salinan port template saat create. |
| `host_port` | `integer` | Nullable. Port host hasil inspect Docker. |
| `started_at`, `stopped_at` | `timestamptz` | Nullable. |
| `created_at`, `updated_at` | `timestamptz` | Not null, default `now()`. |

Index `(user_id, created_at DESC)` dan unique `(user_id, name)`. Delete menghapus row
container (hard delete); jejak operasi ada di audit log.

Batasan resource: `cpu_millis` 250–2000, `memory_mb` 128–2048. Nilai kosong saat
create memakai default template. `name` dinormalisasi? Tidak: ditolak bila tidak
sesuai pola lowercase `[a-z0-9-]{3,40}`, tidak diawali/diakhiri `-`.

## 6. Runtime dan isolasi

Interface sempit agar service mudah dites:

```go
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

`RuntimeInfo` berisi `Running bool`, `ExitCode int`, `OOMKilled bool`,
`Status string`, dan `HostPort int` (port hasil publish, 0 jika tidak ada).
Error dinormalisasi ke `ErrRuntimeUnavailable`, `ErrNotFound`, dan error operasi
umum. Raw error Docker hanya boleh masuk log internal, tidak dikirim ke client dan
tidak disimpan di DB.

**Spec container yang dibuat:**

- Nama `sumoslop-<deployment uuid>`.
- Image dan command hanya dari template database. Request client tidak bisa
  mengubah image, command, env, volume, network, atau port.
- Labels: `sumoslop.managed=true`, `sumoslop.deployment_id=<uuid>`,
  `sumoslop.user_id=<uuid>`.
- Resource: `NanoCPUs = cpu_millis * 1_000_000`;
  `Memory = memory_mb * 1024 * 1024`; `MemorySwap` sama dengan `Memory` (swap off);
  `PidsLimit = 128`.
- Security: `Privileged=false`, tanpa bind mount host, tanpa mount Docker socket,
  `SecurityOpt=["no-new-privileges"]`. Tidak ada `AutoRemove`.
- Port: jika template punya `container_port`, bind TCP ke
  `<CONTAINER_BIND_HOST>:0:<container_port>`. Docker memilih port host bebas; setelah
  start, inspect mengambil `HostPort`. Default `CONTAINER_BIND_HOST=127.0.0.1` agar
  hanya lokal. URL akses dihitung handler:
  `http://<CONTAINER_PUBLIC_HOST>:<host_port>` (default host `localhost`).
- Image dipastikan ada lebih dulu (`EnsureImage`); pull hanya bila image belum ada.
  Operasi create dibatasi timeout 2 menit; stop/restart memakai timeout stop 10 detik.
- Operasi lifecycle create/start/stop/restart memakai context `WithoutCancel` dengan
  timeout agar hasil Docker tetap tercatat di DB walau client memutus koneksi.

Docker daemon adalah trust boundary: API yang memegang socket punya akses kuat ke host.
Karena itu hanya template allowlist yang bisa dijalankan, tidak ada input bebas image
atau host mount. Deployment nyata diarahkan ke host/VPS khusus, bukan Render free.

## 7. Lifecycle, quota, dan status

Status DB: `creating`, `running`, `stopped`, `failed`.

**Create (sinkron):**
1. Validasi input dan template aktif; ambil default CPU/memori.
2. Dalam transaksi singkat: cek batas jumlah deployment user (semua row dihitung;
   default `CONTAINER_MAX_PER_USER=3`) dan unique name, lalu insert row `creating`.
3. Panggil runtime: `EnsureImage`, `Create`, `Start`, `Inspect` untuk host port.
4. Sukses: update row `running`, `container_id`, `host_port`, `started_at`,
   `failure_code=NULL`; tulis audit `container.created`; balas `201`.
5. Gagal: best-effort `Remove` container yang sempat dibuat, hapus row `creating`,
   balas error (`503 runtime_unavailable` atau `502 runtime_error`). Tidak ada row
   ghost saat create gagal.
6. Row `creating` yang tertinggal lebih dari 2 menit (crash) dianggap gagal dengan
   `failure_code=create_interrupted` saat dibaca; user bisa delete.

**Start/stop/restart:**
- Operasi pada deployment yang sama diserialisasi dengan row lock/advisory lock
  per deployment agar request bersamaan tidak saling menimpa.
- `start`: jika container tidak ada di runtime, tandai `failed`/`runtime_missing` dan
  balas `409 container_unavailable`. Jika sudah `running`, idempoten `200`. Selain itu
  `Start`, update `running`, `started_at`, bersihkan `stopped_at` dan `failure_code`,
  audit `container.started`.
- `stop`: jika sudah `stopped`, idempoten `200`; panggil `Stop` timeout 10 detik,
  update `stopped`, `stopped_at`, audit `container.stopped`.
- `restart`: container harus ada; panggil `Restart`, update `running`, `started_at`,
  `stopped_at=NULL`, `failure_code=NULL`, audit `container.restarted`.
- Kegagalan runtime saat aksi: update `failed` + `failure_code`, balas `502`/`503`.
  Aksi boleh dicoba lagi bila container masih ada.

**Delete:**
- `Remove` dengan `Force=true` bila container ada di runtime; jika runtime bilang
  container sudah tidak ada, tetap hapus row.
- Jika runtime tidak bisa dihubungi, balas `503 runtime_unavailable` dan row tetap ada
  (menghindari orphan container yang tidak bisa dilacak). Sukses menghapus row dan
  menulis audit `container.deleted`; balas `200 { "id": "...", "deleted": true }`.

**Status monitoring (lazy reconcile):**
- Setiap `GET /containers` dan `GET /containers/{id}` melakukan inspect container yang
  punya `container_id` dan menyimpan transisi status ke DB.
- Mapping Docker: `running`/`restarting` -> `running`; `created`/`exited`/`paused`
  dengan exit 0 atau OOM tidak aktif -> `stopped`; `OOMKilled` atau exit code non-nol
  -> `failed`/`container_exited`; inspect `not found` -> `failed`/`runtime_missing`.
- Jika runtime tidak tersedia saat read, list/detail tetap mengembalikan status
  tersimpan terakhir (tidak gagal seluruh halaman); tidak ada mutasi status.
- Console melakukan polling list/detail tiap 5 detik selagi halaman terbuka.
- Tidak ada background reconciler di P1; read + polling sudah memenuhi status
  monitoring dan menjaga scope tetap kecil.

## 8. API

Semua endpoint memakai session cookie, envelope console, ownership user login.
Resource milik user lain -> `404`.

- `GET /api/v1/container-templates`
  - `200` data array template aktif: `id`, `display_name`, `description`, `image`,
    `container_port`, `default_cpu_millis`, `default_memory_mb`, `is_active`.
- `GET /api/v1/containers`
  - `200` data array deployment milik user, terbaru dulu, sudah direkonsiliasi.
  - Item: `id`, `name`, `template_id`, `template_display_name`, `image`, `status`,
    `failure_code`, `cpu_millis`, `memory_mb`, `container_port`, `host_port`,
    `access_url`, `created_at`, `updated_at`, `started_at`, `stopped_at`.
- `POST /api/v1/containers`
  - Body: `{ "name": "web-saya", "template_id": "nginx", "cpu_millis": 500, "memory_mb": 256 }`
    (`cpu_millis`/`memory_mb` opsional).
  - `201` data deployment.
  - `422` validasi field (`name`, `template_id`, `cpu_millis`, `memory_mb`).
  - `409` nama sudah dipakai atau `container_limit_reached`.
  - `502` `runtime_error`, `503` `runtime_unavailable`.
- `GET /api/v1/containers/{id}` -> `200` data deployment; `404` bukan milik user.
- `POST /api/v1/containers/{id}/start` -> `200` data deployment; `409` bila
  container tidak tersedia di runtime; `502`/`503` runtime error.
- `POST /api/v1/containers/{id}/stop` -> `200` data deployment; idempoten.
- `POST /api/v1/containers/{id}/restart` -> `200` data deployment; `409` bila
  container tidak tersedia.
- `DELETE /api/v1/containers/{id}` -> `200` `{ "id": "...", "deleted": true }`;
  `503` runtime tidak tersedia.
- `access_url`: null bila template tanpa port atau `host_port` belum diketahui;
  selain itu `http://<CONTAINER_PUBLIC_HOST>:<host_port>`.

Audit events: `container.created`, `container.started`, `container.stopped`,
`container.restarted`, `container.deleted`, dengan `ref_type="container"` dan
`ref_id` UUID deployment. Tidak mencatat detail yang sensitif.

## 9. Configuration

| Variable | Default | Catatan |
| --- | --- | --- |
| `DOCKER_HOST` | `unix:///var/run/docker.sock` | Dihormati SDK Docker. Boleh `tcp://...` untuk daemon remote. |
| `CONTAINER_BIND_HOST` | `127.0.0.1` | Host IP untuk publish port container. |
| `CONTAINER_PUBLIC_HOST` | `localhost` | Host yang ditampilkan di `access_url`. |
| `CONTAINER_MAX_PER_USER` | `3` | Batas jumlah deployment per user; harus `>= 1`. |

Startup tidak gagal bila Docker socket belum ada; error runtime baru muncul saat
endpoint container dipanggil (`503`). Ini menjaga API tetap hidup di Render free.

Docker Compose lokal:
- Service `api` mount `/var/run/docker.sock:/var/run/docker.sock`.
- Image API berjalan sebagai user `app` (UID 10001). Compose menambahkan
  `group_add: ["${DOCKER_GID:-999}"]` agar proses bisa membuka socket; docs menjelaskan
  cara membaca GID socket host (`stat -c '%g' /var/run/docker.sock`) dan mengeset
  `DOCKER_GID` bila berbeda.
- Environment container ditambahkan ke service `api`.

## 10. Frontend

Nav group baru **Container**:
- `Deployments` -> `/dashboard/containers`
- `Templates` -> `/dashboard/containers/templates`

Route lazy:
- `/dashboard/containers` daftar deployment.
- `/dashboard/containers/new` form create (query `template` untuk prefill).
- `/dashboard/containers/templates` katalog template.
- `/dashboard/containers/:id` detail deployment.

Halaman dan komponen (copy UI Indonesia, pola yang ada):
- **Deployments**: tabel/kartu berisi nama, template/image, badge status (`Membuat`,
  `Berjalan`, `Berhenti`, `Gagal`), CPU/memori, port/URL akses, dan aksi
  Mulai/Hentikan/Restart/Hapus. Aksi destruktif memakai AlertDialog konfirmasi.
  Polling 5 detik; tombol create menuju `/dashboard/containers/new`.
- **Create**: field Nama, Template (Select dari katalog), CPU (pilihan 250/500/1000/
  2000 mCPU), Memori (128/256/512/1024/2048 MB); default mengikuti template terpilih.
  Error validasi server ditampilkan di form/toast; sukses toast dan navigasi ke detail.
- **Templates**: grid kartu template berisi nama, deskripsi, image, port, default
  resource, tombol Deploy menuju form dengan `?template=<id>`.
- **Detail**: kartu status, metadata, resource, `access_url` yang bisa diklik, dan
  aksi lifecycle yang sama. Polling 5 detik.
- Loading skeleton, empty state, dan error state konsisten dengan halaman wallet/AI.

API layer `web/src/features/containers/api/{types,service,queries}.ts` dengan query
key `['container-templates']`, `['containers']`, `['containers', id]`; mutasi
meng-invalidasi list/detail terkait.

## 11. Testing

Backend:
- Unit: validasi nama/resource/template, mapping status Docker, formatter response,
  service dengan fake runtime (create sukses/gagal/cleanup, quota, nama unik,
  start/stop/restart idempoten, ownership 404, delete runtime unavailable,
  rekonsiliasi running/exited/OOM/not found, row `creating` basi).
- Handler + router: envelope, status code, auth cookie, audit event, error mapping
  `409/422/502/503`, route terdaftar.
- Integration PostgreSQL: migrasi tabel + seed template, unique/quota, lifecycle
  dengan fake runtime, ownership lintas user. `storetest.Reset` ditambah truncate
  `containers`, `container_templates` (lalu seed ulang template untuk test).
- Adapter Docker: unit test helper mapping/spec dan test opsional bertag
  `docker`/env yang memakai daemon nyata (create/start/inspect/stop/restart/remove
  container `alpine`/`nginx`). CI normal tidak wajib punya Docker daemon untuk test
  Go; smoke nyata dilakukan manual di mesin dengan Docker.
- Manual smoke: stack lokal dengan socket host, buat deployment nginx, buka
  `access_url` sampai halaman default Nginx tampil, cek status berubah saat stop/start/
  restart, delete menghapus container dari `docker ps -a`, dan endpoint milik user lain
  `404`.

Frontend:
- Service/queries test (mapping wire, endpoint, invalidasi).
- Component/page test: render daftar + status + aksi, konfirmasi hapus, create form
  prefill template + submit error/sukses, templates grid, detail polling.
- Route smoke test dan nav test untuk grup Container.

## 12. Documentation dan deploy

- `api/openapi.yaml`: tag `containers`, path `/api/v1/container-templates` dan
  `/api/v1/containers*`, schema `ContainerTemplate`, `ContainerDeployment`,
  `ContainerCreateRequest`, error `503`.
- `docs/api.md`: config, endpoint, curl flow create/start/stop/restart/delete, aturan
  resource/allowlist, status monitoring, catatan socket.
- `docs/deploy.md`: syarat Docker daemon untuk fitur container, mount socket dan
  `DOCKER_GID` di Compose, catatan Render free tidak mendukung container nyata.
- `README.md`, `docs/sumopod-features.md`, `.env.example`, `api/docker-compose.yml`,
  `render.yaml` (tetap tanpa socket; docs jelas).
- `api/openapi.yaml` versi tetap 1.0.0 atau dinaikkan? Tetap 1.0.0 sampai rilis.

## 13. Keputusan yang diambil

- Lifecycle sinkron dalam request; create yang gagal tidak meninggalkan row.
- Status monitoring lazy saat read + polling console, tanpa background worker.
- Tidak ada billing container di P1.
- Batas resource global (bukan per-template): CPU 250–2000 mCPU, memori 128–2048 MB,
  PidsLimit 128, swap off, no-new-privileges, port bind default loopback.
- Template seed: nginx, redis, alpine worker.
- Quota default 3 deployment per user, dapat diatur lewat env.
- API tidak gagal boot tanpa Docker daemon; endpoint container mengembalikan `503`.
