export interface SavedGame {
  id: string
  date: string
  player: string
  seconds: number
  won: boolean
  countries: string[]
}
export function useGameHistory() {
  const games = useState<SavedGame[]>('saved-games', () => [])
  const loaded = useState('history-loaded', () => false)
  const storageError = useState('history-storage-error', () => false)
  function load() {
    if (loaded.value) return
    loaded.value = true
    try {
      const raw: unknown = JSON.parse(localStorage.getItem('geobingo-history') || '[]')
      if (!Array.isArray(raw)) return
      games.value = raw.filter((v): v is SavedGame => Boolean(v)
        && typeof v.id === 'string' && v.id.length <= 80
        && typeof v.date === 'string' && /^\d{4}-\d{2}-\d{2}$/.test(v.date)
        && typeof v.player === 'string' && v.player.length <= 40
        && Number.isSafeInteger(v.seconds) && v.seconds >= 0
        && typeof v.won === 'boolean'
        && Array.isArray(v.countries) && v.countries.length === 9
        && v.countries.every((c: unknown) => typeof c === 'string' && c.length <= 32 && /^(?:[a-z]{2}(?:-[a-z]{3})?|[a-z]{4,24}(?:-[a-z]{2,24})*)$/.test(c))).slice(-100)
    } catch { storageError.value = true }
  }
  function save(game: SavedGame) {
    load()
    if (games.value.some(v => v.id === game.id)) return
    games.value = [...games.value, game].slice(-100)
    try { localStorage.setItem('geobingo-history', JSON.stringify(games.value)) }
    catch { storageError.value = true }
  }
  function mergeGames(incoming: readonly SavedGame[]): number {
    load()
    const seen = new Set(games.value.map(v => v.id))
    const fresh = incoming.filter(v => {
      if (seen.has(v.id)) return false
      seen.add(v.id)
      return true
    })
    if (fresh.length === 0) return 0
    games.value = [...games.value, ...fresh].sort((a, b) => a.date.localeCompare(b.date)).slice(-100)
    try { localStorage.setItem('geobingo-history', JSON.stringify(games.value)) }
    catch { storageError.value = true }
    return fresh.length
  }
  onMounted(load)
  return { games, loaded, storageError, load, save, mergeGames }
}
