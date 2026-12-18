import { gameAPI, gameHandler, jsonGameBody } from '../../../../utils/game-api'
import { challengeParticipantHeaders } from '../../../../utils/game-session'
import { enforceRateLimit } from '../../../../utils/rate-limit'
import { isChallengeCode, record } from '../../../../../shared/game-contract'

export default gameHandler(async event => {
  enforceRateLimit(event, 'challenge-progress', 120, 60_000)
  const rawCode = getRouterParam(event, 'code')
  const code = typeof rawCode === 'string' ? rawCode.trim().toUpperCase() : ''
  if (!isChallengeCode(code)) throw createError({ statusCode: 400 })

  const body = await jsonGameBody(event)
  if (!record(body) || Object.keys(body).length !== 1) throw createError({ statusCode: 400 })
  const filledCount = body.filledCount
  if (typeof filledCount !== 'number' || !Number.isSafeInteger(filledCount) || filledCount < 0 || filledCount > 9) {
    throw createError({ statusCode: 400 })
  }

  const headers = challengeParticipantHeaders(event)
  if (!headers?.['X-Challenge-Participant']) throw createError({ statusCode: 409 })

  await gameAPI(event, `/challenges/${code}/progress`, { filled_count: filledCount }, headers)
  return { ok: true, filledCount }
})
