import { formatCountdown, localTodayISO, nextMidnightMs } from '~/utils/game-rules'
import type { GameDifficulty } from '#shared/game-themes'

export function useDailyBoardStatus() {
  const api = useGameApi()
  const { games } = useGameHistory()
  const dailyDate = useState<string>('daily-status-date', () => '')
  const dailyDifficulty = useState<GameDifficulty | null>('daily-status-difficulty', () => null)
  const loaded = useState<boolean>('daily-status-loaded', () => false)
  const countdown = ref('')

  let timer: ReturnType<typeof setInterval> | undefined
  let active = true

  function tick() {
    countdown.value = formatCountdown(nextMidnightMs(new Date()))
  }

  async function refresh() {
    if (!import.meta.client) return
    try {
      const status = await api.dailyStatus('geography')
      if (!active) return
      dailyDate.value = status.date
      dailyDifficulty.value = status.difficulty ?? null
      loaded.value = true
    } catch {
      loaded.value = true
    }
  }

  const targetDate = computed(() => dailyDate.value || localTodayISO())
  const todayCompleted = computed(() =>
    games.value.some(game => game.date === targetDate.value && game.won),
  )

  onMounted(() => {
    tick()
    timer = setInterval(tick, 1000)
    if (!loaded.value) void refresh()
  })

  onBeforeUnmount(() => {
    active = false
    if (timer) clearInterval(timer)
  })

  return {
    dailyDate: targetDate,
    dailyDifficulty,
    todayCompleted,
    countdown,
    refresh,
  }
}
