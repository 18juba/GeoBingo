import { durationLabel } from '~/utils/game-display'

export function useGameClock(canRun: () => boolean) {
  const elapsed = ref(0)
  const time = computed(() => durationLabel(elapsed.value))
  let startedAt = 0
  let timer: ReturnType<typeof setInterval> | undefined

  function update() {
    if (!startedAt) return
    elapsed.value = Math.max(0, Math.floor((Date.now() - startedAt) / 1000))
  }

  function clearTimer() {
    if (timer) {
      clearInterval(timer)
      timer = undefined
    }
  }

  function resume() {
    if (typeof document === 'undefined' || document.hidden || !startedAt || !canRun()) return
    update()
    if (!timer) timer = setInterval(update, 1000)
  }

  function start(initialDurationMs = 0) {
    if (timer || !canRun()) return
    startedAt = Date.now() - Math.max(0, initialDurationMs)
    resume()
  }

  function stop(finalDurationMs?: number) {
    clearTimer()
    if (typeof finalDurationMs === 'number') {
      elapsed.value = Math.max(0, Math.floor(finalDurationMs / 1000))
    }
  }

  function reset() {
    clearTimer()
    startedAt = 0
    elapsed.value = 0
  }

  function onVisibilityChange() {
    if (document.hidden) clearTimer()
    else resume()
  }

  onMounted(() => {
    document.addEventListener('visibilitychange', onVisibilityChange)
  })

  onBeforeUnmount(() => {
    document.removeEventListener('visibilitychange', onVisibilityChange)
    clearTimer()
  })

  return { elapsed, time, start, stop, reset }
}
