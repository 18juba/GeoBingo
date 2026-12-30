import { describe, expect, test } from 'bun:test'
import { readFileSync } from 'node:fs'
import {
  GUIDE_CONTENT,
  GUIDE_PATHS,
  OG_IMAGE_HEIGHT,
  OG_IMAGE_PATH,
  OG_IMAGE_WIDTH,
  SITE_URL,
  buildGuideJsonLd,
  buildHomeJsonLd,
  buildPageJsonLd,
  buildSitemapXml,
  canonicalUrl,
  getSitemapRoutes,
  guideAlternateLinks,
  ogImageUrl,
  type SeoLocale,
} from '../shared/seo'

const readPublic = (name: string) =>
  readFileSync(new URL(`../public/${name}`, import.meta.url), 'utf8')

describe('SEO canonical URLs, hreflang and sitemap', () => {
  test('canonicalUrl normalizes trailing slashes and base URL', () => {
    expect(canonicalUrl('/')).toBe('https://geobingo.earth/')
    expect(canonicalUrl('/como-jogar/')).toBe('https://geobingo.earth/como-jogar')
    expect(canonicalUrl('en', 'https://geobingo.earth/')).toBe('https://geobingo.earth/en')
    expect(ogImageUrl()).toBe(`${SITE_URL}${OG_IMAGE_PATH}`)
  })

  test('guideAlternateLinks defines reciprocal hreflang across pt-BR, en, es and x-default', () => {
    const alternates = guideAlternateLinks()
    expect(alternates).toEqual([
      { hreflang: 'pt-BR', href: 'https://geobingo.earth/como-jogar' },
      { hreflang: 'en', href: 'https://geobingo.earth/en' },
      { hreflang: 'es', href: 'https://geobingo.earth/es' },
      { hreflang: 'x-default', href: 'https://geobingo.earth/en' },
    ])
  })

  test('sitemap.xml includes all canonical indexable routes and excludes utility/API paths', () => {
    const routes = getSitemapRoutes()
    const paths = routes.map(route => route.path)
    expect(paths).toEqual(['/', '/como-jogar', '/en', '/es', '/game', '/ranking', '/rodadas', '/passaporte'])
    expect(paths).not.toContain('/reportar')
    expect(paths).not.toContain('/configuracoes')

    const xml = buildSitemapXml('2026-12-29')
    expect(xml).toStartWith('<?xml version="1.0" encoding="UTF-8"?>')
    expect(xml).toContain('xmlns="http://www.sitemaps.org/schemas/sitemap/0.9"')
    expect(xml).toContain('xmlns:xhtml="http://www.w3.org/1999/xhtml"')
    expect(xml).toContain('xmlns:image="http://www.google.com/schemas/sitemap-image/1.1"')
    expect(xml).toContain('<loc>https://geobingo.earth/</loc>')
    expect(xml).toContain('<loc>https://geobingo.earth/como-jogar</loc>')
    expect(xml).toContain('<loc>https://geobingo.earth/en</loc>')
    expect(xml).toContain('<loc>https://geobingo.earth/es</loc>')
    expect(xml).toContain('<lastmod>2026-12-29</lastmod>')
    expect(xml).toContain('hreflang="x-default" href="https://geobingo.earth/en"')
    expect(xml).toContain('<image:loc>https://geobingo.earth/images/og-cover.png</image:loc>')
    expect(xml).not.toContain('/reportar')
    expect(xml).not.toContain('/configuracoes')
    expect(xml).not.toContain('/api/')
  })
})

