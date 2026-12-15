<script setup lang="ts">
import type { GameTheme } from '#shared/game-themes'
import type { Leaderboard } from '#shared/game-contract'
import { durationLabel } from '~/utils/game-display'

const { t, formatDay } = useI18n()
useSeoMeta({ title: () => 'GeoBingo · ' + t('Ranking de hoje') })
const api = useGameApi()
const theme = ref<GameTheme>('geography')
const day = ref('')
const ranking = ref<Leaderboard['entries']>([])
const loading = ref(true)
const error = ref(false)
let request: AbortController | undefined

const podiumOrder = (position: number) => position === 1 ? 'order-2' : position === 2 ? 'order-1' : 'order-3'
const entryFor = (position: number) => ranking.value[position - 1]

async function loadRanking() {
  request?.abort()
  const controller = new AbortController()
  request = controller
  loading.value = true
  error.value = false
  day.value = ''
  ranking.value = []
  try {
    const data = await api.leaderboard(theme.value, controller.signal)
    if (!controller.signal.aborted) {
      day.value = data.date
      ranking.value = data.entries
    }
  } catch {
    if (!controller.signal.aborted) error.value = true
  } finally {
    if (!controller.signal.aborted) loading.value = false
  }
}

watch(theme, loadRanking)
onMounted(loadRanking)
onBeforeUnmount(() => request?.abort())
</script>
<template>
  <WorldPage>
    <WorldBackLink chevron />
    <WorldSplit>
      <template #menu>
        <h1 class="mb-2 text-[clamp(48px,7vw,78px)] leading-[1.02] font-normal short-desktop:text-[clamp(42px,9svh,68px)]">{{ t('Ranking de hoje') }}</h1>
        <p v-if="day" class="mb-5 text-[24px] text-[var(--color-accent)] short-desktop:mb-3">{{ formatDay(day, true) }}</p>
        <ThemeButtons v-model="theme" class="mt-2" />
        <WorldNotice v-if="loading" role="status">{{ t('Carregando ranking…') }}</WorldNotice>
        <template v-if="error">
          <WorldNotice role="alert">{{ t('Não foi possível carregar o ranking.') }}</WorldNotice>
          <GameAction variant="secondary" type="button" class="mt-3" @click="loadRanking">{{ t('Tentar novamente') }}</GameAction>
        </template>
      </template>

      <section
        class="ranking-view min-h-[340px] max-[900px]:min-h-[220px]"
        :aria-label="day ? t('Ranking de {day}', { day: formatDay(day) }) : t('Ranking de hoje')"
      >
        <template v-if="!loading && !error">
          <div v-if="!ranking.length" class="flex min-h-[260px] flex-col items-center justify-center gap-4 rounded-xl border border-[var(--color-border-subtle)] bg-[var(--color-surface)] p-8 text-center">
            <PixelGlobe alt="" width="110" height="110" class="size-[110px] opacity-80" />
            <p class="font-[var(--font-body)] text-[16px] text-[var(--color-ink-muted)]">{{ t('Nenhum resultado publicado hoje.') }}</p>
          </div>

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
                <strong class="block text-[30px] leading-[1.1] font-normal [overflow-wrap:anywhere] max-[480px]:line-clamp-2 max-[480px]:text-[clamp(17px,4.8vw,21px)] max-[480px]:leading-[1.08]">
                  {{ entryFor(position)?.player || '—' }}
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
                class="mt-2 flex items-center gap-4 rounded-md border border-[var(--color-border-subtle)] bg-[var(--color-surface-elevated)] px-5 py-3 first:mt-0"
              >
                <span class="min-w-6 text-[var(--color-ink-subtle)] tabular-nums">{{ game.position }}</span>
                <strong class="min-w-0 font-normal [overflow-wrap:anywhere]">{{ game.player }}</strong>
                <span class="ml-auto whitespace-nowrap text-[var(--color-accent)] tabular-nums">{{ durationLabel(Math.floor(game.seconds)) }}</span>
              </li>
            </ol>
          </template>
        </template>
      </section>
    </WorldSplit>
  </WorldPage>
</template>
