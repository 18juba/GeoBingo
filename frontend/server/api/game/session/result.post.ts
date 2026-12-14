import { gameAPI, gameHandler, jsonGameBody, requestTheme } from '../../../utils/game-api'
import { sessionTokenForMatch } from '../../../utils/game-session'
import { enforceRateLimit } from '../../../utils/rate-limit'
import { normalizePlayerName, record } from '../../../../shared/game-contract'
import type { PublishedResult } from '../../../../shared/game-contract'

export default gameHandler(async event => {
  const theme = requestTheme(event)
  enforceRateLimit(event, 'session-result', 20, 60_000)
  const body = await jsonGameBody(event)
  if (!record(body) || Object.keys(body).length !== 1) throw createError({ statusCode: 400 })
  const playerName = normalizePlayerName(body.playerName)
  if (!playerName) throw createError({ statusCode: 400 })

  const token = sessionTokenForMatch(event, theme, getQuery(event).match)
  const data = await gameAPI(event, `/sessions/${token}/result`, { player_name: playerName })
  if (!record(data) || typeof data.player_name !== 'string' || typeof data.duration_ms !== 'number'
    || !Number.isSafeInteger(data.duration_ms) || data.duration_ms < 0) {
    throw createError({ statusCode: 502 })
  }
  const response: PublishedResult = {
    published: true,
    playerName: data.player_name,
    durationMs: data.duration_ms,
  }
  return response
})
