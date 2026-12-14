import { gameHandler, gameAPI, requestTheme, gameDay } from '../../../utils/game-api'
import { isGameDate, record } from '../../../../shared/game-contract'
export default gameHandler(async event => {
  const theme = requestTheme(event)
  const data = await gameAPI(event, `/themes/${theme}/daily/dates`)
  if (!record(data) || data.theme !== theme || !Array.isArray(data.dates) || !data.dates.every(isGameDate)) {
    throw createError({ statusCode: 502, statusMessage: 'Invalid game response' })
  }
  const today = gameDay(event)
  return { dates: [...new Set(data.dates)].filter(date => date <= today).sort().reverse() }
})
