import type { FunnelEvent, GameModality } from '#shared/game-contract'
import type { GameTheme } from '#shared/game-themes'

export function useFunnelMetrics() {
  const api = useGameApi()
  function track(event: FunnelEvent, meta?: { theme?: GameTheme; modality?: GameModality }) {
    if (!import.meta.client) return
    void api.trackMetric(event, meta)
  }
  return { track }
}
