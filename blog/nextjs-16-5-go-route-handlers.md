---
title: "Next.js 16.5 Go Route Handlers: How route.go Works"
description: "A hands-on guide to route.go in Next.js 16.5: setup, real Go handlers for JSON, dynamic segments, streaming and webhooks, production builds, benchmarks, and the current limitations."
slug: nextjs-16-5-go-route-handlers-route-go
tags: [nextjs, go, golang, app-router, turbopack]
---

# Next.js 16.5 Go Route Handlers: How route.go Works

Next.js 16.5 lets you write App Router API endpoints in Go. Instead of `route.ts`, you drop a `route.go` file into `app/`, export functions named `GET`, `POST` and so on, and Next.js compiles them into a native executable that sits next to your Node.js server.

Most early coverage repeats the release notes. This post walks through a working demo app with seven Go routes, shows what each one teaches, and lists the things that broke or surprised me while testing.

> **Experimental:** `route.go` is behind `experimental.goRoutes` in Next.js 16.5 and is not recommended for production yet.

The full demo is on GitHub: **[link to your repo]**

## What route.go actually is

A Go Route Handler is a plain Go `net/http` handler that lives in the App Router file tree:

```go
// app/api/hello/route.go
package route

import (
	"encoding/json"
	"net/http"
	"runtime"
)

func GET(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Hello from Go!",
		"go":      runtime.Version(),
	})
}
```

That file serves `GET /api/hello`. There is no router to register and no `main` function to write. Next.js generates the entrypoint and the method dispatch for you.

Everything else in your app is unchanged: React rendering, `route.ts` handlers and Pages Router pages still run on Node.js. Go only handles the routes you write in Go.

## Requirements

- **Next.js 16.5 with Turbopack.** Webpack is not supported.
- **Go 1.24 or newer** on your `PATH`, or the `TURBOPACK_GO` environment variable pointing at the Go executable.
- Go is needed for `next dev` and `next build`. `next start` runs the already-compiled executable, so your production server does not need Go.

If Go is missing, you won't get a friendly error page. On my first run, `next dev` printed:

```
⚠ Could not map next/go to the installed Next.js in .../go.mod: spawn go ENOENT
```

Every Go route then returned a `500` and Turbopack wrote a panic log, while the TypeScript routes kept working. The panic log has the real reason: `Go not found on PATH; install Go 1.24 or newer`. If all your Go routes return 500, run `go version` first.

## Setup

Turn on the experiment in `next.config.ts`:

```ts
import type { NextConfig } from 'next'

const nextConfig: NextConfig = {
  output: 'standalone', // optional, explained in the deployment section
  experimental: {
    goRoutes: true,
  },
}

export default nextConfig
```

If your routes import shared Go packages (or SDK packages such as `next/go/proxy`), add a Go module at the project root:

```
module example.com/nextjs-go-routes-demo

go 1.24
```

`next dev` and `next build` add a `next/go` requirement and a local `replace` to this `go.mod` that points at the SDK inside your installed `next` package. Commit those changes.

## The rules of a route.go file

These are the conventions that tripped me up, straight from the API reference and confirmed in testing:

1. **The package is `package route`, not `package main`.** Next.js imports your route directory as a package and generates `main` itself.
2. **Method functions must be in `route.go`.** Each one has the signature `func(w http.ResponseWriter, r *http.Request)`. You can put helpers in sibling files in the same folder, but a `GET` declared in a sibling file is silently not registered.
3. **`HEAD` and `OPTIONS` come for free.** `HEAD` falls back to `GET` with the body suppressed. `OPTIONS` returns `204` with an `Allow` header. Any other method you didn't define gets a `405`.
4. **Don't create `zz_next_route_*.go` files.** That name is reserved for generated code.

## Seven routes, seven lessons

Here is what each route in the demo shows.

| Route | File | Shows |
| --- | --- | --- |
| `GET /api/hello` | `app/api/hello/route.go` | Minimal JSON handler |
| `GET, POST /api/items` | `app/api/items/route.go` | JSON decoding, validation, sibling helper file |
| `GET, DELETE /api/items/:id` | `app/api/items/[id]/route.go` | Dynamic segment |
| `GET /api/docs/*` | `app/api/docs/[...slug]/route.go` | Catch-all segment and `ParamValues` |
| `GET /api/stream` | `app/api/stream/route.go` | Server-Sent Events and `MaxDuration` |
| `POST /api/webhook` | `app/api/webhook/route.go` | HMAC verification, runtime env vars |
| `GET /api/hash/go` | `app/api/hash/go/route.go` | CPU-heavy work for benchmarking |

### 1. JSON bodies, validation and sibling files

