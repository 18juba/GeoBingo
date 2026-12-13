import type { GameBoard, GameResult } from '../../shared/game-contract'
export function useGameApi() {
  const board = (date?: string, signal?: AbortSignal) => $fetch<GameBoard>(date ? `/api/game/boards/${encodeURIComponent(date)}` : '/api/game/boards/today', { signal, retry: 0, timeout: 10000 })
  const dates = () => $fetch<{ dates: string[] }>('/api/game/boards/dates', { retry: 0, timeout: 10000 })
  const submit = (date: string, matrix: string[][], signal?: AbortSignal) => $fetch<GameResult>(`/api/game/boards/${encodeURIComponent(date)}/submit`, { method: 'POST', body: { matrix }, signal, retry: 0, timeout: 30000 })
  return { board, dates, submit }
}
