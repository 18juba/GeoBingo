import { gameAPI, gameDay, gameHandler, requestTheme } from '../../utils/game-api'
import { isGameDate, record } from '../../../shared/game-contract'

export default gameHandler(async event => {
  const theme = requestTheme(event)
  const data = await gameAPI(event, `/themes/${theme}/daily/today/leaderboard`)
  // Allow 1-day clock skew around midnight while still rejecting arbitrary future dates.
  if (!record(data) || data.theme !== theme || !isGameDate(data.date) || data.date > gameDay(event, 1)
    || (data.entries !== null && !Array.isArray(data.entries))) throw createError({ statusCode: 502 })

  const entries = (data.entries ?? []).slice(0, 100).map((entry, index) => {
    if (!record(entry) || entry.position !== index + 1 || typeof entry.player_name !== 'string'
      || entry.player_name.length > 80 || typeof entry.duration_ms !== 'number' || !Number.isSafeInteger(entry.duration_ms)
      || entry.duration_ms < 0) throw createError({ statusCode: 502 })
    return { position: entry.position, player: entry.player_name, seconds: entry.duration_ms / 1000 }
  })
  return { date: data.date, entries }
})
