# Sumoslop — AI Marketplace dan Gateway OpenAI-Compatible

Tanggal: 2026-12-18
Status: disetujui
Posisi: menutup P1 AI Marketplace. Memakai wallet IDR yang sudah ada, non-streaming.

## 1. Intent

Membangun AI Marketplace yang memenuhi brief P1: katalog model dan harga, manajemen
API key, playground, endpoint OpenAI-compatible, serta usage tracking dan billing.
Saldo memakai wallet IDR yang sudah ada. Upstream bisa adapter Sumopod AI atau provider
fake untuk test dan demo lokal.

Keputusan pendekatan yang sudah disetujui: gateway milik Sumoslop sendiri. Pengguna
membuat API key `sk-...`, client eksternal memanggil `POST /v1/chat/completions` ke API
kita, request diteruskan ke upstream, usage dicatat, dan wallet dipotong.

## 2. Scope

**Masuk:**

- Tabel model, API key, usage, dan seed model.
- Katalog model dan harga IDR per 1M token.
- API key: buat, lihat hint, rotate, revoke. Raw key hanya tampil sekali.
- Gateway OpenAI-compatible non-streaming: `GET /v1/models`,
  `POST /v1/chat/completions`, auth `Authorization: Bearer sk-...`.
- Playground di console memakai session cookie dan endpoint sendiri.
- Reservasi saldo sebelum memanggil upstream, settlement sesuai token aktual,
  pelepasan hold saat gagal atau kedaluwarsa, dan sweeper hold kedaluwarsa.
- `Idempotency-Key` opsional di gateway untuk mencegah tagihan ganda saat retry.
- Ledger wallet memakai `kind = 'usage'`. Label `usage` ditambahkan di tampilan
  overview, dan `GET /api/v1/dashboard/summary` ikut memakai saldo tersedia.
- Usage log per request (channel, model, token, biaya, status).
- Adapter upstream `fake` (default) dan `sumopod`, plus config env.
- Empat halaman console: Models, Playground, API Keys, Usage.
- Rate limit per API key dan per user untuk playground.
- OpenAPI, README, docs, `.env.example`, `render.yaml`, dan test.

**Keluar:**

- Streaming SSE / token-per-token.
- Tool calling, function calling, vision, image, audio, embeddings.
- Saldo AI USD terpisah atau konversi kurs.
- Batas kredit per API key dan pembatasan model per API key.
- CRUD model oleh admin atau sinkronisasi harga dinamis dari Sumopod.
- Menyimpan prompt, pesan, atau completion di database/log.
- Usage analytics, grafik, atau admin dashboard.
- Refund, penagihan gagal, atau penagihan request yang ditolak sebelum reservasi.
- Halaman `/dashboard/ai-chat` yang lama tetap demo lokal; tidak diubah.

## 3. Arsitektur

```text
Client eksternal --Bearer sk-...--> /v1/chat/completions --+
                                                           |
Console (cookie) --POST /api/v1/ai/playground/chat--------+--> ai.Service
                                                                 |
                                              reserve hold di wallet
                                                                 |
                                              provider.Chat(upstream)
                                                                 |
                                              settle: debit + usage + ledger
```

Modul baru `api/internal/ai` memiliki service yang sama untuk gateway dan playground.
Perbedaan channel hanya pada `channel` (`api` atau `playground`), `api_key_id` (nullable),
dan bentuk respons HTTP (OpenAI vs envelope).

## 4. Data model

Migrasi baru `000004_ai_marketplace.up.sql` dan down-nya. Down menghapus tabel dengan
urutan foreign key yang aman.

### 4.1 `ai_models`

