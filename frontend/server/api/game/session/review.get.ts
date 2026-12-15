import { gameAPI, gameHandler, requestTheme } from '../../../utils/game-api'
import { sessionTokenForMatch } from '../../../utils/game-session'
import { enforceRateLimit } from '../../../utils/rate-limit'
import { publicReview } from '../../../../shared/game-contract'

export default gameHandler(async event => {
  const theme = requestTheme(event)
  enforceRateLimit(event, 'session-review', 60, 60_000)
  const token = sessionTokenForMatch(event, theme, getQuery(event).match)
  const data = await gameAPI(event, `/sessions/${token}/review`)
  try {
    return publicReview(data, theme)
  } catch {
    throw createError({ statusCode: 502 })
  }
})
