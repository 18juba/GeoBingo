export interface PassportEntry {
  firstAt: string
  count: number
}

const STORAGE_KEY = 'geobingo-passport-v1'
const ISO3_RE = /^[A-Z]{3}$/

function readStore(): Record<string, PassportEntry> {
  if (!import.meta.client) return {}
  try {
    const raw: unknown = JSON.parse(localStorage.getItem(STORAGE_KEY) || '{}')
    if (!raw || typeof raw !== 'object' || Array.isArray(raw)) return {}
    const clean: Record<string, PassportEntry> = {}
    for (const [id, value] of Object.entries(raw as Record<string, unknown>)) {
      if (!ISO3_RE.test(id) || !value || typeof value !== 'object' || Array.isArray(value)) continue
      const item = value as { firstAt?: unknown; count?: unknown }
      const firstAt = typeof item.firstAt === 'string' && item.firstAt.length <= 32 ? item.firstAt : new Date().toISOString().slice(0, 10)
      const count = typeof item.count === 'number' && Number.isSafeInteger(item.count) && item.count > 0 ? item.count : 1
      clean[id] = { firstAt, count }
    }
    return clean
  } catch {
    return {}
  }
}

export function usePassport() {
  const entries = useState<Record<string, PassportEntry>>('geobingo-passport', () => ({}))
  const loaded = useState('geobingo-passport-loaded', () => false)

  function load() {
    if (loaded.value || !import.meta.client) return
    loaded.value = true
    entries.value = readStore()
  }

  function recordDiscovery(ids: readonly string[]): string[] {
    load()
    const today = new Date().toISOString().slice(0, 10)
    const next = { ...entries.value }
    const newlyUnlocked: string[] = []
    let changed = false
    for (const raw of ids) {
      const id = raw.trim().toUpperCase()
      if (!ISO3_RE.test(id)) continue
      const existing = next[id]
      if (existing) {
        next[id] = { firstAt: existing.firstAt, count: existing.count + 1 }
      } else {
        next[id] = { firstAt: today, count: 1 }
        newlyUnlocked.push(id)
      }
      changed = true
    }
    if (!changed) return []
    entries.value = next
    if (import.meta.client) {
      try {
        localStorage.setItem(STORAGE_KEY, JSON.stringify(next))
      } catch {
        // Ignore storage quota or private-mode failures.
      }
    }
    return newlyUnlocked
  }

  function mergeEntries(incoming: Readonly<Record<string, PassportEntry>>): number {
    load()
    const next = { ...entries.value }
    let added = 0
    for (const [rawId, entry] of Object.entries(incoming)) {
      const id = rawId.trim().toUpperCase()
      if (!ISO3_RE.test(id)) continue
      const existing = next[id]
      if (!existing) {
        next[id] = { firstAt: entry.firstAt, count: entry.count }
        added++
      } else {
        const earliest = entry.firstAt < existing.firstAt ? entry.firstAt : existing.firstAt
        next[id] = { firstAt: earliest, count: Math.max(existing.count, entry.count) }
      }
    }
    entries.value = next
    if (import.meta.client) {
      try {
        localStorage.setItem(STORAGE_KEY, JSON.stringify(next))
      } catch {
        // Ignore storage quota or private-mode failures.
      }
    }
    return added
  }

  const discoveredIds = computed(() => Object.keys(entries.value).sort())
  const discoveredCount = computed(() => discoveredIds.value.length)
  const isDiscovered = (id: string) => Boolean(entries.value[id.toUpperCase()])
  const entryFor = (id: string) => entries.value[id.toUpperCase()] ?? null

  onMounted(load)

  return {
    entries: readonly(entries),
    loaded: readonly(loaded),
    discoveredIds,
    discoveredCount,
    isDiscovered,
    entryFor,
    recordDiscovery,
    mergeEntries,
    load,
  }
}
