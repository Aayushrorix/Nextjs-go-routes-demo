# Next.js 16.5 Go Route Handlers Demo

Working examples of `route.go`, the experimental Go Route Handlers added in Next.js 16.5. A React page runs on Node.js, and the API routes under `app/api` are written in Go.

> `route.go` is experimental in Next.js 16.5 and not recommended for production yet.

## Requirements

- Node.js 20.9+ (tested on 22.23)
- Go 1.24+ on `PATH`, or set `TURBOPACK_GO` to the Go executable (tested on 1.24.7)
- Next.js 16.5.0 with Turbopack (Webpack is unsupported)

## Run it

```bash
npm install
WEBHOOK_SECRET=test-secret npm run dev
```

Open http://localhost:3000 and click the buttons, or use `curl` (below).

## What's inside

| Route | File | Shows |
| --- | --- | --- |
| `GET /api/hello` | `app/api/hello/route.go` | Minimal JSON handler |
| `GET, POST /api/items` | `app/api/items/route.go` | JSON body decoding, validation, `MaxBytesReader`, a sibling helper file (`respond.go`) |
| `GET, DELETE /api/items/:id` | `app/api/items/[id]/route.go` | Dynamic segment with `r.PathValue("id")` |
| `GET /api/docs/*` | `app/api/docs/[...slug]/route.go` | Catch-all segment, generated `ParamValues` helper |
| `GET /api/stream` | `app/api/stream/route.go` | Server-Sent Events with `http.Flusher`, disconnect handling, `MaxDuration` |
| `POST /api/webhook` | `app/api/webhook/route.go` | HMAC signature check on the raw body, runtime env vars |
| `GET /api/hash/go` | `app/api/hash/go/route.go` | CPU-heavy work in Go |
| `GET /api/hash/ts` | `app/api/hash/ts/route.ts` | The same work in a normal `route.ts`, for comparison |

`internal/store` is an ordinary Go package imported by two routes.

## Try the routes

```bash
B=http://localhost:3000
curl $B/api/hello
curl -X POST -H 'Content-Type: application/json' -d '{"name":"First"}' $B/api/items
curl $B/api/items
curl -i -X OPTIONS $B/api/items              # automatic Allow header
curl $B/api/docs/guides/a%2Fb/intro          # PathValue vs ParamValues
curl -N $B/api/stream                         # streaming
curl "$B/api/hash/go?rounds=20000"

SIG=$(printf '{"event":"paid"}' | openssl dgst -sha256 -hmac test-secret | awk '{print $2}')
curl -i -X POST -H "X-Signature: sha256=$SIG" -d '{"event":"paid"}' $B/api/webhook
```

## Production build

```bash
npm run build
WEBHOOK_SECRET=test-secret npm start
```

`next build` compiles every `route.go` into one executable under `.next/server/go-routes-*`. With `output: 'standalone'` (set in `next.config.ts`), that executable is copied into `.next/standalone`, so the server runs without Go installed:

```bash
cd .next/standalone && WEBHOOK_SECRET=test-secret node server.js
```

## Benchmark

With a production server running:

```bash
npm run bench          # BASE_URL, ROUNDS and DURATION are configurable
```

## Tested results (4 Dec 2026)

Next.js 16.5.0, Go 1.24.7, Node.js 22.23.5, Linux x64, 2 vCPUs.

**Everything below worked:** JSON responses, POST with validation (400/422), automatic `OPTIONS` (`Allow: GET, HEAD, OPTIONS, POST`) and `405` for unsupported methods, dynamic and catch-all segments, streaming with `[DONE]`, HMAC webhook (204 valid, 401 invalid), hot recompiling in `next dev`, and the standalone build with Go removed from `PATH`.

**Build output:** one 8.7 MB executable for all 7 Go routes. Build took about 7 seconds.

**Benchmark** (`next start`, 20 connections, 8 s, 20,000 SHA-256 rounds per request):

| Route | Requests/sec | p50 latency | p99 latency |
| --- | --- | --- | --- |
| `route.go` | 708 | 28 ms | 75 ms |
| `route.ts` | 34 | 478 ms | 4,793 ms |

This is a deliberately CPU-heavy test that also includes Node.js's per-call overhead for `createHash`. Expect much smaller gaps for I/O-bound routes that mostly wait on a database or API. `GET /api/hello` alone served about 4,260 requests/sec (50 connections) through the default Node.js server.

## Gotchas found while testing

1. **State is NOT shared between routes in `next dev`.** After `POST /api/items`, `GET /api/items/1` returns 404 in dev, but 200 in production. Dev compiles each route as its own process; production compiles all routes into one process, so package-level state (like `internal/store`) is shared. Never rely on in-memory state; use a database.
2. **`--experimental-new-server` fails on the npm release.** `next start --experimental-new-server` exits with "missing the Switchyard binary for linux/x64". The binary is listed in `dist/server/switchyard/targets.json` but isn't included in `next@16.5.0`. Use the default `next start` until it ships.
3. **The route package can't be `package main`.** Use `package route`; Next.js generates the entrypoint.
4. **Method functions must live in `route.go`.** Sibling files (like `respond.go`) can hold helpers, but a `GET` declared there is not registered.
5. **Go reads env vars at runtime.** `next.config` env inlining doesn't apply; set `WEBHOOK_SECRET` in the process environment.
6. **Builds target the build machine.** CGO is disabled and cross-compilation isn't supported, so build on the same OS and CPU architecture you deploy to (for example, build inside your Linux Docker image, not on a Mac).
7. **Missing Go fails quietly at startup, then loudly per request.** Without Go on `PATH`, `next dev` still starts and only warns `Could not map next/go ... spawn go ENOENT`. Every Go route then returns `500` and Turbopack writes a panic log saying `Go not found on PATH`, while `route.ts` routes keep working. Install Go 1.24+ (`brew install go` on macOS), check with `go version`, and restart `next dev`.

## Not supported yet

WebSockets, HTTP trailers, ISR, `generateStaticParams`, `output: 'export'`, Go modules that need CGO, Go workspaces, vendoring, and cross-compilation. Dependencies must already be in the Go module cache (`go mod download`) before `next build`.

## Sources

- [Next.js 16.5 release notes](https://nextjs.org/blog/next-16-5)
- [Native Languages in Next.js](https://nextjs.org/blog/native-languages-in-nextjs)
- [`route.go` API reference](https://nextjs.org/docs/app/api-reference/file-conventions/route-go)
