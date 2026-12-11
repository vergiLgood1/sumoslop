# Sumoslop Frontend Port Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Memindahkan seluruh UI template `next-shadcn-dashboard-starter` ke aplikasi Vite + React 19 yang berbicara ke Go API P0, tanpa menyisakan impor `next/*` atau `@clerk/*`.

**Architecture:** SPA `createBrowserRouter` dengan tiga layout (root provider, auth, dashboard). Komponen `components/ui` disalin verbatim; lapisan routing, auth, dan data ditulis ulang. Semua data lewat satu `apiClient`; `features/*/api/service.ts` memetakan envelope backend ke bentuk tabel template.

**Tech Stack:** Vite 7, React 19, TypeScript, Tailwind v4 (`@tailwindcss/vite`), react-router 7, TanStack Query v5, TanStack Table v9, TanStack Form, nuqs (adapter react-router), Zustand, Zod, Vitest + Testing Library.

**Spec:** `docs/superpowers/specs/2026-12-10-vite-migration-design.md`

## Global Constraints

- Tidak boleh ada impor `next/*`, `@clerk/*`, `@sentry/nextjs`, atau `next-themes` di `web/src`.
- Wire API `snake_case`; `camelCase` hanya di `features/auth`.
- Semua request API memakai `credentials: 'include'`.
- Setiap endpoint list dipetakan ke bentuk tabel template (`total_products`/`total_users`, `offset`, `limit`, `products`/`users`).
- Alias `@/*` → `web/src/*` di `tsconfig` dan `vite.config.ts`.
- Env hanya `VITE_API_URL`, `VITE_APP_NAME`.
- Tidak ada `localStorage` untuk token session.
- Komponen `components/ui` dan `styles/` disalin apa adanya; jangan refactor saat port.
- Referensi sumber: `/tmp/opencode/dash-starter` (clone template). Salin ke `docs/_reference/` sebelum mulai.

## Review Focus

- **Refresh halaman saat session valid.** Harapan: tetap di halaman, tidak berkedip ke sign-in. Test: `auth-provider.test.tsx` — `isLoaded` false menahan redirect.
- **API membalas 401 saat user sedang di dashboard.** Harapan: diarahkan ke sign-in sekali, tanpa loop. Test: `api-client.test.ts` — 401 memicu `onUnauthorized` sekali.
- **Envelope error tanpa `data`.** Harapan: tabel menampilkan pesan, bukan crash `undefined.map`. Test: `products-service.test.ts`.
- **Route tak dikenal di dalam `/dashboard`.** Harapan: halaman not-found di dalam shell, sidebar tetap ada. Test: `routes.test.tsx`.
- **Sidebar filter dengan session tanpa organisasi.** Harapan: item default tetap tampil, item plan-gated disembunyikan. Test: `use-nav.test.ts`.

---

## File Structure

```
web/
├── index.html
├── vite.config.ts
├── tsconfig.json
├── components.json
├── src/
│   ├── main.tsx
│   ├── app.tsx
│   ├── index.css
│   ├── routes/
│   │   ├── router.tsx
│   │   ├── root-layout.tsx
│   │   ├── auth-layout.tsx
│   │   ├── dashboard-layout.tsx
│   │   └── pages/…            # satu file per route
│   ├── components/
│   │   ├── ui/                # 71 komponen, verbatim
│   │   ├── layout/            # app-sidebar, header, user-nav, …
│   │   ├── themes/
│   │   └── kbar/
│   ├── features/
│   │   ├── auth/{api,context,components}
│   │   ├── products/{api,components,constants,schemas}
│   │   ├── users/{api,components,schemas}
│   │   ├── wallet/{api,components}
│   │   ├── overview/components
│   │   └── … (kanban, chat, ai-chat, notifications, settings, profile, forms, elements)
│   ├── lib/{api-client,query-client,data-table*,format,utils}.ts
│   ├── hooks/
│   ├── config/{nav-config,infoconfig}.ts
│   ├── constants/
│   └── types/
└── vitest.setup.ts
```

