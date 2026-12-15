import { gameAPI, gameHandler, jsonGameBody, requestTheme } from '../../../utils/game-api'
import { enforceRateLimit } from '../../../utils/rate-limit'
import { publicChallenge, record } from '../../../../shared/game-contract'
import { isGameDifficulty } from '../../../../shared/game-themes'

export default gameHandler(async event => {
  const theme = requestTheme(event)
  enforceRateLimit(event, 'challenge-create', 20, 60_000)
  const value = await jsonGameBody(event)
  if (!record(value) || Object.keys(value).some(key => key !== 'difficulty')) {
    throw createError({ statusCode: 400 })
  }
  const difficulty = value.difficulty === undefined ? 'any' : value.difficulty
  if (!isGameDifficulty(difficulty)) throw createError({ statusCode: 400 })

  const data = await gameAPI(event, `/themes/${theme}/challenges`, { difficulty })
  try {
    return publicChallenge(data, theme)
  } catch {
    throw createError({ statusCode: 502 })
  }
})
