<script setup lang="ts">
import type { GameDifficulty, GameTheme } from '#shared/game-themes'
import type { Leaderboard } from '#shared/game-contract'
import { SITE_URL, buildPageJsonLd } from '#shared/seo'
import { durationLabel } from '~/utils/game-display'
import { shouldIgnoreGlobalKey } from '~/utils/keyboard'
import { formatLocaleShortDate } from '~/utils/share'

const { t, locale, formatDay } = useI18n()
const runtimeConfig = useRuntimeConfig()
const baseUrl = String(runtimeConfig.public?.siteUrl || SITE_URL)
const { publishedFor } = usePlayerName()
const api = useGameApi()
const theme = ref<GameTheme>('geography')
const dates = ref<string[]>([])
const dateDifficulties = ref<Record<string, GameDifficulty>>({})
const selectedDate = ref('')
const dateQuery = ref('')
const datePickerRef = ref<{ focus: () => void }>()
const todayDate = ref('')
const day = ref('')
const ranking = ref<Leaderboard['entries']>([])
const loading = ref(true)
const error = ref(false)
let request: AbortController | undefined
let datesRequest: AbortController | undefined

const isViewingPastDate = computed(() => Boolean(selectedDate.value && todayDate.value && selectedDate.value !== todayDate.value))
const headingText = computed(() => t('Ranking'))
const activeDate = computed(() => selectedDate.value || day.value)
const formattedActiveDate = computed(() => activeDate.value ? formatLocaleShortDate(activeDate.value, locale.value) : '')
usePageSeo({
  title: () => `${headingText.value} · GeoBingo`,
  description: () => t('Confira os tempos mais rápidos do desafio diário de geografia no GeoBingo e compare resultados de hoje e de cartelas anteriores.'),
  path: '/ranking',
  jsonLd: () => buildPageJsonLd({
    pageType: 'WebPage',
    path: '/ranking',
    name: `${t('Ranking')} · GeoBingo`,
    description: t('Confira os tempos mais rápidos do desafio diário de geografia no GeoBingo e compare resultados de hoje e de cartelas anteriores.'),
    locale: locale.value,
    breadcrumbs: [
      { name: 'GeoBingo', path: '/' },
      { name: t('Ranking'), path: '/ranking' },
    ],
    baseUrl,
  }),
})

const ownName = computed(() => day.value ? publishedFor(day.value).toLowerCase() : '')
const isOwnEntry = (player: string) => Boolean(ownName.value && player.trim().toLowerCase() === ownName.value)
const playLink = computed(() => isViewingPastDate.value && selectedDate.value
  ? { path: '/game', query: { date: selectedDate.value } }
  : '/game')

const podiumOrder = (position: number) => position === 1 ? 'order-2' : position === 2 ? 'order-1' : 'order-3'
const entryFor = (position: number) => ranking.value[position - 1]

async function loadDates() {
  datesRequest?.abort()
  const controller = new AbortController()
  datesRequest = controller
  try {
    const result = await api.dates(theme.value, controller.signal)
    if (!controller.signal.aborted) {
      dates.value = result.dates
      dateDifficulties.value = result.difficulties ?? {}
    }
  } catch {
    // Non-blocking: today's leaderboard still loads without archive dates.
  }
}

async function loadRanking(targetDate = selectedDate.value) {
  request?.abort()
  const controller = new AbortController()
  request = controller
  loading.value = true
  error.value = false
  day.value = ''
  ranking.value = []
  try {
    const dateParam = targetDate && (!todayDate.value || targetDate !== todayDate.value) ? targetDate : undefined
    const data = await api.leaderboard(theme.value, controller.signal, dateParam)
    if (!controller.signal.aborted) {
      day.value = data.date
      ranking.value = data.entries
      if (!dateParam) {
        todayDate.value = data.date
        if (!selectedDate.value) selectedDate.value = data.date
      }
    }
  } catch {
    if (!controller.signal.aborted) error.value = true
  } finally {
    if (!controller.signal.aborted) loading.value = false
  }
}

function selectRankingDate(date: string) {
  selectedDate.value = date
  dateQuery.value = ''
  void loadRanking(date)
}

const currentDateIndex = computed(() => {
  const active = selectedDate.value || day.value
  return dates.value.indexOf(active)
})
const olderDate = computed(() => {
  const idx = currentDateIndex.value
  return idx >= 0 && idx < dates.value.length - 1 ? dates.value[idx + 1]! : ''
})
const newerDate = computed(() => {
  const idx = currentDateIndex.value
  return idx > 0 ? dates.value[idx - 1]! : ''
})

