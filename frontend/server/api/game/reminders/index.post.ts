import { gameAPI, gameHandler, jsonGameBody } from '../../../utils/game-api'
import { playerHeaders } from '../../../utils/game-session'
import { enforceRateLimit } from '../../../utils/rate-limit'
import { record } from '../../../../shared/game-contract'

export default gameHandler(async event => {
  enforceRateLimit(event, 'reminder', 10, 60_000)
  const value = await jsonGameBody(event)
  if (!record(value) || Object.keys(value).some(key => key !== 'endpoint' && key !== 'hourUtc')
    || typeof value.endpoint !== 'string' || !value.endpoint.startsWith('https://') || value.endpoint.length > 1024
    || typeof value.hourUtc !== 'number' || !Number.isInteger(value.hourUtc) || value.hourUtc < 0 || value.hourUtc > 23) {
    throw createError({ statusCode: 400 })
  }
  await gameAPI(event, '/reminders', { endpoint: value.endpoint, hour_utc: value.hourUtc }, playerHeaders(event))
  return { ok: true }
})
