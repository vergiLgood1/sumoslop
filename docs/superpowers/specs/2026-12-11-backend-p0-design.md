# Sumoslop — Backend Go P0 (Auth, User, Wallet, Payment)

Tanggal: 2026-12-11
Status: menunggu approval
Posisi: fase pertama. Frontend diport setelah endpoint P0 stabil.

## 1. Intent

Kontrak API dibangun lebih dulu supaya port frontend tidak menulis lapisan data dua kali.
P0 mencakup auth, user, wallet, dan top-up lewat payment sandbox — inti yang dipakai
halaman login, dashboard, dan billing. Container dan AI (P1) menyusul di design terpisah.

Tujuan akhir P0: aplikasi Go bisa dijalankan sendiri, diuji lewat HTTP, dan frontend
cukup menempelkan `apiClient` ke endpoint yang sudah ada.

## 2. Scope

**Masuk:** registrasi, login, logout, session cookie, profil, wallet, ledger,
top-up, webhook payment dengan verifikasi signature, idempotensi, audit log,
rate limit, migrasi DB, docker-compose, test.

**Keluar:** container deployment, AI marketplace, API key AI, usage billing, admin
dashboard penuh, analytics lanjutan. Semua P1 ke design berikutnya.

## 3. Stack

| Bagian | Pilihan | Alasan |
|---|---|---|
| HTTP | `net/http` + `chi v5` | ringan, middleware eksplisit, mudah dibaca reviewer |
| DB | PostgreSQL 18 + `pgx v5` (pgxpool) | query SQL terlihat, tidak disembunyikan ORM |
| Migrasi | `golang-migrate` | file SQL naik/turun, jelas |
| Cache | Valkey 9 (protokol Redis) + `redis/go-redis v9` | rate limit counter |
| Session | opaque token, SHA-256 disimpan di DB | bisa dicabut, tidak ada JWT yang tak bisa ditarik |
| Password | argon2id (`x/crypto/argon2`) | rekomendasi OWASP, tanpa dependensi asing |
| Validasi | `go-playground/validator v10` | tag deklaratif, pesan terstruktur |
| Log | `log/slog` (JSON) | stdlib, tidak perlu framework |
| Test | `go test` + `net/http/httptest`, integration lewat docker compose | tanpa testcontainers, ringan |

Modul Go: `sumoslop/api` (sesuaikan bila repo punya path publik).

## 4. Struktur

```
api/
├── cmd/server/main.go
├── internal/
│   ├── config/          # env -> struct, fail fast
│   ├── http/            # router, middleware, handler per modul
│   │   ├── middleware/  # auth, cors, ratelimit, recover, requestid, audit
│   │   └── httpx/       # envelope response, error mapping
│   ├── auth/            # service: register, login, session, password
│   ├── user/            # profil, admin list
│   ├── wallet/          # balance, ledger, transaksi
│   ├── payment/         # topup, provider interface, webhook
│   ├── audit/
│   └── store/           # pgx repository per agregat
├── migrations/
├── docker-compose.yml
└── Makefile
```

## 5. Skema database

```sql
CREATE TYPE user_role AS ENUM ('user', 'admin');
CREATE TYPE user_status AS ENUM ('active', 'suspended');
CREATE TYPE topup_status AS ENUM ('pending', 'paid', 'expired', 'failed');

CREATE TABLE users (
  id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  email         citext UNIQUE NOT NULL,
  name          text NOT NULL,
  password_hash text NOT NULL,
  role          user_role NOT NULL DEFAULT 'user',
  status        user_status NOT NULL DEFAULT 'active',
  image_url     text,
  created_at    timestamptz NOT NULL DEFAULT now(),
  updated_at    timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE sessions (
  id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id    uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  token_hash bytea NOT NULL UNIQUE,
  ip         inet,
  user_agent text,
  expires_at timestamptz NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE wallets (
  user_id      uuid PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
  balance      bigint NOT NULL DEFAULT 0 CHECK (balance >= 0),
  currency     char(3) NOT NULL DEFAULT 'IDR',
  updated_at   timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE ledger_entries (
  id          bigserial PRIMARY KEY,
  user_id     uuid NOT NULL REFERENCES wallets(user_id),
  amount      bigint NOT NULL,
  kind        text NOT NULL,
  ref_type    text,
  ref_id      uuid,
  created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE topups (
  id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id        uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  amount         bigint NOT NULL CHECK (amount > 0),
  status         topup_status NOT NULL DEFAULT 'pending',
  provider       text NOT NULL,
  provider_ref   text UNIQUE,
  expires_at     timestamptz NOT NULL,
  created_at     timestamptz NOT NULL DEFAULT now(),
  paid_at        timestamptz
);

CREATE TABLE payment_events (
  id           bigserial PRIMARY KEY,
  provider     text NOT NULL,
  event_id     text NOT NULL,
  payload      jsonb NOT NULL,
  received_at  timestamptz NOT NULL DEFAULT now(),
  processed_at timestamptz,
  UNIQUE (provider, event_id)
);

-- Entitas demo: mengisi halaman tabel template apa adanya.
CREATE TABLE products (
  id          bigserial PRIMARY KEY,
  photo_url   text NOT NULL DEFAULT '',
  name        text NOT NULL,
  description text NOT NULL DEFAULT '',
  category    text NOT NULL,
  price       bigint NOT NULL DEFAULT 0,
  created_at  timestamptz NOT NULL DEFAULT now(),
  updated_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE audit_logs (
  id         bigserial PRIMARY KEY,
  actor_id   uuid REFERENCES users(id),
  action     text NOT NULL,
  target     text,
  meta       jsonb,
  ip         inet,
  created_at timestamptz NOT NULL DEFAULT now()
);
```

