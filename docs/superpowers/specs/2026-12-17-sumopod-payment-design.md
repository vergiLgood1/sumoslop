# Sumoslop — Adapter Managed Payment Sumopod

Tanggal: 2026-12-17
Status: disetujui dan diimplementasikan
Posisi: menutup gap P0 terakhir. Tidak mengubah frontend.

## 1. Intent

Ganti stub `PAYMENT_PROVIDER=sumopod` dengan adapter nyata untuk Managed Payment
Sumopod. Kontrak diambil dari docs resmi (`docs.sumopod-features.md`): create payment
lewat `X-Api-Key`, webhook Svix atau `X-Webhook-Token`, event `payment.completed`,
`payment.failed`, `payment.expired`. Provider sandbox lokal tetap default.

## 2. Scope

**Masuk:** provider Sumopod, verifikasi webhook Svix dan token, parsing event dan
status, penyimpanan `payment_url`, migrasi kolom, status failed/expired di service,
config env, wiring provider di `main.go`, test unit dan integration dengan fake server
Sumopod, dokumentasi.

**Keluar:** merchant wallet Sumopod, withdrawals, refund, biaya gateway, dashboard
Sumopod, polling status ke API Sumopod, save & test webhook dari dashboard, perubahan
UI. Live mode cukup ganti base URL, API key, dan secret.

## 3. Kontrak provider

Create payment:

```
POST {SUMOPOD_PAYMENT_BASE_URL}/api/v1/payments
Content-Type: application/json
X-Api-Key: <SUMOPOD_PAYMENT_API_KEY>

{
  "order_id": "<topup_id>",
  "amount": 50000,
  "currency": "IDR",
  "payment_method_type_code": "QRIS",
  "success_return_url": "...",   // opsional, hanya bila env diisi
  "cancel_return_url": "..."     // opsional, hanya bila env diisi
}
```

`order_id` memakai UUID top-up kita. `provider_ref` yang disimpan sama dengan
`order_id`, jadi webhook dan `GET /topups/{id}` memakai kolom yang sama. Respons
wajib memuat `payment_link_url`. `payment_code` dan field lain diabaikan. Timeout
10 detik, error non-2xx dan JSON rusak menjadi error tanpa membocorkan key.

Webhook: `payment.completed`, `payment.failed`, `payment.expired`. Payload boleh flat
atau dibungkus `data`. `order_id` wajib ada. `amount` dicek pada event lunas. Status
dipetakan ke `paid`, `failed`, `expired`, termasuk bila status hanya terlihat di tipe
event. Event id diambil dari header `svix-id`, lalu `event_id`/`id` di payload, lalu
SHA-256 body untuk mode token.

Verifikasi:

- Svix: `svix-id`, `svix-timestamp`, `svix-signature`; secret `whsec_...` dibuang
  prefix-nya lalu di-base64-decode; HMAC-SHA256 atas `id.timestamp.body`; toleransi
  lima menit; header boleh berisi beberapa `v1,<base64>`; perbandingan constant time.
- Token: `X-Webhook-Token` dibandingkan constant time dengan `whtok_...`.
- Bila keduanya dikonfigurasi, salah satu yang valid diterima. Tidak ada secret yang
  ditulis ke log.

## 4. Perubahan kode

