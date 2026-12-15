import { gameAPI, gameHandler, requestTheme, sameOrigin } from '../../../../utils/game-api'
import { challengeParticipantHeaders } from '../../../../utils/game-session'
import { enforceRateLimit } from '../../../../utils/rate-limit'
import { isChallengeCode, publicChallenge } from '../../../../../shared/game-contract'

export default gameHandler(async event => {
  const theme = requestTheme(event)
  enforceRateLimit(event, 'challenge-start', 20, 60_000)
  sameOrigin(event)
  const rawCode = getRouterParam(event, 'code')
  const code = typeof rawCode === 'string' ? rawCode.trim().toUpperCase() : ''
  if (!isChallengeCode(code)) throw createError({ statusCode: 400 })

  const headers = challengeParticipantHeaders(event, theme)
  if (!headers) throw createError({ statusCode: 409 })

  const data = await gameAPI(
    event,
    `/themes/${theme}/challenges/${code}/start`,
    {},
    headers,
  )
  try {
    return publicChallenge(data, theme)
  } catch {
    throw createError({ statusCode: 502 })
  }
})
