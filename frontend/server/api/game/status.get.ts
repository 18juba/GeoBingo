import { gameHandler, gameAPI } from '../../utils/game-api'
export default gameHandler(async event => {
  try { await gameAPI(event, '/health/live'); return { available: true } }
  catch { return { available: false } }
})
