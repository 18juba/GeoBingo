import { gameHandler, gameAPI, privateResponse } from '../../utils/game-api'
export default gameHandler(async event => {
  privateResponse(event)
  try { await gameAPI(event, '/health/live'); return { available: true } }
  catch { return { available: false } }
})
