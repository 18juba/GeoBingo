import { gameAPI, gameHandler } from '../../../utils/game-api'
import { challengeParticipantHeaders } from '../../../utils/game-session'
import { enforceRateLimit } from '../../../utils/rate-limit'
import { isChallengeCode, publicChallenge } from '../../../../shared/game-contract'

export default gameHandler(async event => {
  enforceRateLimit(event, 'challenge-read', 180, 60_000)
  const rawCode = getRouterParam(event, 'code')
  const code = typeof rawCode === 'string' ? rawCode.trim().toUpperCase() : ''
  if (!isChallengeCode(code)) throw createError({ statusCode: 400 })

  const data = await gameAPI(
    event,
    `/challenges/${code}`,
    undefined,
    challengeParticipantHeaders(event),
  )
  try {
    return publicChallenge(data)
  } catch {
    throw createError({ statusCode: 502 })
  }
})
