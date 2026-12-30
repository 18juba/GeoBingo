<script setup lang="ts">
import boardCountries from '~/utils/board-countries.json'
import { countryAliases, normalizeCountry } from '~/utils/countries'
import { isLocalBoardImage, optionImageCandidates } from '~/utils/game-display'
import { moveFocusByArrow, shouldIgnoreGlobalKey } from '~/utils/keyboard'
import type { EntityFact, FactLocale } from '#shared/game-contract'
import { SITE_URL, buildPageJsonLd } from '#shared/seo'

const { t, locale, countryName, formatDay } = useI18n()
const runtimeConfig = useRuntimeConfig()
const baseUrl = String(runtimeConfig.public?.siteUrl || SITE_URL)
usePageSeo({
  title: () => `${t('Passaporte de Países (250 Bandeiras)')} · GeoBingo`,
  description: () => t('Colecione as 250 bandeiras em pixel art no Passaporte do GeoBingo. Acerte países nas partidas para carimbar continentes e desbloquear 2.250 curiosidades.'),
  path: '/passaporte',
  jsonLd: () => buildPageJsonLd({
    pageType: 'CollectionPage',
    path: '/passaporte',
    name: `${t('Passaporte de Países (250 Bandeiras)')} · GeoBingo`,
    description: t('Colecione as 250 bandeiras em pixel art no Passaporte do GeoBingo. Acerte países nas partidas para carimbar continentes e desbloquear 2.250 curiosidades.'),
    locale: locale.value,
    breadcrumbs: [
      { name: 'GeoBingo', path: '/' },
      { name: t('Passaporte'), path: '/passaporte' },
    ],
    baseUrl,
  }),
})

const api = useGameApi()
const passport = usePassport()
const { settings } = useGameSettings()

type CatalogCountry = { id: string; code: string; name: string; flag: boolean; capital: string; continent: string; imageUrl?: string }
const catalog = boardCountries as CatalogCountry[]
const entityImageUrls = shallowRef<Record<string, string>>({})
let entitiesRequest: AbortController | undefined

const query = ref('')
const selectedContinents = ref<string[]>([])
const activeCountry = ref<CatalogCountry | null>(null)
const dialogOpen = ref(false)
const factsLoading = ref(false)
const factsError = ref(false)
const factsCache = ref<Record<string, EntityFact[]>>({})
const failedImages = ref<Record<string, boolean>>({})
const searchInputRef = ref<{ focus: () => void }>()
const continentGroupEl = ref<HTMLElement>()
const activeContinentIndex = ref(0)
const gridEl = ref<HTMLElement>()
const activeCountryId = ref('')

const continents = ['África', 'América do Norte', 'América do Sul', 'Antártida', 'Ásia', 'Europa', 'Oceania'] as const

function clearContinents() {
  selectedContinents.value = []
}

function toggleContinent(continent: string) {
  if (selectedContinents.value.includes(continent)) {
    selectedContinents.value = selectedContinents.value.filter(item => item !== continent)
  } else {
    selectedContinents.value = [...selectedContinents.value, continent]
  }
}

const continentStats = computed(() => {
  const byCont = new Map<string, { total: number; unlocked: number }>()
  for (const cont of continents) byCont.set(cont, { total: 0, unlocked: 0 })
  for (const country of catalog) {
    const bucket = byCont.get(country.continent) ?? { total: 0, unlocked: 0 }
    bucket.total++
    if (passport.isDiscovered(country.id)) bucket.unlocked++
    byCont.set(country.continent, bucket)
  }
  return continents.map(name => ({
    name,
    ...(byCont.get(name) || { total: 0, unlocked: 0 }),
  }))
})

const localizedCatalog = computed(() =>
  catalog
    .map(country => ({
      ...country,
      imageUrl: entityImageUrls.value[country.id],
      displayName: countryName(country.code, country.name),
      searchKeys: countryAliases(country).map(normalizeCountry),
      discovered: passport.isDiscovered(country.id),
      entry: passport.entryFor(country.id),
    }))
    .sort((a, b) => {
      if (a.discovered !== b.discovered) return a.discovered ? -1 : 1
      return a.displayName.localeCompare(b.displayName, locale.value)
    }),
)

