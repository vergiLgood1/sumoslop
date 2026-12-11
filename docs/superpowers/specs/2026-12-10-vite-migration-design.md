# Sumoslop — Migrasi Template Dashboard ke Vite

Tanggal: 2026-12-10
Status: menunggu approval
Scope: Port frontend, dikerjakan setelah backend P0 (lihat
`2026-12-11-backend-p0-design.md`). Lapisan UI tanpa API diport lebih dulu, paralel
dengan pengerjaan backend.

## 1. Intent

`PROJECT_BRIEF.md` menetapkan stack frontend React + Vite. Template
`vergiLgood1/next-shadcn-dashboard-starter` (fork dari Kiranism, Next.js 16) memberi
UI dashboard lengkap dan berfungsi. Daripada membangun ulang 71 komponen shadcn dan
sistem tabel/form dari nol, template diport ke Vite supaya seluruh asetnya bisa dipakai.

Tujuannya bukan menjalankan Next.js di dalam Vite, melainkan memindahkan lapisan UI
yang tidak bergantung pada Next ke aplikasi Vite yang bersih, lalu menyambungkannya ke
REST API Go.

## 2. Goals

- Aplikasi Vite + React 19 + TS + Tailwind v4 berjalan dengan seluruh halaman template.
- Semua 71 komponen `components/ui` dan 9 komponen `components/layout` berfungsi.
- Routing setara: setiap route Next punya padanan react-router.
- Tidak ada dependensi `next`, `@clerk/*`, atau `@sentry/nextjs` yang tersisa.
- Auth memakai antarmuka pengganti bertipe sama, diisi session cookie dari Go.
- Halaman bertabel langsung memanggil REST Go; tidak ada lapisan mock yang dibuang.
- `tsc --noEmit` dan `vite build` lolos tanpa error.

## 3. Non-goals

- Menulis backend di dokumen ini. Backend P0 punya design sendiri dan dikerjakan lebih dulu.
- Memperbaiki atau merapikan desain visual template.
- Menghapus halaman demo (kanban, chat, ai-chat, workspaces, forms demo). Semua diport.
  Penghapusan dilakukan di akhir pengembangan bila terbukti tidak dipakai.
- SSR, streaming, atau Server Components. Aplikasi murni SPA.
- Migrasi Sentry. Jika observability dibutuhkan, dipilih ulang nanti.

## 4. Constraints

- Brief mengikat: React + Vite, backend Go, PostgreSQL, Redis, Docker.
- Template berlisensi MIT, aman dipakai dan dimodifikasi.
- Repo sekarang kosong kecuali `PROJECT_BRIEF.md`.
- Port harus bisa dibandingkan dengan sumber aslinya kapan saja.
- Kontrak API ditetapkan lebih dulu oleh backend P0; frontend mengikuti, bukan menebak.

## 5. Approaches

**A — Bedah di tempat (destruktif).** Clone template jadi root, ubah `package.json`
dari Next ke Vite, hapus Clerk, rename `app/` jadi routes. Cepat, tetapi tidak ada
pembanding; komponen yang terlewat baru ketahuan saat runtime.

**B — Scaffold Vite baru, salin per lapisan.** `web/` baru dari Vite, salin lapisan
yang tidak bergantung Next hampir verbatim, tulis ulang hanya lapisan routing, auth,
dan data. Clone asli disimpan sebagai referensi baca-saja untuk diff.

**C — Strangler.** Next tetap jalan sebagai acuan visual, port per fitur ke Vite
dengan pencocokan tampilan. Paling aman, paling mahal; tiga runtime berjalan bersamaan.

**Dipilih: B.** Mayoritas file (ui, styles, hooks, lib, config, types) tidak menyentuh
API Next, jadi penyalinan verbatim mempertahankan kualitas. Yang ditulis ulang terbatas
pada ~40 file routing/auth/data, dan tiap file punya padanan di referensi untuk diff.

## 6. Struktur repo

```
sumoslop/
├── web/                 # Vite SPA
├── api/                 # Go backend (fase berikutnya)
├── docs/
│   ├── superpowers/specs/
│   └── _reference/      # clone template, baca-saja, tidak ikut build
├── docker-compose.yml
└── PROJECT_BRIEF.md
```