describe('Structured data (JSON-LD) for SEO and AEO', () => {
  test('homepage JSON-LD emits WebSite and VideoGame/WebApplication graph', () => {
    const schema = buildHomeJsonLd('pt-BR')
    expect(schema['@context']).toBe('https://schema.org')
    const graph = schema['@graph'] as Array<Record<string, unknown>>
    expect(graph).toHaveLength(2)

    const website = graph[0]!
    expect(website['@type']).toBe('WebSite')
    expect(website.url).toBe('https://geobingo.earth/')
    expect(website.inLanguage).toEqual(['pt-BR', 'en-US', 'es-ES'])

    const game = graph[1]!
    expect(game['@type']).toEqual(['VideoGame', 'WebApplication'])
    expect(game.isAccessibleForFree).toBe(true)
    expect(game.image).toBe('https://geobingo.earth/images/og-cover.png')
    expect(game.playMode).toEqual(['SinglePlayer', 'MultiPlayer'])
    expect((game.offers as Record<string, unknown>).price).toBe('0')
    expect((game.creator as Array<Record<string, unknown>>).map(c => c.name)).toEqual([
      'Stephany Oliveira',
      'Jorge Lucas',
    ])
  })

  test('multilingual guide JSON-LD keeps verbatim parity with visible HowTo steps and FAQ items', () => {
    for (const locale of ['pt-BR', 'en-US', 'es-ES'] as SeoLocale[]) {
      const content = GUIDE_CONTENT[locale]
      expect(content.path).toBe(GUIDE_PATHS[locale])
      expect(content.steps).toHaveLength(3)
      expect(content.faqs.length).toBeGreaterThanOrEqual(8)

      const schema = buildGuideJsonLd(content)
      const graph = schema['@graph'] as Array<Record<string, unknown>>
      const webPage = graph.find(node => node['@type'] === 'WebPage')!
      const howTo = graph.find(node => node['@type'] === 'HowTo')!
      const faqPage = graph.find(node => node['@type'] === 'FAQPage')!
      const breadcrumbs = graph.find(node => node['@type'] === 'BreadcrumbList')!

      expect(webPage.inLanguage).toBe(locale)
      expect((webPage.primaryImageOfPage as Record<string, unknown>).width).toBe(OG_IMAGE_WIDTH)
      expect((webPage.primaryImageOfPage as Record<string, unknown>).height).toBe(OG_IMAGE_HEIGHT)
      expect((howTo.step as Array<Record<string, unknown>>).map(s => s.name)).toEqual(content.steps.map(s => s.title))
      expect((faqPage.mainEntity as Array<Record<string, unknown>>).map(q => q.name)).toEqual(
        content.faqs.map(f => f.question),
      )
      expect((breadcrumbs.itemListElement as Array<Record<string, unknown>>)).toHaveLength(2)
    }
  })

  test('subpage JSON-LD builds CollectionPage and BreadcrumbList cleanly', () => {
    const schema = buildPageJsonLd({
      pageType: 'CollectionPage',
      path: '/passaporte',
      name: 'Passaporte · GeoBingo',
      description: '258 bandeiras.',
      locale: 'pt-BR',
      breadcrumbs: [
        { name: 'GeoBingo', path: '/' },
        { name: 'Passaporte', path: '/passaporte' },
      ],
    })
    const graph = schema['@graph'] as Array<Record<string, unknown>>
    expect(graph[0]?.['@type']).toBe('CollectionPage')
    expect(graph[0]?.url).toBe('https://geobingo.earth/passaporte')
    expect(graph[1]?.['@type']).toBe('BreadcrumbList')
  })
})

describe('Crawler & AEO static assets', () => {
  test('robots.txt allows Google, Bing and AI answer bots while blocking /api/ and pointing to sitemap', () => {
    const robots = readPublic('robots.txt')
    for (const bot of ['Googlebot', 'Bingbot', 'Google-Extended', 'OAI-SearchBot', 'GPTBot', 'PerplexityBot', 'ClaudeBot', 'Claude-SearchBot']) {
      expect(robots).toContain(`User-agent: ${bot}`)
    }
    expect(robots).toContain('Disallow: /api/')
    expect(robots).toContain('Sitemap: https://geobingo.earth/sitemap.xml')
    expect(robots).not.toContain('Disallow: /_nuxt/')
  })

  test('llms.txt and llms-full.txt follow llmstxt.org conventions and cite geobingo.earth accurately', () => {
    const llms = readPublic('llms.txt')
    const llmsFull = readPublic('llms-full.txt')
    expect(llms).toStartWith('# GeoBingo\n\n> GeoBingo (https://geobingo.earth/)')
    expect(llms).toContain('https://geobingo.earth/en')
    expect(llms).toContain('https://geobingo.earth/como-jogar')
    expect(llms).toContain('https://geobingo.earth/es')
    expect(llms).toContain('https://geobingo.earth/llms-full.txt')
    expect(llms).not.toContain('geobingo.example')

    expect(llmsFull).toStartWith('# GeoBingo')
    expect(llmsFull).toContain('https://geobingo.earth/')
    expect(llmsFull).toContain('258 countries and territories')
    expect(llmsFull).toContain('2,322 curated')
    expect(llmsFull).toContain('Edson')
    expect(llmsFull).toContain('Guilherme')
    expect(llmsFull).not.toContain('geobingo.example')
  })

  test('manifest.webmanifest is valid JSON with categories and shortcuts', () => {
    const manifest = JSON.parse(readPublic('manifest.webmanifest'))
    expect(manifest.name).toBe('GeoBingo')
    expect(manifest.id).toBe('/')
    expect(manifest.categories).toEqual(['games', 'education', 'trivia'])
    expect(Array.isArray(manifest.shortcuts) && manifest.shortcuts.length).toBeGreaterThanOrEqual(4)
  })

  test('og-cover.png exists with exact 1200x630 PNG dimensions', () => {
    const bytes = readFileSync(new URL('../public/images/og-cover.png', import.meta.url))
    expect(bytes[0]).toBe(0x89)
    expect(bytes[1]).toBe(0x50)
    expect(bytes[2]).toBe(0x4e)
    expect(bytes[3]).toBe(0x47)
    const width = bytes.readUInt32BE(16)
    const height = bytes.readUInt32BE(20)
    expect(width).toBe(OG_IMAGE_WIDTH)
    expect(height).toBe(OG_IMAGE_HEIGHT)
  })
})
