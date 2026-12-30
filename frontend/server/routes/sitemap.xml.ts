import { SITE_URL, buildSitemapXml } from '../../shared/seo'
import { gameDay } from '../utils/game-api'

export default defineEventHandler(event => {
  const config = useRuntimeConfig(event)
  const baseUrl = String(config.public?.siteUrl || SITE_URL)
  const today = gameDay(event)
  const xml = buildSitemapXml(today, baseUrl)

  setResponseHeaders(event, {
    'Content-Type': 'application/xml; charset=utf-8',
    'Cache-Control': 'public, max-age=3600, s-maxage=3600',
    'X-Content-Type-Options': 'nosniff',
  })

  return xml
})