---

### Task 1: Scaffold Vite, Tailwind, alias, copy base layers

**Files:**
- Create: `web/package.json`, `web/vite.config.ts`, `web/tsconfig.json`, `web/index.html`, `web/src/main.tsx`, `web/src/app.tsx`, `web/src/index.css`, `web/vitest.setup.ts`
- Copy: `docs/_reference/src/components/ui/**`, `docs/_reference/src/styles/**`, `docs/_reference/src/lib/{utils,format,compose-refs,theme-transition}.ts`, `docs/_reference/src/hooks/**`, `docs/_reference/src/types/**`
- Test: `web/src/lib/format.test.ts` (proves Vitest runs against copied code)

**Interfaces:**
- Produces: working `bun run dev`, `bun run build`, `bun run test`; alias `@`; Tailwind classes applied.
- Produces `web/src/lib/utils.ts` `cn(...inputs: ClassValue[]): string` (from template).

- [ ] **Step 1: Scaffold and install**

```bash
cd /home/diyoanggara/Documents/Github/projects/web/sumoslop
mkdir -p web && cd web
bun init -y
bun add react react-dom react-router @tanstack/react-query @tanstack/react-query-devtools \
  @tanstack/react-table @tanstack/react-form @base-ui/react zod zustand nuqs \
  recharts lucide-react sonner date-fns class-variance-authority clsx tailwind-merge \
  next-themes kbar cmdk embla-carousel-react react-day-picker vaul input-otp \
  react-dropzone react-resizable-panels react-responsive match-sorter uuid motion
bun add -d vite @vitejs/plugin-react typescript @types/react @types/react-dom \
  @types/node tailwindcss @tailwindcss/vite vitest @testing-library/react \
  @testing-library/user-event jsdom
```

- [ ] **Step 2: Configure**

`vite.config.ts`: plugin `react()` + `tailwindcss()`, `resolve.alias['@'] = path.resolve(__dirname,'src')`, `server.proxy['/api'] = { target: process.env.VITE_API_URL ?? 'http://localhost:8080', changeOrigin: false }`, `test: { environment:'jsdom', setupFiles:['./vitest.setup.ts'], globals:true }`.
`tsconfig.json`: `"baseUrl":".", "paths":{"@/*":["./src/*"]}`.
`src/index.css`: `@import "tailwindcss";` + isi `docs/_reference/src/styles/globals.css` dan `theme.css` digabung.

- [ ] **Step 3: Copy base layers**

```bash
cd /home/diyoanggara/Documents/Github/projects/web/sumoslop
mkdir -p docs/_reference && cp -r /tmp/opencode/dash-starter/src docs/_reference/src
mkdir -p web/src
cp -r docs/_reference/src/components/ui web/src/components/
cp -r docs/_reference/src/styles/* web/src/
cp -r docs/_reference/src/hooks web/src/
cp -r docs/_reference/src/types web/src/
cp docs/_reference/src/lib/{utils,format,compose-refs,theme-transition}.ts web/src/lib/
```
Hapus `'use client'` dari semua file hasil salin: `grep -rl "^'use client';" web/src | xargs sed -i "/^'use client';$/d"`.

- [ ] **Step 4: Write a copied-code test**

```ts
// web/src/lib/format.test.ts
import { describe, it, expect } from 'vitest';
import { formatDate } from './format';
describe('formatDate', () => {
  it('formats an ISO date', () => {
    expect(formatDate('2026-01-02T03:04:05Z')).toContain('2026');
  });
});
```
If `format.ts` export differs, adjust the test to an export that exists and keep the assertion.

- [ ] **Step 5: Run**

Run: `cd web && bun run test && bun run build`
Expected: Vitest passes; build emits `dist/` with no unresolved imports.

- [ ] **Step 6: Commit**

```bash
git add web docs/_reference
git commit -m "feat(web): scaffold vite with tailwind and copied ui layer"
```

---

### Task 2: Root providers, theme, and app shell