function onRankingKeydown(event: KeyboardEvent) {
  if (shouldIgnoreGlobalKey(event)) return
  if (event.key === '/' && dates.value.length > 1) {
    event.preventDefault()
    datePickerRef.value?.focus()
    return
  }
  const inGroup = event.target instanceof Element && Boolean(event.target.closest('[role="group"],[role="radiogroup"],[role="listbox"],[role="grid"]'))
  if (inGroup) return
  if ((event.key === '[' || event.key === 'ArrowLeft') && olderDate.value) {
    event.preventDefault()
    selectRankingDate(olderDate.value)
  } else if ((event.key === ']' || event.key === 'ArrowRight') && newerDate.value) {
    event.preventDefault()
    selectRankingDate(newerDate.value)
  }
}

watch(theme, () => {
  todayDate.value = ''
  selectedDate.value = ''
  dateQuery.value = ''
  void loadDates()
  void loadRanking('')
})
onMounted(() => {
  void loadDates()
  void loadRanking('')
  window.addEventListener('keydown', onRankingKeydown)
})
onBeforeUnmount(() => {
  request?.abort()
  datesRequest?.abort()
  window.removeEventListener('keydown', onRankingKeydown)
})
</script>
<template>
  <WorldPage>
    <div class="mx-auto w-full max-w-[1240px]">
    <WorldBackLink chevron />
    <WorldSplit>
      <template #menu>
        <h1 class="mb-2 text-[clamp(48px,7vw,78px)] leading-[1.02] font-normal short-desktop:text-[clamp(42px,9svh,68px)]">{{ headingText }}</h1>
        <p v-if="day" class="mb-4 text-[24px] text-[var(--color-accent)] short-desktop:mb-3">{{ formatDay(day, true) }}</p>
        <ThemeButtons v-model="theme" class="mt-2" />
        <div v-if="dates.length > 1" class="mt-3 flex items-center gap-2">
          <DatePicker
            ref="datePickerRef"
            :model-value="selectedDate || day"
            v-model:query="dateQuery"
            :available-dates="dates"
            :date-difficulties="dateDifficulties"
            :placeholder="t('Data')"
            :aria-label="t('Filtrar ranking por data')"
            :disabled="loading"
            compact
            shortcut="/"
            @update:model-value="selectRankingDate"
            @select="selectRankingDate"
          />
          <UiIconButton
            icon="i-pixelarticons-chevron-left"
            :label="t('Dia anterior')"
            variant="surface"
            size="md"
            :disabled="loading || !olderDate"
            @click="olderDate && selectRankingDate(olderDate)"
          />
          <UiIconButton
            icon="i-pixelarticons-chevron-right"
            :label="t('Próximo dia')"
            variant="surface"
            size="md"
            :disabled="loading || !newerDate"
            @click="newerDate && selectRankingDate(newerDate)"
          />
        </div>
        <GameAction
          v-if="isViewingPastDate && todayDate"
          variant="subtle"
          size="sm"
          class="mt-2 !px-0 !text-[18px] text-[var(--color-accent)]"
          @click="selectRankingDate(todayDate)"
        >
          {{ t('Voltar para hoje') }}
        </GameAction>
        <WorldNotice v-if="loading" role="status">{{ t('Carregando ranking…') }}</WorldNotice>
        <template v-if="error">
          <WorldNotice role="alert">{{ t('Não foi possível carregar o ranking.') }}</WorldNotice>
          <GameAction variant="secondary" type="button" class="mt-3" @click="loadRanking()">{{ t('Tentar novamente') }}</GameAction>
        </template>
      </template>

      <section
        class="ranking-view flex min-h-[260px] flex-col justify-center self-center max-[900px]:min-h-[220px]"
        :aria-label="day ? t('Ranking de {day}', { day: formatDay(day) }) : t('Ranking')"
      >
        <template v-if="!loading && !error">
          <UiPanel v-if="!ranking.length" variant="default" padding="lg" class="flex min-h-[260px] flex-col items-center justify-center gap-4 !border text-center">
            <p class="font-body text-[16px] text-[var(--color-ink-muted)]">
              {{ isViewingPastDate && formattedActiveDate
                ? t('Nenhum resultado publicado em {date}.', { date: formattedActiveDate })
                : t('Nenhum resultado publicado hoje.') }}
            </p>
            <GameAction variant="board-primary" :to="playLink">
              {{ isViewingPastDate && formattedActiveDate
                ? t('Jogar cartela {date}', { date: formattedActiveDate })
                : t('Jogar cartela de hoje') }}
            </GameAction>
          </UiPanel>

          <template v-else>
            <ol class="podium flex w-full items-end pt-8 max-[900px]:pt-4 short-desktop:pt-3">
              <li
                v-for="position in [1, 2, 3]"
                :key="position"
                class="podium-place min-w-0 flex-1 text-center"
                :class="['place-' + position, podiumOrder(position)]"
              >
                <span class="sr-only">{{ t('{position}º lugar', { position }) }}: </span>
                <img
                  :src="'/images/medal-' + position + '.svg'"
                  alt=""
                  width="90"
                  height="90"
                  class="mx-auto mb-4 max-w-full short-desktop:mb-2.5"
                  :class="position === 1
                    ? 'size-24 max-[480px]:size-[68px] short-desktop:size-[clamp(62px,11svh,92px)]'
                    : 'size-[72px] max-[480px]:size-[52px] short-desktop:size-[clamp(52px,9.5svh,70px)]'"
                >
                <strong
                  class="block text-[30px] leading-[1.1] font-normal [overflow-wrap:anywhere] max-[480px]:line-clamp-2 max-[480px]:text-[clamp(17px,4.8vw,21px)] max-[480px]:leading-[1.08]"
                  :class="entryFor(position) && isOwnEntry(entryFor(position)!.player) && 'text-[var(--color-accent-soft)]'"
                >
                  {{ entryFor(position)?.player || '—' }}
                  <span v-if="entryFor(position) && isOwnEntry(entryFor(position)!.player)" class="ml-1 font-body text-[12px] text-[var(--color-accent)]">({{ t('Você') }})</span>
                </strong>
                <span class="text-[22px] text-[var(--color-ink-muted)] tabular-nums max-[480px]:text-[18px]">
                  {{ entryFor(position) ? durationLabel(Math.floor(entryFor(position)!.seconds)) : t('Sem resultado') }}
                </span>
                <div
                  class="podium-block mt-4 grid place-items-center rounded-t-lg border-t-[6px] text-[clamp(40px,7.5svh,62px)] leading-none tabular-nums max-[480px]:text-[44px] short-desktop:mt-3"
                  aria-hidden="true"
                  :class="position === 1
                    ? 'h-40 border-[#78a759] bg-[#28392e] text-[#f0d88b] short-desktop:h-[clamp(100px,22svh,154px)]'
                    : position === 3
                      ? 'h-20 border-[#876c73] bg-[#312d3a] text-[#d5a88c] short-desktop:h-[clamp(56px,11.5svh,78px)]'
                      : 'h-[104px] border-[#597c89] bg-[#26313e] text-[#a9d4e0] short-desktop:h-[clamp(64px,14svh,98px)]'"
                >
                  <span>{{ position }}</span>
                </div>
              </li>
            </ol>

            <ol
              v-if="ranking.length > 3"
              start="4"
              tabindex="0"
              :aria-label="t('Demais posições')"
              class="ranking-rest mx-auto mt-5 max-h-60 overflow-auto rounded-lg focus-visible:outline-[3px] focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)] short-desktop:mt-3.5 short-desktop:max-h-[clamp(100px,28svh,210px)]"
            >
              <li
                v-for="game in ranking.slice(3)"
                :key="game.position"
                class="mt-2 flex items-center gap-4 rounded-md border px-5 py-3 first:mt-0"
                :class="isOwnEntry(game.player)
                  ? 'border-[var(--color-accent)] bg-[var(--color-accent-bg)]'
                  : 'border-[var(--color-border-subtle)] bg-[var(--color-surface-elevated)]'"
              >
                <span class="min-w-6 text-[var(--color-ink-subtle)] tabular-nums">{{ game.position }}</span>
                <strong class="min-w-0 font-normal [overflow-wrap:anywhere]">
                  {{ game.player }}
                  <span v-if="isOwnEntry(game.player)" class="ml-1.5 font-body text-[12px] text-[var(--color-accent)]">({{ t('Você') }})</span>
                </strong>
                <span class="ml-auto whitespace-nowrap text-[var(--color-accent)] tabular-nums">{{ durationLabel(Math.floor(game.seconds)) }}</span>
              </li>
            </ol>
          </template>
        </template>
      </section>
    </WorldSplit>
    </div>
  </WorldPage>
</template>
