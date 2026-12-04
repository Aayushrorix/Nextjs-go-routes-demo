// GET /api/hash/ts?rounds=20000
// The same CPU-heavy work as /api/hash/go, written as a normal route.ts.
import { createHash } from 'node:crypto'

export const dynamic = 'force-dynamic'

export function GET(request: Request) {
  const value = Number(new URL(request.url).searchParams.get('rounds'))
  const rounds = Number.isInteger(value) && value >= 1 && value <= 1_000_000 ? value : 20_000

  let sum = createHash('sha256').update('rorix').digest()
  for (let i = 1; i < rounds; i++) {
    sum = createHash('sha256').update(sum).digest()
  }

  return Response.json({ runtime: 'node', rounds, hash: sum.toString('hex') })
}
