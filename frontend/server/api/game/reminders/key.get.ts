import { gameAPI, gameHandler } from '../../../utils/game-api'
import { record } from '../../../../shared/game-contract'

export default gameHandler(async event => {
  const data = await gameAPI(event, '/reminders/key')
  if (!record(data) || typeof data.public_key !== 'string' || !/^[A-Za-z0-9_-]{80,100}$/.test(data.public_key)) {
    throw createError({ statusCode: 502 })
  }
  return { publicKey: data.public_key }
})
