export interface BoardCategory { slug: string; label: string; group: string }
export interface GameBoard { date: string; rows: BoardCategory[]; columns: BoardCategory[] }
export interface GameResult { won: boolean; cells: boolean[] }
const record = (v: unknown): v is Record<string, unknown> => !!v && typeof v === 'object' && !Array.isArray(v)
export function isGameDate(value: unknown): value is string {
  return typeof value === 'string' && /^\d{4}-\d{2}-\d{2}$/.test(value)
    && !Number.isNaN(Date.parse(value + 'T00:00:00Z')) && new Date(value + 'T00:00:00Z').toISOString().slice(0, 10) === value
}
export function publicBoard(value: unknown): GameBoard {
  if (!record(value) || value.game_mode !== 'geography' || typeof value.play_date !== 'string' || !isGameDate(value.play_date.slice(0, 10))) throw new Error('Invalid board')
  const categories = (items: unknown): BoardCategory[] => {
    if (!Array.isArray(items) || items.length !== 3) throw new Error('Invalid categories')
    return items.map(item => {
      if (!record(item) || typeof item.slug !== 'string' || !/^[a-z0-9-]{1,80}$/.test(item.slug)
        || typeof item.label !== 'string' || !item.label.trim() || item.label.length > 120
        || typeof item.group_key !== 'string' || !/^[a-z0-9_-]{1,40}$/.test(item.group_key)) throw new Error('Invalid category')
      return { slug: item.slug, label: item.label, group: item.group_key }
    })
  }
  return { date: value.play_date.slice(0, 10), rows: categories(value.rows), columns: categories(value.columns) }
}
export function submissionMatrix(body: unknown, ids: Set<string>): string[][] {
  if (!record(body) || Object.keys(body).length !== 1 || !Array.isArray(body.matrix) || body.matrix.length !== 3) throw new Error('Invalid matrix')
  const matrix = body.matrix.map(row => {
    if (!Array.isArray(row) || row.length !== 3 || row.some(id => typeof id !== 'string' || !/^[A-Z]{3}$/.test(id) || !ids.has(id))) throw new Error('Invalid country')
    return row as string[]
  })
  if (new Set(matrix.flat()).size !== 9) throw new Error('Duplicate countries')
  return matrix
}
export function publicResult(won: unknown, cells: unknown): GameResult {
  if (typeof won !== 'boolean' || !Array.isArray(cells) || cells.length !== 9 || cells.some(v => typeof v !== 'boolean') || won !== cells.every(Boolean)) throw new Error('Inconsistent validation')
  return { won, cells }
}
