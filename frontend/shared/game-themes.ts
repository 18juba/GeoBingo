export const themeLabels = {
  geography: 'Geografia',
  football_brasileirao: 'Brasileirão',
  football_conmebol: 'CONMEBOL',
} as const

export type GameTheme = keyof typeof themeLabels
export const gameThemes = Object.keys(themeLabels) as GameTheme[]
export const visibleGameThemes: readonly GameTheme[] = ['geography']
export const isGameTheme = (value: unknown): value is GameTheme =>
  typeof value === 'string' && Object.hasOwn(themeLabels, value)

export const difficulties = ['any', 'easy', 'medium', 'hard'] as const
export type GameDifficulty = typeof difficulties[number]
export const isGameDifficulty = (value: unknown): value is GameDifficulty =>
  difficulties.some(difficulty => difficulty === value)

export interface GameOption {
  id?: string
  name: string
  code: string
  flag: boolean
  imageUrl?: string
  continent: string
  aliases: string[]
}
