import { gameDay, gameHandler, jsonGameBody, requestTheme } from '../../../utils/game-api'
import { challengeParticipantHeaders, startSession } from '../../../utils/game-session'
import { enforceRateLimit } from '../../../utils/rate-limit'
import { isChallengeCode, isGameDate, record } from '../../../../shared/game-contract'
import { isGameDifficulty } from '../../../../shared/game-themes'

export default gameHandler(async event => {
  const theme = requestTheme(event)
  enforceRateLimit(event, 'session-create', 30, 60_000)
  const value = await jsonGameBody(event)
  if (!record(value) || Object.keys(value).some(key => !['modality', 'date', 'difficulty', 'challenge_code'].includes(key))) {
    throw createError({ statusCode: 400 })
  }
  if (value.modality === 'practice' && value.date === undefined && value.challenge_code === undefined && isGameDifficulty(value.difficulty)) {
    return startSession(event, theme, { modality: 'practice', difficulty: value.difficulty })
  }
  if (value.modality === 'challenge' && value.date === undefined && value.difficulty === undefined) {
    const code = typeof value.challenge_code === 'string' ? value.challenge_code.trim().toUpperCase() : ''
    if (!isChallengeCode(code)) throw createError({ statusCode: 400 })
    return startSession(
      event,
      theme,
      { modality: 'challenge', challenge_code: code },
      challengeParticipantHeaders(event, theme),
    )
  }
  if (value.modality !== 'daily' || value.difficulty !== undefined || value.challenge_code !== undefined
    || (value.date !== undefined && (!isGameDate(value.date) || value.date > gameDay(event)))) {
    throw createError({ statusCode: 400 })
  }
  return startSession(event, theme, { modality: 'daily', ...(value.date ? { date: value.date } : {}) })
})
