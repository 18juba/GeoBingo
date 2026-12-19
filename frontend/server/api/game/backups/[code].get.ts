import { gameAPI, gameHandler } from '../../../utils/game-api'
import { enforceRateLimit } from '../../../utils/rate-limit'
import { isBackupCode, publicBackupRecord } from '../../../../shared/game-contract'

export default gameHandler(async event => {
  enforceRateLimit(event, 'backup-read', 30, 60_000)
  const rawCode = getRouterParam(event, 'code')
  const code = typeof rawCode === 'string' ? rawCode.trim().toUpperCase() : ''
  if (!isBackupCode(code)) throw createError({ statusCode: 400 })

  const data = await gameAPI(event, `/backups/${code}`)
  try {
    return publicBackupRecord(data)
  } catch {
    throw createError({ statusCode: 502 })
  }
})
