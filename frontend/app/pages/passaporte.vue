<script setup lang="ts">
import boardCountries from '~/utils/board-countries.json'
import { countryAliases, normalizeCountry } from '~/utils/countries'
import { computeDailyStreak } from '~/utils/game-rules'
import { isLocalBoardImage, optionImageCandidates } from '~/utils/game-display'
import type { EntityFact, FactLocale } from '#shared/game-contract'

const { t, locale, countryName, formatDay } = useI18n()
useSeoMeta({ title: () => 'GeoBingo · ' + t('Passaporte') })

const api = useGameApi()
const passport = usePassport()
const { games } = useGameHistory()

type CatalogCountry = { id: string; code: string; name: string; flag: boolean; capital: string; continent: string }
const catalog = boardCountries as CatalogCountry[]

const query = ref('')
const selectedContinent = ref('all')
const onlyDiscovered = ref(false)
const activeCountry = ref<CatalogCountry | null>(null)
const dialogOpen = ref(false)
const factsLoading = ref(false)
const factsError = ref(false)
const factsCache = ref<Record<string, EntityFact[]>>({})
const failedImages = ref<Record<string, boolean>>({})

const continents = ['África', 'América do Norte', 'América do Sul', 'Antártida', 'Ásia', 'Europa', 'Oceania'] as const

const todayISO = computed(() => {
  const parts = new Intl.DateTimeFormat('en-CA', { year: 'numeric', month: '2-digit', day: '2-digit' }).formatToParts(new Date())
  const get = (type: string) => parts.find(p => p.type === type)?.value || ''
  return `${get('year')}-${get('month')}-${get('day')}`
})

const streak = computed(() => computeDailyStreak(games.value, todayISO.value))
const progressPct = computed(() => Math.round((passport.discoveredCount.value / Math.max(1, catalog.length)) * 100))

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
    if (selectedContinent.value !== 'all' && item.continent !== selectedContinent.value) return false
    if (onlyDiscovered.value && !item.discovered) return false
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

const imageFor = (country: { code: string; flag: boolean }) =>
  optionImageCandidates(country).find(src => !failedImages.value[src]) || ''

