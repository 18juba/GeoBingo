import type { AchievementsResponse, BackupCreated, BackupPayload, BackupRecord, ChallengeBoard, DailyBoardStatus, FactLocale, FunnelEvent, GameModality, GameResult, GameSession, GuessResponse, Leaderboard, League, LeagueDurationKind, PublishedResult, SessionFacts, SessionReview, SessionSlot } from '#shared/game-contract'
import type { GameTheme, GameDifficulty } from '#shared/game-themes'

export function useGameApi() {
  const dates = (theme: GameTheme = 'geography', signal?: AbortSignal) =>
    $fetch<{ dates: string[]; difficulties?: Record<string, GameDifficulty> }>('/api/game/boards/dates', { query: { theme }, signal, retry: 0, timeout: 10000 })
  const dailyStatus = (theme: GameTheme = 'geography', signal?: AbortSignal) =>
    $fetch<DailyBoardStatus>('/api/game/daily-status', { query: { theme }, signal, retry: 0, timeout: 10000 })
  const achievements = (theme: GameTheme, ids: string[], signal?: AbortSignal) =>
    $fetch<AchievementsResponse>('/api/game/achievements', { method: 'POST', query: { theme }, body: { ids }, signal, retry: 0, timeout: 10000 })
  const entities = (theme: GameTheme, signal?: AbortSignal) => $fetch<{ entities: { id: string; name: string; aliases: string[]; imageUrl?: string }[] }>('/api/game/entities', { query: { theme }, signal, retry: 0, timeout: 10000 })
  const leaderboard = (theme: GameTheme, signal?: AbortSignal, date?: string) =>
    $fetch<Leaderboard>('/api/game/leaderboard', { query: { theme, ...(date ? { date } : {}) }, signal, retry: 0, timeout: 10000 })
  const session = (theme: GameTheme, slot: SessionSlot, signal?: AbortSignal) => $fetch<GameSession>('/api/game/session', { query: { theme, slot }, signal, retry: 0, timeout: 10000 })
  const startSession = (theme: GameTheme, options: { modality: GameModality; date?: string; difficulty?: GameDifficulty; challenge_code?: string }, signal?: AbortSignal) =>
    $fetch<GameSession>('/api/game/session', { method: 'POST', query: { theme }, body: options, signal, retry: 0, timeout: 10000 })
  const guess = (theme: GameTheme, match: string, payload: { row: number; column: number; answer_id: string }, signal?: AbortSignal) =>
    $fetch<GuessResponse>('/api/game/session/guess', { method: 'POST', query: { theme, match }, body: payload, signal, retry: 0, timeout: 10000 })
  const facts = (theme: GameTheme, match: string, locale: FactLocale, entityId?: string, signal?: AbortSignal) =>
    $fetch<SessionFacts>('/api/game/session/facts', { query: { theme, match, locale, ...(entityId ? { entity_id: entityId } : {}) }, signal, retry: 0, timeout: 10000 })
  const previewFacts = (theme: GameTheme, match: string, locale: FactLocale, entityId: string, signal?: AbortSignal) =>
    $fetch<SessionFacts>('/api/game/session/preview-facts', { query: { theme, match, locale, entity_id: entityId }, signal, retry: 0, timeout: 10000 })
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
  const challenge = (code: string, signal?: AbortSignal) =>
    $fetch<ChallengeBoard>(`/api/game/challenges/${encodeURIComponent(code)}`, { signal, retry: 0, timeout: 10000 })
  const joinChallenge = (code: string, playerName: string, signal?: AbortSignal) =>
    $fetch<ChallengeBoard>(`/api/game/challenges/${encodeURIComponent(code)}/join`, {
      method: 'POST',
      body: { playerName },
      signal,
      retry: 0,
      timeout: 10000,
    })
  const startChallenge = (code: string, signal?: AbortSignal) =>
    $fetch<ChallengeBoard>(`/api/game/challenges/${encodeURIComponent(code)}/start`, {
      method: 'POST',
      signal,
      retry: 0,
      timeout: 10000,
    })
  const rematchChallenge = (code: string, signal?: AbortSignal) =>
    $fetch<ChallengeBoard>(`/api/game/challenges/${encodeURIComponent(code)}/rematch`, {
      method: 'POST',
      signal,
      retry: 0,
      timeout: 10000,
    })
  const createLeague = (
    theme: GameTheme,
    payload: { name: string; playerName: string; durationKind?: LeagueDurationKind; startDate?: string; endDate?: string },
    signal?: AbortSignal,
  ) =>
    $fetch<League>('/api/game/leagues', {
      method: 'POST',
      query: { theme },
      body: payload,
      signal,
      retry: 0,
      timeout: 10000,
    })
  const league = (code: string, signal?: AbortSignal) =>
    $fetch<League>(`/api/game/leagues/${encodeURIComponent(code)}`, { signal, retry: 0, timeout: 10000 })
  const joinLeague = (code: string, playerName: string, signal?: AbortSignal) =>
    $fetch<League>(`/api/game/leagues/${encodeURIComponent(code)}/join`, {
      method: 'POST',
      body: { playerName },
      signal,
      retry: 0,
      timeout: 10000,
    })
  const reminderKey = () =>
    $fetch<{ publicKey: string }>('/api/game/reminders/key', { retry: 0, timeout: 10000 })
  const saveReminder = (endpoint: string, hourUtc: number) =>
    $fetch<{ ok: true }>('/api/game/reminders', { method: 'POST', body: { endpoint, hourUtc }, retry: 0, timeout: 10000 })
  const cancelReminder = () =>
    $fetch<{ ok: true }>('/api/game/reminders/cancel', { method: 'POST', retry: 0, timeout: 10000 })
  const trackMetric = (event: FunnelEvent, meta?: { theme?: GameTheme; modality?: GameModality }) =>
    $fetch<{ ok: true }>('/api/game/metrics', {
      method: 'POST',
      body: { event, ...(meta?.theme ? { theme: meta.theme } : {}), ...(meta?.modality ? { modality: meta.modality } : {}) },
      retry: 0,
      timeout: 5000,
    }).catch(() => undefined)
  const updateChallengeProgress = (code: string, filledCount: number, signal?: AbortSignal) =>
    $fetch<{ ok: true; filledCount: number }>(`/api/game/challenges/${encodeURIComponent(code)}/progress`, {
      method: 'POST',
      body: { filledCount },
      signal,
      retry: 0,
      timeout: 10000,
    })
  const submitSession = (theme: GameTheme, match: string, matrix: string[][], signal?: AbortSignal) =>
    $fetch<GameResult & { durationMs: number; session: GameSession }>('/api/game/session/submit', { method: 'POST', query: { theme, match }, body: { matrix }, signal, retry: 0, timeout: 15000 })
  const publishResult = (theme: GameTheme, match: string, playerName: string, signal?: AbortSignal) =>
    $fetch<PublishedResult>('/api/game/session/result', { method: 'POST', query: { theme, match }, body: { playerName }, signal, retry: 0, timeout: 10000 })
  const createBackup = (payload: BackupPayload, signal?: AbortSignal) =>
    $fetch<BackupCreated>('/api/game/backups', { method: 'POST', body: payload, signal, retry: 0, timeout: 10000 })
  const getBackup = (code: string, signal?: AbortSignal) =>
    $fetch<BackupRecord>(`/api/game/backups/${encodeURIComponent(code)}`, { signal, retry: 0, timeout: 10000 })
  return { dates, dailyStatus, achievements, entities, leaderboard, session, startSession, guess, facts, previewFacts, catalogFacts, review, createChallenge, challenge, joinChallenge, startChallenge, rematchChallenge, updateChallengeProgress, createLeague, league, joinLeague, reminderKey, saveReminder, cancelReminder, trackMetric, submitSession, publishResult, createBackup, getBackup }
}