`docs/_reference/` berisi clone template tanpa `.git`, dipakai untuk diff. Tidak
di-commit sebagai dependency; cukup salinan kerja.

## 7. Pemetaan lapisan

| Sumber (`src/`) | Perlakuan | Catatan |
|---|---|---|
| `components/ui` (71) | salin verbatim | shadcn di Base UI, tanpa Next |
| `components/themes`, `styles/` | salin verbatim | Tailwind v4, CSS-only |
| `components/layout` | salin + edit | `next/link`, `next/navigation`, Clerk |
| `components/kbar` | salin + edit | `useRouter` → `useNavigate` |
| `lib/data-table-*` | salin verbatim | murni TanStack Table |
| `lib/{utils,format,compose-refs,theme-transition,form*}`, `hooks/*` | salin + edit | sebagian kecil pakai `next/navigation` |
| `lib/{api-client,query-client,searchparams}` | tulis ulang | base URL, adapter nuqs |
| `features/*/components` | salin + edit | buang `'use client'`, perbaiki navigasi |
| `features/*/api` | tulis ulang | panggil `apiClient`, signature tetap |
| `app/**/page.tsx` | tulis ulang | jadi route module |
| `app/api/**` | buang | diganti Go |
| `middleware`, `next.config`, Sentry | buang | tidak ada padanan |

## 8. Pemetaan route

| Next | Vite |
|---|---|
| `app/page.tsx` (redirect) | `/` → redirect `/dashboard/overview` |
| `auth/sign-in`, `auth/sign-up` | `/auth/sign-in`, `/auth/sign-up` |
| `dashboard/page.tsx` (redirect) | `/dashboard` → redirect `/dashboard/overview` |
| `dashboard/overview` | `/dashboard/overview` |
| `dashboard/product` | `/dashboard/product` |
| `dashboard/product/new` | `/dashboard/product/new` |
| `dashboard/product/[productId]` | `/dashboard/product/:productId` |
| `dashboard/users` | `/dashboard/users` |
| `dashboard/react-query` | `/dashboard/react-query` |
| `dashboard/kanban` | `/dashboard/kanban` |
| `dashboard/chat` | `/dashboard/chat` |
| `dashboard/ai-chat` | `/dashboard/ai-chat` |
| `dashboard/notifications` | `/dashboard/notifications` |
| `dashboard/settings` + 4 sub | `/dashboard/settings` + sub |
| `dashboard/profile` | `/dashboard/profile` |
| `dashboard/workspaces` + `team` | `/dashboard/workspaces` + `/team` |
| `dashboard/billing` | `/dashboard/billing` |
| `dashboard/exclusive` | `/dashboard/exclusive` |
| `dashboard/elements/{states,icons}` | `/dashboard/elements/{states,icons}` |
| `dashboard/forms/{basic,advanced,multi-step,sheet-form}` | sama |
| `dashboard/not-found`, `dashboard/[...rest]` | route `*` di dalam dashboard |
| `app/not-found`, `app/error`, `global-error` | route `*` global + `errorElement` |
| `maintenance` | `/maintenance` |

Router: `createBrowserRouter` dengan satu layout root (theme + auth + query providers),
satu layout auth, satu layout dashboard (sidebar/header/kbar).

## 9. Auth

Clerk dipakai di 50 file dengan permukaan API kecil: `useUser`, `useAuth`,
`useOrganization`, `useOrganizationList`, `useClerk`, `Show`, `UserButton`,
`UserProfile`, `SignIn`, `SignUp`, `SignOutButton`, `PricingTable`,
`OrganizationList`, `OrganizationProfile`, `ClerkProvider`.

Diganti satu modul `features/auth/`:

```ts
// context.tsx
type SessionUser = { id: string; name: string; email: string; imageUrl?: string; role: 'user' | 'admin' };
type AuthContextValue = {
  user: SessionUser | null;
  isLoaded: boolean;
  isSignedIn: boolean;
  signIn(email: string, password: string): Promise<void>;
  signUp(input: SignUpInput): Promise<void>;
  signOut(): Promise<void>;
};
```

