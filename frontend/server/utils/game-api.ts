import type { H3Event } from 'h3'
import { Buffer } from 'node:buffer'
import { randomUUID } from 'node:crypto'
import { isIP } from 'node:net'
import { isGameTheme } from '../../shared/game-themes'

const VALID_REQUEST_ID = /^[A-Za-z0-9_.-]{1,64}$/
export function requestIdFor(event: H3Event): string {
  const existing = event.context.requestId
  if (typeof existing === 'string' && VALID_REQUEST_ID.test(existing)) return existing
  const incoming = getHeader(event, 'x-request-id')
  const id = incoming && VALID_REQUEST_ID.test(incoming) ? incoming : randomUUID()
  event.context.requestId = id
  setResponseHeader(event, 'X-Request-ID', id)
  return id
}
function logBffError(event: H3Event, status: number, reason: string) {
  const entry = {
    level: 'error',
    service: 'frontend',
    request_id: requestIdFor(event),
    method: event.method,
    path: getRequestURL(event).pathname,
    status,
    reason,
    time: new Date().toISOString(),
  }
  console.error(JSON.stringify(entry))
}

export function gameDay(event: H3Event, offsetDays = 0) {
  const date = new Date(Date.now() + offsetDays * 86_400_000)
  const parts = new Intl.DateTimeFormat('en-CA', { timeZone: useRuntimeConfig(event).gameTimezone, year: 'numeric', month: '2-digit', day: '2-digit' }).formatToParts(date)
  const part = (name: string) => parts.find(p => p.type === name)!.value
  return `${part('year')}-${part('month')}-${part('day')}`
}
/** Milliseconds until the board changes, at midnight in the game time zone. */
export function msUntilNextDay(timeZone: string, now = new Date()): number {
  const parts = new Intl.DateTimeFormat('en-GB', { timeZone, hour: 'numeric', minute: 'numeric', second: 'numeric', hourCycle: 'h23' }).formatToParts(now)
  const part = (name: string) => Number(parts.find(p => p.type === name)?.value)
  return 86_400_000 - ((part('hour') * 60 + part('minute')) * 60 + part('second')) * 1000 - now.getUTCMilliseconds()
}
export function isTrustedProxy(event: H3Event): boolean {
  const value = useRuntimeConfig(event).trustProxy
  return value === true || String(value).toLowerCase() === 'true'
}
export function resolveClientIP(
  headers: { realIP?: string; forwardedFor?: string },
  remoteAddress: string | undefined,
  trustProxy: boolean,
): string {
  if (trustProxy) {
    const realIP = headers.realIP?.trim()
    if (realIP && isIP(realIP)) return realIP
    if (headers.forwardedFor) {
      const parts = headers.forwardedFor.split(',')
      for (let i = parts.length - 1; i >= 0; i -= 1) {
        const candidate = parts[i]?.trim()
        if (candidate && isIP(candidate)) return candidate
      }
    }
  }
  return remoteAddress?.trim() || 'unknown'
}
export function clientIP(event: H3Event): string {
  return resolveClientIP(
    { realIP: getHeader(event, 'x-real-ip'), forwardedFor: getHeader(event, 'x-forwarded-for') },
    event.node.req.socket?.remoteAddress,
    isTrustedProxy(event),
  )
}
export function isSecureRequest(event: H3Event): boolean {
  const config = useRuntimeConfig(event)
  const explicit = String(config.cookieSecure ?? '').trim().toLowerCase()
  if (explicit === 'true') return true
  if (explicit === 'false') return false
  if (isTrustedProxy(event)) {
    const forwardedProto = getHeader(event, 'x-forwarded-proto')?.split(',')[0]?.trim().toLowerCase()
    if (forwardedProto === 'https') return true
    if (forwardedProto === 'http') return false
  }
  return getRequestURL(event).protocol === 'https:'
}
export function expectedOrigin(event: H3Event): string {
  const config = useRuntimeConfig(event)
  const configured = String(config.appOrigin ?? '').trim()
  if (configured) {
    try { return new URL(configured).origin } catch { /* fall through */ }
  }
  const trustProxy = isTrustedProxy(event)
  if (trustProxy) {
    const host = getHeader(event, 'x-forwarded-host')?.split(',')[0]?.trim() || getHeader(event, 'host')
    const proto = getHeader(event, 'x-forwarded-proto')?.split(',')[0]?.trim().toLowerCase()
      || getRequestURL(event).protocol.replace(':', '')
    if (host && (proto === 'http' || proto === 'https')) {
      try { return new URL(`${proto}://${host}`).origin } catch { /* fall through */ }
    }
  }
  return getRequestURL(event).origin
}
export function privateResponse(event: H3Event) {
  setResponseHeaders(event, { 'Cache-Control': 'no-store', 'X-Content-Type-Options': 'nosniff' })
}
export function gameHandler(handler: (event: H3Event) => Promise<unknown>) {
  return defineEventHandler(async event => {
    privateResponse(event)
    requestIdFor(event)
    try { return await handler(event) }
    catch (error) {
      const requested = (error as { statusCode?: number })?.statusCode
      const status = requested && [400, 403, 404, 409, 413, 415, 422, 429, 502, 503].includes(requested) ? requested : 503
      const messages: Record<number, string> = {
        400: 'Invalid game request',
        403: 'Cross-site submission denied',
        404: 'Game unavailable',
        409: 'Game state changed',
        413: 'Submission too large',
        415: 'JSON required',
        422: 'Game request refused',
        429: 'Too many requests',
        502: 'Invalid game response',
        503: 'Game service unavailable',
      }
      if (status >= 500) {
        logBffError(event, status, messages[status] || 'internal_error')
      }
      setResponseStatus(event, status)
      // Return a small JSON error even in development: no stack, cause or request URL.
      return { error: messages[status] }
    }
  })
}
export function sameOrigin(event: H3Event) {
  const origin = getHeader(event, 'origin')
  const fetchSite = getHeader(event, 'sec-fetch-site')
  if ((origin && origin !== expectedOrigin(event)) || fetchSite === 'cross-site' || fetchSite === 'same-site') {
    throw createError({ statusCode: 403, statusMessage: 'Cross-site submission denied' })
  }
}
export async function gameBody(event: H3Event, limit = 4096): Promise<unknown> {
  const request = event.node.req
  if (Number(getHeader(event, 'content-length')) > limit) {
    setResponseHeader(event, 'Connection', 'close')
    request.pause()
    throw createError({ statusCode: 413, statusMessage: 'Submission too large' })
  }
  if (request.readableEnded) {
    throw createError({ statusCode: 400, statusMessage: 'Invalid submission' })
  }
  return new Promise((resolve, reject) => {
    let size = 0
    const chunks: Buffer[] = []
    const timer = setTimeout(() => {
      cleanup()
      setResponseHeader(event, 'Connection', 'close')
      request.pause()
      reject(createError({ statusCode: 400, statusMessage: 'Request body timeout' }))
    }, 10_000)
    const cleanup = () => {
      clearTimeout(timer)
      request.off('data', data)
      request.off('end', end)
      request.off('error', failed)
      request.off('aborted', failed)
    }
    const failed = () => { cleanup(); reject(createError({ statusCode: 400, statusMessage: 'Invalid submission' })) }
    const data = (chunk: Buffer) => {
      size += chunk.length
      if (size > limit) {
        cleanup()
        setResponseHeader(event, 'Connection', 'close')
        request.pause()
        reject(createError({ statusCode: 413, statusMessage: 'Submission too large' }))
      } else chunks.push(chunk)
    }
    const end = () => {
      cleanup()
      try { resolve(JSON.parse(Buffer.concat(chunks).toString('utf8'))) }
      catch { reject(createError({ statusCode: 400, statusMessage: 'Invalid JSON' })) }
    }
    request.on('data', data); request.once('end', end); request.once('error', failed); request.once('aborted', failed)
  })
}
const THEME_API_ROUTE = /^\/themes\/(geography|football_brasileirao|football_conmebol)\/(entities|achievements|sessions|leagues|challenges(?:\/[A-Z0-9]{6,16}(?:\/(?:join|start|rematch|progress))?)?|daily\/(today|(?:today|\d{4}-\d{2}-\d{2})\/leaderboard|dates))$/
const CHALLENGE_API_ROUTE = /^\/challenges\/[A-Z0-9]{6,16}(?:\/(?:join|start|rematch|progress))?$/
const LEAGUE_API_ROUTE = /^\/leagues\/[A-Z0-9]{6,16}(?:\/join)?$/
const REMINDER_API_ROUTE = /^\/reminders(?:\/(?:key|cancel))?$/
const BACKUP_API_ROUTE = /^\/backups(?:\/[A-Z0-9]{6,16})?$/
const SESSION_API_ROUTE = /^\/sessions\/[a-f0-9]{64}(?:\/(?:guesses|submit|result|review))?$/
const SESSION_FACTS_API_ROUTE = /^\/sessions\/[a-f0-9]{64}\/(?:facts|preview-facts)\?locale=(?:pt-BR|en-US|es-ES)(?:&entity_id=(?:[A-Z]{3}|[a-z0-9]+(?:-[a-z0-9]+)*))?$/
const CATALOG_FACTS_API_ROUTE = /^\/themes\/(geography|football_brasileirao|football_conmebol)\/facts\?locale=(?:pt-BR|en-US|es-ES)&ids=(?:[A-Z]{3}|[a-z0-9]+(?:-[a-z0-9]+)*)(?:,(?:[A-Z]{3}|[a-z0-9]+(?:-[a-z0-9]+)*)){0,49}$/

