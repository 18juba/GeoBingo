import { gameAPI, gameHandler, jsonGameBody } from '../../utils/game-api'
import { enforceRateLimit } from '../../utils/rate-limit'
import { isFunnelEvent, record } from '../../../shared/game-contract'
import { isGameTheme } from '../../../shared/game-themes'

const VALID_MODALITIES = new Set(['daily', 'practice', 'challenge'])

export default gameHandler(async event => {
  enforceRateLimit(event, 'metrics', 120, 60_000)
  const value = await jsonGameBody(event, 1024)
  if (!record(value) || Object.keys(value).some(key => !['event', 'theme', 'modality'].includes(key))) {
    throw createError({ statusCode: 400 })
  }
  if (!isFunnelEvent(value.event)) throw createError({ statusCode: 400 })
  const payload: Record<string, string> = { event: value.event }
  if (value.theme !== undefined) {
    if (!isGameTheme(value.theme)) throw createError({ statusCode: 400 })
    payload.theme = value.theme
  }
  if (value.modality !== undefined) {
    if (typeof value.modality !== 'string' || !VALID_MODALITIES.has(value.modality)) {
      throw createError({ statusCode: 400 })
    }
    payload.modality = value.modality
  }
  await gameAPI(event, '/metrics/events', payload)
  setResponseStatus(event, 202)
  return { ok: true }
})
