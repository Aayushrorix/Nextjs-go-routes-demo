// Compares /api/hash/go and /api/hash/ts against a running server.
// Usage: npm run build && npm start   (in another terminal)
//        npm run bench
import autocannon from 'autocannon'

const base = process.env.BASE_URL ?? 'http://localhost:3000'
const rounds = process.env.ROUNDS ?? '20000'
const duration = Number(process.env.DURATION ?? 10)

async function run(name, path) {
  const result = await autocannon({
    url: `${base}${path}?rounds=${rounds}`,
    connections: 20,
    duration,
  })
  return {
    route: name,
    'req/s': Math.round(result.requests.average),
    'p50 ms': result.latency.p50,
    'p99 ms': result.latency.p99,
    errors: result.errors + result.non2xx,
  }
}

const rows = []
for (const [name, path] of [['route.go', '/api/hash/go'], ['route.ts', '/api/hash/ts']]) {
  // Warm up so the first compile/start isn't measured.
  await fetch(`${base}${path}?rounds=${rounds}`)
  rows.push(await run(name, path))
}
console.table(rows)