- `useUser()`, `useAuth()`, `useSession()` menjaga nama hook asli agar diff kecil.
- `show`/`protect` diganti `<Can role="admin">` berbasis RBAC dari session.
- `UserButton` diganti dropdown di `components/layout/user-nav.tsx`.
- Sign-in/sign-up jadi form sendiri (TanStack Form + Zod).
- Organisasi dipertahankan sebagai konsep: `useOrganization` mengembalikan organisasi
  dari backend. Halaman workspaces/team memakai tabel sendiri, bukan komponen Clerk.
  `OrgSwitcher` tetap di sidebar.
- `nav-config.ts` mempertahankan `requireOrg`, `permission`, `plan`; filter `use-nav.ts`
  bekerja terhadap organisasi/peran dari session sehingga halaman billing dan exclusive
  tetap tampil bergaya gated.
- PricingTable di halaman billing diganti komponen wallet + top-up (fase billing).
- `ClerkProvider` diganti `AuthProvider`.

**Transport:** `AuthProvider` membaca session dari Go.

- Saat mount: `GET /auth/session`. 200 → isi user; 401 → `isSignedIn=false`.
- `signIn` memanggil `POST /auth/login`, lalu set user dari response body.
- `signOut` memanggil `POST /auth/logout`, lalu kosongkan state.
- Cookie `HttpOnly`, `Secure`, `SameSite=Lax`, di-set server. Frontend tidak menyentuh
  token dan tidak menyimpan apa pun di `localStorage`.
- `isLoaded=false` selama request session pertama; guard menahan render sampai selesai,
  supaya tidak ada kedipan redirect ke sign-in saat refresh.
- `apiClient` memakai `credentials: 'include'`; 401 dari endpoint mana pun memicu
  `signOut` lokal + redirect, kecuali saat request session itu sendiri.

## 10. Data layer

Backend P0 sudah menyediakan endpoint nyata, jadi port langsung menempel ke REST.
Tidak ada fixtures store dan tidak ada mock auth.

- `lib/api-client.ts`: satu `fetch` wrapper. `baseURL` dari `VITE_API_URL`
  (default `http://localhost:8080/api/v1`), `credentials: 'include'`, header JSON,
  parsing envelope `{ success, time, total, data, message, errors }`, normalisasi error
  ke `ApiError`, `onUnauthorized` → `signOut` + redirect.
- Setiap `features/<fitur>/api/service.ts` mempertahankan signature aslinya
  (`getProducts(params)`, `createProduct(input)`, dst.) dan memanggil path relatif
  (`/products`) lewat `apiClient`.
- Envelope, nama filter, dan bentuk sort mengikuti backend P0. Karena backend dibuat
  lebih dulu, tabel, parser, dan kolom tinggal disesuaikan sekali.
- Server prefetch + `HydrationBoundary` + `dehydrate` (16 titik) dihapus. Ganti
  `useQuery`/`useSuspenseQuery` dengan `queryOptions` per fitur, `invalidateQueries`
  setelah mutasi.
- `nuqs` memakai adapter react-router (`nuqs/adapters/react-router/v7`, verifikasi
  versi saat implementasi). Semua state tabel tetap URL-synced.
- Halaman yang belum punya endpoint (kanban, chat, ai-chat, notifications) memakai state
  lokal atau `constants/` demo. Ditandai `TODO(api)` agar terdaftar.
- Kontrak tipe diturunkan dari response nyata. Wire selalu `snake_case`; hanya modul
  auth yang memetakan ke `camelCase` (`SessionUser.imageUrl`). Setiap `service.ts`
  memetakan list envelope backend ke bentuk yang diharapkan tabel template
  (`total_products`/`total_users`, `offset`, `limit`, `products`/`users`).
- Bila backend berubah, hanya `features/*/api/types.ts` dan mapper-nya yang ikut berubah.

## 11. Parallel routes overview

`@area_stats`, `@bar_stats`, `@pie_stats`, `@sales` menjadi empat komponen di dalam
grid overview. Masing-masing dibungkus `ErrorBoundary` + `Suspense` sendiri, sehingga
satu chart gagal tidak menjatuhkan yang lain. Efek loading bertingkat khas Next hilang;
diganti skeleton per kartu.

## 12. Tailwind, env, build

