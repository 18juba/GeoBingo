import { gameAPI, gameHandler, jsonGameBody, requestTheme } from '../../utils/game-api'
import { enforceRateLimit } from '../../utils/rate-limit'
import { publicAchievements, record } from '../../../shared/game-contract'

const MAX_IDS = 400
const ISO3_RE = /^[A-Z]{3}$/

export default gameHandler(async event => {
  enforceRateLimit(event, 'achievements', 30, 60_000)
  const theme = requestTheme(event)
  const value = await jsonGameBody(event, 16 * 1024)
  if (!record(value) || Object.keys(value).some(key => key !== 'ids') || !Array.isArray(value.ids)) {
    throw createError({ statusCode: 400 })
  }
  const seen = new Set<string>()
  const ids: string[] = []
  for (const raw of value.ids) {
    if (typeof raw !== 'string') throw createError({ statusCode: 400 })
    const clean = theme === 'geography' ? raw.trim().toUpperCase() : raw.trim()
    if (!clean) continue
    if (theme === 'geography' && !ISO3_RE.test(clean)) throw createError({ statusCode: 400 })
    if (seen.has(clean)) continue
    seen.add(clean)
    ids.push(clean)
    if (ids.length > MAX_IDS) throw createError({ statusCode: 400 })
  }
  const data = await gameAPI(event, `/themes/${theme}/achievements`, { ids })
  try {
    return publicAchievements(data, theme)
  } catch {
    throw createError({ statusCode: 502 })
  }
})
