import { gameAPI, gameHandler, sameOrigin } from '../../../../utils/game-api'
import { challengeParticipantHeaders, saveChallengeParticipant } from '../../../../utils/game-session'
import { enforceRateLimit } from '../../../../utils/rate-limit'
import { isChallengeCode, publicChallenge } from '../../../../../shared/game-contract'

export default gameHandler(async event => {
  enforceRateLimit(event, 'challenge-rematch', 15, 60_000)
  sameOrigin(event)
  const rawCode = getRouterParam(event, 'code')
  const code = typeof rawCode === 'string' ? rawCode.trim().toUpperCase() : ''
  if (!isChallengeCode(code)) throw createError({ statusCode: 400 })

  const headers = challengeParticipantHeaders(event)
  if (!headers) throw createError({ statusCode: 409 })

  const data = await gameAPI(event, `/challenges/${code}/rematch`, {}, headers)
  saveChallengeParticipant(event, data)
  try {
    return publicChallenge(data)
  } catch {
    throw createError({ statusCode: 502 })
  }
})