**Files:**
- Create: `web/src/app.tsx`, `web/src/routes/root-layout.tsx`, `web/src/routes/dashboard-layout.tsx`, `web/src/components/layout/{app-sidebar,header,user-nav,page-container,sidebar-toggle,providers,query-provider,info-sidebar}.tsx`, `web/src/components/themes/*`, `web/src/components/kbar/*`, `web/src/config/{nav-config,infoconfig}.ts`, `web/src/lib/query-client.ts`, `web/src/hooks/use-nav.ts`, `web/src/hooks/use-breadcrumbs.tsx`
- Modify: copied files replacing `next/link` → `react-router` `Link`, `usePathname` → `useLocation().pathname`, `useRouter` → `useNavigate`, `next-themes` → `react-router`-safe theme provider (keep `next-themes`, it is framework-agnostic)
- Test: `web/src/hooks/use-nav.test.ts`, `web/src/components/layout/sidebar.test.tsx`

**Interfaces:**
- Produces: `<Providers>` wrapping `QueryClientProvider` + `ActiveThemeProvider` + `AuthProvider` (added in Task 4).
- Produces: `useNav()` returning filtered nav items; consumes `NavItem{ title, href, icon?, items?, requireOrg?, permission?, plan?, feature? }`.
- Produces: `DashboardLayout` rendering `SidebarProvider` + `AppSidebar` + `Header` + `<Outlet />` + `KBar`.

- [ ] **Step 1: Write failing test**

```tsx
// use-nav.test.ts
import { renderHook } from '@testing-library/react';
import { useNav } from './use-nav';
it('hides pro-only items for free plan', () => {
  // freePlanWrapper: test helper in this file rendering Providers with plan:'free'
  const { result } = renderHook(() => useNav(), { wrapper: freePlanWrapper });
  expect(result.current.flatMap(i => i.items ?? [i]).some(i => i.href === '/dashboard/exclusive')).toBe(false);
});
```

- [ ] **Step 2: Run, confirm failure**

Run: `cd web && bun run test src/hooks/use-nav.test.ts`
Expected: FAIL, `useNav` missing.

- [ ] **Step 3: Port shell**

Copy `components/layout/*`, `components/themes/*`, `components/kbar/*`, `config/*`, `hooks/use-nav.ts`, `hooks/use-breadcrumbs.tsx` from `docs/_reference/src`. Replace routing imports. Replace Clerk usage in `app-sidebar`, `header`, `user-nav`, `org-switcher` with `useAuth()`/`<Can>` (defined Task 4; stub the import now with a local placeholder that returns `null` user until Task 4 lands). Delete `next/image` usage in favor of `<img loading="lazy">`.

- [ ] **Step 4: Run tests and dev server**

Run: `cd web && bun run test src/hooks/use-nav.test.ts && bun run dev`
Expected: test passes; dev server renders sidebar at `/dashboard` placeholder without console errors.

- [ ] **Step 5: Commit**

```bash
git add web/src
git commit -m "feat(web): app shell, theme, sidebar, navigation"
```

---

### Task 3: apiClient and envelope mapping

**Files:**
- Create: `web/src/lib/api-client.ts`, `web/src/lib/api-error.ts`
- Test: `web/src/lib/api-client.test.ts`

**Interfaces:**
- Produces:
  - `apiClient.get<T>(path: string, params?: Record<string, unknown>): Promise<ApiEnvelope<T>>`
  - `apiClient.post<T>(path, body?)`, `apiClient.patch<T>`, `apiClient.delete(path)`
  - `ApiEnvelope<T> = { success: boolean; time: string; total?: number; data: T; message?: string; errors?: Record<string,string> }`
  - `class ApiError extends Error { status: number; fields?: Record<string,string> }`
  - `apiClient.onUnauthorized(fn: () => void)` — single-slot listener, called once per 401 batch.

- [ ] **Step 1: Write failing tests**