```go
// app/api/items/route.go
package route

import (
	"encoding/json"
	"net/http"
	"strings"

	"example.com/nextjs-go-routes-demo/internal/store"
)

func GET(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, store.List())
}

func POST(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name string `json:"name"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1 MB limit
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}
	name := strings.TrimSpace(input.Name)
	if name == "" {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "name is required"})
		return
	}
	writeJSON(w, http.StatusCreated, store.Create(name))
}
```

`writeJSON` lives in `app/api/items/respond.go`, a sibling file in the same `route` package. `store` is an ordinary Go package under `internal/store`, imported by its module path. Both work exactly as they would in any Go project.

Because this route defines `GET` and `POST`, an `OPTIONS` request returns `Allow: GET, HEAD, OPTIONS, POST` without any extra code:

```bash
curl -i -X OPTIONS http://localhost:3000/api/items
```

### 2. Dynamic segments with r.PathValue

A folder named `[id]` becomes a path value you read with Go's standard `r.PathValue`:

```go
// app/api/items/[id]/route.go
func GET(w http.ResponseWriter, r *http.Request) {
	item, ok := store.Get(r.PathValue("id"))
	if !ok {
		notFound(w)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(item)
}
```

Bracketed folder names aren't valid Go import paths, but that doesn't matter: Next.js compiles each route from a virtual directory and maps errors back to your real files.

### 3. Catch-all segments and ParamValues

For `[...slug]`, `r.PathValue("slug")` joins all segments with `/`. That loses information when a segment itself contains an encoded slash. Next.js generates a `ParamValues` helper in your route package to solve this:

```go
// app/api/docs/[...slug]/route.go
func GET(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"pathValue":   r.PathValue("slug"),
		"paramValues": ParamValues(r, "slug"),
	})
}
```

```bash
curl http://localhost:3000/api/docs/guides/a%2Fb/intro
# {"paramValues":["guides","a/b","intro"],"pathValue":"guides/a/b/intro"}
```

`pathValue` can't tell `a%2Fb` apart from two segments. `ParamValues` can.

One catch: `ParamValues` only exists when the route runs through Next.js. Plain `go test` or `go run` on the route folder won't find it.

### 4. Streaming and MaxDuration

Go's `http.Flusher` works for streaming. This route sends Server-Sent Events one word at a time and stops as soon as the client disconnects:

```go
// app/api/stream/route.go
const MaxDuration = 30 // seconds, read statically by Next.js

