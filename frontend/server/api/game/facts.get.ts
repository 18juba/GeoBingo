import { gameAPI, gameHandler, requestTheme } from '../../utils/game-api'
import { validAnswer } from '../../utils/game-session'
import { enforceRateLimit } from '../../utils/rate-limit'
import { SUPPORTED_FACT_LOCALES, publicFacts } from '../../../shared/game-contract'
import type { FactLocale } from '../../../shared/game-contract'

function isFactLocale(value: unknown): value is FactLocale {
  return typeof value === 'string' && (SUPPORTED_FACT_LOCALES as readonly string[]).includes(value)
}

export default gameHandler(async event => {
  const theme = requestTheme(event)
  enforceRateLimit(event, 'catalog-facts', 60, 60_000)
  const query = getQuery(event)
  const locale = query.locale === undefined ? 'pt-BR' : query.locale
  if (!isFactLocale(locale)) throw createError({ statusCode: 400 })

  const rawIds = typeof query.ids === 'string' ? query.ids : ''
  const ids = [...new Set(rawIds.split(',').map(part => part.trim()).filter(Boolean))]
  if (ids.length === 0 || ids.length > 50 || ids.some(id => !validAnswer(id, theme))) {
    throw createError({ statusCode: 400 })
  }

  const data = await gameAPI(event, `/themes/${theme}/facts?locale=${locale}&ids=${ids.join(',')}`)
  try {
    return publicFacts(data, theme, locale)
  } catch {
    throw createError({ statusCode: 502 })
  }
})