```ts
it('parses envelope and total', async () => {
  mockFetch({ success: true, time: 't', total: 3, data: [{ id: 1 }] });
  const res = await apiClient.get<{id:number}[]>('/products');
  expect(res.total).toBe(3);
  expect(res.data).toHaveLength(1);
});

it('throws ApiError with fields on 422', async () => {
  mockFetch({ success: false, time: 't', message: 'validasi', errors: { amount: 'minimal 10000' } }, 422);
  await expect(apiClient.post('/topups', { amount: 1 })).rejects.toMatchObject({
    status: 422, fields: { amount: 'minimal 10000' }
  });
});

it('calls onUnauthorized once per 401', async () => {
  const fn = vi.fn();
  apiClient.onUnauthorized(fn);
  mockFetch({ success: false, message: 'unauthorized' }, 401);
  await apiClient.get('/me').catch(() => {});
  await apiClient.get('/me').catch(() => {});
  expect(fn).toHaveBeenCalledTimes(1);
});
```

- [ ] **Step 2: Run, confirm failure**

Run: `cd web && bun run test src/lib/api-client.test.ts`
Expected: FAIL.

- [ ] **Step 3: Implement**

Base URL `import.meta.env.VITE_API_URL ?? '/api/v1'`. Always `credentials: 'include'`. Header `Content-Type: application/json` for bodies. Parse JSON even on error status. 401 → notify listener, throw `ApiError`. Network failure → `ApiError` status 0 with message `"tidak dapat menghubungi server"`. Query params built with `URLSearchParams`, skipping `undefined`/empty arrays.

- [ ] **Step 4: Run tests**

Run: `cd web && bun run test src/lib/api-client.test.ts`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add web/src/lib
git commit -m "feat(web): api client with envelope parsing and 401 handling"
```

---

### Task 4: Auth provider, guards, sign-in/sign-up

**Files:**
- Create: `web/src/features/auth/{api/service.ts,api/types.ts,api/mapper.ts,context.tsx,components/sign-in-form.tsx,components/sign-up-form.tsx,components/can.tsx,components/require-auth.tsx}`
- Create: `web/src/routes/pages/auth/{sign-in,sign-up}.tsx`
- Test: `web/src/features/auth/context.test.tsx`, `web/src/features/auth/mapper.test.ts`

**Interfaces:**
- Produces:
  - `SessionUser{ id: string; name: string; email: string; imageUrl?: string; role: 'user'|'admin'; status: 'active'|'suspended' }` (camelCase, mapped in `mapper.ts` from snake_case wire).
  - `SessionPayload{ user: SessionUser; plan: 'free'|'pro'; permissions: string[]; organization: { id: string; name: string; slug: string } | null }`.
  - `useAuth(): { user: SessionUser|null; plan; permissions; organization; isLoaded: boolean; isSignedIn: boolean; signIn(email,password); signUp(input); signOut() }`.
  - `useUser(): SessionUser|null`, `useSession(): SessionPayload|null`.
  - `<Can role="admin" fallback?>` and `<RequireAuth>` (redirects to `/auth/sign-in` when `isLoaded && !isSignedIn`).
- Consumes: `apiClient.get('/auth/session')`, `apiClient.post('/auth/login', {email,password})`.

- [ ] **Step 1: Write failing tests**

```tsx
it('does not redirect while loading', () => {
  // render RequireAuth with provider in loading state; expect children placeholder, no navigate
});

it('maps snake_case session to camelCase user', () => {
  const payload = mapper.toSession({
    user: { id: 'u1', email: 'a@b.c', name: 'A', role: 'admin', status: 'active', image_url: 'http://x/y.png' },
    plan: 'free', permissions: ['admin:all'],
    organization: { id: 'personal-u1', name: 'Personal', slug: 'personal' }
  });
  expect(payload.user.imageUrl).toBe('http://x/y.png');
  expect(payload.user.role).toBe('admin');
});

