import { gameHandler, requestTheme } from '../../../utils/game-api'
import { currentSession } from '../../../utils/game-session'

export default gameHandler(async event => {
  const { session } = await currentSession(event, requestTheme(event))
  return session
})
