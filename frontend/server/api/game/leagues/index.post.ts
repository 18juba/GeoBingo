import { gameAPI, gameHandler, jsonGameBody, requestTheme } from '../../../utils/game-api'
import { leagueMemberHeaders, saveLeagueMember } from '../../../utils/game-session'
import { enforceRateLimit } from '../../../utils/rate-limit'
import { isGameDate, isLeagueDurationKind, normalizeLeagueName, normalizePlayerName, publicLeague, record } from '../../../../shared/game-contract'

const ALLOWED_KEYS = new Set(['name', 'playerName', 'durationKind', 'startDate', 'endDate'])

export default gameHandler(async event => {
  enforceRateLimit(event, 'league-create', 10, 60_000)
  const theme = requestTheme(event)
  const value = await jsonGameBody(event)
  if (!record(value) || Object.keys(value).some(key => !ALLOWED_KEYS.has(key))) {
    throw createError({ statusCode: 400 })
  }
  const name = normalizeLeagueName(value.name)
  const playerName = normalizePlayerName(value.playerName)
  if (!name || !playerName) throw createError({ statusCode: 400 })

  const durationKind = value.durationKind === undefined ? '7d' : value.durationKind
  if (!isLeagueDurationKind(durationKind)) throw createError({ statusCode: 400 })

  const payload: Record<string, string> = {
    name,
    player_name: playerName,
    duration_kind: durationKind,
  }
  if (durationKind === 'custom') {
    if (!isGameDate(value.startDate) || !isGameDate(value.endDate) || value.endDate < value.startDate) {
      throw createError({ statusCode: 400 })
    }
    payload.start_date = value.startDate
    payload.end_date = value.endDate
  }

  const data = await gameAPI(
    event,
    `/themes/${theme}/leagues`,
    payload,
    leagueMemberHeaders(event),
  )
  saveLeagueMember(event, data)
  setResponseStatus(event, 201)
  try {
    return publicLeague(data)
  } catch {
    throw createError({ statusCode: 502 })
  }
})