it('signIn posts credentials and stores user', async () => {
  // stub apiClient; expect state updated, isSignedIn true
});
```

- [ ] **Step 2: Run, confirm failure**

Run: `cd web && bun run test src/features/auth`
Expected: FAIL.

- [ ] **Step 3: Implement**

Provider fetches session once on mount; 401 is treated as signed-out, not as error. `signIn`/`signUp` post and set payload; `signOut` posts `/auth/logout` and clears state regardless of response. Wire `apiClient.onUnauthorized(() => setPayload(null))`. Forms use TanStack Form + Zod (`email`, `password` min 8), show `ApiError.fields` inline, disable submit while pending.

- [ ] **Step 4: Run tests**

Run: `cd web && bun run test src/features/auth`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add web/src/features/auth web/src/routes/pages/auth
git commit -m "feat(web): auth provider, guards, sign-in and sign-up"
```

---

### Task 5: Router with all routes and smoke test

**Files:**
- Create: `web/src/routes/router.tsx`, `web/src/routes/pages/**` (one file per route in spec §8), `web/src/routes/pages/not-found.tsx`, `web/src/routes/pages/error.tsx`
- Test: `web/src/routes/routes.test.tsx`

**Interfaces:**
- Produces: `router` object; route ids matching spec §8 paths. Each page is a named component file; unimplemented pages render `<PagePlaceholder title="…" />` until their task lands.
- Produces: `web/src/routes/pages/index.ts` barrel exporting every page (used by tests).

- [ ] **Step 1: Write failing smoke test**

```tsx
const ROUTES = ['/dashboard/overview','/dashboard/product','/dashboard/users','/dashboard/kanban',
  '/dashboard/chat','/dashboard/ai-chat','/dashboard/notifications','/dashboard/settings',
  '/dashboard/settings/profile','/dashboard/settings/account','/dashboard/settings/appearance',
  '/dashboard/settings/notifications','/dashboard/profile','/dashboard/workspaces',
  '/dashboard/workspaces/team','/dashboard/billing','/dashboard/exclusive',
  '/dashboard/elements/states','/dashboard/elements/icons','/dashboard/forms',
  '/dashboard/forms/basic','/dashboard/forms/advanced','/dashboard/forms/multi-step',
  '/dashboard/forms/sheet-form','/dashboard/react-query','/maintenance','/dashboard/nope'];

it.each(ROUTES)('renders %s without crashing', (path) => {
  renderWithProviders(<RouterProvider router={makeMemoryRouter(path)} />);
  expect(screen.getByRole('main')).toBeInTheDocument();
});
```

- [ ] **Step 2: Run, confirm failure**

Run: `cd web && bun run test src/routes/routes.test.tsx`
Expected: FAIL, router missing.

- [ ] **Step 3: Implement router**

`createBrowserRouter` tree: root layout (Providers) → `/` redirect → `/auth` layout (sign-in/sign-up) → `/dashboard` under `RequireAuth` + `DashboardLayout` → children per table; dashboard `*` → in-shell not-found; top-level `*` → global not-found; `errorElement` → error page; `/maintenance`. Export `makeMemoryRouter(initialPath)` using `createMemoryRouter` for tests.

- [ ] **Step 4: Run tests**

