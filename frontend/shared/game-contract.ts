import type { GameTheme } from './game-themes'

export interface BoardCategory { slug: string; label: string; group: string }
export interface GameBoard { date: string; rows: BoardCategory[]; columns: BoardCategory[] }
export interface GameResult { won: boolean; cells: boolean[] }
export interface GameSession { match: string; board: GameBoard; modality: 'daily' | 'practice'; matrix: string[][]; attempts: number; durationMs: number; won: boolean; finished: boolean; cellResults?: boolean[] }
export interface PublishedResult { published: true; playerName: string; durationMs: number }
export interface Leaderboard { date: string; entries: { position: number; player: string; seconds: number }[] }
export const record = (v: unknown): v is Record<string, unknown> => !!v && typeof v === 'object' && !Array.isArray(v)
const DISALLOWED_NAME_CHARS = /[\p{Cc}\p{Cf}\p{Zl}\p{Zp}\u2800\u3164\uFFA0\u115F\u1160\u180E]/u
const EXCESSIVE_COMBINING = /[\p{Mn}\p{Me}]{3,}/u
export function normalizePlayerName(value: unknown): string | null {
  if (typeof value !== 'string') return null
  if (DISALLOWED_NAME_CHARS.test(value) || EXCESSIVE_COMBINING.test(value)) return null
  const normalized = value.trim().replace(/\s+/g, ' ')
  const runes = Array.from(normalized)
  if (runes.length < 1 || runes.length > 40) return null
  if (!runes.some(ch => !/\s/u.test(ch) && !/[\p{Mn}\p{Me}]/u.test(ch))) return null
  return normalized
}
export function isGameDate(value: unknown): value is string {
  return typeof value === 'string' && /^\d{4}-\d{2}-\d{2}$/.test(value)
    && !Number.isNaN(Date.parse(value + 'T00:00:00Z')) && new Date(value + 'T00:00:00Z').toISOString().slice(0, 10) === value
}
export function publicBoard(value: unknown, theme: GameTheme = 'geography', practice = false): GameBoard {
  if (!record(value) || value.theme !== theme) throw new Error('Invalid board')
  const date = typeof value.play_date === 'string' ? value.play_date.slice(0, 10) : ''
  if (!practice && !isGameDate(date)) throw new Error('Invalid board date')
  const categories = (items: unknown): BoardCategory[] => {
    if (!Array.isArray(items) || items.length !== 3) throw new Error('Invalid categories')
    return items.map(item => {
      if (!record(item) || typeof item.slug !== 'string' || !/^[a-z0-9-]{1,80}$/.test(item.slug)
        || typeof item.label !== 'string' || !item.label.trim() || item.label.length > 120
        || typeof item.group_key !== 'string' || !/^[a-z0-9_:-]{1,100}$/.test(item.group_key)) throw new Error('Invalid category')
      return { slug: item.slug, label: item.label, group: item.group_key }
    })
  }
  return { date, rows: categories(value.rows), columns: categories(value.columns) }
}
export function submissionMatrix(body: unknown, ids: ReadonlySet<string>): string[][] {
  if (!record(body) || Object.keys(body).length !== 1 || !Array.isArray(body.matrix) || body.matrix.length !== 3) throw new Error('Invalid matrix')
  const matrix = body.matrix.map(row => {
    if (!Array.isArray(row) || row.length !== 3 || row.some(id => typeof id !== 'string' || !ids.has(id))) throw new Error('Invalid country')
    return row as string[]
  })
  if (new Set(matrix.flat()).size !== 9) throw new Error('Duplicate countries')
  return matrix
}
export function publicResult(won: unknown, cells: unknown): GameResult {
  if (typeof won !== 'boolean' || !Array.isArray(cells) || cells.length !== 9 || cells.some(v => typeof v !== 'boolean') || won !== cells.every(Boolean)) throw new Error('Inconsistent validation')
  return { won, cells }
}