| Kolom | Tipe | Aturan |
| --- | --- | --- |
| `id` | `text` | Primary key. Nama model publik yang dikirim client. |
| `display_name` | `text` | Not null. |
| `description` | `text` | Not null, default `''`. |
| `upstream_model` | `text` | Not null. Nama model yang dikirim ke provider. |
| `context_window` | `integer` | Not null, `> 0`. |
| `max_output_tokens` | `integer` | Not null, `> 0`. |
| `input_price_per_1m` | `bigint` | Not null, `>= 0`, IDR per 1.000.000 token input. |
| `output_price_per_1m` | `bigint` | Not null, `>= 0`, IDR per 1.000.000 token output. |
| `is_active` | `boolean` | Not null, default `true`. |
| `created_at` | `timestamptz` | Not null, default `now()`. |
| `updated_at` | `timestamptz` | Not null, default `now()`. |

Seed tiga model aktif. Harga ini adalah tarif demo yang dikonfigurasi lokal, bukan
salinan harga live Sumopod:

| `id` / `upstream_model` | `display_name` | Context | Max output | Input / 1M | Output / 1M |
| --- | --- | --- | --- | --- | --- |
| `gpt-4o-mini` | GPT-4o mini | 128000 | 16384 | 2000 | 8000 |
| `deepseek-v4-flash` | DeepSeek V4 Flash | 128000 | 8192 | 1000 | 4000 |
| `qwen3.7-flash` | Qwen 3.7 Flash | 64000 | 8192 | 800 | 3200 |

### 4.2 `ai_api_keys`

| Kolom | Tipe | Aturan |
| --- | --- | --- |
| `id` | `uuid` | Primary key, `gen_random_uuid()`. |
| `user_id` | `uuid` | Not null, references `users(id) ON DELETE CASCADE`. |
| `name` | `text` | Not null. |
| `key_hash` | `bytea` | Not null, unique. SHA-256 dari raw key. |
| `key_hint` | `text` | Not null. Contoh `sk-AbCd...wxyz`. |
| `last_used_at` | `timestamptz` | Nullable. |
| `revoked_at` | `timestamptz` | Nullable. Null berarti aktif. |
| `created_at` | `timestamptz` | Not null, default `now()`. |
| `updated_at` | `timestamptz` | Not null, default `now()`. |

Index `(user_id, created_at DESC)`.

Format raw key: `sk-` + 32 byte acak dari crypto/rand, base64url tanpa padding (43
karakter), total 46 karakter. `key_hint` = 7 karakter pertama + `...` + 4 karakter
terakhir. Raw key tidak pernah disimpan, tidak ditulis ke log/audit, dan hanya
dikembalikan pada respons create/rotate.

### 4.3 `ai_usage`

| Kolom | Tipe | Aturan |
| --- | --- | --- |
| `id` | `uuid` | Primary key, `gen_random_uuid()`. Juga menjadi id `chatcmpl-<uuid>`. |
| `user_id` | `uuid` | Not null, references `users(id) ON DELETE CASCADE`. |
| `api_key_id` | `uuid` | Nullable, references `ai_api_keys(id) ON DELETE SET NULL`. Null untuk playground. |
| `model_id` | `text` | Not null, references `ai_models(id)`. |
| `channel` | `text` | Not null, check `IN ('playground', 'api')`. |
| `status` | `text` | Not null, check `IN ('pending', 'succeeded', 'failed')`. |
| `reserved_cost` | `bigint` | Not null, `>= 0`. Hold dalam IDR. |
| `cost` | `bigint` | Not null, default `0`, `>= 0`. Biaya final yang didebit. |
| `prompt_tokens` | `integer` | Not null, default `0`, `>= 0`. |
| `completion_tokens` | `integer` | Not null, default `0`, `>= 0`. |
| `failure_code` | `text` | Nullable. |
| `idempotency_key` | `text` | Nullable. Hanya diisi dari header gateway. |
| `created_at` | `timestamptz` | Not null, default `now()`. |
| `completed_at` | `timestamptz` | Nullable. |

