const STORAGE_KEY = 'geobingo-player'
const MAX_PLAYER_LENGTH = 40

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

  return { read, write, maxLength: MAX_PLAYER_LENGTH }
}
