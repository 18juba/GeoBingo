import { gameHandler, requestTheme } from '../../../utils/game-api'
import { currentSession } from '../../../utils/game-session'
import { isSessionSlot } from '../../../../shared/game-contract'

export default gameHandler(async event => {
  const slot = getQuery(event).slot ?? 'daily'
  if (!isSessionSlot(slot)) throw createError({ statusCode: 400 })
  return currentSession(event, requestTheme(event), slot)
})
