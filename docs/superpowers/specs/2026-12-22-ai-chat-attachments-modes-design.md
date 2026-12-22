# Desain Attachment, Mode AI, dan Toolbar Composer

Tanggal: 2026-12-22
Status: disetujui

## Tujuan

Menambahkan upload file nyata (teks/kode, PDF, gambar), mode AI (`Auto`, `Tanpa berpikir`, `Low`, `Medium`, `High`), dan memindahkan model picker ke toolbar composer di halaman `/dashboard/ai/chat`.

## Batasan

- Prompt, pesan, completion, API key, dan `Authorization` tidak boleh disimpan atau dilog.
- Attachment adalah file pengguna sementara, bukan riwayat chat. TTL 15 menit, maks 5 MB per file, maks 3 file per pesan.
- Backend tetap non-streaming. Provider default tetap fake.
- UI dan error berbahasa Indonesia; kode/komentar/dokumen teknis berbahasa Inggris.
- Tidak ada upload untuk gateway `/v1`; attachment hanya untuk playground dengan session.
- Perubahan folder `web/src/components/chat` yang sudah ada di working tree dipertahankan.

## Pendekatan

1. **Penyimpanan attachment**
   - PostgreSQL `bytea` sementara di tabel `ai_attachments` (dipilih): satu stack, cocok untuk Render, TTL dan ownership dicek SQL, tanpa kredensial tambahan.
   - Disk lokal: tidak andal saat instance ephemeral/multi-instance.
   - Object storage: butuh layanan dan konfigurasi tambahan di luar stack.

2. **Ekstraksi PDF**
   - Parser Go murni saat upload (dipilih): validasi otoritatif di server, error cepat jika PDF rusak/terenkripsi.
   - Ekstraksi di browser: mudah dilewati dan hasil tidak konsisten.
   - Layanan eksternal: menambah dependensi operasional.
   - PDF hasil scan/OCR dan halaman bergambar tidak didukung; PDF tanpa teks yang bisa diekstrak ditolak saat upload dengan error 422 yang jelas. Hanya teks PDF.

3. **Gambar multimodal**
   - Content parts OpenAI-compatible dari adapter provider (dipilih): gambar kecil dikirim sebagai `image_url` data URI ke provider Sumopod; teks tetap string biasa.
   - Placeholder teks saja: bukan dukungan gambar nyata.
   - Setiap model punya flag `supports_vision`; UI menolak gambar untuk model non-vision dan server memvalidasi ulang sebelum reserve hold.

## Desain

### Database

Migrasi `000006_ai_attachments`:

- Tambah `supports_vision boolean not null default false` ke `ai_models`; seed `gpt-4o-mini = true`, model lain `false`.
- Tabel `ai_attachments`:
  - `id uuid primary key`
  - `user_id uuid references users(id) on delete cascade`
  - `filename text` (hanya untuk tampilan, tidak pernah dipakai sebagai path)
  - `mime_type text`
  - `kind text check (kind in ('text','pdf','image'))`
  - `size_bytes integer`
  - `content bytea` (hanya gambar)
  - `text_content text` (hasil baca teks/PDF)
  - `created_at timestamptz`, `expires_at timestamptz`
  - index `(user_id, expires_at)`

Sweeper AI yang sudah berjalan ikut menghapus attachment kedaluwarsa setiap menit. Akses juga mengecek expiry secara lazy.

### API console

- `POST /api/v1/ai/attachments` (`multipart/form-data`, field `file`, session auth).
  - Deteksi tipe dari magic bytes/isi: teks UTF-8 (txt, md, csv, json, xml, source code), PDF (`%PDF-`), gambar PNG/JPEG/WebP/GIF.
  - Teks/PDF diekstrak saat upload; PDF rusak/terenkripsi atau PDF tanpa teks yang bisa diekstrak ditolak 422 dengan pesan jelas. Gambar disimpan byte-nya.
  - Respons envelope `data`: `{id, filename, mime_type, kind, size_bytes, expires_at}`.
