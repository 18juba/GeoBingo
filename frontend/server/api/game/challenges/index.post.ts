import { gameAPI, gameHandler, jsonGameBody, requestTheme } from '../../../utils/game-api'
import { saveChallengeParticipant } from '../../../utils/game-session'
import { enforceRateLimit } from '../../../utils/rate-limit'
import { normalizePlayerName, publicChallenge, record } from '../../../../shared/game-contract'
import { isGameDifficulty } from '../../../../shared/game-themes'

export default gameHandler(async event => {
  const theme = requestTheme(event)
  enforceRateLimit(event, 'challenge-create', 20, 60_000)
  const value = await jsonGameBody(event)
  if (!record(value) || Object.keys(value).some(key => key !== 'difficulty' && key !== 'playerName')) {
    throw createError({ statusCode: 400 })
  }
  const difficulty = value.difficulty === undefined ? 'any' : value.difficulty
  if (!isGameDifficulty(difficulty)) throw createError({ statusCode: 400 })

  let playerName: string | undefined
  if (value.playerName !== undefined && value.playerName !== '') {
    const normalized = normalizePlayerName(value.playerName)
    if (!normalized) throw createError({ statusCode: 400 })
    playerName = normalized
  }

  const data = await gameAPI(event, `/themes/${theme}/challenges`, {
    difficulty,
    ...(playerName ? { player_name: playerName } : {}),
  })
  saveChallengeParticipant(event, theme, data)
  try {
    return publicChallenge(data, theme)
  } catch {
    throw createError({ statusCode: 502 })
  }
})