`products` sengaja memakai `bigserial` agar `id` numerik, sama dengan tipe tabel
template. `users.id` tetap uuid; kolom `id` pada list user dimap ke uuid string di
frontend, dan tabel template diubah dari `number` ke `string`.

Uang disimpan sebagai `bigint` satuan terkecil (rupiah tanpa desimal). Ledger append-only;
`wallets.balance` adalah cache yang selalu ditulis dalam transaksi DB yang sama dengan
entri ledger. Tidak ada update saldo di luar transaksi.

## 6. Kontrak HTTP

Envelope mengikuti template supaya tabel frontend dipakai apa adanya:

```json
{ "success": true, "time": "2026-12-11T10:00:00Z", "total": 42, "data": {} }
```

```json
{ "success": false, "time": "...", "message": "email sudah terdaftar",
  "errors": { "email": "sudah dipakai" } }
```

**Konvensi penamaan:** wire selalu `snake_case` (`photo_url`, `created_at`), sama
dengan tipe tabel template dan kolom PostgreSQL. Konversi ke `camelCase` hanya terjadi
di satu tempat: mapper auth (`features/auth/api/mapper.ts`). Tidak ada mapper global.

**Bentuk list.** Endpoint list mengembalikan `data` sebagai array dan `total` sebagai
jumlah baris setelah filter:

```json
{ "success": true, "time": "...", "total": 128,
  "data": [ { "id": 1, "photo_url": "...", "name": "...", "category": "...",
              "price": 12000, "description": "...", "created_at": "...",
              "updated_at": "..." } ] }
```

Service frontend memetakan ini ke bentuk yang diharapkan tabel template
(`total_products`, `offset`, `limit`, `products`). Mapping itu satu fungsi per fitur,
bukan tanggung jawab backend.

**Session.** `GET /auth/session`, `POST /auth/login`, `POST /auth/register` mengembalikan
user yang sama bentuknya, plus plan dan permission untuk sidebar:

```json
{ "success": true, "time": "...",
  "data": {
    "user": { "id": "uuid", "email": "a@b.c", "name": "A", "role": "user",
              "status": "active", "image_url": null },
    "plan": "free",
    "permissions": [],
    "organization": { "id": "personal-uuid", "name": "Personal", "slug": "personal" }
  } }
```

P0 tidak punya tabel organisasi atau plan berbayar. `organization` adalah organisasi
personal yang diturunkan dari user (id deterministik), `plan` selalu `free`,
`permissions` kosong kecuali admin (`["admin:all"]`). Struktur ini cukup untuk filter
`nav-config` tanpa memaksa skema baru; saat organisasi nyata dibuat, bentuknya tidak
berubah.

`total` hanya untuk endpoint list. Kode status dipakai semestinya: 400, 401, 403, 404,
409, 422 (validasi), 429 (rate limit), 500.

### Endpoint

