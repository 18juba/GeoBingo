import { createHash } from 'node:crypto'
import type { H3Event } from 'h3'
import { publicBoard, record } from '../../shared/game-contract'
import type { GameSession } from '../../shared/game-contract'
import type { GameTheme } from '../../shared/game-themes'
import { gameAPI } from './game-api'

const validToken = (value: unknown): value is string => typeof value === 'string' && /^[a-f0-9]{64}$/.test(value)
const validCount = (value: unknown): value is number => typeof value === 'number' && Number.isSafeInteger(value) && value >= 0
export const validAnswer = (value: unknown, theme: GameTheme): value is string =>
  typeof value === 'string' && (theme === 'geography' ? /^[A-Z]{3}$/ : /^(?=.{1,60}$)[a-z0-9]+(?:-[a-z0-9]+)*$/).test(value)

const cookieName = (theme: GameTheme) => `geobingo-session-${theme}`

export function projectSession(value: unknown, theme: GameTheme): GameSession {
  if (!record(value) || !validToken(value.id) || value.theme !== theme || (value.modality !== 'daily' && value.modality !== 'practice')
    || !validCount(value.attempts) || !validCount(value.duration_ms) || typeof value.won !== 'boolean'
    || !Array.isArray(value.matrix) || value.matrix.length !== 3
    || !value.matrix.every(row => Array.isArray(row) && row.length === 3 && row.every(id => id === '' || validAnswer(id, theme)))) {
    throw createError({ statusCode: 502 })
  }
  try {
    return { match: createHash('sha256').update(value.id).digest('hex'), board: publicBoard(value.board, theme, value.modality === 'practice'), modality: value.modality,
      matrix: value.matrix, attempts: value.attempts, durationMs: value.duration_ms, won: value.won }
  } catch { throw createError({ statusCode: 502 }) }
}

export async function currentSession(event: H3Event, theme: GameTheme) {
  const token = getCookie(event, cookieName(theme))
  if (!validToken(token)) throw createError({ statusCode: 404 })
  return { token, session: projectSession(await gameAPI(event, `/sessions/${token}`), theme) }
}

export async function startSession(event: H3Event, theme: GameTheme, body: Record<string, unknown>) {
  const data = await gameAPI(event, `/themes/${theme}/sessions`, body)
  const session = projectSession(data, theme)
  if (!record(data) || !validToken(data.id)) throw createError({ statusCode: 502 })
  setCookie(event, cookieName(theme), data.id, {
    httpOnly: true, sameSite: 'strict', secure: getRequestURL(event).protocol === 'https:', path: '/api/game/session', maxAge: 86400,
  })
  return session
}

export async function answerCatalog(event: H3Event, theme: GameTheme) {
  const data = await gameAPI(event, `/themes/${theme}/entities`)
  if (!record(data) || data.theme !== theme || !Array.isArray(data.entities) || data.entities.length > 1000) {
    throw createError({ statusCode: 502 })
  }
  return data.entities.map(value => {
    if (!record(value) || !validAnswer(value.id, theme) || typeof value.name !== 'string'
      || !value.name.trim() || value.name.length > 150 || !Array.isArray(value.aliases)) throw createError({ statusCode: 502 })
    const aliases = value.aliases.filter((alias): alias is string => typeof alias === 'string' && alias.length <= 150).slice(0, 35)
    return { id: value.id, name: value.name, aliases }
  })
}