Index `(user_id, created_at DESC)`, partial index
`ai_usage_pending_idx ON ai_usage (user_id, created_at) WHERE status = 'pending'`, dan
unique partial index `ai_usage_idempotency_idx ON ai_usage (user_id, idempotency_key)
WHERE idempotency_key IS NOT NULL`.

Prompt, pesan, dan completion tidak disimpan di tabel ini. Karena completion tidak
disimpan, replay `Idempotency-Key` tidak bisa mengembalikan respons lama; replay ditolak
`409` tanpa panggilan upstream dan tanpa tagihan.

## 5. Billing

Semua uang integer IDR. Token integer non-negatif.

### 5.1 Rumus biaya

Untuk setiap komponen (input dan output), biaya dibulatkan ke atas:

```text
cost(tokens, pricePer1M) = (tokens * pricePer1M + 999999) / 1000000   // integer
```

Biaya total = `cost(prompt_tokens, input_price_per_1m) +
cost(completion_tokens, output_price_per_1m)`. Token nol berarti biaya nol.
Contoh: 1000 input dan 500 output pada `gpt-4o-mini` = 2 + 4 = 6 IDR.

### 5.2 Reservasi (hold)

Sebelum memanggil upstream, request membuat baris `ai_usage` berstatus `pending`
dengan `reserved_cost`:

```text
input_upper  = context_window
output_upper = max_tokens request (jika ada) atau max_output_tokens model
reserved     = cost(input_upper, input_price_per_1m)
             + cost(output_upper, output_price_per_1m)
```

Hold tidak mengurangi `wallets.balance` dan tidak menulis ledger. Saldo tersedia =
`wallets.balance - SUM(reserved_cost FROM ai_usage WHERE user_id = ... AND
status = 'pending' AND created_at > now() - 5 menit)`.

Transaksi reservasi:

1. Lock baris wallet user dengan `FOR UPDATE`.
2. Tandai baris `pending` milik user yang `created_at <= now() - 5 menit` menjadi
   `failed`, `failure_code = 'hold_expired'`, `completed_at = now()`.
3. Hitung total hold aktif.
4. Kalau `balance - hold < reserved`, tolak dengan `402` (`saldo tidak mencukupi`)
   tanpa membuat baris usage.
5. Insert baris `ai_usage` `pending`. Kalau channel `api`, update
   `ai_api_keys.last_used_at = now()`. Untuk request gateway dengan header
   `Idempotency-Key`, unique index menjadi penjaga terakhir: kalau insert bentrok,
   transaksi di-rollback dan handler mengembalikan `409` tanpa memanggil upstream.

Konstanta: timeout HTTP upstream 60 detik, TTL hold 5 menit. Reservasi dan settlement
memakai lock wallet yang sama sehingga request bersamaan tidak bisa memakai saldo yang
sama dua kali.

Context request tidak dipakai untuk menulis hasil billing. Panggilan upstream memakai
context request dengan timeout 60 detik, jadi client yang putus membatalkan panggilan
upstream. Settlement sukses dan pencatatan gagal memakai `context.WithoutCancel` dengan
timeout 10 detik, sehingga hold selalu selesai dan respons upstream valid yang sudah
diterima tetap ditagih walau client sudah disconnect.

### 5.3 Settlement sukses

Setelah upstream merespons valid, transaksi settlement:

1. Lock wallet user `FOR UPDATE`.
2. Jalankan expiry hold yang sama seperti langkah reservasi.
3. Lock baris `ai_usage` `FOR UPDATE`. Kalau status bukan `pending`, jangan debit dan
   kembalikan error (tidak ada debit ganda).
4. Hitung biaya aktual dari `usage` upstream. Kalau token melebihi batas model
   (`prompt_tokens > context_window` atau `completion_tokens > output_upper`), anggap
   respons upstream tidak valid: settlement gagal dengan `failure_code =
   'invalid_usage'`, tanpa debit, dan handler mengembalikan `502`.
