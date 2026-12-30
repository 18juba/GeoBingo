import { gameAPI, gameHandler } from '../../../utils/game-api'
import { leagueMemberHeaders } from '../../../utils/game-session'
import { enforceRateLimit } from '../../../utils/rate-limit'
import { isLeagueCode, publicLeague } from '../../../../shared/game-contract'

export default gameHandler(async event => {
  enforceRateLimit(event, 'league-get', 60, 60_000)
  const rawCode = getRouterParam(event, 'code')
  const code = typeof rawCode === 'string' ? rawCode.trim().toUpperCase() : ''
  if (!isLeagueCode(code)) throw createError({ statusCode: 400 })

  const data = await gameAPI(event, `/leagues/${code}`, undefined, leagueMemberHeaders(event))
  try {
    return publicLeague(data)
  } catch {
    throw createError({ statusCode: 502 })
  }
})
