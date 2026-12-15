import { gameAPI, gameHandler, jsonGameBody, requestTheme } from '../../../../utils/game-api'
import { challengeParticipantHeaders, saveChallengeParticipant } from '../../../../utils/game-session'
import { enforceRateLimit } from '../../../../utils/rate-limit'
import { isChallengeCode, normalizePlayerName, publicChallenge, record } from '../../../../../shared/game-contract'

export default gameHandler(async event => {
  const theme = requestTheme(event)
  enforceRateLimit(event, 'challenge-join', 30, 60_000)
  const rawCode = getRouterParam(event, 'code')
  const code = typeof rawCode === 'string' ? rawCode.trim().toUpperCase() : ''
  if (!isChallengeCode(code)) throw createError({ statusCode: 400 })

  const value = await jsonGameBody(event)
  if (!record(value) || Object.keys(value).some(key => key !== 'playerName')) {
    throw createError({ statusCode: 400 })
  }
  const playerName = normalizePlayerName(value.playerName)
  if (!playerName) throw createError({ statusCode: 400 })

  const data = await gameAPI(
    event,
    `/themes/${theme}/challenges/${code}/join`,
    { player_name: playerName },
    challengeParticipantHeaders(event, theme),
  )
  saveChallengeParticipant(event, theme, data)
  try {
    return publicChallenge(data, theme)
  } catch {
    throw createError({ statusCode: 502 })
  }
})
