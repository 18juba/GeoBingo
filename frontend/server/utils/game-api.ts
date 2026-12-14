import type { H3Event } from 'h3'
import { Buffer } from 'node:buffer'
import { isGameTheme } from '../../shared/game-themes'

export function gameDay(event: H3Event) {
  const parts = new Intl.DateTimeFormat('en-CA', { timeZone: useRuntimeConfig(event).gameTimezone, year: 'numeric', month: '2-digit', day: '2-digit' }).formatToParts(new Date())
  const part = (name: string) => parts.find(p => p.type === name)!.value
  return `${part('year')}-${part('month')}-${part('day')}`
}
export function privateResponse(event: H3Event) {
  setResponseHeaders(event, { 'Cache-Control': 'no-store', 'X-Content-Type-Options': 'nosniff' })
}
export function gameHandler(handler: (event: H3Event) => Promise<unknown>) {
  return defineEventHandler(async event => {
    privateResponse(event)
    try { return await handler(event) }
    catch (error) {
      const requested = (error as { statusCode?: number })?.statusCode
      const status = requested && [400,403,404,409,413,415,502,503].includes(requested) ? requested : 503
      const messages: Record<number, string> = { 400:'Invalid game request',403:'Cross-site submission denied',404:'Game unavailable',409:'Game state changed',413:'Submission too large',415:'JSON required',502:'Invalid game response',503:'Game service unavailable' }
      setResponseStatus(event, status)
      // Return a small JSON error even in development: no stack, cause or request URL.
      return { error: messages[status] }
    }
  })
}
export function sameOrigin(event: H3Event) {
  const origin = getHeader(event, 'origin')
  const fetchSite = getHeader(event, 'sec-fetch-site')
  if ((origin && origin !== getRequestURL(event).origin) || fetchSite === 'cross-site' || fetchSite === 'same-site') {
    throw createError({ statusCode: 403, statusMessage: 'Cross-site submission denied' })
  }
}
export async function gameBody(event: H3Event): Promise<unknown> {
  const limit = 4096
  const request = event.node.req
  if (Number(getHeader(event, 'content-length')) > limit) {
    request.resume()
    throw createError({ statusCode: 413, statusMessage: 'Submission too large' })
  }
  return new Promise((resolve, reject) => {
    let size = 0
    const chunks: Buffer[] = []
    const cleanup = () => { request.off('data', data); request.off('end', end); request.off('error', failed); request.off('aborted', failed) }
    const failed = () => { cleanup(); reject(createError({ statusCode: 400, statusMessage: 'Invalid submission' })) }
    const data = (chunk: Buffer) => {
      size += chunk.length
      if (size > limit) {
        cleanup(); request.resume()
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
export async function gameAPI(event: H3Event, path: string, body?: Record<string, unknown>): Promise<unknown> {
  // The destination is server configuration, never a client URL or wildcard proxy.
  const themeRoute = /^\/themes\/(geography|football_brasileirao|football_conmebol)\/(entities|sessions|daily\/(today\/leaderboard|dates))$/
  const sessionRoute = /^\/sessions\/[a-f0-9]{64}(?:\/guesses)?$/
  if (path !== '/health/live' && !themeRoute.test(path) && !sessionRoute.test(path)) {
    throw createError({ statusCode: 400, statusMessage: 'Invalid game operation' })
  }
  let url: URL
  try {
    url = new URL(useRuntimeConfig(event).gameApiBase)
    if (!['http:', 'https:'].includes(url.protocol) || url.username || url.password || url.search || url.hash || url.pathname !== '/') throw new Error()
  } catch { throw createError({ statusCode: 503, statusMessage: 'Game service unavailable' }) }
  try {
    return await $fetch(new URL(path, url).href, { method: body === undefined ? 'GET' : 'POST', body, timeout: 6000, retry: 0, redirect: 'error',
      headers: { accept: 'application/json' }, credentials: 'omit',
    })
  } catch (error) {
    const status = (error as { response?: { status?: number } }).response?.status
    // Never forward error bodies, infrastructure addresses, cookies or response headers.
    throw createError({ statusCode: status === 404 ? 404 : status === 400 ? 400 : 503,
      statusMessage: status === 404 ? 'Board unavailable' : status === 400 ? 'Invalid board submission' : 'Game service unavailable' })
  }
}

export function requestTheme(event: H3Event) {
  const theme = getQuery(event).theme ?? 'geography'
  if (!isGameTheme(theme)) throw createError({ statusCode: 400 })
  return theme
}

export async function jsonGameBody(event: H3Event) {
  sameOrigin(event)
  if (getHeader(event, 'content-type')?.split(';')[0]?.trim().toLowerCase() !== 'application/json') {
    throw createError({ statusCode: 415 })
  }
  return gameBody(event)
}