func GET(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unavailable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache, no-transform")

	words := strings.Fields("Hello from a Go Route Handler streaming inside Next.js")
	ticker := time.NewTicker(150 * time.Millisecond)
	defer ticker.Stop()

	for _, word := range words {
		select {
		case <-r.Context().Done():
			return // client went away
		case <-ticker.C:
			fmt.Fprintf(w, "data: %s\n\n", word)
			flusher.Flush()
		}
	}
	fmt.Fprint(w, "data: [DONE]\n\n")
	flusher.Flush()
}
```

`MaxDuration` is the Go equivalent of `export const maxDuration` in `route.ts`. The rules are strict because Next.js reads it from the source without running your code:

- It must be a positive integer literal in seconds, as a `const` or `var`.
- It can be untyped or an integer type like `int`.
- `time.Duration` is a build error, because Go would read `30` as 30 nanoseconds.
- Arithmetic, function calls and env reads are build errors.

### 5. Webhooks and environment variables

Signature checks need the raw body, so read it with `io.ReadAll` before parsing:

```go
// app/api/webhook/route.go
func POST(w http.ResponseWriter, r *http.Request) {
	secret := os.Getenv("WEBHOOK_SECRET")
	if secret == "" {
		http.Error(w, "WEBHOOK_SECRET is not set", http.StatusInternalServerError)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	given, err := hex.DecodeString(strings.TrimPrefix(r.Header.Get("X-Signature"), "sha256="))
	if err != nil {
		http.Error(w, "invalid signature", http.StatusUnauthorized)
		return
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	if !hmac.Equal(given, mac.Sum(nil)) {
		http.Error(w, "invalid signature", http.StatusUnauthorized)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
```

Note `os.Getenv`. Go handlers read the real process environment at runtime. The `env` option in `next.config` inlines values into JavaScript bundles only, so it has no effect on Go. Set secrets in the environment of the server process.

Test it with:

```bash
SIG=$(printf '{"event":"paid"}' | openssl dgst -sha256 -hmac test-secret | awk '{print $2}')
curl -i -X POST -H "X-Signature: sha256=$SIG" -d '{"event":"paid"}' \
  http://localhost:3000/api/webhook
```

## Dev vs production: one process or many?

This is the most important behavior difference, and it caught me out.

- **`next dev` compiles each route on its own**, so editing one route recompiles only that route. Each route also runs as its own process.
- **`next build` compiles every `route.go` into one executable**, and `next start` runs it as one process that serves all Go routes.

The demo's `internal/store` keeps items in memory. In production, `POST /api/items` followed by `GET /api/items/1` returns the item, because both routes share the store. In `next dev`, the same request returns `404`, because each route has its own copy of the store.

Two takeaways:

1. **Don't rely on in-memory state.** Use a database or cache for anything that matters.
2. **Package-level side effects run once for every route at startup in production.** Registering the same pattern on `http.DefaultServeMux`, the same `flag`, or the same global metric from two routes will conflict. One compile error, or one failing `init`, takes down every Go route, not just one.

## Production build and deployment

```bash
npm run build
WEBHOOK_SECRET=test-secret npm start
```

In my build, all seven Go routes compiled into one 8.7 MB executable under `.next/server/`, and the build took about 7 seconds.

With `output: 'standalone'`, Next.js copies that executable into `.next/standalone` with its permissions intact, so you can deploy without a Go toolchain:

```bash
cd .next/standalone && WEBHOOK_SECRET=test-secret node server.js
```

I confirmed this works with Go removed from `PATH`.

**Build on the platform you deploy to.** Builds target the build machine's OS and CPU architecture with CGO disabled, and cross-compilation is not supported. If you deploy to Linux containers, run `next build` inside the Linux image, not on your Mac.

For platform deployments through an adapter, the adapter must support `runtime: 'go'`.

## Benchmark: Go vs TypeScript for CPU-heavy work

The demo has two routes that do the same work, 20,000 rounds of SHA-256: one in `route.go` and one in `route.ts`. I ran them with `autocannon` against `next start` (20 connections, 8 seconds).

Test machine: Next.js 16.5.0, Go 1.24.7, Node.js 22.23.5, Linux x64, 2 vCPUs.

| Route | Requests/sec | p50 latency | p99 latency |
| --- | --- | --- | --- |
| `route.go` | 708 | 28 ms | 75 ms |
| `route.ts` | 34 | 478 ms | 4,793 ms |

That's roughly 20 times the throughput. Before you quote that number, know where it comes from:

- This test is deliberately CPU-bound. It also includes the per-call overhead of Node's `createHash`, which Go doesn't pay.
- Most real API routes spend their time waiting on a database or another API. For those, expect a much smaller gap.
- For comparison, the minimal `GET /api/hello` served about 4,260 requests/sec at 50 connections through the default `next start` server.

The honest pitch for `route.go` is this: if a route is CPU-heavy (hashing, image or data processing, parsing), or you already have Go code you want to reuse, you can now run it inside your Next.js app without a separate service.

### What about the new server?

Next.js 16.5 also has `next start --experimental-new-server`, which can route requests to Go directly instead of going through Node.js. On the npm release of `next@16.5.0` it fails with "missing the Switchyard binary for linux/x64". The binary is listed in `dist/server/switchyard/targets.json` but not included in the package. Use the default `next start` until it ships.

## Current limitations

As of Next.js 16.5, these are not supported:

- WebSockets and HTTP trailers
- ISR, `generateStaticParams`, and `output: 'export'` (Go routes always run dynamically)
- JavaScript segment config such as `dynamic`, `revalidate` and `runtime` (only `MaxDuration` applies)
- Go modules that need CGO
- Go workspaces, vendoring, source symlinks, versioned module replacements and cross-compilation
- Downloading dependencies at build time: run `go mod download` before `next build`
- Runtime file reads aren't traced into the build, so use `go:embed` for assets
- `page.go`, `layout.go` and Go Pages Router API routes

A Go route also can't share its URL with another Route Handler or page. The same experiment enables `proxy.go`, Go's version of `proxy.ts`, which deserves its own post.

## Should you use it?

Not in production yet. It's experimental, and one crash or failed `init` affects every Go route at once.

It's worth trying now if:

- You have CPU-bound endpoints that are slow in Node.js.
- You already maintain Go code and run it as a separate service only because your frontend is Next.js.
- You want to learn where Next.js is heading: `route.go` is part of a broader push to support native languages inside Next.js.

Clone the demo, run `npm install && WEBHOOK_SECRET=test-secret npm run dev`, and try the routes yourself.

## Sources

- [Next.js 16.5 release notes](https://nextjs.org/blog/next-16-5)
- [Native Languages in Next.js](https://nextjs.org/blog/native-languages-in-nextjs)
- [`route.go` API reference](https://nextjs.org/docs/app/api-reference/file-conventions/route-go)