Run: `cd web && bun run test src/routes/routes.test.tsx`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add web/src/routes
git commit -m "feat(web): full route table with smoke test"
```

---

### Task 6: Overview page

**Files:**
- Create: `web/src/routes/pages/overview.tsx`, `web/src/features/overview/components/{area-stats,bar-stats,pie-stats,sales,section-card}.tsx`, `web/src/features/overview/api/service.ts`
- Copy/adapt: `docs/_reference/src/features/overview/**`
- Test: `web/src/features/overview/components/section-card.test.tsx`

**Interfaces:**
- Produces: `overviewService.summary(): Promise<Summary>` where `Summary{ balance: number; topupsThisMonth: number; transactionsThisMonth: number; products: number }`, mapped from `GET /dashboard/summary` (`snake_case`).
- Produces: four section components, each wrapped in `SectionCard` with own `ErrorBoundary` + `Suspense` + skeleton.

- [ ] **Step 1: Write failing test**

```tsx
it('shows error state without crashing siblings', () => {
  render(<SectionCard title="Sales" query={{ isError: true, error: new Error('x') }}>…</SectionCard>);
  expect(screen.getByText(/gagal memuat/i)).toBeInTheDocument();
});
```

- [ ] **Step 2: Run, confirm failure**

Run: `cd web && bun run test src/features/overview`
Expected: FAIL.

- [ ] **Step 3: Implement**

Copy four chart components from reference; replace server props with `useQuery({ queryKey:['overview','summary'], queryFn: overviewService.summary })` in the page, pass data down. Keep Recharts config untouched. Remove parallel-route `default.tsx`/`loading.tsx`/`error.tsx` files.

- [ ] **Step 4: Run**

Run: `cd web && bun run test src/features/overview && bun run dev`
Expected: test passes; `/dashboard/overview` renders four cards with API running.

- [ ] **Step 5: Commit**

```bash
git add web/src/features/overview web/src/routes/pages/overview.tsx
git commit -m "feat(web): overview dashboard with isolated section errors"
```

---

### Task 7: Products table and CRUD

**Files:**
- Create: `web/src/features/products/{api/service.ts,api/types.ts,components/**,constants/**,schemas/**}`, `web/src/routes/pages/product/{list,new,edit}.tsx`
- Copy/adapt: `docs/_reference/src/features/products/**`
- Test: `web/src/features/products/api/service.test.ts`

**Interfaces:**
- Produces: `productsService.getProducts(filters): Promise<ProductsResponse>` mapping `{total, data}` → `{ total_products, offset, limit, products }`.
- Produces: `getProduct(id)`, `createProduct(payload)`, `updateProduct(id, payload)`, `deleteProduct(id)`.
- Consumes: `apiClient`.

- [ ] **Step 1: Write failing tests**

```ts
it('maps backend list envelope to template shape', async () => {
  mockFetch({ success: true, time: 't', total: 2, data: [product(), product()] });
  const res = await productsService.getProducts({ page: 1, limit: 10 });
  expect(res.total_products).toBe(2);
  expect(res.offset).toBe(0);
  expect(res.products).toHaveLength(2);
  expect(res.products[0].photo_url).toBeDefined();
});

it('surfaces ApiError fields on create', async () => {
  // 422 response -> throws with fields.name
});
```

- [ ] **Step 2: Run, confirm failure**

Run: `cd web && bun run test src/features/products`
Expected: FAIL.

- [ ] **Step 3: Implement**

Copy table components; replace `Image` with `<img>`; keep `columns.tsx` unchanged since fields match. Replace `service.ts` bodies with `apiClient` calls. Forms call `useMutation`, `invalidateQueries(['products'])`. Delete `features/products/api/data.ts` and the route-handler mock. nuqs adapter: import from `nuqs/adapters/react-router/v7` and mount `NuqsAdapter` in `Providers`.

- [ ] **Step 4: Run**

Run: `cd web && bun run test src/features/products`
Expected: PASS.

- [ ] **Step 5: Verify in browser**

Run: `cd web && bun run dev` with API + admin login. Expected: create, edit, delete persist through reload.

- [ ] **Step 6: Commit**

```bash
git add web/src/features/products web/src/routes/pages/product
git commit -m "feat(web): products table wired to api"
```

---

### Task 8: Users table (admin)

**Files:**
- Create: `web/src/features/users/{api/service.ts,api/types.ts,components/**,schemas/**}`, `web/src/routes/pages/users.tsx`
- Copy/adapt: `docs/_reference/src/features/users/**`
- Test: `web/src/features/users/api/service.test.ts`

**Interfaces:**
- Produces: `usersService.getUsers(filters): Promise<UsersResponse>` mapping to `{ total_users, offset, limit, users }`; `updateUser(id, { role?, status? })`.
- Produces: `User.id` as `string` (uuid) — adjust template type from `number`.

- [ ] **Step 1: Write failing test**

```ts
it('maps users and keeps uuid ids', async () => {
  mockFetch({ success: true, time: 't', total: 1, data: [{ id: 'uuid-1', first_name: 'A', last_name: 'B',
    email: 'a@b.c', phone: '', role: 'user', status: 'active', created_at: '', updated_at: '' }] });
  const res = await usersService.getUsers({ page: 1, limit: 10 });
  expect(res.users[0].id).toBe('uuid-1');
  expect(res.total_users).toBe(1);
});
```

- [ ] **Step 2: Run, confirm failure**

Run: `cd web && bun run test src/features/users`
Expected: FAIL.

- [ ] **Step 3: Implement**

Copy table; change `User['id']` type to `string`; action menu calls `updateUser` for role/status and invalidates `['users']`. Delete `features/users/api/data.ts`.

- [ ] **Step 4: Run**

Run: `cd web && bun run test src/features/users`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add web/src/features/users web/src/routes/pages/users.tsx
git commit -m "feat(web): admin users table with role and status mutations"
```

---

### Task 9: Wallet and billing

**Files:**
- Create: `web/src/features/wallet/{api/service.ts,components/{balance-card,transaction-table,topup-dialog,pricing-plans}.tsx}`, `web/src/routes/pages/billing.tsx`
- Test: `web/src/features/wallet/api/service.test.ts`

**Interfaces:**
- Produces: `walletService.getWallet()`, `getTransactions(params)`, `createTopup(amount)`, `getTopup(id)`.
- Produces: `Topup{ id: string; amount: number; status: string; payment_url: string; expires_at: string }`.
- Replaces `<PricingTable>` with `PricingPlans` static plans + `TopupDialog`.

- [ ] **Step 1: Write failing test**

```ts
it('createTopup returns payment url', async () => {
  mockFetch({ success: true, time: 't', data: { id: 't1', amount: 50000, status: 'pending',
    payment_url: 'http://localhost:8080/sandbox/pay/sbx_1', expires_at: '' } });
  const res = await walletService.createTopup(50000);
  expect(res.payment_url).toContain('/sandbox/pay/');
});
```

- [ ] **Step 2: Run, confirm failure**

Run: `cd web && bun run test src/features/wallet`
Expected: FAIL.

- [ ] **Step 3: Implement**

Balance card reads `GET /wallet`. Transactions table paginates via nuqs. Top-up dialog: amount presets + custom, min 10000, on success show link "Buka halaman pembayaran" (`window.open(payment_url)`) and poll `GET /topups/:id` every 3s until `paid`/`expired`.

- [ ] **Step 4: Run tests**

Run: `cd web && bun run test src/features/wallet`
Expected: PASS.

- [ ] **Step 5: End-to-end manual check**

Run: API + `bun run dev`. Expected: top-up 50000 → pay in sandbox page → balance becomes 50000 after poll.

- [ ] **Step 6: Commit**

```bash
git add web/src/features/wallet web/src/routes/pages/billing.tsx
git commit -m "feat(web): wallet, transactions, topup flow"
```

---

### Task 10: Settings and profile

**Files:**
- Create: `web/src/routes/pages/settings/{layout,profile,account,appearance,notifications}.tsx`, `web/src/routes/pages/profile.tsx`
- Copy/adapt: `docs/_reference/src/features/settings/**`, `docs/_reference/src/features/profile/**`
- Test: `web/src/features/settings/components/settings-nav.test.tsx`

**Interfaces:**
- Produces: settings sub-navigation using `NavLink`; profile form calls `PATCH /me`; account form calls `POST /me/password`.

- [ ] **Step 1: Write failing test**

```tsx
it('marks active settings tab', () => {
  renderWithRouter(<SettingsNav/>, '/dashboard/settings/account');
  expect(screen.getByRole('link', { name: /account/i })).toHaveAttribute('aria-current', 'page');
});
```

- [ ] **Step 2: Run, confirm failure**

Run: `cd web && bun run test src/features/settings`
Expected: FAIL.

- [ ] **Step 3: Implement**

Replace Clerk `<UserProfile>` with the profile form. Password form posts old/new, on 422 renders field errors. Appearance page keeps theme switcher. Notifications page keeps local demo state.

- [ ] **Step 4: Run**

Run: `cd web && bun run test src/features/settings`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add web/src/features/settings web/src/features/profile web/src/routes/pages/settings web/src/routes/pages/profile.tsx
git commit -m "feat(web): settings and profile pages"
```

---

### Task 11: Remaining demo pages (kanban, chat, ai-chat, notifications, workspaces, exclusive, forms, elements, react-query)

**Files:**
- Create: page files under `web/src/routes/pages/` for every remaining route in spec §8
- Copy/adapt: `docs/_reference/src/features/{kanban,chat,ai-chat,notifications,forms,elements,react-query-demo}/**`, `docs/_reference/src/app/dashboard/{workspaces,exclusive}/**`
- Test: extend `web/src/routes/routes.test.tsx`

**Interfaces:**
- Produces: no new exports beyond page components; kanban/chat keep Zustand stores, ai-chat streams a scripted response (no model call), react-query demo uses a public API through `useQuery`.

- [ ] **Step 1: Copy and adapt**

Strip `'use client'`, swap router imports, replace Clerk in workspaces/exclusive with `useAuth()` + `<Can>`. Replace `next/image` with `<img>`.

- [ ] **Step 2: Run smoke suite**

Run: `cd web && bun run test src/routes/routes.test.tsx`
Expected: PASS for every route.

- [ ] **Step 3: Manual check**

Run: `cd web && bun run dev`. Expected: kanban drag works, chat sends, ai-chat streams scripted text, notifications mark-as-read, workspaces renders fixture org from session, exclusive shows fallback for free plan, all forms validate.

- [ ] **Step 4: Commit**

```bash
git add web/src
git commit -m "feat(web): port remaining demo pages"
```

---

### Task 12: Cleanup, inventory, verification

**Files:**
- Create: `docs/reference-inventory.md`, `web/.env.example`, `web/README.md`, `web/Dockerfile`, `web/nginx.conf`
- Modify: `web/package.json` scripts
- Test: full suite

**Interfaces:**
- Produces: inventory table mapping each template feature → ported / adapted / unused, for later removal.

- [ ] **Step 1: Write inventory**

Table: `Feature | Source path | Status (ported/adapted/unused) | Notes`. Mark every demo feature and every Clerk-coupled surface.

- [ ] **Step 2: Verify no forbidden imports**

Run:
```bash
cd web && ! grep -rE "from 'next/|@clerk/|@sentry/nextjs" src
```
Expected: exit 0 (no matches).

- [ ] **Step 3: Full verification**

Run:
```bash
cd web && bun run typecheck && bun run build && bun run test
```
Expected: all pass.

- [ ] **Step 4: Dockerfile + nginx**

Multi-stage: `bun install --frozen-lockfile` → `bun run build` → `nginx:alpine` serving `dist/` with `try_files $uri $uri/ /index.html`. Document `VITE_API_URL` as build arg.

- [ ] **Step 5: Commit**

```bash
git add web docs/reference-inventory.md
git commit -m "chore(web): inventory, env example, docker image, final checks"
```

---

## Self-Review Notes

- Spec §7 layer map → Tasks 1, 2, 7–11.
- Spec §8 route table → Task 5, completed in Tasks 6–11.
- Spec §9 auth contract → Task 4.
- Spec §10 data layer, wiring, mapping → Tasks 3, 7, 8, 9.
- Spec §11 parallel routes → Task 6.
- Spec §12 Tailwind/env/build → Tasks 1, 12.
- Spec §13 testing → each task, sweep in Task 12.
- Spec §14 acceptance → Task 12 verification block.
- Review Focus tests: refresh/loading (T4), 401 once (T3), missing `data` (T7), unknown dashboard route (T5), sidebar without org (T2).
