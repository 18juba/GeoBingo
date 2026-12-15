<script setup lang="ts">
const { t, formatDay } = useI18n()
import type { GameTheme } from '#shared/game-themes'
import type { Leaderboard } from '#shared/game-contract'
import { durationLabel } from '~/utils/game-display'
useSeoMeta({ title: () => 'GeoBingo · ' + t('Ranking diário') })
const api = useGameApi()
const theme = ref<GameTheme>('geography')
const day = ref('')
const ranking = ref<Leaderboard['entries']>([])
const loading = ref(true)
const error = ref(false)
let request: AbortController | undefined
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
  } catch { if (!controller.signal.aborted) error.value = true }
  finally { if (!controller.signal.aborted) loading.value = false }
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
        <h1 class="mb-5 text-[80px] leading-[1.05] max-[900px]:text-[64px] max-[480px]:text-[54px] short-desktop:mb-3 short-desktop:text-[clamp(44px,10svh,72px)]">{{ t('Ranking') }}</h1><p class="w-max max-w-[calc(100%+50px)] text-[30px] leading-[1.2] text-[#bcbcca] max-[900px]:w-auto max-[900px]:max-w-full max-[900px]:text-[26px] short-desktop:max-w-full short-desktop:text-[clamp(23px,4.4svh,28px)]">{{ t('Quem completou a cartela mais rápido?') }}</p>
        <ThemeButtons v-model="theme" />
        <WorldNotice v-if="day">{{ formatDay(day) }}</WorldNotice>
        <WorldNotice v-if="loading" role="status">{{ t('Carregando ranking…') }}</WorldNotice>
        <template v-if="error">
          <WorldNotice role="alert">{{ t('Não foi possível carregar o ranking.') }}</WorldNotice>
          <GameAction variant="secondary" type="button" @click="loadRanking">{{ t('Tentar novamente') }}</GameAction>
        </template>
      </template>
      <section v-if="!loading && !error" class="ranking-view" :aria-label="t('Ranking de {day}',{day:formatDay(day)})">
        <div class="podium flex w-full items-end pt-[50px] max-[900px]:pt-4 short-desktop:pt-3.5">
          <div v-for="position in [2,1,3]" :key="position" class="podium-place min-w-0 flex-1 text-center" :class="'place-'+position">
            <img :src="'/images/medal-'+position+'.svg'" :alt="t('{position}º lugar',{position})" width="90" height="90"
              class="mx-auto mb-[18px] max-w-full short-desktop:mb-2.5"
              :class="position === 1
                ? 'size-24 max-[480px]:size-[70px] short-desktop:size-[clamp(65px,12svh,96px)]'
                : 'size-[72px] max-[480px]:size-[54px] short-desktop:size-[clamp(54px,10svh,72px)]'">
            <strong class="block text-[32px] leading-[1.1] [overflow-wrap:anywhere] max-[480px]:text-[24px]">{{ ranking[position-1]?.player || '—' }}</strong>
            <span class="text-[24px] text-[#bcbcca] max-[480px]:text-[19px]">{{ ranking[position-1] ? durationLabel(Math.floor(ranking[position-1]!.seconds)) : t('Sem resultado') }}</span>
            <div class="podium-block mt-5 grid place-items-center rounded-t-md border-t-[6px] text-[clamp(42px,8svh,64px)] leading-none tabular-nums max-[480px]:text-[48px] short-desktop:mt-3" aria-hidden="true"
              :class="position === 1
                ? 'h-40 border-[#78a759] bg-[#28392e] text-[#f0d88b] short-desktop:h-[clamp(105px,23svh,160px)]'
                : position === 3
                  ? 'h-20 border-[#876c73] bg-[#312d3a] text-[#d5a88c] short-desktop:h-[clamp(58px,12svh,80px)]'
                  : 'h-[100px] border-[#597c89] bg-[#26313e] text-[#a9d4e0] short-desktop:h-[clamp(64px,14svh,100px)]'"><span>{{ position }}</span></div>
          </div>
        </div>
        <p v-if="!ranking.length" class="p-[26px] text-center text-[26px] text-[#bcbcca] max-[480px]:p-5">{{ t('Nenhum resultado publicado hoje.') }}</p>
        <ol v-if="ranking.length > 3" class="ranking-rest mx-auto mt-6 max-h-60 overflow-auto short-desktop:mt-3.5 short-desktop:max-h-[clamp(100px,28svh,210px)]" start="4">
          <li v-for="game in ranking.slice(3)" :key="game.position" class="mt-2 flex gap-4 rounded-md bg-[#202235] px-5 py-3.5"><span>{{ game.position }}</span><strong class="min-w-0 [overflow-wrap:anywhere]">{{ game.player }}</strong><span class="ml-auto whitespace-nowrap text-[#7fc2cd]">{{ durationLabel(Math.floor(game.seconds)) }}</span></li>
        </ol>
      </section>
    </WorldSplit>
  </WorldPage>
</template>
