import { gameAPI, gameHandler, jsonGameBody, requestTheme } from '../../../utils/game-api'
import { answerCatalog, currentSession, projectSession } from '../../../utils/game-session'
import { publicResult, record, submissionMatrix } from '../../../../shared/game-contract'

export default gameHandler(async event => {
  const theme = requestTheme(event)
  const body = await jsonGameBody(event)
  const { token, session } = await currentSession(event, theme)
  if (getQuery(event).match !== session.match) throw createError({ statusCode: 409 })
  const catalog = await answerCatalog(event, theme)
  let matrix: string[][]
  try { matrix = submissionMatrix(body, new Set(catalog.map(entity => entity.id))) }
  catch { throw createError({ statusCode: 400 }) }

  // Correct answers already recorded by the Go session are immutable.
  if (session.matrix.some((row, r) => row.some((id, c) => id && id !== matrix[r]?.[c]))) {
    throw createError({ statusCode: 409 })
  }
  let progress = session
  for (const [row, answers] of matrix.entries()) {
    for (const [column, answer_id] of answers.entries()) {
      const recorded = progress.matrix[row]?.[column]
      if (recorded) {
        if (recorded !== answer_id) throw createError({ statusCode: 409 })
        continue
      }
      const result = await gameAPI(event, `/sessions/${token}/guesses`, { row, column, answer_id })
      if (!record(result)) throw createError({ statusCode: 502 })
      progress = projectSession(result.session, theme)
    }
  }
  if (progress.matrix.some((row, r) => row.some((id, c) => id && id !== matrix[r]?.[c]))) throw createError({ statusCode: 409 })
  const cells = progress.matrix.flatMap((row, r) => row.map((id, c) => id === matrix[r]?.[c]))
  try { return { ...publicResult(progress.won, cells), durationMs: progress.durationMs } }
  catch { throw createError({ statusCode: 502 }) }
})