5. Pastikan saldo tersedia setelah hold baris ini dilepas cukup untuk biaya aktual.
6. Update baris menjadi `succeeded` dengan token, `cost`, `completed_at`.
7. Kurangi `wallets.balance` sebesar `cost`. Kalau `cost > 0`, tulis satu
   `ledger_entries`: `amount = -cost`, `kind = 'usage'`, `ref_type = 'ai_usage'`,
   `ref_id = ai_usage.id`. Kalau `cost = 0`, tidak ada ledger entry.

Karena biaya aktual selalu `<= reserved_cost` untuk respons yang valid, saldo yang
tersisa tidak bisa negatif.

### 5.4 Settlement gagal

Kalau upstream error, timeout, respons rusak, atau usage tidak valid: dalam transaksi
yang mengunci wallet lalu baris usage, ubah `status = 'failed'`, `cost = 0`, token 0,
`failure_code` (`upstream_error`, `invalid_usage`, atau `context_length_exceeded`),
`completed_at = now()`. Hold
otomatis lepas karena status bukan `pending`. Tidak ada ledger entry.

`GET /api/v1/wallet` dan `GET /api/v1/dashboard/summary` sama-sama melaporkan saldo
tersedia (balance dikurangi hold aktif), dengan bentuk respons yang sama. Ledger tetap
hanya berisi debit yang sudah settle.

### 5.5 Sweeper dan tampilan ledger

Sweeper kecil berjalan di proses API (goroutine dengan ticker 1 menit) dan menjalankan
`UPDATE ai_usage SET status = 'failed', failure_code = 'hold_expired',
completed_at = now() WHERE status = 'pending' AND created_at <= now() - interval '5
minutes'` untuk semua user. Query idempoten dan aman bila ada lebih dari satu instance.
Lazy expiry di reservasi/settlement tetap ada. Usage `pending` yang tertinggal karena
restart akan berubah menjadi `failed` paling lambat sekitar 6 menit setelah dibuat.

Frontend overview perlu mengenali `kind = 'usage'`: tambahkan ke tipe
`TransactionKind`, label `Pemakaian` di `KIND_LABEL`, dan ikon di daftar transaksi
overview. Tabel wallet sudah punya label dan filter `usage`; pastikan test terkait
diperbarui.

## 6. Gateway OpenAI-compatible

Dua route root-level, di luar `/api/v1`, sehingga base URL untuk OpenAI SDK adalah
`https://<host>/v1`. Respons gateway memakai skema OpenAI, bukan envelope Sumoslop.
Autentikasi memakai header `Authorization: Bearer <raw key>`, bukan cookie. Route
`/v1/*` dikecualikan dari pemeriksaan CSRF Origin karena memakai Bearer token, bukan
cookie; tidak ada CORS allowlist untuk route ini.

### 6.1 `GET /v1/models`

Auth API key aktif. Mengembalikan model aktif dalam format OpenAI:

```json
{
  "object": "list",
  "data": [
    { "id": "gpt-4o-mini", "object": "model", "created": 1766000000, "owned_by": "sumoslop" }
  ]
}
```

Harga tidak ada di respons OpenAI; harga tersedia di endpoint katalog console.

### 6.2 `POST /v1/chat/completions`

Body maks 1 MiB. Field yang didukung:

| Field | Aturan |
| --- | --- |
| `model` | Wajib. Harus id model aktif. |
| `messages` | Wajib, 1–100 item. `role` salah satu `system`, `user`, `assistant`; `content` string tidak kosong. Array/multimodal ditolak. |
| `max_tokens` | Opsional, integer `1..max_output_tokens` model. |
| `temperature` | Opsional, angka `0..2`. |
| `top_p` | Opsional, angka `0..1`. |
| `stream` | Boleh `false`/tidak ada. `true` ditolak `400` dengan code `unsupported_parameter`. |

Field lain diabaikan. Header `Idempotency-Key` opsional (1–128 karakter setelah
trim). Key yang sama untuk user yang sama ditolak `409` tanpa panggilan upstream;
client tanpa key yang retry setelah respons hilang masih bisa ditagih lagi.

