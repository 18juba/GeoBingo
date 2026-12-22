import { appendFile, mkdir, readdir, stat } from 'node:fs/promises'
import { resolve, join } from 'node:path'
import { randomUUID } from 'node:crypto'
import { gameBody, gameDay, gameHandler, sameOrigin } from '../utils/game-api'
import { enforceRateLimit } from '../utils/rate-limit'
import { record } from '../../shared/game-contract'

const MAX_DAILY_FILE_BYTES = 2 * 1024 * 1024
const MAX_TOTAL_REPORTS_BYTES = 10 * 1024 * 1024

export default gameHandler(async event => {
  sameOrigin(event)
  enforceRateLimit(event, 'reports', 10, 10 * 60_000)
  if (getHeader(event, 'content-type')?.split(';')[0]?.trim().toLowerCase() !== 'application/json') {
    throw createError({ statusCode: 415 })
  }
  const body = await gameBody(event, 8192)
  if (!record(body) || typeof body.title !== 'string' || typeof body.description !== 'string'
    || !body.title.trim() || !body.description.trim() || body.title.length > 100 || body.description.length > 1500) {
    throw createError({ statusCode: 400 })
  }
  const directory = resolve(useRuntimeConfig(event).reportsDirectory)
  const id = randomUUID()
  const day = gameDay(event)
  const filename = `reports-${day}.jsonl`
  const line = JSON.stringify({ id, createdAt: new Date().toISOString(), title: body.title.trim(), description: body.description.trim() }) + '\n'
  const lineBytes = Buffer.byteLength(line, 'utf8')
  try {
    await mkdir(directory, { recursive: true, mode: 0o700 })
    const entries = await readdir(directory)
    let totalBytes = 0
    let dailyBytes = 0
    for (const entry of entries) {
      if (!entry.endsWith('.jsonl')) continue
      try {
        const info = await stat(join(directory, entry))
        if (!info.isFile()) continue
        totalBytes += info.size
        if (entry === filename) dailyBytes = info.size
      } catch { /* ignore disappearing file */ }
    }
    if (dailyBytes + lineBytes > MAX_DAILY_FILE_BYTES || totalBytes + lineBytes > MAX_TOTAL_REPORTS_BYTES) {
      console.warn(JSON.stringify({ level: 'warn', service: 'frontend', event: 'reports_quota_exceeded', dailyBytes, totalBytes, time: new Date().toISOString() }))
      throw createError({ statusCode: 503 })
    }
    await appendFile(join(directory, filename), line, { encoding: 'utf8', mode: 0o600 })
  } catch (error) {
    if ((error as { statusCode?: number }).statusCode === 503) throw error
    throw createError({ statusCode: 503 })
  }
  setResponseStatus(event, 201)
  return { id }
})
