import { createHash } from 'node:crypto'
import type { H3Event } from 'h3'
import { isChallengeCode, publicBoard, publicResult, record } from '../../shared/game-contract'
import type { GameSession } from '../../shared/game-contract'
import type { GameTheme } from '../../shared/game-themes'
import { gameAPI, isSecureRequest } from './game-api'

const validToken = (value: unknown): value is string => typeof value === 'string' && /^[a-f0-9]{64}$/.test(value)
const validCount = (value: unknown): value is number => typeof value === 'number' && Number.isSafeInteger(value) && value >= 0
export const safeEntityImage = (value: unknown): string | undefined => {
  if (typeof value !== 'string') return undefined
  const trimmed = value.trim()
  if (!trimmed || trimmed.includes('..')) return undefined
  if (/^\/images\/[a-z0-9/_-]+\.(?:png|webp|svg|jpe?g)$/i.test(trimmed) && !trimmed.includes('//')) {
    return trimmed
  }
  try {
    const url = new URL(trimmed)
    if (url.protocol !== 'https:' || url.username || url.password || url.port || url.search || url.hash) {
      return undefined
    }
    const allowedRestCountries = url.hostname === 'flags.restcountries.com'
      && /^\/v5\/(?:w[0-9]+\/|svg\/)[a-z]{2}\.(?:png|svg)$/.test(url.pathname)
    const allowedFlagCdn = url.hostname === 'flagcdn.com'
      && /^\/(?:w[0-9]+\/)?[a-z]{2}\.(?:png|svg)$/.test(url.pathname)
    if (allowedRestCountries || allowedFlagCdn) return url.href
  } catch {
    return undefined
  }
  return undefined
}
export const validAnswer = (value: unknown, theme: GameTheme): value is string =>
  typeof value === 'string' && (theme === 'geography' ? /^[A-Z]{3}$/ : /^(?=.{1,60}$)[a-z0-9]+(?:-[a-z0-9]+)*$/).test(value)

const cookieName = (theme: GameTheme) => `geobingo-session-${theme}`
const CHALLENGE_COOKIE_NAME = 'geobingo-challenge'
const LEAGUE_COOKIE_NAME = 'geobingo-league'
export const matchForToken = (token: string) => createHash('sha256').update(token).digest('hex')

export function sessionCookieToken(event: H3Event, theme: GameTheme): string | undefined {
  const token = getCookie(event, cookieName(theme))
  return validToken(token) ? token : undefined
}

export function challengeParticipantToken(event: H3Event): string | undefined {
  const token = getCookie(event, CHALLENGE_COOKIE_NAME)
  return validToken(token) ? token : undefined
}

export function challengeParticipantHeaders(event: H3Event): Record<string, string> | undefined {
  const token = challengeParticipantToken(event)
  return token ? { 'x-challenge-participant': token } : undefined
}

export function saveChallengeParticipant(event: H3Event, data: unknown) {
  if (record(data) && validToken(data.participant_token)) {
    setCookie(event, CHALLENGE_COOKIE_NAME, data.participant_token, {
      httpOnly: true, sameSite: 'strict', secure: isSecureRequest(event), path: '/api/game', maxAge: 86400,
    })
  }
}

export function leagueMemberToken(event: H3Event): string | undefined {
  const token = getCookie(event, LEAGUE_COOKIE_NAME)
  return validToken(token) ? token : undefined
}

export function leagueMemberHeaders(event: H3Event): Record<string, string> | undefined {
  const token = leagueMemberToken(event)
  return token ? { 'x-league-member': token } : undefined
}

export function saveLeagueMember(event: H3Event, data: unknown) {
  if (record(data) && validToken(data.member_token)) {
    setCookie(event, LEAGUE_COOKIE_NAME, data.member_token, {
      httpOnly: true, sameSite: 'strict', secure: isSecureRequest(event), path: '/api/game', maxAge: 365 * 86400,
    })
  }
}

interface CachedCatalog {
  entities: { id: string; name: string; aliases: string[]; imageUrl?: string }[]
  expiresAt: number
}
const CATALOG_TTL_MS = 60_000
const catalogCache = new Map<string, CachedCatalog>()

