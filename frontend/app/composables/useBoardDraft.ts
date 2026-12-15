import type { MaybeRefOrGetter } from 'vue'
import type { GameTheme } from '#shared/game-themes'

export interface BoardDraft {
  player: string
  answers: unknown[]
}

export function useBoardDraft(theme: MaybeRefOrGetter<GameTheme>) {
  const key = () => `geobingo-draft-${toValue(theme)}`

  function read(match: string): BoardDraft | undefined {
    try {
      const value = JSON.parse(sessionStorage.getItem(key()) || 'null')
      if (value?.match === match && Array.isArray(value.answers) && value.answers.length === 9) {
        return {
          player: typeof value.player === 'string' ? value.player.slice(0, 40) : '',
          answers: value.answers as unknown[],
        }
      }
    } catch { /* Storage is optional. */ }
    return undefined
  }

  function write(match: string, player: string, answerIds: string[]) {
    try {
      sessionStorage.setItem(key(), JSON.stringify({ match, player, answers: answerIds }))
    } catch { /* The current tab can keep playing. */ }
  }

  function clear() {
    try {
      sessionStorage.removeItem(key())
    } catch { /* The submitted result is already confirmed. */ }
  }

  return { read, write, clear }
}
