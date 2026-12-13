import { gameHandler, gameAPI, privateResponse, gameDay, boardDate } from '../../../utils/game-api'
import { isGameDate } from '../../../../shared/game-contract'
export default gameHandler(async event => {
  privateResponse(event)
  const data = await gameAPI(event, '/boards/geography/dates') as { game_mode?: unknown; dates?: unknown }
  if (!data || data.game_mode !== 'geography' || !Array.isArray(data.dates) || !data.dates.every(isGameDate)) throw createError({ statusCode: 502, statusMessage: 'Invalid game response' })
  return { dates: [...new Set(data.dates as string[])].filter(date => date <= gameDay(event)).sort().reverse() }
})