Request valid direservasi, diteruskan ke provider, lalu disettle. Tidak ada pre-check
tokenizer lokal. Kalau upstream menolak prompt karena melebihi context window dengan
kode error `context_length_exceeded`, provider memetakan ke `ErrContextLength` dan
gateway mengembalikan `400` dengan code `context_length_exceeded` tanpa biaya. Respons
non-streaming standar:

```json
{
  "id": "chatcmpl-<uuid>",
  "object": "chat.completion",
  "created": 1766000000,
  "model": "gpt-4o-mini",
  "choices": [
    {
      "index": 0,
      "message": { "role": "assistant", "content": "..." },
      "finish_reason": "stop"
    }
  ],
  "usage": { "prompt_tokens": 100, "completion_tokens": 50, "total_tokens": 150 }
}
```

`model` pada respons selalu id publik, bukan nama upstream. `created` Unix detik UTC.
`usage.total_tokens` dihitung `prompt_tokens + completion_tokens`.

### 6.3 Error gateway

Bentuk error OpenAI:

```json
{
  "error": {
    "message": "saldo tidak mencukupi",
    "type": "insufficient_quota",
    "param": null,
    "code": "insufficient_balance"
  }
}
```

| Status | `type` | `code` | Kapan |
| --- | --- | --- | --- |
| 400 | `invalid_request_error` | `invalid_request` / `unsupported_parameter` / `context_length_exceeded` | JSON rusak, field tidak valid, `stream: true`, prompt melebihi context upstream. |
| 401 | `authentication_error` | `invalid_api_key` | Header hilang, key salah, dicabut, atau user suspended. |
| 402 | `insufficient_quota` | `insufficient_balance` | Saldo tersedia kurang dari hold. |
| 404 | `invalid_request_error` | `model_not_found` | Model tidak ada atau tidak aktif. |
| 409 | `invalid_request_error` | `idempotency_key_reused` | `Idempotency-Key` sudah pernah dipakai user ini. |
| 429 | `rate_limit_error` | `rate_limit_exceeded` | Rate limit terlampaui. Header `Retry-After`. |
| 502 | `upstream_error` | `upstream_error` | Upstream non-2xx, timeout, JSON rusak, atau usage tidak valid. |
| 500 | `server_error` | `internal_error` | Error internal. Pesan generik. |

Pesan error dalam bahasa Indonesia. `GET /v1/models` dengan key tidak valid memakai
bentuk error yang sama.

### 6.4 Rate limit

Memakai limiter Redis yang sudah ada. Gateway: 60 request per menit per `ai_api_keys.id`.
Playground: 60 request per menit per `user_id`. Bisa diatur lewat
`AI_RATE_LIMIT_PER_MINUTE` (default 60, `0` menonaktifkan). Di atas batas: `429`,
`Retry-After`, dan body error sesuai channel (OpenAI untuk gateway, envelope untuk
playground).

## 7. Endpoint console

Semua memakai session cookie, middleware auth yang ada, dan envelope Sumoslop.
Ownership: resource milik user lain menghasilkan `404`.

### 7.1 `GET /api/v1/ai/models`

List model aktif. `data` array model:

```json
{
  "id": "gpt-4o-mini",
  "display_name": "GPT-4o mini",
  "description": "Model cepat dan hemat untuk chat umum.",
  "context_window": 128000,
  "max_output_tokens": 16384,
  "input_price_per_1m": 2000,
  "output_price_per_1m": 8000,
  "currency": "IDR",
  "is_active": true
}
```

### 7.2 API keys

