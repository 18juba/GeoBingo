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
  <main class="world-page">
    <NuxtLink class="world-back" to="/">‹ {{ t('Voltar ao menu') }}</NuxtLink>
    <div class="world-split">
      <section class="world-menu">
        <img class="world-logo" src="/images/group-6.svg" alt="GeoBingo" width="563" height="124">
        <h1>{{ t('Ranking') }}</h1><p>{{ t('Quem completou a cartela mais rápido?') }}</p>
        <ThemeButtons v-model="theme" />
        <p v-if="day" class="local-note">{{ formatDay(day) }}</p>
        <p v-if="loading" class="local-note" role="status">{{ t('Carregando ranking…') }}</p>
        <template v-if="error">
          <p class="local-note" role="alert">{{ t('Não foi possível carregar o ranking.') }}</p>
          <button type="button" class="secondary-action" @click="loadRanking">{{ t('Tentar novamente') }}</button>
        </template>
      </section>
      <section v-if="!loading && !error" class="ranking-view" :aria-label="t('Ranking de {day}',{day:formatDay(day)})">
        <div class="podium">
          <div v-for="position in [2,1,3]" :key="position" class="podium-place" :class="'place-'+position">
            <img :src="'/images/medal-'+position+'.svg'" :alt="t('{position}º lugar',{position})" width="90" height="90">
            <strong>{{ ranking[position-1]?.player || '—' }}</strong>
            <span>{{ ranking[position-1] ? durationLabel(Math.floor(ranking[position-1]!.seconds)) : t('Sem resultado') }}</span>
            <div class="podium-block" aria-hidden="true"><span>{{ position }}</span></div>
          </div>
        </div>
        <p v-if="!ranking.length" class="ranking-empty">{{ t('Nenhum resultado publicado hoje.') }}</p>
        <ol v-if="ranking.length > 3" class="ranking-rest" start="4">
          <li v-for="game in ranking.slice(3)" :key="game.position"><span>{{ game.position }}</span><strong>{{ game.player }}</strong><span>{{ durationLabel(Math.floor(game.seconds)) }}</span></li>
        </ol>
      </section>
    </div>
  </main>
</template>
<style src="../assets/css/secondary.css"></style>
