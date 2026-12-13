# Reference template inventory

Source: `docs/_reference` (the Next.js + Clerk dashboard template this app was ported
from). Every row states what happened to that surface in `web/`, so a later cleanup pass
can delete the reference tree without re-reading it.

Status legend: **ported** = same behaviour on this app's own API/auth; **adapted** = kept
the UI but changed the data source or gate; **unused** = deliberately not carried over.

## Pages and routes

| Feature | Source path | Status | Notes |
|---|---|---|---|
| Root redirect | `app/page.tsx` | ported | `/` → `/dashboard/overview` |
| Dashboard redirect | `app/dashboard/page.tsx` | ported | `/dashboard` → `/dashboard/overview` |
| Overview (parallel routes) | `app/dashboard/overview/**`, `app/dashboard/overview/@*_stats` | adapted | Parallel-route slots flattened into one route; charts render from `GET /reports/overview` and `GET /wallet` |
| Product list | `app/dashboard/product/page.tsx`, `features/products/**` | adapted | `GET /products`; router search params instead of nuqs; hand-rolled table |
| Product create | `app/dashboard/product/new/**` | adapted | `POST /products` |
| Product edit | `app/dashboard/product/[productId]/**` | adapted | `GET/PATCH/DELETE /products/{id}` |
| Users | `app/dashboard/users/**`, `features/users/**` | adapted | `GET /users`, `PATCH /users/{id}`; role/status dialogs only, no user CRUD |
| React Query demo | `app/dashboard/react-query/**`, `features/react-query-demo/**` | adapted | Next server prefetch dropped for a plain `useQuery` against PokéAPI |
| Kanban | `app/dashboard/kanban/**`, `features/kanban/**` | ported | Zustand store + dnd-kit, in-memory demo data |
| Chat | `app/dashboard/chat/**`, `features/chat/**` | ported | Zustand + scripted auto-replies, no backend |
| AI chat | `app/dashboard/ai-chat/**`, `features/ai-chat/**` | adapted | Streamed locally from scripted turns; the template's `ai` SDK dependency was dropped |
| Notifications | `app/dashboard/notifications/**`, `features/notifications/**` | ported | Local store, mark-as-read; header popover shares it |
| Settings shell + 4 pages | `app/dashboard/settings/**`, `features/settings/**` | adapted | Layout route + index redirect; profile and password talk to `PATCH /me` and `POST /me/password`; appearance/notifications stay local |
| Profile | `app/dashboard/profile/[[...profile]]` | adapted | Clerk `<UserProfile>` replaced by this app's profile form (name + avatar URL) |
| Workspaces | `app/dashboard/workspaces/**` | adapted | Clerk `<OrganizationList>` replaced by a card for the session organization |
| Workspaces team | `app/dashboard/workspaces/team/[[...rest]]` | adapted | Clerk `<OrganizationProfile>` replaced by a members table (session user + fixtures) |
| Billing | `app/dashboard/billing/**`, `features/wallet` | adapted | Clerk plan gate replaced by `plan` from the session; real wallet, transactions and sandbox top-up flow |
| Exclusive | `app/dashboard/exclusive/**` | adapted | Clerk organization-plan gate replaced by `plan !== 'pro'` fallback |
| Forms showcase | `app/dashboard/forms/**`, `features/forms/**` | ported | TanStack Form field infrastructure copied to `web/src/components/forms` |
| Elements: icons | `app/dashboard/elements/icons/**`, `features/elements/**` | ported | Gallery reads this app's `Icons` map |
| Elements: states | `app/dashboard/elements/states/**` | ported | Empty/error/loading gallery |
| Sign in / sign up | `app/auth/sign-in/**`, `app/auth/sign-up/**` | adapted | Clerk forms replaced by this app's auth forms |
| Not found | `app/dashboard/[...rest]/page.tsx`, `app/dashboard/not-found.tsx` | adapted | One client-side `NotFoundPage` for both levels |
| Error | `app/dashboard/error.tsx` | adapted | `ErrorPage` is the router `errorElement` |
| Maintenance | template sandbox page | ported | Standalone `/maintenance` page |

## Clerk-coupled surfaces removed

| Surface | Source path | Status | Notes |
|---|---|---|---|
| Auth provider and hooks | `app/layout.tsx`, `middleware.ts`, `features/auth/**` | adapted | `AuthProvider` owns the session from `GET /me`; `useAuth()` exposes user, plan, permissions, organization |
| Route protection | `middleware.ts`, `app/dashboard/layout.tsx` | adapted | `<RequireAuth>` in the router; API still enforces every call |
| Access gates | `<Show when={...}>`, `auth.protect()` in every page | adapted | `<Can>` for role/permission; direct `plan` checks for plan gates |
| Organization switcher | `components/org-switcher.tsx` | adapted | Renders the session organization, no switcher |
| Organization creation/management | `features/organizations/**` | unused | The API has one organization per user |
| Webhooks/clerk API routes | `app/api/**` | unused | Backend owns all writes |
| Sign-in/sign-up catch-all screens | `app/auth/**/[[...*]]` | adapted | Replaced by first-party forms |
| Clerk instrumentation | `instrumentation.ts`, `instrumentation-client.ts` | unused | Sentry/Clerk bootstrap not needed |
| Proxy/middleware | `proxy.ts` | unused | No server runtime in this app |

## Template infrastructure deliberately dropped

| Item | Source path | Status | Notes |
|---|---|---|---|
| Data-table hook cluster | `hooks/use-data-table.ts`, `lib/data-table-{features,filters,parsers,types,utils}.ts`, `lib/searchparams.ts` | unused | Depends on nuqs, which the react-router adapter cannot run under Vitest; tables are hand-rolled per feature |
| File uploader | `components/file-uploader.tsx` | unused | The ported field carries a minimal inline uploader |
| `next-themes` | dependency | unused | Replaced by `components/themes/theme-provider.tsx` + an inline `index.html` script, so no `<script>` is rendered by React |
| Form field scaffolding | `components/forms/**`, `lib/form.ts`, `lib/form-context.ts` | ported | Copied as-is |
| Kbar command bar | `components/kbar/**` | ported | Shortcuts, theme switching included |
| Remaining unused UI primitives | `components/ui/**` | ported | Kept whole, matching upstream |

## Dependencies removed during the port

`next`, `next-themes`, `@clerk/*`, `@sentry/nextjs`, `nuqs` (kept installed for the dead
data-table cluster; remove together with it), `server-only`, `react-responsive`,
`match-sorter`, `react-dropzone`, `vaul`, `lucide-react`.

## Known follow-ups

- Delete the dead data-table cluster above together with the `nuqs` dependency.
- `billingInfoContent` was dropped with the Clerk copy; restore a wallet-oriented
  infobar if the billing page ever wants one.
