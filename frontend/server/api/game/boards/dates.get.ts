import { gameHandler, gameAPI, requestTheme, gameDay } from '../../../utils/game-api'
import { isGameDate, record } from '../../../../shared/game-contract'
import type { GameDifficulty } from '../../../../shared/game-themes'

const VALID_DIFFICULTIES = new Set<string>(['easy', 'medium', 'hard'])

export default gameHandler(async event => {
  const theme = requestTheme(event)
  const data = await gameAPI(event, `/themes/${theme}/daily/dates`)
  if (!record(data) || data.theme !== theme || !Array.isArray(data.dates) || !data.dates.every(isGameDate)) {
    throw createError({ statusCode: 502, statusMessage: 'Invalid game response' })
  }
  const today = gameDay(event)
  const dates = [...new Set(data.dates)].filter(date => date <= today).sort().reverse()
  const allowed = new Set(dates)
  const difficulties: Record<string, GameDifficulty> = {}
  if (record(data.difficulties)) {
    for (const [date, value] of Object.entries(data.difficulties)) {
      if (allowed.has(date) && typeof value === 'string' && VALID_DIFFICULTIES.has(value)) {
        difficulties[date] = value as GameDifficulty
      }
    }
  }
  return { dates, difficulties }
})
