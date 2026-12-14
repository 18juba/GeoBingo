import { appendFile, mkdir } from 'node:fs/promises'
import { resolve, join } from 'node:path'
import { randomUUID } from 'node:crypto'
import { gameBody, privateResponse, sameOrigin } from '../utils/game-api'
import { record } from '../../shared/game-contract'

export default defineEventHandler(async event => {
  privateResponse(event)
  sameOrigin(event)
  if (getHeader(event, 'content-type')?.split(';')[0]?.trim().toLowerCase() !== 'application/json') {
    throw createError({ statusCode: 415, statusMessage: 'JSON required' })
  }
  const body = await gameBody(event, 8192)
  if (!record(body) || typeof body.title !== 'string' || typeof body.description !== 'string'
    || !body.title.trim() || !body.description.trim() || body.title.length > 100 || body.description.length > 1500) {
    throw createError({ statusCode: 400, statusMessage: 'Invalid report' })
  }
  const directory = resolve(useRuntimeConfig(event).reportsDirectory)
  const id = randomUUID()
  try {
    await mkdir(directory, { recursive: true })
    await appendFile(join(directory, 'reports.jsonl'), JSON.stringify({ id, createdAt: new Date().toISOString(), title: body.title.trim(), description: body.description.trim() }) + '\n', { encoding: 'utf8', mode: 0o600 })
  } catch {
    throw createError({ statusCode: 503, statusMessage: 'Report storage unavailable' })
  }
  setResponseStatus(event, 201)
  return { id }
})
