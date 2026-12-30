import { activeDailyStreak, formatCountdown, localTodayISO } from '~/utils/game-rules'
import type { GameDifficulty } from '#shared/game-themes'

const RETRY_MS = 60_000

export function useDailyBoardStatus() {
  const api = useGameApi()
  const { streak } = useDailyStreak()
  const boardDate = useState<string>('daily-status-date', () => '')
  const dailyDifficulty = useState<GameDifficulty | null>('daily-status-difficulty', () => null)
  // The server says when the board changes: it follows the game time zone, not this device.
  const changesAt = useState<number>('daily-status-changes-at', () => 0)
  const refreshAt = useState<number>('daily-status-refresh-at', () => 0)
  const countdown = ref('')
  let timer: ReturnType<typeof setInterval> | undefined

  async function refresh() {
    refreshAt.value = Date.now() + RETRY_MS
    try {
      const status = await api.dailyStatus('geography')
      boardDate.value = status.date
      dailyDifficulty.value = status.difficulty ?? null
      changesAt.value = Date.now() + status.nextInMs
      refreshAt.value = changesAt.value
      updateCountdown()
    } catch { /* The next tick after RETRY_MS tries again. */ }
  }

  function updateCountdown() {
    const left = changesAt.value - Date.now()
    countdown.value = left > 0 ? formatCountdown(left) : ''
  }

  function tick() {
    updateCountdown()
    if (Date.now() >= refreshAt.value) void refresh()
  }

  const dailyDate = computed(() => boardDate.value || localTodayISO())
  const currentStreak = computed(() => activeDailyStreak(streak.value, dailyDate.value))
  const todayScore = computed(() => streak.value?.last === dailyDate.value ? streak.value.correct : null)

  onMounted(() => {
    tick()
    timer = setInterval(tick, 1000)
  })
  onBeforeUnmount(() => clearInterval(timer))

  return { dailyDate, dailyDifficulty, countdown, currentStreak, todayScore }
}
