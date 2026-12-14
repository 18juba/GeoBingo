import type { GameResult, GameSession, Leaderboard, PublishedResult } from '#shared/game-contract'
import type { GameTheme, GameDifficulty } from '#shared/game-themes'

export function useGameApi() {
  const dates = (theme: GameTheme = 'geography', signal?: AbortSignal) => $fetch<{ dates: string[] }>('/api/game/boards/dates', { query: { theme }, signal, retry: 0, timeout: 10000 })
  const entities = (theme: GameTheme, signal?: AbortSignal) => $fetch<{ entities: { id: string; name: string; aliases: string[]; imageUrl?: string }[] }>('/api/game/entities', { query: { theme }, signal, retry: 0, timeout: 10000 })
  const leaderboard = (theme: GameTheme, signal?: AbortSignal) => $fetch<Leaderboard>('/api/game/leaderboard', { query: { theme }, signal, retry: 0, timeout: 10000 })
  const session = (theme: GameTheme, signal?: AbortSignal) => $fetch<GameSession>('/api/game/session', { query: { theme }, signal, retry: 0, timeout: 10000 })
  const startSession = (theme: GameTheme, options: { modality: 'daily' | 'practice'; date?: string; difficulty?: GameDifficulty }, signal?: AbortSignal) =>
    $fetch<GameSession>('/api/game/session', { method: 'POST', query: { theme }, body: options, signal, retry: 0, timeout: 10000 })
  const submitSession = (theme: GameTheme, match: string, matrix: string[][], signal?: AbortSignal) =>
    $fetch<GameResult & { durationMs: number; session: GameSession }>('/api/game/session/submit', { method: 'POST', query: { theme, match }, body: { matrix }, signal, retry: 0, timeout: 15000 })
  const publishResult = (theme: GameTheme, match: string, playerName: string, signal?: AbortSignal) =>
    $fetch<PublishedResult>('/api/game/session/result', { method: 'POST', query: { theme, match }, body: { playerName }, signal, retry: 0, timeout: 10000 })
  return { dates, entities, leaderboard, session, startSession, submitSession, publishResult }
}