| Method | Path | Auth | Catatan |
|---|---|---|---|
| POST | `/api/v1/auth/register` | – | buat user + wallet kosong, langsung login |
| POST | `/api/v1/auth/login` | – | set cookie session |
| POST | `/api/v1/auth/logout` | user | hapus session aktif |
| GET | `/api/v1/auth/session` | – | 200 + user, atau 401 |
| GET | `/api/v1/me` | user | profil |
| PATCH | `/api/v1/me` | user | nama, image |
| POST | `/api/v1/me/password` | user | butuh password lama, cabut session lain |
| GET | `/api/v1/wallet` | user | saldo + ringkasan |
| GET | `/api/v1/wallet/transactions` | user | list ledger, filter, paginate |
| POST | `/api/v1/topups` | user | buat top-up, dapat `payment_url` |
| GET | `/api/v1/topups/:id` | owner | status top-up |
| POST | `/api/v1/webhooks/payments` | signature | idempoten |
| GET | `/api/v1/dashboard/summary` | user | kartu overview |
| GET | `/api/v1/products` | user | data demo tabel produk |
| POST | `/api/v1/products` | admin | demo |
| PATCH | `/api/v1/products/:id` | admin | demo |
| DELETE | `/api/v1/products/:id` | admin | demo |
| GET | `/api/v1/users` | admin | list user |
| PATCH | `/api/v1/users/:id` | admin | ubah `role` dan/atau `status` |
| GET | `/api/v1/products/:id` | user | detail produk demo |

Endpoint `products` dan `users` ada supaya halaman tabel template tidak perlu diubah.
Keduanya entitas demo, bukan domain inti.

## 7. Auth dan session

- Registrasi: validasi email + password minimal 8 karakter, hash argon2id dengan
  **m=19456 KiB, t=2, p=1** (profil OWASP), salt 16 byte, disimpan sebagai string PHC
  `$argon2id$v=19$m=19456,t=2,p=1$<salt>$<hash>`.
- Login: bandingkan hash constant-time, selalu jalankan hash walau email tidak ada
  (cegah timing oracle), pesan error seragam "email atau password salah".
- Session: 32 byte acak (base64url) jadi token; DB simpan `sha256(token)`. Cookie
  `sumoslop_session`, `HttpOnly`, `Secure`, `SameSite=Lax`, `Path=/`, umur 7 hari.
  Login memutar token baru (tidak ada fixation).
- Middleware auth: baca cookie → hash → lookup → cek `expires_at` → taruh user di context.
- Mutasi wajib lolos cek `Origin` terhadap allowlist env; tolak bila `Origin` asing.
- Ganti password: verifikasi password lama, update hash, hapus semua session lain.
- `users.status='suspended'` menolak login dan mematikan seluruh session user tersebut.
- Admin pertama dibuat lewat subcommand `go run ./cmd/createadmin -email ... -password ...`.
  Idempoten: bila email sudah ada, hanya memastikan `role='admin'`. Tidak ada admin seed
  di migrasi, dan tidak ada promosi lewat env.
- Rate limit: register 3/menit per IP, login 5/menit per (IP, email), top-up 10/menit
  per user, endpoint umum 120/menit per user. Counter di Redis, jendela tetap.

## 8. Wallet, top-up, payment

**Provider interface:**

```go
type Provider interface {
    CreateTopup(ctx context.Context, in CreateTopupInput) (TopupResult, error)
    ParseWebhook(r *http.Request) (Event, error)
}
```

Dua implementasi:
- `sandbox`: provider lokal, membuat `payment_url` ke halaman sandbox milik sendiri
  (`/sandbox/pay/:ref`) yang bisa menandai lunas. **Ini yang dikirim sebagai state P0.**
  Dipilih sadar karena dokumen dan credential sandbox Sumopod tidak tersedia; gap dicatat
  di `docs/api.md` dan README.
- `sumopod`: adapter tipis, diisi saat dokumen/credential sandbox tersedia. Selama
  belum ada, server menolak start bila dipilih. Domain logic, webhook, dan test tidak
  berubah saat adapter ini diaktifkan — hanya `PAYMENT_PROVIDER=sumopod` plus secret.

**Alur top-up:**
1. `POST /topups` membuat baris `pending` + `provider_ref`, kembalikan `payment_url`.
2. User menyelesaikan pembayaran di sandbox.
3. Provider mengirim webhook `POST /webhooks/payments`.
4. Handler: baca raw body, verifikasi `X-Sumoslop-Signature: t=<unix>,v1=<hmac>`,
   HMAC-SHA256 atas `t + "." + body`, toleransi 5 menit, bandingkan constant-time.
5. Idempotensi: `INSERT INTO payment_events (provider, event_id) ... ON CONFLICT DO NOTHING`.
   Bila konflik → balas 200 `{replayed:true}`, tidak menyentuh saldo.
6. Transaksi DB: lock wallet `FOR UPDATE`, cek top-up masih `pending` dan nominal cocok,
   set `paid`, tambah `wallets.balance`, tulis `ledger_entries`, tandai event diproses.