- `DELETE /api/v1/ai/attachments/{id}`: hapus attachment milik user. Milik orang lain/kedaluwarsa/tidak ada → 404. Respons `200` data `{id, deleted: true}`.
- `POST /api/v1/ai/playground/chat` menerima tambahan:
  - `attachments`: array UUID unik, maks 3, opsional, hanya untuk pesan terakhir user. Attachment milik user lain/kedaluwarsa → 422. Pesan terakhir user boleh berteks kosong bila membawa attachment. Jika ada gambar dan model `supports_vision = false` → 422.
  - `reasoning_effort`: opsional, salah satu `none|low|medium|high`; klien tidak mengirim field untuk `Auto`.
- Gateway `/v1/chat/completions` menolak `attachments` dengan `invalid_request_error` 400 (`unsupported_parameter`) tetapi menerima `reasoning_effort` opsional.

### Pemrosesan chat

- Teks dan PDF attachment digabung sebagai blok berlabel (`Lampiran: <filename>`) ke pesan user terakhir sebelum provider dipanggil.
- Gambar attachment diteruskan ke `ChatRequest.Images`; adapter Sumopod mengubah pesan user terakhir menjadi content array `[{type:"text"}, {type:"image_url", image_url:{url:"data:<mime>;base64,..."}}]`. Pesan tanpa gambar tetap string.
- Jika pesan user kosong dan hanya ada gambar, teks pengganti berlabel `Lampiran: <filename>` disusun agar provider menerima teks non-kosong.
- Fake provider menghitung gambar sebagai prompt token tetap (konstanta terdokumentasi, 256 token/gambar) dan tetap deterministik.
- Attachment tidak dihapus saat chat gagal/sukses; tetap sampai TTL, dihapus user, atau sweeper, sehingga retry dan regenerate masih bisa memakai attachment yang sama.
- `reasoning_effort` diteruskan ke request Sumopod (`json:"reasoning_effort,omitempty"`); fake provider mengabaikannya.
- Tidak ada prompt, completion, atau isi attachment yang dicatat ke log/audit.

### Frontend

- `apiClient` mendapat helper upload `FormData` dengan credentials dan penanganan envelope/error yang sama.
- `aiService` mendapat `uploadAttachment(file)` dan `deleteAttachment(id)`.
- Composer:
  - Baris chip attachment memakai komponen `Attachment` (state upload/done/error), tombol hapus, dan pratinjau gambar dari object URL lokal.
  - Toolbar bawah kiri: paperclip, model picker (dipindah dari header), mode picker (`Auto`, `Tanpa berpikir`, `Low`, `Medium`, `High`). Kanan: tombol kirim.
  - Pilih file → validasi ukuran/jumlah di UI → langsung upload. Kirim dinonaktifkan selama upload berjalan atau ada error upload yang belum dihapus.
  - Gambar ditolak di UI bila model terpilih tidak `supports_vision`; mengganti model ke non-vision saat chip gambar ada menampilkan peringatan dan menonaktifkan kirim sampai gambar dihapus atau model diganti.
  - Pesan tanpa teks tetap bisa dikirim bila punya minimal satu attachment siap.
  - Kirim membawa ID attachment + `reasoning_effort`; error tetap mempertahankan draft dan attachment.
  - Riwayat lokal menyimpan metadata attachment pada turn user (nama/tipe/ID) agar edit/regenerate mengirim ulang ID yang sama; chip tampil di bubble user dan edit memulihkan lampiran ke composer.
- Model picker di header dihapus.

### Test

- Go: validasi `reasoning_effort`, multipart upload (teks/PDF/gambar, terlalu besar, tipe salah, PDF rusak), ownership/expiry/delete, integrasi chat dengan attachment teks/PDF/gambar, fake provider image token, payload Sumopod content parts + `reasoning_effort`, migrasi.
- Web: upload service `FormData`, composer upload state/remove/error, pengiriman `attachments` + `reasoning_effort`, model & mode picker di toolbar, tampilan metadata attachment pada turn, edit/regenerate, penolakan gambar untuk model non-vision, kirim pesan attachment-only.

## Non-goal

- OCR PDF scan, arsip/office/audio/video, pustaka file permanen, endpoint upload gateway, streaming, penyimpanan riwayat chat di server.
