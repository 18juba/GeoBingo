<script setup lang="ts">
import { themeLabels, visibleGameThemes } from '#shared/game-themes'
import type { GameDifficulty, GameTheme } from '#shared/game-themes'
import { SITE_URL, buildPageJsonLd } from '#shared/seo'
import { normalizeCountry } from '~/utils/countries'
import { difficultyBadgeTone, difficultyLabelKey, localTodayISO } from '~/utils/game-rules'
import { shouldIgnoreGlobalKey } from '~/utils/keyboard'
import { formatLocaleShortDate } from '~/utils/share'

const { t, locale, formatDay } = useI18n()
const runtimeConfig = useRuntimeConfig()
const baseUrl = String(runtimeConfig.public?.siteUrl || SITE_URL)
usePageSeo({
  title: () => `${t('Cartelas')} · GeoBingo`,
  description: () => t('Jogue o arquivo de cartelas anteriores do GeoBingo. Escolha qualquer data disponível e teste seus conhecimentos de geografia na grade 3×3.'),
  path: '/rodadas',
  jsonLd: () => buildPageJsonLd({
    pageType: 'CollectionPage',
    path: '/rodadas',
    name: `${t('Cartelas')} · GeoBingo`,
    description: t('Jogue o arquivo de cartelas anteriores do GeoBingo. Escolha qualquer data disponível e teste seus conhecimentos de geografia na grade 3×3.'),
    locale: locale.value,
    breadcrumbs: [
      { name: 'GeoBingo', path: '/' },
      { name: t('Cartelas'), path: '/rodadas' },
    ],
    baseUrl,
  }),
})
const api = useGameApi()
const { dailyDifficulty } = useDailyBoardStatus()
const theme = ref<GameTheme>('geography')
const query = ref('')
const dates = ref<string[]>([])
const difficulties = ref<Record<string, GameDifficulty>>({})
const selectedDate = ref('')
const loading = ref(true)
const error = ref(false)
const listEl = ref<HTMLElement>()
const datePickerRef = ref<{ focus: () => void }>()
const playButtonRef = ref<{ focus: () => void }>()
let request: AbortController | undefined

const showTheme = computed(() => visibleGameThemes.length > 1)
const hasMultipleYears = computed(() => new Set(dates.value.map(d => d.slice(0, 4))).size > 1)
const boards = computed(() => {
  const term = normalizeCountry(query.value.trim())
  if (!term) return dates.value
  return dates.value.filter(date => {
    const [year = '', month = '', day = ''] = date.split('-')
    const searchable = [
      date,
      `${day}/${month}`,
      `${day}/${month}/${year}`,
      formatDay(date, true),
      t(themeLabels[theme.value]),
    ].join(' ')
    return normalizeCountry(searchable).includes(term)
  })
})
const visibleDate = computed(() => boards.value.includes(selectedDate.value) ? selectedDate.value : boards.value[0])
const isTodaySelected = computed(() => Boolean(visibleDate.value && visibleDate.value === localTodayISO()))
function difficultyForDate(date: string): GameDifficulty | null {
  const fromList = difficulties.value[date]
  if (fromList === 'easy' || fromList === 'medium' || fromList === 'hard') return fromList
  if (date === localTodayISO() && theme.value === 'geography') return dailyDifficulty.value
  return null
}
function difficultyName(date: string): string {
  const key = difficultyLabelKey(difficultyForDate(date))
  return key ? t(key) : ''
}
const selectedDifficulty = computed(() => visibleDate.value ? difficultyForDate(visibleDate.value) : null)
const selectedDifficultyText = computed(() => visibleDate.value ? difficultyName(visibleDate.value) : '')
const playButtonLabel = computed(() => {
  if (!visibleDate.value) return ''
  if (isTodaySelected.value) return t('Jogar cartela de hoje')
  return t('Jogar cartela {date}', { date: formatLocaleShortDate(visibleDate.value, locale.value) })
})