| Area | Perubahan |
|---|---|
| `provider.go` | Tambah `VerifyWebhook(r, body) error` ke `Provider`. `ParseWebhook` hanya mem-parsing setelah verifikasi. |
| `sandbox.go` | Implementasi `VerifyWebhook` memakai `Signature` yang sama (`X-Sumoslop-Signature`). |
| `sumopod.go` | Baru: HTTP client, verify Svix/token, parse webhook. |
| `webhook.go` handler | Baca body sekali, panggil `provider.VerifyWebhook`, lalu `ParseWebhook`. Error `ErrBadSignature` tetap 401. Error domain (`httpx`) diteruskan agar 404/409 sampai ke provider. |
| `service.go` | `HandleWebhook` hanya mengkredit saat status `paid`; `failed` dan `expired` menutup top-up tanpa kredit. Simpan `payment_url` saat create. |
| `store/topups.go` | Baca/tulis `payment_url`; tambah `MarkTopupExpired`. |
| `migrations/000003` | `ALTER TABLE topups ADD COLUMN payment_url text` plus down. |
| `config.go` | Validasi nilai `PAYMENT_PROVIDER`, field Sumopod, aturan wajib per provider. |
| `main.go` | Factory provider: sandbox atau sumopod; `SandboxPage` hanya untuk sandbox. |

## 5. Konfigurasi

| Variable | Default | Aturan |
|---|---|---|
| `PAYMENT_PROVIDER` | `sandbox` | `sandbox` atau `sumopod`. Nilai lain gagal boot. |
| `PAYMENT_WEBHOOK_SECRET` | `dev-secret-change-me` | Wajib non-default di production saat provider sandbox. |
| `SUMOPOD_PAYMENT_API_KEY` | — | Wajib saat provider sumopod. |
| `SUMOPOD_PAYMENT_BASE_URL` | `https://api-pay-sandbox.sumopod.com` | Live: `https://api-pay.sumopod.com`. Harus http/https; wajib https di production. |
| `SUMOPOD_PAYMENT_WEBHOOK_SECRET` | — | `whsec_...` untuk verifikasi Svix; harus base64 valid setelah prefix. |
| `SUMOPOD_PAYMENT_WEBHOOK_TOKEN` | — | `whtok_...` untuk verifikasi token. |
| `SUMOPOD_PAYMENT_SUCCESS_URL` | — | Opsional, dikirim sebagai `success_return_url`. |
| `SUMOPOD_PAYMENT_CANCEL_URL` | — | Opsional, dikirim sebagai `cancel_return_url`. |

Saat provider sumopod, minimal salah satu dari webhook secret atau token wajib ada.
Production tidak memaksa host live, jadi sandbox sumopod tetap bisa dipakai untuk demo.

## 6. Test

- Fake server Sumopod: request shape, header, body, parsing respons, error non-2xx,
  JSON rusak, redirect opsional.
- Svix: signature valid, salah, multiple signature, timestamp basi, header kurang.
- Token: cocok, salah, kosong.
- Parser: payload flat dan `data`, tiga status, event id dari header/payload/hash.
- Handler: 401 signature salah, 400 payload rusak, 404 order tidak dikenal, 409 nominal
  salah, 200 event valid dan replay.
- Integrasi: top-up via fake Sumopod lalu webhook completed mengkredit sekali; failed
  dan expired tidak mengkredit; replay aman.
- Konfigurasi: nilai provider salah, field wajib hilang, production sandbox vs sumopod.
- Migrasi naik/turun/naik.

## 7. Dokumentasi

Update `docs/api.md`, `docs/deploy.md`, `api/.env.example`, `README.md`, dan
`docs/sumopod-features.md`: env baru, cara verifikasi webhook, status top-up, dan
catatan jujur bahwa adapter diuji terhadap fake server, belum terhadap sandbox asli
tanpa API key.

## 8. Revisi pasca-review

- `paid` tetap boleh mengkredit top-up yang sudah `failed`/`expired`, kecuali yang
  sudah `paid`; replay tetap idempoten.
- Secret Svix divalidasi saat boot; production mewajibkan base URL `https`.
- Tipe event diprioritaskan di atas `status`; `amount` menerima angka atau string,
  dan event `paid` tanpa `amount` ditolak `400` tanpa menutup top-up.
- `id` payload diberi namespace status agar event berbeda dengan id pembayaran yang
  sama tidak saling menimpa; `payment_link_url` wajib http/https dengan host.
- Log `topup paid` dipindah setelah commit.