| Method dan path | Perilaku |
| --- | --- |
| `GET /api/v1/ai/keys` | List key milik user, terbaru dulu, termasuk yang sudah dicabut. |
| `POST /api/v1/ai/keys` | Body `{ "name": "..." }`. Nama di-trim, wajib 1–64 karakter. `201`, data berisi key record plus `"key": "<raw>"` sekali. |
| `POST /api/v1/ai/keys/{id}/rotate` | Hanya key aktif milik user. Ganti hash dan hint, `last_used_at = null`, `200`, data berisi record plus raw key baru. Key lama langsung tidak berlaku. Key dicabut menghasilkan `409`. |
| `DELETE /api/v1/ai/keys/{id}` | Revoke dengan mengisi `revoked_at`; idempoten. `200`, data record dengan `status: "revoked"`. |

Bentuk key record (tanpa raw):

```json
{
  "id": "<uuid>",
  "name": "produksi",
  "key_hint": "sk-AbCd...wxyz",
  "status": "active",
  "created_at": "2026-12-18T10:00:00Z",
  "last_used_at": null,
  "revoked_at": null
}
```

`status` adalah `"active"` bila `revoked_at` null, selain itu `"revoked"`.

### 7.3 Playground

`POST /api/v1/ai/playground/chat` dengan session cookie. Body dan validasi sama dengan
`POST /v1/chat/completions` (tanpa `stream` dan tanpa idempotency key). Billing dan
usage sama; `channel = 'playground'`, `api_key_id = null`. Respons `data` berisi objek
chat completion yang sama ditambah `cost` (IDR integer) untuk ditampilkan di UI. Error
memakai envelope; `402` untuk saldo tidak mencukupi, `404` model tidak ada, `422`
validasi field termasuk `context_length_exceeded`, `502` upstream gagal, `429` rate
limit. Perlu menambah kind error `402 Payment Required` di `httpx`.

### 7.4 Usage

`GET /api/v1/ai/usage?page=1&limit=10` mengembalikan list usage milik user, terbaru
dulu, dengan `total`. Tidak ada filter tambahan. Item:

```json
{
  "id": "<uuid>",
  "model_id": "gpt-4o-mini",
  "channel": "api",
  "api_key_id": "<uuid or null>",
  "status": "succeeded",
  "prompt_tokens": 100,
  "completion_tokens": 50,
  "total_tokens": 150,
  "cost": 1,
  "failure_code": null,
  "created_at": "2026-12-18T10:00:00Z",
  "completed_at": "2026-12-18T10:00:02Z"
}
```

`status` bisa `pending`, `succeeded`, atau `failed`. `cost` 0 untuk failed/pending.

## 8. Provider upstream

Interface internal:

```go
type ChatRequest struct {
    Model        string // upstream_model
    Messages     []Message
    MaxTokens    *int
    Temperature  *float64
    TopP         *float64
}

type ChatResponse struct {
    Content          string
    FinishReason     string
    PromptTokens     int
    CompletionTokens int
}
```

`Provider.Chat(ctx, req) (ChatResponse, error)`. Error upstream dibungkus sentinel
`ErrUpstream`, dan `ErrContextLength` untuk penolakan context window yang dikenali,
tanpa membocorkan key atau body upstream ke client. Service memvalidasi token terhadap
batas model sebelum settlement.

### 8.1 Fake provider

`AI_PROVIDER=fake` (default). Tidak memanggil jaringan. Balasan deterministik
berdasarkan pesan user terakhir, usage dihitung deterministik (jumlah kata), dan
menghormati `max_tokens` dengan memotong balasan bila perlu. Kalau jumlah token
melebihi `context_window` model, fake mengembalikan `ErrContextLength`. Dipakai untuk
test dan demo lokal tanpa API key Sumopod. Respons tetap melewati billing dan usage log
yang sama.

### 8.2 Sumopod provider

`AI_PROVIDER=sumopod`. Request:

```text
POST {SUMOPOD_AI_BASE_URL}/chat/completions
Authorization: Bearer <SUMOPOD_AI_API_KEY>
Content-Type: application/json
```

