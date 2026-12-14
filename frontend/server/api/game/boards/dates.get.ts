import { gameHandler, gameAPI, requestTheme, gameDay } from '../../../utils/game-api'
import { isGameDate } from '../../../../shared/game-contract'
export default gameHandler(async event => {
  const theme = requestTheme(event)
  const data = await gameAPI(event, `/themes/${theme}/daily/dates`) as { theme?: unknown; dates?: unknown }
  if (!data || data.theme !== theme || !Array.isArray(data.dates) || !data.dates.every(isGameDate)) throw createError({ statusCode: 502, statusMessage: 'Invalid game response' })
  return { dates: [...new Set(data.dates as string[])].filter(date => date <= gameDay(event)).sort().reverse() }
})