const filtered = computed(() => {
  const term = normalizeCountry(query.value)
  return localizedCatalog.value.filter(item => {
    if (selectedContinents.value.length > 0 && !selectedContinents.value.includes(item.continent)) return false
    if (term && !item.searchKeys.some(key => key.includes(term))) return false
    return true
  })
})

const activeFacts = computed(() => {
  if (!activeCountry.value) return []
  return factsCache.value[`${locale.value}|${activeCountry.value.id}`] ?? []
})

const curatedFacts = computed(() => {
  const curated = activeFacts.value.filter(item => item.source === 'curated')
  return curated.length > 0 ? curated : activeFacts.value.slice(0, 3)
})

const imageFor = (country: { id: string; code: string; flag: boolean; imageUrl?: string }) =>
  optionImageCandidates({ ...country, imageUrl: country.imageUrl ?? entityImageUrls.value[country.id] }, settings.value.flagStyle)
    .find(src => !failedImages.value[src]) || ''

function markImageFailed(country: { id: string; code: string; flag: boolean; imageUrl?: string }) {
  const src = imageFor(country)
  if (src) failedImages.value[src] = true
}

async function loadFactsFor(country: CatalogCountry) {
  const key = `${locale.value}|${country.id}`
  if (factsCache.value[key]) return
  factsLoading.value = true
  factsError.value = false
  try {
    const res = await api.catalogFacts('geography', locale.value as FactLocale, [country.id])
    factsCache.value = { ...factsCache.value, [key]: res.facts[country.id] ?? [] }
  } catch {
    factsError.value = true
  } finally {
    factsLoading.value = false
  }
}

function openCountry(country: CatalogCountry) {
  if (!passport.isDiscovered(country.id)) return
  activeCountry.value = country
  dialogOpen.value = true
  void loadFactsFor(country)
}

const firstDiscoveredId = computed(() => filtered.value.find(item => item.discovered)?.id || '')
const focusableCountryId = computed(() =>
  filtered.value.some(item => item.discovered && item.id === activeCountryId.value)
    ? activeCountryId.value
    : firstDiscoveredId.value,
)

function gridColumnCount(): number {
  if (!gridEl.value) return 5
  const cols = getComputedStyle(gridEl.value).gridTemplateColumns.trim().split(/\s+/).filter(Boolean).length
  return Math.max(1, cols)
}

function onGridKeydown(event: KeyboardEvent, currentIndex: number) {
  const list = filtered.value
  if (!list.length) return
  const cols = gridColumnCount()
  let step = 0
  let target = -1
  if (event.key === 'ArrowRight') step = 1
  else if (event.key === 'ArrowLeft') step = -1
  else if (event.key === 'ArrowDown') step = cols
  else if (event.key === 'ArrowUp') step = -cols
  else if (event.key === 'Home') target = list.findIndex(item => item.discovered)
  else if (event.key === 'End') {
    for (let i = list.length - 1; i >= 0; i--) {
      if (list[i]!.discovered) { target = i; break }
    }
  } else return
  event.preventDefault()

  if (step !== 0) {
    for (let i = currentIndex + step; i >= 0 && i < list.length; i += step) {
      if (list[i]!.discovered) { target = i; break }
    }
    if (target === -1) {
      const unit = step > 0 ? 1 : -1
      for (let i = currentIndex + unit; i >= 0 && i < list.length; i += unit) {
        if (list[i]!.discovered) { target = i; break }
      }
    }
  }
  if (target === -1 || target === currentIndex) return
  const chosen = list[target]
  if (!chosen) return
  activeCountryId.value = chosen.id
  void nextTick(() => {
    const btn = gridEl.value?.querySelector<HTMLButtonElement>(`button[data-country-id="${chosen.id}"]`)
    btn?.focus()
  })
}

function onSearchKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape' && query.value) {
    event.preventDefault()
    event.stopPropagation()
    query.value = ''
  }
}

function onContinentKeydown(event: KeyboardEvent) {
  const moved = moveFocusByArrow(event, continentGroupEl.value, { orientation: 'horizontal' })
  if (!moved || !continentGroupEl.value) return
  const buttons = Array.from(continentGroupEl.value.querySelectorAll<HTMLButtonElement>('button'))
  const nextIndex = buttons.indexOf(moved as HTMLButtonElement)
  if (nextIndex !== -1) activeContinentIndex.value = nextIndex
}