Base URL default `https://ai.sumopod.com/v1`, sehingga path menjadi
`/v1/chat/completions`. Body hanya berisi field yang didukung: `model` (upstream),
`messages`, dan field opsional yang dikirim client. Timeout 60 detik. Respons harus
2xx, JSON valid, ada minimal satu choice dengan `message.content`, dan `usage`
`prompt_tokens`/`completion_tokens` integer non-negatif. Kalau tidak, kembalikan
`ErrUpstream`. Non-2xx dan timeout juga `ErrUpstream`, kecuali HTTP `400` dengan
`error.code = "context_length_exceeded"` (format error OpenAI) yang menjadi
`ErrContextLength`.

Tidak ada log prompt, pesan, completion, API key, atau header Authorization. Log hanya
metadata aman seperti model, status upstream, dan durasi.

## 9. Konfigurasi

| Variable | Default | Aturan |
| --- | --- | --- |
| `AI_PROVIDER` | `fake` | `fake` atau `sumopod`. Nilai lain gagal boot. |
| `SUMOPOD_AI_API_KEY` | — | Wajib dan non-kosong saat `AI_PROVIDER=sumopod`. Di-trim. |
| `SUMOPOD_AI_BASE_URL` | `https://ai.sumopod.com/v1` | URL absolut `http`/`https`; trailing slash dibuang. Wajib `https` saat production dan `AI_PROVIDER=sumopod`. |
| `AI_RATE_LIMIT_PER_MINUTE` | `60` | Integer `>= 0`; `0` menonaktifkan rate limit. |

`render.yaml`: tambahkan `AI_PROVIDER=fake` eksplisit agar demo tetap jalan tanpa key.
`.env.example`, `docs/api.md`, `docs/deploy.md`, README diperbarui.

## 10. Frontend

Nav group baru `AI Marketplace` di sidebar:

| Item | Route | Isi |
| --- | --- | --- |
| Models | `/dashboard/ai/models` | Tabel/kartu model aktif: nama, deskripsi, context window, max output, harga input/output per 1M dalam IDR. |
| Playground | `/dashboard/ai/playground` | Pilih model, tulis pesan, kirim dengan session, tampilkan percakapan, token, dan biaya IDR. Tombol New Chat. Error saldo/upstream ditampilkan jelas. |
| API Keys | `/dashboard/ai/api-keys` | Form buat key (nama), list dengan hint/status/last used, aksi rotate dan revoke dengan konfirmasi. Raw key tampil sekali di dialog dengan tombol copy dan peringatan. |
| Usage | `/dashboard/ai/usage` | Tabel usage dengan pagination: waktu, model, channel, token input/output/total, biaya IDR, status. |

Struktur mengikuti pola fitur yang ada: `web/src/features/ai/{api,components}`,
halaman lazy di `web/src/routes/pages/ai/`, query options dan mutation options
TanStack Query. Invalidasi query wallet/usage setelah chat atau mutasi key.
Format uang memakai `formatIDR`. Bahasa UI Indonesia mengikuti halaman wallet/product.
Tanggal/format waktu memakai helper `formatDateTime`.

## 11. Keamanan dan audit

- Raw API key hanya ada di memori saat dibuat/dirotasi dan di respons sekali; DB
  menyimpan SHA-256. Lookup key memakai hash unik; key dicabut dan user suspended
  ditolak `401`.
- Rotate menimpa hash sehingga key lama langsung mati. Revoke tidak menghapus baris
  agar usage dan audit tetap bisa ditelusuri.
- Audit log untuk `ai_key.created`, `ai_key.rotated`, `ai_key.revoked` (tanpa raw key).
- API key tidak bisa mengakses endpoint console (Bearer hanya untuk `/v1/*`), dan
  cookie session tidak bisa memakai `/v1/*`.
- Input request dibatasi 1 MiB; `messages` maks 100; `max_tokens` dibatasi model.
- Prompt dan completion tidak disimpan/dilog. Field sensitif tidak masuk log.
- Biaya dan hold dihitung di server dari harga DB; client tidak bisa mengirim harga
  atau saldo.
