const STORAGE_KEY = 'geobingo-difficulty-wins-v1'

export interface DifficultyWins {
  easy: boolean
  medium: boolean
  hard: boolean
}

export function useAchievements() {
  const wins = useState<DifficultyWins>('difficulty-wins', () => ({ easy: false, medium: false, hard: false }))
  const loaded = useState<boolean>('difficulty-wins-loaded', () => false)

  function load() {
    if (loaded.value || !import.meta.client) return
    loaded.value = true
    try {
      const raw: unknown = JSON.parse(localStorage.getItem(STORAGE_KEY) || '{}')
      if (!raw || typeof raw !== 'object' || Array.isArray(raw)) return
      const obj = raw as Record<string, unknown>
      wins.value = {
        easy: obj.easy === true,
        medium: obj.medium === true,
        hard: obj.hard === true,
      }
    } catch {
      // Ignore unavailable storage.
    }
  }

  function recordDifficultyWin(difficulty?: string | null) {
    load()
    if (difficulty !== 'easy' && difficulty !== 'medium' && difficulty !== 'hard') return
    if (wins.value[difficulty]) return
    wins.value = { ...wins.value, [difficulty]: true }
    if (!import.meta.client) return
    try {
      localStorage.setItem(STORAGE_KEY, JSON.stringify(wins.value))
    } catch {
      // Ignore unavailable storage.
    }
  }

  const allDifficulties = computed(() => wins.value.easy && wins.value.medium && wins.value.hard)
  const unlockedCount = computed(() =>
    Number(wins.value.easy) + Number(wins.value.medium) + Number(wins.value.hard),
  )

  onMounted(load)

  return {
    difficultyWins: wins,
    allDifficulties,
    unlockedCount,
    load,
    recordDifficultyWin,
  }
}
