import { gameHandler, gameAPI, privateResponse, sameOrigin, boardDate, gameBody } from '../../../../utils/game-api'
import catalog from '../../../../../app/utils/board-countries.json'
import { submissionMatrix, publicResult } from '../../../../../shared/game-contract'
export default gameHandler(async event => {
  privateResponse(event)
  sameOrigin(event)
  const date = boardDate(event)
  if (getHeader(event, 'content-type')?.split(';')[0]?.trim().toLowerCase() !== 'application/json') throw createError({ statusCode: 415, statusMessage: 'JSON required' })
  const body = await gameBody(event)
  let matrix: string[][]
  try { matrix = submissionMatrix(body, new Set(catalog.map(country => country.id))) }
  catch { throw createError({ statusCode: 400, statusMessage: 'Invalid board submission' }) }
  const validation = await gameAPI(event, `/boards/geography/${date}/validate`, { matrix }) as { won?: unknown }
  // Cell verdicts are requested only after an explicit, complete submission.
  const verdicts: unknown[] = []
  for (let row = 0; row < 3; row++) {
    const items = await Promise.all(matrix[row]!.map(async (country_id, column) => {
      const result = await gameAPI(event, `/boards/geography/${date}/guesses`, { row, column, country_id }) as { correct?: unknown }
      return result?.correct
    }))
    verdicts.push(...items)
  }
  try { return publicResult(validation?.won, verdicts) }
  catch { throw createError({ statusCode: 502, statusMessage: 'Invalid game response' }) }
})
