import { gameAPI, gameHandler, requestTheme } from '../../../utils/game-api'
import { sessionTokenForMatch, validAnswer } from '../../../utils/game-session'
import { enforceRateLimit } from '../../../utils/rate-limit'
import { SUPPORTED_FACT_LOCALES, publicFacts } from '../../../../shared/game-contract'
import type { FactLocale } from '../../../../shared/game-contract'

function isFactLocale(value: unknown): value is FactLocale {
  return typeof value === 'string' && (SUPPORTED_FACT_LOCALES as readonly string[]).includes(value)
}

export default gameHandler(async event => {
  const theme = requestTheme(event)
  enforceRateLimit(event, 'session-facts', 60, 60_000)
  const query = getQuery(event)
  const token = sessionTokenForMatch(event, theme, query.match)
  const locale = query.locale === undefined ? 'pt-BR' : query.locale
  if (!isFactLocale(locale)) throw createError({ statusCode: 400 })

  const rawEntity = query.entity_id
  let entityParam = ''
  if (rawEntity !== undefined && rawEntity !== '') {
    if (!validAnswer(rawEntity, theme)) throw createError({ statusCode: 400 })
    entityParam = `&entity_id=${rawEntity}`
  }

  const data = await gameAPI(event, `/sessions/${token}/facts?locale=${locale}${entityParam}`)
  try {
    return publicFacts(data, theme, locale)
  } catch {
    throw createError({ statusCode: 502 })
  }
})
