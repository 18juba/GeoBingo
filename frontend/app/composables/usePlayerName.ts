const STORAGE_KEY = 'geobingo-player'
const PUBLISHED_KEY = 'geobingo-published-ranking'
const MAX_PLAYER_LENGTH = 40

function readPublishedMap(): Record<string, string> {
  if (!import.meta.client) return {}
  try {
    const raw: unknown = JSON.parse(localStorage.getItem(PUBLISHED_KEY) || '{}')
    if (!raw || typeof raw !== 'object' || Array.isArray(raw)) return {}
    const clean: Record<string, string> = {}
    for (const [date, name] of Object.entries(raw as Record<string, unknown>)) {
      if (/^\d{4}-\d{2}-\d{2}$/.test(date) && typeof name === 'string' && name.trim()) {
        clean[date] = name.trim().slice(0, MAX_PLAYER_LENGTH)
      }
    }
    return clean
  } catch {
    return {}
  }
}

export function usePlayerName() {
  function read(): string {
    if (!import.meta.client) return ''
    try {
      const value = localStorage.getItem(STORAGE_KEY) || ''
      return Array.from(value.trim().replace(/\s+/g, ' ')).slice(0, MAX_PLAYER_LENGTH).join('')
    } catch {
      return ''
    }
  }

  function write(value: string) {
    if (!import.meta.client) return
    try {
      const normalized = Array.from(value.trim().replace(/\s+/g, ' ')).slice(0, MAX_PLAYER_LENGTH).join('')
      if (normalized) localStorage.setItem(STORAGE_KEY, normalized)
    } catch { /* Storage is optional. */ }
  }

  function rememberPublished(date: string, playerName: string) {
    if (!import.meta.client || !/^\d{4}-\d{2}-\d{2}$/.test(date)) return
    const normalized = Array.from(playerName.trim().replace(/\s+/g, ' ')).slice(0, MAX_PLAYER_LENGTH).join('')
    if (!normalized) return
    try {
      const current = readPublishedMap()
      const keys = Object.keys(current).sort().slice(-30)
      const next: Record<string, string> = {}
      for (const key of keys) next[key] = current[key]!
      next[date] = normalized
      localStorage.setItem(PUBLISHED_KEY, JSON.stringify(next))
    } catch { /* Storage is optional. */ }
  }

  function publishedFor(date: string): string {
    if (!/^\d{4}-\d{2}-\d{2}$/.test(date)) return ''
    return readPublishedMap()[date] || ''
  }

  return { read, write, rememberPublished, publishedFor, maxLength: MAX_PLAYER_LENGTH }
}
