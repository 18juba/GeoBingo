import type { H3Event } from 'h3'

interface Bucket {
  tokens: number
  lastSeen: number
}

const MAX_BUCKETS = 10_000
const IDLE_TTL_MS = 10 * 60 * 1000
const buckets = new Map<string, Bucket>()

function clientIP(event: H3Event): string {
  const trustProxy = process.env.NUXT_TRUST_PROXY === 'true'
  if (trustProxy) {
    const xff = getHeader(event, 'x-forwarded-for')
    if (xff) {
      const first = xff.split(',')[0]?.trim()
      if (first) return first
    }
    const realIP = getHeader(event, 'x-real-ip')?.trim()
    if (realIP) return realIP
  }
  return event.node.req.socket?.remoteAddress || 'unknown'
}

function evictStale(now: number) {
  const cutoff = now - IDLE_TTL_MS
  for (const [key, bucket] of buckets) {
    if (bucket.lastSeen < cutoff) buckets.delete(key)
  }
  if (buckets.size >= MAX_BUCKETS) {
    const oldest = buckets.keys().next().value
    if (oldest) buckets.delete(oldest)
  }
}

export function enforceRateLimit(event: H3Event, scope: string, maxRequests: number, windowMs: number) {
  if (process.env.NUXT_RATE_LIMIT_DISABLED === 'true' || maxRequests <= 0 || windowMs <= 0) return
  const now = Date.now()
  const key = `${scope}:${clientIP(event)}`
  const refillPerMs = maxRequests / windowMs

  let bucket = buckets.get(key)
  if (!bucket) {
    if (buckets.size >= MAX_BUCKETS) evictStale(now)
    bucket = { tokens: maxRequests, lastSeen: now }
    buckets.set(key, bucket)
  } else {
    const elapsed = Math.max(0, now - bucket.lastSeen)
    bucket.tokens = Math.min(maxRequests, bucket.tokens + elapsed * refillPerMs)
    bucket.lastSeen = now
    // Refresh insertion order for simple LRU eviction.
    buckets.delete(key)
    buckets.set(key, bucket)
  }

  if (bucket.tokens >= 1) {
    bucket.tokens -= 1
    return
  }

  const retrySeconds = Math.max(1, Math.ceil((1 - bucket.tokens) / refillPerMs / 1000))
  setResponseHeader(event, 'Retry-After', String(retrySeconds))
  throw createError({ statusCode: 429, statusMessage: 'Too many requests' })
}
