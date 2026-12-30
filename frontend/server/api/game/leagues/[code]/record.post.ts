import { gameAPI, gameHandler, requestTheme, sameOrigin } from '../../../../utils/game-api'
import { leagueMemberHeaders, sessionCookieToken } from '../../../../utils/game-session'
import { enforceRateLimit } from '../../../../utils/rate-limit'
import { isLeagueCode, publicLeague } from '../../../../../shared/game-contract'

export default gameHandler(async event => {
  enforceRateLimit(event, 'league-record', 20, 60_000)
  sameOrigin(event)
  const rawCode = getRouterParam(event, 'code')
  const code = typeof rawCode === 'string' ? rawCode.trim().toUpperCase() : ''
  if (!isLeagueCode(code)) throw createError({ statusCode: 400 })

  const memberHeaders = leagueMemberHeaders(event)
  if (!memberHeaders) throw createError({ statusCode: 409 })

  const theme = requestTheme(event)
  const sessionId = sessionCookieToken(event, theme)
  if (!sessionId) throw createError({ statusCode: 409 })

  const data = await gameAPI(
    event,
    `/leagues/${code}/record`,
    { session_id: sessionId },
    memberHeaders,
  )
  try {
    return publicLeague(data)
  } catch {
    throw createError({ statusCode: 502 })
  }
})