export function isAllowedGameAPIPath(path: string): boolean {
  return path === '/health/live'
    || path === '/metrics/events'
    || THEME_API_ROUTE.test(path)
    || CHALLENGE_API_ROUTE.test(path)
    || LEAGUE_API_ROUTE.test(path)
    || REMINDER_API_ROUTE.test(path)
    || BACKUP_API_ROUTE.test(path)
    || SESSION_API_ROUTE.test(path)
    || SESSION_FACTS_API_ROUTE.test(path)
    || CATALOG_FACTS_API_ROUTE.test(path)
}

export async function gameAPI(event: H3Event, path: string, body?: Record<string, unknown>, extraHeaders?: Record<string, string>): Promise<unknown> {
  // The destination is server configuration, never a client URL or wildcard proxy.
  if (!isAllowedGameAPIPath(path)) {
    throw createError({ statusCode: 400, statusMessage: 'Invalid game operation' })
  }
  let url: URL
  try {
    url = new URL(useRuntimeConfig(event).gameApiBase)
    if (!['http:', 'https:'].includes(url.protocol) || url.username || url.password || url.search || url.hash || url.pathname !== '/') throw new Error()
  } catch { throw createError({ statusCode: 503, statusMessage: 'Game service unavailable' }) }
  try {
    const headers: Record<string, string> = { ...(extraHeaders ?? {}), accept: 'application/json', 'x-request-id': requestIdFor(event) }
    const ip = clientIP(event)
    if (isIP(ip)) {
      headers['x-real-ip'] = ip
      headers['x-forwarded-for'] = ip
    }
    if (body !== undefined) headers['content-type'] = 'application/json'
    return await $fetch(new URL(path, url).href, { method: body === undefined ? 'GET' : 'POST', body, timeout: 10000, retry: 0, redirect: 'error',
      headers, credentials: 'omit',
    })
  } catch (error) {
    const status = (error as { response?: { status?: number } }).response?.status
    // Never forward error bodies, infrastructure addresses, cookies or response headers.
    const mapped = status && [400, 404, 409, 422, 429].includes(status) ? status : 503
    throw createError({ statusCode: mapped })
  }
}

export function requestTheme(event: H3Event) {
  const theme = getQuery(event).theme ?? 'geography'
  if (!isGameTheme(theme)) throw createError({ statusCode: 400 })
  return theme
}

export async function jsonGameBody(event: H3Event, limit = 4096) {
  sameOrigin(event)
  if (getHeader(event, 'content-type')?.split(';')[0]?.trim().toLowerCase() !== 'application/json') {
    throw createError({ statusCode: 415 })
  }
  return gameBody(event, limit)
}