function onPageKeydown(event: KeyboardEvent) {
  if (dialogOpen.value || shouldIgnoreGlobalKey(event) || event.key !== '/') return
  event.preventDefault()
  searchInputRef.value?.focus()
}

async function loadEntityImages() {
  entitiesRequest?.abort()
  const controller = new AbortController()
  entitiesRequest = controller
  try {
    const res = await api.entities('geography', controller.signal)
    if (controller.signal.aborted) return
    const urls: Record<string, string> = {}
    for (const entity of res.entities) {
      if (entity.imageUrl) urls[entity.id] = entity.imageUrl
    }
    entityImageUrls.value = urls
  } catch {
    // Non-blocking: falls back to local pixelated flags if unavailable.
  }
}

onMounted(() => {
  window.addEventListener('keydown', onPageKeydown)
  void loadEntityImages()
})
onBeforeUnmount(() => {
  window.removeEventListener('keydown', onPageKeydown)
  entitiesRequest?.abort()
})

watch(locale, () => {
  if (dialogOpen.value && activeCountry.value) {
    void loadFactsFor(activeCountry.value)
  }
})
</script>

<template>
  <WorldPage>
    <section class="mx-auto w-full max-w-[1240px]">
      <WorldBackLink chevron />

      <header class="mb-6 flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 class="text-[clamp(40px,5.6vw,62px)] leading-[1.05] font-normal">{{ t('Passaporte') }}</h1>
          <p class="mt-1 font-body text-[15px] text-[var(--color-ink-muted)]">
            {{ t('Acerte países nas partidas para carimbar sua bandeira e desbloquear curiosidades.') }}
          </p>
        </div>
        <div class="flex items-center gap-3">
          <UiBadge tone="accent" size="md" class="text-[26px]">
            {{ passport.discoveredCount.value }}/{{ catalog.length }}
          </UiBadge>
        </div>
      </header>

      <div class="mb-4">
        <UiInput
          ref="searchInputRef"
          v-model="query"
          type="search"
          variant="search"
          size="sm"
          leading-icon="i-pixelarticons-search"
          :aria-label="t('Buscar país')"
          :placeholder="t('Buscar país')"
          clearable
          :clear-label="t('Limpar busca')"
          wrapper-class="w-full"
          @keydown="onSearchKeydown"
        >
          <template #trailing>
            <UiKbd v-if="!query" aria-hidden="true">/</UiKbd>
          </template>
        </UiInput>
      </div>

      <div ref="continentGroupEl" class="mb-5 flex flex-wrap gap-1.5" role="group" :aria-label="t('Filtrar por continente')" @keydown="onContinentKeydown">
        <UiChip
          size="xs"
          class="whitespace-nowrap"
          :active="selectedContinents.length === 0"
          :aria-pressed="selectedContinents.length === 0"
          :tabindex="activeContinentIndex === 0 ? 0 : -1"
          @focus="activeContinentIndex = 0"
          @click="clearContinents"
        >
          {{ t('Todos') }} ({{ passport.discoveredCount.value }}/{{ catalog.length }})
        </UiChip>
        <UiChip
          v-for="(cont, ci) in continentStats"
          :key="cont.name"
          size="xs"
          class="whitespace-nowrap"
          :active="selectedContinents.includes(cont.name)"
          :aria-pressed="selectedContinents.includes(cont.name)"
          :tabindex="activeContinentIndex === ci + 1 ? 0 : -1"
          @focus="activeContinentIndex = ci + 1"
          @click="toggleContinent(cont.name)"
        >
          {{ t(cont.name) }} ({{ cont.unlocked }}/{{ cont.total }})
        </UiChip>
      </div>

      <div v-if="filtered.length" ref="gridEl" class="grid grid-cols-5 gap-2.5 max-[980px]:grid-cols-4 max-[720px]:grid-cols-3 max-[480px]:grid-cols-2">
        <button
          v-for="(country, index) in filtered"
          :key="country.id"
          :data-country-id="country.id"
          type="button"
          :disabled="!country.discovered"
          :tabindex="country.discovered ? (country.id === focusableCountryId ? 0 : -1) : undefined"
          class="group relative flex min-h-[112px] flex-col items-center justify-center gap-1.5 rounded-lg border-2 px-2.5 py-3 text-center focus-visible:outline-[3px] focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)] motion-safe:transition-[transform,border-color,background-color] motion-safe:duration-150"
          :class="country.discovered
            ? 'cursor-pointer border-[var(--color-success-border)]/75 bg-[var(--color-surface-elevated)] hover:border-[var(--color-accent)] hover:bg-[var(--color-surface-hover)] motion-safe:active:scale-[0.98]'
            : 'cursor-default border-[var(--color-border-subtle)] bg-[var(--color-surface)]/70 opacity-60'"
          :aria-label="country.discovered ? `${country.displayName} · ${t('Ver curiosidades')}` : `${t('País bloqueado')} · ${t(country.continent)}`"
          @focus="country.discovered && (activeCountryId = country.id)"
          @click="openCountry(country)"
          @keydown="onGridKeydown($event, index)"
        >
          <template v-if="country.discovered">
            <small v-if="country.entry && country.entry.count > 1" class="absolute top-1.5 right-2 text-[14px] leading-none text-[var(--color-accent)] tabular-nums">×{{ country.entry.count }}</small>
            <img
              v-if="imageFor(country)"
              :src="imageFor(country)"
              alt=""
              width="60"
              height="40"
              loading="lazy"
              class="h-10 w-[60px] object-contain"
              :class="isLocalBoardImage(imageFor(country)) && '[image-rendering:pixelated]'"
              @error="markImageFailed(country)"
            >
            <span class="line-clamp-2 text-[19px] leading-[1.1] text-white">{{ country.displayName }}</span>
          </template>
          <template v-else>
            <UIcon name="i-pixelarticons-lock" class="size-6 text-[var(--color-ink-subtle)]" aria-hidden="true" />
            <span class="text-[19px] leading-none text-[var(--color-ink-subtle)]">???</span>
            <small class="font-body text-[11px] text-[var(--color-ink-subtle)]">{{ t(country.continent) }}</small>
          </template>
        </button>
      </div>
      <WorldNotice v-else role="status">{{ t('Nenhum país encontrado.') }}</WorldNotice>

      <GameDialog
        v-model:open="dialogOpen"
        :title="activeCountry ? countryName(activeCountry.code, activeCountry.name) : t('Passaporte')"
        :description="t('Curiosidades desbloqueadas sobre este país.')"
        size="md"
        flow
      >
        <section v-if="activeCountry" class="dialog-scroll grid min-h-0 gap-4 overflow-auto px-7 pt-5 pb-6 max-[480px]:px-4">
          <header class="flex items-center gap-4">
            <img
              v-if="imageFor(activeCountry)"
              :src="imageFor(activeCountry)"
              alt=""
              width="72"
              height="48"
              class="h-12 w-[72px] shrink-0 object-contain"
              :class="isLocalBoardImage(imageFor(activeCountry)) && '[image-rendering:pixelated]'"
            >
            <div class="min-w-0">
              <h2 class="text-[clamp(30px,4vw,42px)] leading-[1.05] font-normal">{{ countryName(activeCountry.code, activeCountry.name) }}</h2>
              <p class="mt-0.5 font-body text-[14px] text-[var(--color-ink-muted)]">
                {{ t(activeCountry.continent) }}<span v-if="activeCountry.capital"> · {{ activeCountry.capital }}</span>
              </p>
              <p v-if="passport.entryFor(activeCountry.id)" class="mt-0.5 font-body text-[12px] text-[var(--color-accent)]">
                {{ t('Carimbado no passaporte em {date}', { date: formatDay(passport.entryFor(activeCountry.id)!.firstAt, true) }) }}
              </p>
            </div>
          </header>

          <WorldNotice v-if="factsLoading" role="status">{{ t('Carregando curiosidades…') }}</WorldNotice>
          <WorldNotice v-else-if="factsError" role="alert">{{ t('Não foi possível carregar as curiosidades agora.') }}</WorldNotice>
          <ul v-else-if="curatedFacts.length" class="grid gap-2.5">
            <UiCallout
              v-for="fact in curatedFacts"
              :key="fact.id"
              as="li"
              tone="success"
              class="px-4 py-3 text-[19px]"
            >
              {{ fact.text }}
            </UiCallout>
          </ul>
        </section>
      </GameDialog>
    </section>
  </WorldPage>
</template>
