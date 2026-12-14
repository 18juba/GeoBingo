import { gameDay, gameHandler, jsonGameBody, requestTheme } from '../../../utils/game-api'
import { startSession } from '../../../utils/game-session'
import { enforceRateLimit } from '../../../utils/rate-limit'
import { isGameDate, record } from '../../../../shared/game-contract'
import { isGameDifficulty } from '../../../../shared/game-themes'

export default gameHandler(async event => {
  const theme = requestTheme(event)
  enforceRateLimit(event, 'session-create', 30, 60_000)
  const value = await jsonGameBody(event)
  if (!record(value) || Object.keys(value).some(key => !['modality', 'date', 'difficulty'].includes(key))) throw createError({ statusCode: 400 })
  if (value.modality === 'practice' && value.date === undefined && isGameDifficulty(value.difficulty)) {
    return startSession(event, theme, { modality: 'practice', difficulty: value.difficulty })
  }
  if (value.modality !== 'daily' || value.difficulty !== undefined
    || (value.date !== undefined && (!isGameDate(value.date) || value.date > gameDay(event)))) throw createError({ statusCode: 400 })
  return startSession(event, theme, { modality: 'daily', ...(value.date ? { date: value.date } : {}) })
})