async function loadDates() {
  request?.abort()
  const controller = new AbortController()
  request = controller
  loading.value = true
  error.value = false
  dates.value = []
  difficulties.value = {}
  selectedDate.value = ''
  try {
    const result = await api.dates(theme.value, controller.signal)
    if (!controller.signal.aborted) {
      dates.value = result.dates
      difficulties.value = result.difficulties ?? {}
    }
  } catch {
    if (!controller.signal.aborted) error.value = true
  } finally {
    if (!controller.signal.aborted) loading.value = false
  }
}

function pickDate(date: string) {
  selectedDate.value = date
  query.value = ''
  void nextTick(() => {
    const active = listEl.value?.querySelector<HTMLButtonElement>('button[aria-current="true"]')
    active?.scrollIntoView({ block: 'nearest' })
  })
}

function playDate(date: string) {
  void navigateTo({ path: '/game', query: { date, theme: theme.value, session: 'new' } })
}

function onListKeydown(event: KeyboardEvent, index: number) {
  if (event.key === 'Enter') {
    const date = boards.value[index]
    if (!date) return
    event.preventDefault()
    playDate(date)
    return
  }
  if (event.key === 'ArrowRight') {
    event.preventDefault()
    playButtonRef.value?.focus()
    return
  }
  let next = index
  if (event.key === 'ArrowDown') next = Math.min(boards.value.length - 1, index + 1)
  else if (event.key === 'ArrowUp') next = Math.max(0, index - 1)
  else if (event.key === 'Home') next = 0
  else if (event.key === 'End') next = boards.value.length - 1
  else return
  event.preventDefault()
  const date = boards.value[next]
  if (!date) return
  selectedDate.value = date
  const buttons = listEl.value?.querySelectorAll<HTMLButtonElement>('button')
  buttons?.[next]?.focus()
}

function onPlayKeydown(event: KeyboardEvent) {
  if (event.key !== 'ArrowLeft') return
  const active = listEl.value?.querySelector<HTMLButtonElement>('button[aria-current="true"]')
    ?? listEl.value?.querySelector<HTMLButtonElement>('button')
  if (!active) return
  event.preventDefault()
  active.focus()
}

function onPageKeydown(event: KeyboardEvent) {
  if (shouldIgnoreGlobalKey(event) || event.key !== '/') return
  event.preventDefault()
  datePickerRef.value?.focus()
}

watch(theme, loadDates)
onMounted(() => {
  void loadDates()
  window.addEventListener('keydown', onPageKeydown)
})
onBeforeUnmount(() => {
  request?.abort()
  window.removeEventListener('keydown', onPageKeydown)
})
</script>

