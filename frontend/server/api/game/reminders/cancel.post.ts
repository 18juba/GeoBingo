import { gameAPI, gameHandler, sameOrigin } from '../../../utils/game-api'
import { knownPlayerHeaders } from '../../../utils/game-session'
import { enforceRateLimit } from '../../../utils/rate-limit'

export default gameHandler(async event => {
  sameOrigin(event)
  enforceRateLimit(event, 'reminder', 10, 60_000)
  const player = knownPlayerHeaders(event)
  if (player) await gameAPI(event, '/reminders/cancel', {}, player)
  return { ok: true }
})
