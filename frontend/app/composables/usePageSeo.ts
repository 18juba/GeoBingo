import type { MaybeRefOrGetter } from 'vue'
import {
  INDEX_ROBOTS,
  NOINDEX_ROBOTS,
  OG_IMAGE_HEIGHT,
  OG_IMAGE_WIDTH,
  OG_LOCALES,
  SITE_NAME,
  SITE_URL,
  alternateOgLocales,
  canonicalUrl,
  ogImageUrl,
  type AlternateLink,
  type SeoLocale,
} from '#shared/seo'

export interface PageSeoOptions {
  title: MaybeRefOrGetter<string>
  description: MaybeRefOrGetter<string>
  path: MaybeRefOrGetter<string>
  locale?: MaybeRefOrGetter<SeoLocale>
  ogTitle?: MaybeRefOrGetter<string>
  ogDescription?: MaybeRefOrGetter<string>
  ogType?: 'website' | 'article'
  ogImageAlt?: MaybeRefOrGetter<string>
  robots?: MaybeRefOrGetter<string>
  noindex?: MaybeRefOrGetter<boolean>
  alternates?: MaybeRefOrGetter<readonly AlternateLink[]>
  jsonLd?: MaybeRefOrGetter<Record<string, unknown> | null>
}

export function usePageSeo(options: PageSeoOptions) {
  const { locale: appLocale } = useI18n()
  const config = useRuntimeConfig()
  const baseUrl = String(config.public?.siteUrl || SITE_URL)

  const activeLocale = () => (options.locale !== undefined ? toValue(options.locale) : appLocale.value)
  const resolvedTitle = () => toValue(options.title)
  const resolvedDescription = () => toValue(options.description)
  const resolvedOgTitle = () => (options.ogTitle !== undefined ? toValue(options.ogTitle) : resolvedTitle())
  const resolvedOgDescription = () => (options.ogDescription !== undefined ? toValue(options.ogDescription) : resolvedDescription())
  const resolvedUrl = () => canonicalUrl(toValue(options.path), baseUrl)
  const resolvedImage = ogImageUrl(baseUrl)
  const resolvedImageAlt = () =>
    options.ogImageAlt !== undefined
      ? toValue(options.ogImageAlt)
      : 'GeoBingo — 3×3 daily geography puzzle game with pixel-art flags'
  const resolvedRobots = () => {
    if (options.robots !== undefined) return toValue(options.robots)
    return options.noindex !== undefined && toValue(options.noindex) ? NOINDEX_ROBOTS : INDEX_ROBOTS
  }

  useSeoMeta({
    title: resolvedTitle,
    description: resolvedDescription,
    robots: resolvedRobots,
    ogSiteName: SITE_NAME,
    ogType: options.ogType ?? 'website',
    ogUrl: resolvedUrl,
    ogTitle: resolvedOgTitle,
    ogDescription: resolvedOgDescription,
    ogLocale: () => OG_LOCALES[activeLocale()],
    ogLocaleAlternate: () => alternateOgLocales(activeLocale()),
    ogImage: resolvedImage,
    ogImageSecureUrl: resolvedImage,
    ogImageType: 'image/png',
    ogImageWidth: OG_IMAGE_WIDTH,
    ogImageHeight: OG_IMAGE_HEIGHT,
    ogImageAlt: resolvedImageAlt,
    twitterCard: 'summary_large_image',
    twitterTitle: resolvedOgTitle,
    twitterDescription: resolvedOgDescription,
    twitterImage: resolvedImage,
    twitterImageAlt: resolvedImageAlt,
  })

  useHead(() => {
    const alternates = options.alternates !== undefined ? toValue(options.alternates) : []
    const schema = options.jsonLd !== undefined ? toValue(options.jsonLd) : null

    return {
      link: [
        { key: 'canonical', rel: 'canonical' as const, href: resolvedUrl() },
        ...alternates.map(alt => ({
          key: `alternate-${alt.hreflang}`,
          rel: 'alternate' as const,
          hreflang: alt.hreflang,
          href: alt.href,
        })),
      ],
      script: schema
        ? [{ key: 'ld-json', type: 'application/ld+json', innerHTML: JSON.stringify(schema) }]
        : [],
    }
  })
}
