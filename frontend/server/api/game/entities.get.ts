import { gameHandler, requestTheme } from '../../utils/game-api'
import { answerCatalog } from '../../utils/game-session'

export default gameHandler(async event => ({ entities: await answerCatalog(event, requestTheme(event)) }))
