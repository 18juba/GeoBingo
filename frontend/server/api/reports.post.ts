import { appendFile, mkdir } from 'node:fs/promises'
import { resolve, join } from 'node:path'
import { randomUUID } from 'node:crypto'

export default defineEventHandler(async event => {
  const body = await readBody<{ title?: unknown; description?: unknown }>(event)
  if (!body || typeof body.title !== 'string' || typeof body.description !== 'string'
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