export function projectSession(value: unknown, theme: GameTheme): GameSession {
  if (!record(value) || !validToken(value.id) || value.theme !== theme
    || (value.modality !== 'daily' && value.modality !== 'practice' && value.modality !== 'challenge')
    || !validCount(value.attempts) || !validCount(value.duration_ms) || typeof value.won !== 'boolean'
    || !Array.isArray(value.matrix) || value.matrix.length !== 3
    || !value.matrix.every(row => Array.isArray(row) && row.length === 3 && row.every(id => id === '' || validAnswer(id, theme)))) {
    throw createError({ statusCode: 502 })
  }
  const challengeCode = isChallengeCode(value.challenge_code) ? value.challenge_code : undefined
  if (value.challenge_code !== undefined && value.challenge_code !== '' && !challengeCode) {
    throw createError({ statusCode: 502 })
  }
  const finished = typeof value.finished === 'boolean'
    ? value.finished
    : (value.won || typeof value.completed_at === 'string')
  let cellResults: boolean[] | undefined
  if (value.cell_results !== undefined) {
    try {
      cellResults = publicResult(value.won, value.cell_results).cells
    } catch {
      throw createError({ statusCode: 502 })
    }
  }
  try {
    return {
      match: matchForToken(value.id),
      board: publicBoard(value.board, theme, value.modality !== 'daily'),
      modality: value.modality,
      ...(challengeCode ? { challengeCode } : {}),
      matrix: value.matrix,
      attempts: value.attempts,
      durationMs: value.duration_ms,
      won: value.won,
      finished,
      ...(cellResults ? { cellResults } : {}),
    }
  } catch { throw createError({ statusCode: 502 }) }
}

export function sessionTokenForMatch(event: H3Event, theme: GameTheme, match: unknown): string {
  const token = getCookie(event, cookieName(theme))
  if (!validToken(token)) throw createError({ statusCode: 404 })
  if (typeof match !== 'string' || match !== matchForToken(token)) throw createError({ statusCode: 409 })
  return token
}

export async function currentSession(event: H3Event, theme: GameTheme) {
  const token = getCookie(event, cookieName(theme))
  if (!validToken(token)) throw createError({ statusCode: 404 })
  try {
    return { token, session: projectSession(await gameAPI(event, `/sessions/${token}`), theme) }
  } catch (error) {
    if ((error as { statusCode?: number }).statusCode === 404) {
      deleteCookie(event, cookieName(theme), { path: '/api/game/session' })
    }
    throw error
  }
}

export async function startSession(event: H3Event, theme: GameTheme, body: Record<string, unknown>, extraHeaders?: Record<string, string>) {
  const data = await gameAPI(event, `/themes/${theme}/sessions`, body, extraHeaders)
  const session = projectSession(data, theme)
  if (!record(data) || !validToken(data.id)) throw createError({ statusCode: 502 })
  setCookie(event, cookieName(theme), data.id, {
    httpOnly: true, sameSite: 'strict', secure: isSecureRequest(event), path: '/api/game/session', maxAge: 86400,
  })
  return session
}

export async function answerCatalog(event: H3Event, theme: GameTheme) {
  const cacheKey = `${useRuntimeConfig(event).gameApiBase}|${theme}`
  const now = Date.now()
  const cached = catalogCache.get(cacheKey)
  if (cached && cached.expiresAt > now) {
    return cached.entities
  }
  const data = await gameAPI(event, `/themes/${theme}/entities`)
  if (!record(data) || data.theme !== theme || !Array.isArray(data.entities) || data.entities.length > 1000) {
    throw createError({ statusCode: 502 })
  }
  const entities = data.entities.map(value => {
    if (!record(value) || !validAnswer(value.id, theme) || typeof value.name !== 'string'
      || !value.name.trim() || value.name.length > 150 || !Array.isArray(value.aliases)) throw createError({ statusCode: 502 })
    const aliases = value.aliases.filter((alias): alias is string => typeof alias === 'string' && alias.length <= 150).slice(0, 35)
    const imageUrl = safeEntityImage(value.image_url)
    return { id: value.id, name: value.name, aliases, ...(imageUrl ? { imageUrl } : {}) }
  })
  catalogCache.set(cacheKey, { entities, expiresAt: now + CATALOG_TTL_MS })
  return entities
}
