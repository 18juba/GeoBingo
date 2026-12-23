import type { AssistantName } from '~/utils/assistants'

export type ShareChannel = 'whatsapp' | 'linkedin' | 'facebook' | 'x' | 'telegram' | 'bluesky' | 'email'

export interface ShareCardAnswer {
  code: string
  name: string
  flag: boolean
  imageUrl?: string
}

export interface ShareCardData {
  title: string
  subtitle?: string
  subtitleIcon?: 'calendar'
  headline: string
  playerName?: string
  answers?: readonly (ShareCardAnswer | null)[]
  answersToggleLabel?: string
  timeText: string
  scoreText: string
  streakCount?: number
  streakLabel?: string
  character?: AssistantName
  url?: string
  text: string
}

export interface ShareChannelOption {
  id: ShareChannel
  label: string
  icon: string
  href: string
  /** True when the network ignores prefilled text query params (LinkedIn, Facebook). */
  copiesTextFirst: boolean
  isEmail?: boolean
}

function stripTrailingUrl(text: string, url: string): string {
  if (!url) return text
  const trimmed = text.trimEnd()
  if (trimmed.endsWith(url)) {
    return trimmed.slice(0, -url.length).trimEnd()
  }
  return trimmed
}

function ensureUrlIncluded(text: string, url: string): string {
  if (!url || text.includes(url)) return text
  return `${text.trimEnd()}\n\n${url}`
}

export function formatLocaleShortDate(isoDate: string, locale: string): string {
  const trimmed = isoDate.trim()
  if (!/^\d{4}-\d{2}-\d{2}$/.test(trimmed)) return trimmed
  const parsed = new Date(`${trimmed}T12:00:00`)
  if (Number.isNaN(parsed.valueOf())) return trimmed
  return new Intl.DateTimeFormat(locale, {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
  }).format(parsed)
}

export function displayShareHost(url?: string): string {
  if (!url) return ''
  try {
    const parsed = new URL(url)
    return `${parsed.host}${parsed.pathname === '/' ? '' : parsed.pathname}`
  } catch {
    return url.replace(/^https?:\/\//, '')
  }
}

export function shareFilename(title: string, subtitle?: string): string {
  const base = [title, subtitle]
    .filter((part): part is string => Boolean(part?.trim()))
    .join('-')
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '')
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '')
  return `${base || 'geobingo'}.png`
}

export function buildRichShareHtml(text: string, imageDataUrl: string, alt: string): string {
  const escape = (value: string) => value
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;')
  const paragraphs = text
    .split('\n')
    .filter(line => line.trim().length > 0)
    .map(line => {
      const trimmed = line.trim()
      if (/^https?:\/\/\S+$/i.test(trimmed)) {
        const safe = escape(trimmed)
        return `<p><a href="${safe}">${safe}</a></p>`
      }
      return `<p>${escape(trimmed)}</p>`
    })
    .join('')
  return `<div>${paragraphs}<p><img src="${escape(imageDataUrl)}" alt="${escape(alt)}" width="600" height="315" /></p></div>`
}

export function buildShareChannels(options: {
  text: string
  url?: string
  title: string
  emailLabel: string
}): ShareChannelOption[] {
  const url = options.url?.trim() || ''
  const fullText = ensureUrlIncluded(options.text, url)
  const textWithoutUrl = stripTrailingUrl(options.text, url)
  const channels: ShareChannelOption[] = [
    {
      id: 'whatsapp',
      label: 'WhatsApp',
      icon: 'i-pixelarticons-whatsapp-solid',
      href: `https://api.whatsapp.com/send?text=${encodeURIComponent(fullText)}`,
      copiesTextFirst: false,
    },
  ]

  if (url) {
    channels.push(
      {
        id: 'linkedin',
        label: 'LinkedIn',
        icon: 'i-pixelarticons-linkedin-2-solid',
        href: `https://www.linkedin.com/sharing/share-offsite/?url=${encodeURIComponent(url)}`,
        copiesTextFirst: true,
      },
      {
        id: 'facebook',
        label: 'Facebook',
        icon: 'i-pixelarticons-facebook-solid',
        href: `https://www.facebook.com/sharer/sharer.php?u=${encodeURIComponent(url)}`,
        copiesTextFirst: true,
      },
    )
  }

  const xParams = new URLSearchParams({ text: textWithoutUrl })
  if (url) xParams.set('url', url)
  channels.push({
    id: 'x',
    label: 'X',
    icon: 'i-pixelarticons-x-solid',
    href: `https://x.com/intent/tweet?${xParams.toString()}`,
    copiesTextFirst: false,
  })

  if (url) {
    const tgParams = new URLSearchParams({ url, text: textWithoutUrl })
    channels.push({
      id: 'telegram',
      label: 'Telegram',
      icon: 'i-pixelarticons-telegram-solid',
      href: `https://t.me/share/url?${tgParams.toString()}`,
      copiesTextFirst: false,
    })
  } else {
    channels.push({
      id: 'telegram',
      label: 'Telegram',
      icon: 'i-pixelarticons-telegram-solid',
      href: `https://t.me/share/url?text=${encodeURIComponent(fullText)}`,
      copiesTextFirst: false,
    })
  }

  channels.push(
    {
      id: 'bluesky',
      label: 'Bluesky',
      icon: 'i-pixelarticons-bluesky',
      href: `https://bsky.app/intent/compose?text=${encodeURIComponent(fullText)}`,
      copiesTextFirst: false,
    },
    {
      id: 'email',
      label: options.emailLabel,
      icon: 'i-pixelarticons-mail',
      href: `mailto:?subject=${encodeURIComponent(options.title)}&body=${encodeURIComponent(fullText)}`,
      copiesTextFirst: false,
      isEmail: true,
    },
  )

  return channels
}
