import { gameAPI, gameHandler, jsonGameBody, requestTheme } from '../../../utils/game-api'
import { answerCatalog, projectSession, sessionTokenForMatch } from '../../../utils/game-session'
import { enforceRateLimit } from '../../../utils/rate-limit'
import { publicResult, record, submissionMatrix } from '../../../../shared/game-contract'

export default gameHandler(async event => {
  const theme = requestTheme(event)
  enforceRateLimit(event, 'session-submit', 30, 60_000)
  const body = await jsonGameBody(event)
  const token = sessionTokenForMatch(event, theme, getQuery(event).match)
  const catalog = await answerCatalog(event, theme)
  let matrix: string[][]
  try { matrix = submissionMatrix(body, new Set(catalog.map(entity => entity.id))) }
  catch { throw createError({ statusCode: 400 }) }

  const result = await gameAPI(event, `/sessions/${token}/submit`, { matrix })
  if (!record(result)) throw createError({ statusCode: 502 })
  const session = projectSession(result.session, theme)
  try {
    return {
      ...publicResult(result.won, result.cell_results),
      durationMs: session.durationMs,
      session,
    }
  } catch {
    throw createError({ statusCode: 502 })
  }
})
