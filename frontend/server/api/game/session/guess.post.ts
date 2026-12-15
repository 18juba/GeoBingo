import { gameAPI, gameHandler, jsonGameBody, requestTheme } from '../../../utils/game-api'
import { answerCatalog, currentSession, matchForToken, projectSession } from '../../../utils/game-session'
import { enforceRateLimit } from '../../../utils/rate-limit'
import { record } from '../../../../shared/game-contract'
import type { GuessResponse } from '../../../../shared/game-contract'

const VALID_REASONS = new Set(['incorrect', 'repeated', 'occupied', 'finished'])

export default gameHandler(async event => {
  const theme = requestTheme(event)
  enforceRateLimit(event, 'session-guess', 60, 60_000)
  const body = await jsonGameBody(event)
  const match = getQuery(event).match
  if (!record(body) || Object.keys(body).length !== 3
    || !Number.isInteger(body.row) || (body.row as number) < 0 || (body.row as number) > 2
    || !Number.isInteger(body.column) || (body.column as number) < 0 || (body.column as number) > 2
    || typeof body.answer_id !== 'string') {
    throw createError({ statusCode: 400 })
  }

  const { token, session } = await currentSession(event, theme)
  if (typeof match !== 'string' || match !== matchForToken(token)) {
    throw createError({ statusCode: 409 })
  }
  // Daily boards remain strictly atomic via /submit so ranking stays cheat-resistant.
  if (session.modality !== 'practice') {
    throw createError({ statusCode: 403 })
  }

  const catalog = await answerCatalog(event, theme)
  if (!catalog.some(entity => entity.id === body.answer_id)) {
    throw createError({ statusCode: 400 })
  }

  const result = await gameAPI(event, `/sessions/${token}/guesses`, {
    row: body.row,
    column: body.column,
    answer_id: body.answer_id,
  })
  if (!record(result) || typeof result.correct !== 'boolean') {
    throw createError({ statusCode: 502 })
  }
  const updatedSession = projectSession(result.session, theme)
  const reason = typeof result.reason === 'string' && VALID_REASONS.has(result.reason)
    ? result.reason as GuessResponse['reason']
    : undefined
  return {
    correct: result.correct,
    ...(reason ? { reason } : {}),
    session: updatedSession,
  } satisfies GuessResponse
})