7. Balas 200 cepat; kegagalan setelah signature valid dicatat dan di-retry oleh provider.

Nominal webhook wajib sama dengan nominal top-up; selisih → tolak, status `failed`,
audit log.

## 9. Keamanan yang diuji

- Ownership: setiap akses resource memakai `user_id` dari session, bukan dari body/query.
  `GET /topups/:id` milik user lain → 404, bukan 403 (tidak bocor keberadaan).
- RBAC: endpoint admin dicek dari `users.role` di DB, bukan klaim klien.
- Webhook: signature salah → 401 tanpa efek samping; replay → 200 tanpa saldo ganda.
- Rate limit: login keenam dalam semenit → 429.
- Audit log ditulis untuk register, login gagal, ganti password, top-up, webhook, aksi admin.

## 10. Konfigurasi

```
APP_ENV=development
HTTP_ADDR=:8080
DATABASE_URL=postgres://sumoslop:sumoslop@localhost:5432/sumoslop?sslmode=disable
REDIS_URL=redis://localhost:6379/0
SESSION_COOKIE=sumoslop_session
SESSION_TTL=168h
ALLOWED_ORIGINS=http://localhost:5173
PAYMENT_PROVIDER=sandbox
PAYMENT_WEBHOOK_SECRET=dev-secret-change-me
SANDBOX_BASE_URL=http://localhost:8080/sandbox
```

`.env.example` di root, dibaca `docker-compose`; server gagal start bila variabel wajib
kosong.

## 10a. Dokumentasi API

Brief mencantumkan "REST API documentation" sebagai deliverable. P0 menghasilkan
`api/openapi.yaml` tulisan tangan yang mencakup semua endpoint §6 (parameter, body,
response envelope, kode error). Diletakkan di repo, bukan digenerate, supaya tidak ada
anotasi handler yang mengotori kode. Divalidasi di CI dengan `npx @redocly/cli lint`.
Dokumentasi alur (register → topup → webhook) ditulis di `docs/api.md`.

## 11. Docker compose

`api`, `postgres:18`, `valkey/valkey:9`. Migrasi dijalankan lewat service `migrate`
(one-shot, `depends_on` sehat). Volume untuk data. Healthcheck `GET /healthz` dan
`GET /readyz` (cek DB + Redis).

## 12. Testing

- **Unit:** hash password (verify roundtrip), signature webhook (valid, salah, kedaluwarsa),
  kalkulasi ledger, validasi input.
- **Integration (butuh DB):** register → login → session → top-up → webhook → saldo naik;
  webhook ganda → saldo tetap; top-up milik user lain → 404; rate limit login → 429.
  Dijalankan dengan `go test ./...` setelah `docker compose up -d postgres valkey`.
- **Smoke:** `httptest` untuk seluruh route, memastikan envelope konsisten.

## 13. Acceptance criteria

1. `go build ./...` dan `go vet ./...` bersih.
2. `go test ./...` lolos (unit selalu; integration bila DB tersedia).
3. Register, login, session, logout bekerja lewat curl.
4. Top-up sandbox menaikkan saldo tepat satu kali untuk satu event.
5. Webhook dengan signature salah ditolak 401 dan tidak mengubah saldo.
6. Request tanpa session ke endpoint user → 401; role user ke endpoint admin → 403.
7. Envelope response sesuai §6 di semua endpoint.
8. `docker compose up` menyalakan api + postgres + valkey + migrate tanpa langkah manual.
9. `cmd/createadmin` membuat admin idempoten; admin bisa mengubah role/status user.
10. `api/openapi.yaml` lolos lint dan memuat seluruh endpoint §6.

## 14. Risiko

- **Sandbox Sumopod belum terdokumentasi.** Mitigasi: provider interface + sandbox lokal;
  adapter asli menyusul tanpa mengubah domain logic. Risiko terbuka: bila penilai
  mensyaratkan sandbox Sumopod asli, P0 butuh credential dan dokumen dari pihak Sumopod.
- **Lock contention wallet.** Satu baris per user, trafik rendah; `FOR UPDATE` cukup.
  Bila perlu, nanti pindah ke `UPDATE ... RETURNING` dengan guard.
- **Cookie lintas domain.** `SameSite=Lax` hanya aman bila SPA dan API satu registrable
  domain. Bila tidak, perlu `SameSite=None; Secure` + CORS credentials.
- **Angka uang.** Semua operasi memakai `int64` satuan terkecil; tidak ada float di
  jalur mana pun.
