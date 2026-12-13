import { gameHandler, gameAPI, privateResponse, gameDay, boardDate } from '../../../utils/game-api'
import { publicBoard } from '../../../../shared/game-contract'
export default gameHandler(async event => {
  privateResponse(event)
  const date = boardDate(event)
  const data = await gameAPI(event, `/boards/geography/${date}`)
  try {
    const board = publicBoard(data)
    if (board.date !== date) throw new Error()
    return board
  } catch { throw createError({ statusCode: 502, statusMessage: 'Invalid game response' }) }
})
