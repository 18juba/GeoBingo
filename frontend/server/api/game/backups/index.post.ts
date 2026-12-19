import { gameAPI, gameHandler, jsonGameBody } from '../../../utils/game-api'
import { enforceRateLimit } from '../../../utils/rate-limit'
import { MAX_BACKUP_BYTES, normalizeBackupPayload, publicBackupCreated } from '../../../../shared/game-contract'

export default gameHandler(async event => {
  enforceRateLimit(event, 'backup-create', 10, 60_000)
  const value = await jsonGameBody(event, MAX_BACKUP_BYTES)
  let payload
  try {
    payload = normalizeBackupPayload(value)
  } catch {
    throw createError({ statusCode: 400 })
  }
  const data = await gameAPI(event, '/backups', {
    passport: payload.passport,
    history: payload.history,
  })
  try {
    return publicBackupCreated(data)
  } catch {
    throw createError({ statusCode: 502 })
  }
})
