import type { SessionSlot } from '#shared/game-contract'
import type { GameTheme } from '#shared/game-themes'

/** Keeps the answers of each unfinished match, one per theme and kind of match. */
export function useBoardDraft() {
  const key = (theme: GameTheme, slot: SessionSlot) => `geobingo-draft-${theme}-${slot}`

  function read(theme: GameTheme, slot: SessionSlot, match: string): unknown[] {
    try {
      const value = JSON.parse(localStorage.getItem(key(theme, slot)) || 'null')
      if (value?.match === match && Array.isArray(value.answers) && value.answers.length === 9) return value.answers
    } catch { /* Storage is optional. */ }
    return []
  }

  function write(theme: GameTheme, slot: SessionSlot, match: string, answers: string[]) {
    try { localStorage.setItem(key(theme, slot), JSON.stringify({ match, answers })) }
    catch { /* The current tab can keep playing. */ }
  }

  function clear(theme: GameTheme, slot: SessionSlot) {
    try { localStorage.removeItem(key(theme, slot)) }
    catch { /* The submitted result is already confirmed. */ }
  }

  return { read, write, clear }
}
