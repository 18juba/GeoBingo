import { isDailyStreak } from '#shared/game-contract'
import type { DailyStreak } from '#shared/game-contract'
import { mergeDailyStreak, recordDailyStreak } from '~/utils/game-rules'

const STORAGE_KEY = 'geobingo-streak'

export function useDailyStreak() {
  const streak = useState<DailyStreak | null>('daily-streak', () => null)
  const loaded = useState('daily-streak-loaded', () => false)

  function load() {
    if (!import.meta.client || loaded.value) return
    loaded.value = true
    try {
      const raw: unknown = JSON.parse(localStorage.getItem(STORAGE_KEY) || 'null')
      if (isDailyStreak(raw)) streak.value = raw
    } catch { /* Storage is optional. */ }
  }

  function save(next: DailyStreak) {
    if (next === streak.value) return
    streak.value = next
    try { localStorage.setItem(STORAGE_KEY, JSON.stringify(next)) }
    catch { /* The current tab keeps the streak. */ }
  }

  function record(date: string, correct: number) {
    load()
    save(recordDailyStreak(streak.value, date, correct))
  }

  function merge(incoming: DailyStreak) {
    load()
    save(mergeDailyStreak(streak.value, incoming))
  }

  onMounted(load)
  return { streak, load, record, merge }
}
