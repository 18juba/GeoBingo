import type { EntityFact, FactLocale } from '#shared/game-contract'
import type { GameTheme } from '#shared/game-themes'
import { pickNextFactId } from '~/utils/game-rules'

const STORAGE_KEY = 'geobingo-seen-facts'
const MAX_STORED_IDS_PER_KEY = 40

function readSeenStore(): Record<string, number[]> {
  if (!import.meta.client) return {}
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    if (!raw) return {}
    const parsed = JSON.parse(raw)
    if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) return {}
    return parsed as Record<string, number[]>
  } catch {
    return {}
  }
}

function writeSeenStore(store: Record<string, number[]>) {
  if (!import.meta.client) return
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(store))
  } catch {
    // Ignore storage quota or privacy-mode failures.
  }
}

export function useEntityFacts() {
  const api = useGameApi()
  const { locale } = useI18n()

  const cache = ref<Record<string, Record<string, EntityFact[]>>>({})
  const activeFacts = ref<Record<string, EntityFact | null>>({})
  const loading = ref(false)
  let inFlightKey = ''

  const cacheKey = (match: string, loc: FactLocale) => `${match}|${loc}`
  const seenKey = (theme: GameTheme, entityId: string, loc: FactLocale) => `${theme}|${entityId}|${loc}`

  function factsFor(match: string | undefined, entityId: string): EntityFact[] {
    if (!match || !entityId) return []
    const bucket = cache.value[cacheKey(match, locale.value as FactLocale)]
    return bucket?.[entityId] ?? []
  }

  function hasMultiple(match: string | undefined, entityId: string): boolean {
    return factsFor(match, entityId).length > 1
  }

  function activeFact(match: string | undefined, entityId: string): EntityFact | null {
    if (!match || !entityId) return null
    return activeFacts.value[`${cacheKey(match, locale.value as FactLocale)}|${entityId}`] ?? null
  }

  function rotateFact(theme: GameTheme, match: string | undefined, entityId: string): EntityFact | null {
    if (!match || !entityId) return null
    const list = factsFor(match, entityId)
    if (list.length === 0) return null
    const loc = locale.value as FactLocale
    const activeKey = `${cacheKey(match, loc)}|${entityId}`
    const current = activeFacts.value[activeKey]
    const store = readSeenStore()
    const storageKey = seenKey(theme, entityId, loc)
    const seen = Array.isArray(store[storageKey]) ? store[storageKey]! : []
    const picked = pickNextFactId(list.map(item => item.id), seen, current?.id)
    if (!picked) return null
    const next = list.find(item => item.id === picked.id) ?? list[0]!
    store[storageKey] = picked.nextSeen.slice(-MAX_STORED_IDS_PER_KEY)
    writeSeenStore(store)
    activeFacts.value = { ...activeFacts.value, [activeKey]: next }
    return next
  }

  function ensureFact(theme: GameTheme, match: string | undefined, entityId: string): EntityFact | null {
    return activeFact(match, entityId) ?? rotateFact(theme, match, entityId)
  }

  async function loadFacts(theme: GameTheme, match: string, entityId?: string, signal?: AbortSignal): Promise<Record<string, EntityFact[]>> {
    const loc = locale.value as FactLocale
    const key = cacheKey(match, loc)
    const requestId = `${key}|${entityId ?? '*'}`
    if (inFlightKey === requestId && loading.value) {
      return cache.value[key] ?? {}
    }
    inFlightKey = requestId
    loading.value = true
    try {
      const response = await api.facts(theme, match, loc, entityId, signal)
      const previous = cache.value[key] ?? {}
      const merged = entityId
        ? { ...previous, ...response.facts }
        : { ...previous, ...response.facts }
      cache.value = { ...cache.value, [key]: merged }
      return merged
    } catch {
      return cache.value[key] ?? {}
    } finally {
      if (inFlightKey === requestId) loading.value = false
    }
  }

  async function loadPreviewFacts(theme: GameTheme, match: string, entityId: string, signal?: AbortSignal): Promise<Record<string, EntityFact[]>> {
    const loc = locale.value as FactLocale
    const key = cacheKey(match, loc)
    const bucket = cache.value[key]
    if (bucket && Object.prototype.hasOwnProperty.call(bucket, entityId)) {
      return bucket
    }
    const requestId = `preview|${key}|${entityId}`
    if (inFlightKey === requestId && loading.value) {
      return cache.value[key] ?? {}
    }
    inFlightKey = requestId
    loading.value = true
    try {
      const response = await api.previewFacts(theme, match, loc, entityId, signal)
      const curatedOnly = (response.facts[entityId] ?? []).filter(item => item.source === 'curated')
      const previous = cache.value[key] ?? {}
      const merged = { ...previous, [entityId]: curatedOnly }
      cache.value = { ...cache.value, [key]: merged }
      return merged
    } catch {
      return cache.value[key] ?? {}
    } finally {
      if (inFlightKey === requestId) loading.value = false
    }
  }

  function reset() {
    cache.value = {}
    activeFacts.value = {}
    loading.value = false
    inFlightKey = ''
  }

  return {
    loading: readonly(loading),
    factsFor,
    hasMultiple,
    activeFact,
    ensureFact,
    rotateFact,
    loadFacts,
    loadPreviewFacts,
    reset,
  }
}
