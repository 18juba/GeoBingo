export type CellState = 'empty' | 'filled' | 'correct' | 'wrong'

export interface Cell {
  country: string | null
  state: CellState
}