- `Idempotency-Key` mencegah tagihan ganda untuk retry dengan key sama; tanpa key,
  retry setelah respons hilang masih bisa ditagih lagi karena completion tidak disimpan.
- `/v1/*` tidak memakai cookie sehingga dikecualikan dari CSRF Origin; tetap memakai
  Bearer auth. Endpoint console tetap terkena CSRF/CORS yang ada.

## 12. Dokumentasi

- `api/openapi.yaml`: tag/path/schema untuk console AI dan gateway `/v1/*`, termasuk
  format error OpenAI.
- `docs/api.md`: konfigurasi AI, endpoint, contoh curl gateway/playground/key, billing
  hold, error `402`, catatan test fake vs real Sumopod.
- `README.md`: update tabel feature coverage (AI Marketplace implemented, bukan out of
  scope), tambah bagian singkat menjalankan demo AI fake, dan known gap bahwa adapter
  Sumopod AI diuji terhadap fake server lokal, bukan API Sumopod asli tanpa key.
- `docs/deploy.md`: env AI di Render, cara mengganti ke Sumopod AI.
- `docs/sumopod-features.md`: tambahkan pemetaan singkat fitur AI yang diimplementasi
  dan yang tidak.

## 13. Rencana test

Backend:

- Unit: rumus biaya/pembulatan, validasi request/model, format key/hint/hash, parsing
  respons Sumopod, pemetaan error.
- Unit dengan HTTP fake server: Sumopod provider mengirim path/header/body benar,
  menangani non-2xx, timeout, JSON rusak, usage hilang/negatif.
- Integrasi Postgres: reservasi menolak saldo kurang `402`; dua reservasi bersamaan
  tidak over-spend; sukses mendebit wallet sekali dan menulis ledger `usage`; gagal
  melepas hold tanpa ledger; hold kedaluwarsa dilepas; sweeper menandai pending lama
  `failed`; saldo wallet dan dashboard summary menampilkan saldo tersedia; usage
  tercatat; `Idempotency-Key` replay `409` tanpa tagihan/panggilan upstream; key
  create/list/rotate/revoke dan ownership; playground dan gateway end-to-end dengan
  provider fake; settlement tetap jalan walau context request dibatalkan.
- Handler/router: envelope vs format OpenAI, auth Bearer vs cookie, `/v1` bebas CSRF,
  rate limit `429`, model nonaktif `404`, `stream: true` ditolak,
  `context_length_exceeded` menjadi `400` tanpa biaya.
- Config: validasi `AI_PROVIDER`, key wajib, base URL production HTTPS, rate limit.

Frontend:

- Test service/mapper tipe wire dan format biaya.
- Test komponen: raw key hanya tampil di dialog sekali, konfirmasi revoke/rotate,
  playground mengirim riwayat dan menampilkan usage/biaya/error.
- Test overview/utils untuk label dan ikon `usage`, serta saldo tersedia.
- Test route/nav dan build/typecheck yang sudah ada.

Manual: jalankan stack lokal dengan `AI_PROVIDER=fake`, top up sandbox, buat key,
panggil `curl` ke `/v1/chat/completions`, cek wallet/ledger/usage, rotate dan revoke.

## 14. Catatan dan batasan

- Model seed dan harga adalah data demo lokal. Tidak ada sinkronisasi harga dari
  Sumopod.
- Adapter Sumopod AI belum diuji dengan API key asli; verifikasi real menunggu kredensial
  Sumopod. Test memakai fake server lokal.
- Tidak ada streaming, jadi playground menunggu jawaban utuh.
- Karena hold memakai `context_window` penuh untuk input, model mahal dengan context
  besar bisa membutuhkan hold lebih besar daripada perkiraan kasar; ini disengaja agar
  biaya aktual tidak pernah melebihi hold.
