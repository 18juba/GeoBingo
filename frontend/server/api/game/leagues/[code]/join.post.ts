import { gameAPI, gameHandler, jsonGameBody } from '../../../../utils/game-api'
import { leagueMemberHeaders, saveLeagueMember } from '../../../../utils/game-session'
import { enforceRateLimit } from '../../../../utils/rate-limit'
import { isLeagueCode, normalizePlayerName, publicLeague, record } from '../../../../../shared/game-contract'

export default gameHandler(async event => {
  enforceRateLimit(event, 'league-join', 20, 60_000)
  const rawCode = getRouterParam(event, 'code')
  const code = typeof rawCode === 'string' ? rawCode.trim().toUpperCase() : ''
  if (!isLeagueCode(code)) throw createError({ statusCode: 400 })

  const value = await jsonGameBody(event)
  if (!record(value) || Object.keys(value).some(key => key !== 'playerName')) {
    throw createError({ statusCode: 400 })
  }
  const playerName = normalizePlayerName(value.playerName)
  if (!playerName) throw createError({ statusCode: 400 })

  const data = await gameAPI(
    event,
    `/leagues/${code}/join`,
    { player_name: playerName },
    leagueMemberHeaders(event),
  )
  saveLeagueMember(event, data)
  try {
    return publicLeague(data)
  } catch {
    throw createError({ statusCode: 502 })
  }
})