function markImageFailed(country: { code: string; flag: boolean }) {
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

watch(locale, () => {
  if (dialogOpen.value && activeCountry.value) {
    void loadFactsFor(activeCountry.value)
  }
})
</script>

<template>
  <WorldPage>
    <section class="mx-auto max-w-[1140px]">
      <WorldBackLink chevron />

      <header class="mb-6 flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 class="text-[clamp(40px,5.6vw,62px)] leading-[1.05] font-normal">{{ t('Passaporte') }}</h1>
          <p class="mt-1 font-[var(--font-body)] text-[15px] text-[var(--color-ink-muted)]">
            {{ t('Acerte países nas partidas para carimbar sua bandeira e desbloquear curiosidades.') }}
          </p>
        </div>
        <div class="flex items-center gap-3">
          <span class="rounded-lg border-2 border-[var(--color-accent)] bg-[var(--color-surface-elevated)] px-4 py-2 text-[26px] leading-none text-[var(--color-accent-soft)] tabular-nums">
            {{ passport.discoveredCount.value }}/{{ catalog.length }}
          </span>
        </div>
      </header>

      <div class="mb-6 grid grid-cols-4 gap-3 max-[760px]:grid-cols-2">
        <div class="rounded-xl border-2 border-[var(--color-border-panel)] bg-[var(--color-surface)] px-4 py-3">
          <p class="font-[var(--font-body)] text-[12px] tracking-[0.06em] text-[var(--color-ink-muted)] uppercase">{{ t('Carimbados') }}</p>
          <p class="mt-1 text-[34px] leading-none text-[var(--color-accent-soft)] tabular-nums">{{ progressPct }}%</p>
          <div class="mt-2 h-2 w-full overflow-hidden rounded-full bg-[var(--color-surface-elevated)]" aria-hidden="true">
            <div class="h-full bg-[var(--color-primary)] motion-safe:transition-[width] motion-safe:duration-300" :style="{ width: progressPct + '%' }" />
          </div>
        </div>
        <div class="rounded-xl border-2 border-[var(--color-border-panel)] bg-[var(--color-surface)] px-4 py-3">
          <p class="font-[var(--font-body)] text-[12px] tracking-[0.06em] text-[var(--color-ink-muted)] uppercase">{{ t('Sequência atual') }}</p>
          <p class="mt-1 flex items-center gap-1.5 text-[34px] leading-none text-[#f6de8a] tabular-nums">
            <UIcon name="i-pixelarticons-zap" class="size-6 shrink-0" aria-hidden="true" />
            {{ streak.current }}
          </p>
        </div>
        <div class="rounded-xl border-2 border-[var(--color-border-panel)] bg-[var(--color-surface)] px-4 py-3">
          <p class="font-[var(--font-body)] text-[12px] tracking-[0.06em] text-[var(--color-ink-muted)] uppercase">{{ t('Melhor sequência') }}</p>
          <p class="mt-1 text-[34px] leading-none text-white tabular-nums">{{ streak.best }}</p>
        </div>
        <div class="rounded-xl border-2 border-[var(--color-border-panel)] bg-[var(--color-surface)] px-4 py-3">
          <p class="font-[var(--font-body)] text-[12px] tracking-[0.06em] text-[var(--color-ink-muted)] uppercase">{{ t('Vitórias no diário') }}</p>
          <p class="mt-1 text-[34px] leading-none text-[var(--color-success-ink)] tabular-nums">
            {{ streak.totalWins }}
            <small v-if="streak.totalGames > 0" class="ml-1 font-[var(--font-body)] text-[13px] text-[var(--color-ink-muted)]">({{ streak.winRate }}%)</small>
          </p>
        </div>
      </div>

      <div class="mb-4 flex flex-wrap items-center gap-3">
        <div class="flex h-11 min-w-[220px] flex-1 items-center gap-2.5 rounded-lg border-2 border-[var(--color-border-panel)] bg-[var(--color-surface-input)] px-3 focus-within:border-[var(--color-accent)]">
          <UIcon name="i-pixelarticons-search" class="size-5 shrink-0 text-[var(--color-ink-muted)]" aria-hidden="true" />
          <input
            v-model="query"
            type="search"
            :aria-label="t('Buscar país')"
            :placeholder="t('Buscar país')"
            class="w-full min-w-0 bg-transparent text-[22px] text-white placeholder:text-[#9599af] focus:outline-none"
          >
        </div>
        <button
          type="button"
          class="inline-flex min-h-11 cursor-pointer items-center gap-2 rounded-lg border-2 px-3.5 py-1.5 text-[20px] focus-visible:outline-[3px] focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)]"
          :class="onlyDiscovered ? 'border-[var(--color-primary)] bg-[var(--color-success-bg)] text-[var(--color-success-ink)]' : 'border-[var(--color-border-panel)] bg-[var(--color-surface)] text-[var(--color-ink-muted)] hover:text-white'"
          :aria-pressed="onlyDiscovered"
          @click="onlyDiscovered = !onlyDiscovered"
        >
          <UIcon :name="onlyDiscovered ? 'i-pixelarticons-check' : 'i-pixelarticons-flag'" class="size-4" aria-hidden="true" />
          {{ t('Apenas carimbados') }}
        </button>
      </div>

      <div class="mb-5 flex flex-wrap gap-2" role="tablist" :aria-label="t('Filtrar por continente')">
        <button
          type="button"
          role="tab"
          :aria-selected="selectedContinent === 'all'"
          class="min-h-10 cursor-pointer rounded-md border-2 px-3 py-1 text-[19px] focus-visible:outline-[3px] focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)]"
          :class="selectedContinent === 'all' ? 'border-[var(--color-accent)] bg-[#273344] text-[var(--color-accent-soft)]' : 'border-[var(--color-border-subtle)] bg-[var(--color-surface)] text-[var(--color-ink-muted)] hover:text-white'"
          @click="selectedContinent = 'all'"
        >
          {{ t('Todos') }} ({{ passport.discoveredCount.value }}/{{ catalog.length }})
        </button>
        <button
          v-for="cont in continentStats"
          :key="cont.name"
          type="button"
          role="tab"
          :aria-selected="selectedContinent === cont.name"
          class="min-h-10 cursor-pointer rounded-md border-2 px-3 py-1 text-[19px] focus-visible:outline-[3px] focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)]"
          :class="selectedContinent === cont.name ? 'border-[var(--color-accent)] bg-[#273344] text-[var(--color-accent-soft)]' : 'border-[var(--color-border-subtle)] bg-[var(--color-surface)] text-[var(--color-ink-muted)] hover:text-white'"
          @click="selectedContinent = cont.name"
        >
          {{ t(cont.name) }} ({{ cont.unlocked }}/{{ cont.total }})
        </button>
      </div>

      <div v-if="filtered.length" class="grid grid-cols-5 gap-2.5 max-[980px]:grid-cols-4 max-[720px]:grid-cols-3 max-[480px]:grid-cols-2">
        <button
          v-for="country in filtered"
          :key="country.id"
          type="button"
          :disabled="!country.discovered"
          class="group flex min-h-[112px] flex-col items-center justify-center gap-1.5 rounded-lg border-2 px-2.5 py-3 text-center focus-visible:outline-[3px] focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)] motion-safe:transition-[transform,border-color,background-color] motion-safe:duration-150"
          :class="country.discovered
            ? 'cursor-pointer border-[var(--color-success-border)]/75 bg-[var(--color-surface-elevated)] hover:border-[var(--color-accent)] hover:bg-[var(--color-surface-hover)] motion-safe:active:scale-[0.98]'
            : 'cursor-default border-[var(--color-border-subtle)] bg-[var(--color-surface)]/70 opacity-60'"
          :aria-label="country.discovered ? `${country.displayName} · ${t('Ver curiosidades')}` : `${t('País bloqueado')} · ${t(country.continent)}`"
          @click="openCountry(country)"
        >
          <template v-if="country.discovered">
            <img
              v-if="imageFor(country)"
              :src="imageFor(country)"
              alt=""
              width="54"
              height="36"
              loading="lazy"
              class="h-9 w-[54px] object-contain"
              :class="isLocalBoardImage(imageFor(country)) && '[image-rendering:pixelated]'"
              @error="markImageFailed(country)"
            >
            <span class="line-clamp-2 text-[19px] leading-[1.1] text-white">{{ country.displayName }}</span>
            <small v-if="country.entry && country.entry.count > 1" class="font-[var(--font-body)] text-[11px] text-[var(--color-accent)] tabular-nums">×{{ country.entry.count }}</small>
          </template>
          <template v-else>
            <UIcon name="i-pixelarticons-lock" class="size-6 text-[var(--color-ink-subtle)]" aria-hidden="true" />
            <span class="text-[19px] leading-none text-[var(--color-ink-subtle)]">???</span>
            <small class="font-[var(--font-body)] text-[11px] text-[var(--color-ink-subtle)]">{{ t(country.continent) }}</small>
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
        <div class="modal-navigation">
          <ModalDismiss :label="t('Fechar')" close @dismiss="dialogOpen = false" />
        </div>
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
              <p class="mt-0.5 font-[var(--font-body)] text-[14px] text-[var(--color-ink-muted)]">
                {{ t(activeCountry.continent) }}<span v-if="activeCountry.capital"> · {{ activeCountry.capital }}</span>
              </p>
              <p v-if="passport.entryFor(activeCountry.id)" class="mt-0.5 font-[var(--font-body)] text-[12px] text-[var(--color-accent)]">
                {{ t('Carimbado no passaporte em {date}', { date: formatDay(passport.entryFor(activeCountry.id)!.firstAt, true) }) }}
              </p>
            </div>
          </header>

          <WorldNotice v-if="factsLoading" role="status">{{ t('Carregando curiosidades…') }}</WorldNotice>
          <WorldNotice v-else-if="factsError" role="alert">{{ t('Não foi possível carregar as curiosidades agora.') }}</WorldNotice>
          <ul v-else-if="curatedFacts.length" class="grid gap-2.5">
            <li
              v-for="fact in curatedFacts"
              :key="fact.id"
              class="rounded-lg border border-[var(--color-success-border)]/70 bg-[var(--color-success-bg)]/45 px-4 py-3 text-[19px] leading-[1.25] text-[#e8f5ec]"
            >
              {{ fact.text }}
            </li>
          </ul>
        </section>
      </GameDialog>
    </section>
  </WorldPage>
</template>
