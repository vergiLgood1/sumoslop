# Sumoslop web

React 19 + Vite 7 console for the Sumoslop API. Ported from the Next.js/Clerk template
in `docs/_reference` (see [`docs/reference-inventory.md`](../docs/reference-inventory.md)
for what was kept, adapted or dropped).

## Requirements

- Bun 1.4+ (the lockfile is `bun.lock`)
- The Go API on `http://localhost:8080` for anything past the sign-in screen

## Development

```bash
bun install
bun run dev          # http://localhost:5173
```

`vite.config.ts` proxies `/api` and `/sandbox` to `DEV_PROXY_TARGET` (default
`http://localhost:8080`), so the browser stays same-origin in development. Copy
`.env.example` to `.env.local` when the API is not on localhost.

## Scripts

| Script | Does |
|---|---|
| `bun run dev` | Vite dev server with HMR and the API proxy |
| `bun run build` | `tsc --noEmit` then a production build into `dist/` |
| `bun run preview` | Serve the built `dist/` locally |
| `bun run test` | Vitest + Testing Library (jsdom) |
| `bun run test:watch` | Same, in watch mode |
| `bun run typecheck` | TypeScript only |

Routes are lazy chunks, so the shell loads first and each page pulls its own feature
code on navigation.

## Environment

| Variable | When | Meaning |
|---|---|---|
| `VITE_API_URL` | build time | Base URL for API calls. Unset means `/api/v1` (same origin). |
| `DEV_PROXY_TARGET` | dev server | Origin the dev proxy forwards `/api` and `/sandbox` to. Default `http://localhost:8080`. |

`VITE_API_URL` is inlined into the bundle by Vite; changing it requires a rebuild.

## Auth and access

The API owns the session. `AuthProvider` calls `GET /me` on load and exposes `user`,
`plan`, `permissions` and `organization`. `<RequireAuth>` guards the dashboard,
`<Can role|permission>` hides controls the server would refuse anyway, and every
mutation is still authorised server-side.

## Docker

```bash
docker build -t sumoslop-web .
docker run --rm -p 8080:80 sumoslop-web
```

The image builds with Bun and serves `dist/` from nginx. Bypass the default same-origin
API path with:

```bash
docker build --build-arg VITE_API_URL=https://api.example.com/api/v1 -t sumoslop-web .
```

`nginx.conf` falls back to `index.html` for client-side routes and caches fingerprinted
assets for a year. It proxies `/api` and `/sandbox` to an `api:8080` upstream, so a
default image works next to an API container on the same Docker network; set
`VITE_API_URL` instead when the API is somewhere else.

## Layout

```
src/
  routes/          router table, layouts, pages (one file per route)
  features/        feature folders: api, components, schemas, utils
  components/      app-wide components, ui/ primitives, forms/ field kit
  lib/             api client, formatting, query client, utils
  hooks/           shared hooks
  config/          navigation and info copy
```
