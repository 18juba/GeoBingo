<script setup lang="ts">
import { themeLabels, visibleGameThemes } from '#shared/game-themes'
import type { GameTheme } from '#shared/game-themes'
import { normalizeCountry } from '~/utils/countries'

const { t, formatDay } = useI18n()
useSeoMeta({ title: () => 'GeoBingo · ' + t('Cartelas anteriores') })
const api = useGameApi()
const theme = ref<GameTheme>('geography')
const query = ref('')
const dates = ref<string[]>([])
const selectedDate = ref('')
const loading = ref(true)
const error = ref(false)
let request: AbortController | undefined
const boards = computed(() => dates.value.filter(date =>
  normalizeCountry([date, formatDay(date), t(themeLabels[theme.value])].join(' ')).includes(normalizeCountry(query.value.trim()))))
const visibleDate = computed(() => boards.value.includes(selectedDate.value) ? selectedDate.value : boards.value[0])
async function loadDates() {
  request?.abort()
  const controller = new AbortController()
  request = controller
  loading.value = true
  error.value = false
  dates.value = []
  selectedDate.value = ''
  try {
    const result = await api.dates(theme.value, controller.signal)
    if (!controller.signal.aborted) dates.value = result.dates
  } catch { if (!controller.signal.aborted) error.value = true }
  finally { if (!controller.signal.aborted) loading.value = false }
}
watch(theme, loadDates)
onMounted(loadDates)
onBeforeUnmount(() => request?.abort())
</script>

<template>
  <main class="world-page">
    <NuxtLink class="world-back" to="/">‹ {{ t('Voltar ao menu') }}</NuxtLink>
    <div class="world-split archive-split">
      <section class="world-menu">
        <img class="world-logo" src="/images/group-6.svg" alt="GeoBingo" width="563" height="124">
        <h1 class="archive-title">{{ t('Pesquisar cartelas') }}</h1>
        <ThemeButtons v-model="theme" />
        <label class="archive-search"><UIcon name="i-lucide-search" aria-hidden="true"/><input v-model="query" :placeholder="t(visibleGameThemes.length > 1 ? 'Tema ou data' : 'Data')" :aria-label="t('Pesquisar cartelas')"></label>
        <p v-if="loading" class="local-note" role="status">{{ t('Carregando cartelas…') }}</p>
        <div v-else-if="error"><p class="local-note" role="alert">{{ t('Não foi possível carregar as datas. Tente novamente.') }}</p><button type="button" class="secondary-action" @click="loadDates">{{ t('Tentar novamente') }}</button></div>
        <ul v-else class="archive-list">
          <li v-for="date in boards" :key="date"><button type="button" :aria-pressed="visibleDate===date" :class="{ chosen:visibleDate===date }" @click="selectedDate = date"><span>{{ formatDay(date) }}</span><strong>{{ t(themeLabels[theme]) }}</strong><span aria-hidden="true">{{ visibleDate===date?'▸':'' }}</span></button></li>
        </ul>
        <p v-if="!loading && !error && !boards.length" class="local-note" role="status">{{ t('Nenhuma cartela encontrada.') }}</p>
        <p class="local-note">{{ t('Cartelas disponíveis no servidor') }}</p>
      </section>
      <section v-if="visibleDate" class="archive-card" :aria-label="t('Cartela selecionada')">
        <header><p>{{ t('Cartela') }} · {{ formatDay(visibleDate, true) }}</p><h2>{{ t(themeLabels[theme]) }}</h2><picture><source srcset="/images/report-globe.webp" media="(prefers-reduced-motion: reduce)"><img src="/images/globo.gif" alt="" width="100" height="100"></picture></header>
        <NuxtLink class="secondary-action archive-play" :to="{path:'/game',query:{date:visibleDate,theme,session:'new'}}">{{ t('Jogar esta cartela') }}</NuxtLink>
      </section>
      <section v-else class="archive-card archive-placeholder">
        <picture><source srcset="/images/report-globe.webp" media="(prefers-reduced-motion: reduce)"><img src="/images/globo.gif" alt="" width="140" height="140"></picture>
        <p>{{ t(loading ? 'Carregando cartelas…' : 'Escolha uma cartela para jogar.') }}</p>
      </section>
    </div>
  </main>
</template>
<style src="../assets/css/secondary.css"></style>
<style scoped>.archive-play {margin-top:20px}</style>
