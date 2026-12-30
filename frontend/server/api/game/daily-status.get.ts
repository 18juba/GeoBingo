import { gameAPI, gameHandler, msUntilNextDay, requestTheme } from '../../utils/game-api'
import { publicDailyStatus } from '../../../shared/game-contract'

export default gameHandler(async event => {
  const theme = requestTheme(event)
  const data = await gameAPI(event, `/themes/${theme}/daily/today`)
  try {
    return publicDailyStatus(data, msUntilNextDay(useRuntimeConfig(event).gameTimezone), theme)
  } catch {
    throw createError({ statusCode: 502 })
  }
})
