<script setup lang="ts">
const { t, formatDay } = useI18n()
import { localDay, durationLabel } from '~/utils/game-display'
useSeoMeta({ title: () => 'GeoBingo · ' + t('Ranking diário') })
const { games, loaded, storageError } = useGameHistory()
const day = ref('')
const input = ref<HTMLInputElement>()
onMounted(() => { day.value = localDay() })
const ranking = computed(() => {
  const best = new Map<string, typeof games.value[number]>()
  for (const game of games.value) {
    if (!game.won || game.date !== day.value) continue
    const key = game.player.toLocaleLowerCase('pt-BR')
    if (!best.has(key) || game.seconds < best.get(key)!.seconds) best.set(key, game)
  }
  return [...best.values()].sort((a,b) => a.seconds-b.seconds || a.id.localeCompare(b.id))
})
function chooseDay() {
  if (input.value?.showPicker) input.value.showPicker()
  else input.value?.focus()
}
</script>
<template>
  <main class="world-page">
    <NuxtLink class="world-back" to="/">‹ {{ t('Voltar ao menu') }}</NuxtLink>
    <div class="world-split">
      <section class="world-menu">
        <img class="world-logo" src="/images/group-6.svg" alt="GeoBingo" width="563" height="124">
        <h1>{{ t('Ranking') }}</h1><p>{{ t('Quem completou a cartela mais rápido?') }}</p>
        <label class="day-control"><span class="sr-only">{{ t('Dia do ranking') }}</span><input ref="input" v-model="day" type="date" :aria-label="t('Dia do ranking')"></label>
        <button class="menu-choice" type="button" @click="chooseDay">{{ t('Escolher outro dia') }}</button>
        <p class="local-note">{{ t('Resultados deste dispositivo') }}</p>
      </section>
      <section class="ranking-view" :aria-label="t('Ranking de {day}',{day:formatDay(day)})">
        <div class="podium">
          <div v-for="position in [2,1,3]" :key="position" class="podium-place" :class="'place-'+position">
            <img :src="'/images/medal-'+position+'.svg'" :alt="t('{position}º lugar',{position})" width="90" height="90">
            <strong>{{ ranking[position-1]?.player || '—' }}</strong>
            <span>{{ ranking[position-1] ? durationLabel(ranking[position-1]!.seconds) : t('Sem resultado') }}</span>
            <div class="podium-block">{{ position }}</div>
          </div>
        </div>
        <p v-if="loaded && !ranking.length" class="ranking-empty">{{ t('Complete a cartela de hoje para aparecer aqui.') }}</p>
        <ol v-if="ranking.length > 3" class="ranking-rest" start="4">
          <li v-for="(game,i) in ranking.slice(3)" :key="game.id"><span>{{ i+4 }}</span><strong>{{ game.player }}</strong><span>{{ durationLabel(game.seconds) }}</span></li>
        </ol>
        <p v-if="storageError" role="status" class="local-note">{{ t('Não foi possível ler os resultados salvos.') }}</p>
      </section>
    </div>
  </main>
</template>
<style src="../assets/css/secondary.css"></style>
