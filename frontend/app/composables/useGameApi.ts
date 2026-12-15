import type { ChallengeBoard, FactLocale, GameModality, GameResult, GameSession, GuessResponse, Leaderboard, PublishedResult, SessionFacts, SessionReview } from '#shared/game-contract'
import type { GameTheme, GameDifficulty } from '#shared/game-themes'

export function useGameApi() {
  const dates = (theme: GameTheme = 'geography', signal?: AbortSignal) => $fetch<{ dates: string[] }>('/api/game/boards/dates', { query: { theme }, signal, retry: 0, timeout: 10000 })
  const entities = (theme: GameTheme, signal?: AbortSignal) => $fetch<{ entities: { id: string; name: string; aliases: string[]; imageUrl?: string }[] }>('/api/game/entities', { query: { theme }, signal, retry: 0, timeout: 10000 })
  const leaderboard = (theme: GameTheme, signal?: AbortSignal) => $fetch<Leaderboard>('/api/game/leaderboard', { query: { theme }, signal, retry: 0, timeout: 10000 })
  const session = (theme: GameTheme, signal?: AbortSignal) => $fetch<GameSession>('/api/game/session', { query: { theme }, signal, retry: 0, timeout: 10000 })
  const startSession = (theme: GameTheme, options: { modality: GameModality; date?: string; difficulty?: GameDifficulty; challenge_code?: string }, signal?: AbortSignal) =>
    $fetch<GameSession>('/api/game/session', { method: 'POST', query: { theme }, body: options, signal, retry: 0, timeout: 10000 })
  const guess = (theme: GameTheme, match: string, payload: { row: number; column: number; answer_id: string }, signal?: AbortSignal) =>
    $fetch<GuessResponse>('/api/game/session/guess', { method: 'POST', query: { theme, match }, body: payload, signal, retry: 0, timeout: 10000 })
  const facts = (theme: GameTheme, match: string, locale: FactLocale, entityId?: string, signal?: AbortSignal) =>
    $fetch<SessionFacts>('/api/game/session/facts', { query: { theme, match, locale, ...(entityId ? { entity_id: entityId } : {}) }, signal, retry: 0, timeout: 10000 })
  const catalogFacts = (theme: GameTheme, locale: FactLocale, ids: string[], signal?: AbortSignal) =>
    $fetch<SessionFacts>('/api/game/facts', { query: { theme, locale, ids: ids.join(',') }, signal, retry: 0, timeout: 10000 })
  const review = (theme: GameTheme, match: string, signal?: AbortSignal) =>
    $fetch<SessionReview>('/api/game/session/review', { query: { theme, match }, signal, retry: 0, timeout: 10000 })
  const createChallenge = (theme: GameTheme, difficulty: GameDifficulty = 'any', playerName?: string, signal?: AbortSignal) =>
    $fetch<ChallengeBoard>('/api/game/challenges', {
      method: 'POST',
      query: { theme },
      body: { difficulty, ...(playerName ? { playerName } : {}) },
      signal,
      retry: 0,
      timeout: 10000,
    })
  const challenge = (theme: GameTheme, code: string, signal?: AbortSignal) =>
    $fetch<ChallengeBoard>(`/api/game/challenges/${encodeURIComponent(code)}`, { query: { theme }, signal, retry: 0, timeout: 10000 })
  const joinChallenge = (theme: GameTheme, code: string, playerName: string, signal?: AbortSignal) =>
    $fetch<ChallengeBoard>(`/api/game/challenges/${encodeURIComponent(code)}/join`, {
      method: 'POST',
      query: { theme },
      body: { playerName },
      signal,
      retry: 0,
      timeout: 10000,
    })
  const startChallenge = (theme: GameTheme, code: string, signal?: AbortSignal) =>
    $fetch<ChallengeBoard>(`/api/game/challenges/${encodeURIComponent(code)}/start`, {
      method: 'POST',
      query: { theme },
      signal,
      retry: 0,
      timeout: 10000,
    })
  const submitSession = (theme: GameTheme, match: string, matrix: string[][], signal?: AbortSignal) =>
    $fetch<GameResult & { durationMs: number; session: GameSession }>('/api/game/session/submit', { method: 'POST', query: { theme, match }, body: { matrix }, signal, retry: 0, timeout: 15000 })
  const publishResult = (theme: GameTheme, match: string, playerName: string, signal?: AbortSignal) =>
    $fetch<PublishedResult>('/api/game/session/result', { method: 'POST', query: { theme, match }, body: { playerName }, signal, retry: 0, timeout: 10000 })
  return { dates, entities, leaderboard, session, startSession, guess, facts, catalogFacts, review, createChallenge, challenge, joinChallenge, startChallenge, submitSession, publishResult }
}