- Tailwind v4 lewat plugin `@tailwindcss/vite`; `globals.css` memakai `@import "tailwindcss"`.
- Alias `@/*` → `src/*` di `tsconfig` dan `vite.config.ts`.
- Env: `VITE_API_URL`, `VITE_APP_NAME`. Tidak ada `NEXT_PUBLIC_*`.
- Script: `dev`, `build`, `preview`, `typecheck`, `lint`, `test`.
- Deploy utama: **Cloudflare Pages** (sesuai brief). Build statis, `VITE_*` di-inject
  saat build. `web/Dockerfile` + nginx (fallback `index.html`) disediakan sebagai opsi
  self-host, bukan target utama.
- Cookie sesi hanya terkirim bila SPA dan API berbagi registrable domain. Rencana:
  `app.<domain>` + `api.<domain>`. Bila nanti dipisah, opsi cadangan adalah
  `SameSite=None; Secure` + CORS credentials, atau proxy `/api/*` lewat Pages Function.

## 13. Testing

Brief mewajibkan unit dan integration test, jadi infrastruktur disiapkan sejak fase 1:

- **Vitest** + `@testing-library/react` + `jsdom`, konfigurasi lewat `vitest/config`
  di `vite.config.ts`.
- **Unit:** `lib/data-table-*` (parser, filter, sort), `lib/format`, `apiClient`
  (envelope, error normalisasi, 401 handling), auth reducer.
- **Smoke route:** render setiap route utama dengan provider tiruan dan `apiClient`
  yang di-stub, pastikan tidak throw. Satu file, tabel route.
- **Integration frontend–backend:** satu suite kecil yang menjalankan alur login →
  dashboard terhadap API lokal (dijalankan manual, tidak di CI).
- `bun run test` masuk acceptance criteria.

## 14. Acceptance criteria

1. `tsc --noEmit` bersih.
2. `vite build` sukses.
3. `grep -rE "next/|@clerk/|next-themes" web/src` → kosong (kecuali komentar).
4. Semua route di tabel §8 merender tanpa error konsol dengan API P0 berjalan.
5. Sidebar, breadcrumb, command palette, theme switcher, tabel search/filter/sort/paginate
   berfungsi di browser.
6. Create/update/delete produk dan user menulis ke PostgreSQL dan terlihat setelah reload.
7. Auth nyata: register, login, refresh tetap masuk, logout membersihkan, guard
   mengarahkan ke `/auth/sign-in`, 401 dari API memicu sign-out.
8. `bun run test` lolos.
9. `docs/_reference/` tersedia untuk diff.

## 15. Risks

- **Base UI + React 19 di Vite.** Kemungkinan perbedaan perilaku portal/SSR. Mitigasi:
  uji komponen dialog/popover lebih dulu.
- **nuqs adapter.** Versi 2.x punya beberapa jalur adapter; salah impor = state tabel
  tidak tersinkron. Mitigasi: verifikasi satu tabel sebelum menyalin sisanya.
- **`next/image`.** Empat pemakaian. Diganti `<img>` dengan `loading="lazy"`, atau
  dihapus bila aset demo.
- **Cookie lintas origin saat dev.** Vite di `:5173`, API di `:8080` — beda origin tapi
  satu host, cookie tetap terkirim. Bila IP/host berbeda, perlu `SameSite=None; Secure`
  (butuh HTTPS) atau proxy `/api` di Vite. Mitigasi: proxy dev di `vite.config.ts`.
- **Kode mati.** Semua halaman demo diport sesuai keputusan. Risiko repo membesar;
  mitigasi berupa inventaris di `docs/reference-inventory.md` agar penghapusan akhir mudah.

## 16. Keputusan yang diambil builder

- Urutan kerja: backend P0 dulu, lapisan UI tanpa API diport paralel, lalu halaman
  ber-API disambungkan.
- Nama file route mengikuti konvensi react-router, dipilih saat implementasi dengan
  syarat konsisten.
- Envelope response mengikuti backend P0 (`success`, `time`, `total`, `data`).
- Path kanonik: baseURL memuat `/api/v1`, service memakai path relatif.
- Organisasi dan gating dipertahankan sebagai data backend, bukan dihapus.