<template>
  <WorldPage>
    <div class="mx-auto w-full max-w-[1240px]">
    <WorldBackLink chevron />
    <WorldSplit>
      <template #menu>
        <h1 class="mb-4 text-[clamp(40px,5.2vw,58px)] leading-[1.05] font-normal short-desktop:mb-3 short-desktop:text-[clamp(38px,7.5svh,54px)]">{{ t('Cartelas') }}</h1>
        <ThemeButtons v-model="theme" />
        <DatePicker
          ref="datePickerRef"
          :model-value="visibleDate || ''"
          v-model:query="query"
          :available-dates="dates"
          :date-difficulties="difficulties"
          :placeholder="t(showTheme ? 'Tema ou data' : 'Data')"
          :aria-label="t('Cartelas')"
          :disabled="loading"
          shortcut="/"
          @update:model-value="selectedDate = $event"
          @select="pickDate"
        />

        <WorldNotice v-if="loading" role="status">{{ t('Carregando cartelas…') }}</WorldNotice>
        <div v-else-if="error">
          <WorldNotice role="alert">{{ t('Não foi possível carregar as datas. Tente novamente.') }}</WorldNotice>
          <GameAction variant="secondary" type="button" class="mt-3" @click="loadDates">{{ t('Tentar novamente') }}</GameAction>
        </div>
        <ul v-else-if="boards.length" ref="listEl" class="archive-list mt-5 max-h-[260px] overflow-auto pr-1 short-desktop:mt-3 short-desktop:max-h-[clamp(115px,29svh,232px)]">
          <li v-for="(date, index) in boards" :key="date">
            <button
              type="button"
              :tabindex="visibleDate === date ? 0 : -1"
              class="flex min-h-14 w-full cursor-pointer items-center gap-3 rounded-lg border border-transparent px-4 py-2 text-left hover:bg-[var(--color-overlay-hover)] aria-[current=true]:border-[var(--color-accent)] aria-[current=true]:bg-[linear-gradient(90deg,#151b2b,#222c3f)] motion-safe:transition-[background-color,border-color] motion-safe:duration-150 short-desktop:min-h-12"
              :aria-current="visibleDate === date ? 'true' : undefined"
              @click="selectedDate = date"
              @keydown="onListKeydown($event, index)"
            >
              <strong v-if="!showTheme" class="text-[26px] font-normal text-white">{{ formatDay(date, hasMultipleYears) }}</strong>
              <template v-else>
                <span class="max-w-[140px] text-[21px] text-[var(--color-accent)]">{{ formatDay(date, hasMultipleYears) }}</span>
                <strong class="text-[26px] font-normal text-white">{{ t(themeLabels[theme]) }}</strong>
              </template>
              <UiBadge
                v-if="difficultyName(date)"
                :tone="difficultyBadgeTone(difficultyForDate(date))"
                size="sm"
                class="ml-auto !font-body"
              >
                {{ difficultyName(date) }}
              </UiBadge>
              <span aria-hidden="true" class="text-[var(--color-accent)]" :class="!difficultyName(date) && 'ml-auto'">{{ visibleDate === date ? '▸' : '' }}</span>
            </button>
          </li>
        </ul>
        <WorldNotice v-if="!loading && !error && !boards.length" role="status">{{ t('Nenhuma cartela encontrada.') }}</WorldNotice>
      </template>

      <UiPanel
        as="section"
        variant="showcase"
        padding="lg"
        class="archive-card min-w-0 self-center max-[900px]:order-first"
        :aria-label="visibleDate ? t('Cartela selecionada') : undefined"
        :class="!visibleDate && 'flex min-h-[340px] flex-col items-center justify-center gap-4 text-center text-[var(--color-ink-muted)] short-desktop:min-h-[clamp(220px,46svh,340px)]'"
      >
        <template v-if="visibleDate">
          <header class="mb-6">
            <p class="text-[22px] text-[var(--color-accent)] max-[480px]:text-[18px]">
              {{ t(showTheme ? 'Cartela' : themeLabels[theme]) }}
            </p>
            <h2 class="text-[clamp(36px,4.5vw,52px)] leading-[1.08] font-normal">
              {{ showTheme ? t(themeLabels[theme]) : formatDay(visibleDate, true) }}
            </h2>
            <p v-if="showTheme" class="mt-1 text-[22px] text-[var(--color-ink-muted)]">{{ formatDay(visibleDate, true) }}</p>
            <UiBadge v-if="selectedDifficultyText" :tone="difficultyBadgeTone(selectedDifficulty)" size="md" class="mt-3 !px-3 !py-1 !text-[22px] !leading-none">
              {{ t('Dificuldade: {difficulty}', { difficulty: selectedDifficultyText }) }}
            </UiBadge>
          </header>
          <GameAction
            ref="playButtonRef"
            variant="dialog-primary"
            class="gap-2"
            :to="{ path: '/game', query: { date: visibleDate, theme, session: 'new' } }"
            @keydown="onPlayKeydown"
          >
            {{ playButtonLabel }}
            <UiKbd aria-hidden="true" tone="accent">↵</UiKbd>
          </GameAction>
        </template>
        <template v-else>
          <p class="font-body text-[16px]">
            {{ t(loading ? 'Carregando cartelas…' : boards.length === 0 && !error ? 'Nenhuma cartela encontrada.' : 'Escolha uma cartela para jogar.') }}
          </p>
        </template>
      </UiPanel>
    </WorldSplit>
    </div>
  </WorldPage>
</template>
