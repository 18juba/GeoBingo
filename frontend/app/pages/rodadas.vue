<script setup lang="ts">
import catalog from '~/utils/board-countries.json'
import { countryAliases } from '~/utils/countries'
import type { GameBoard } from '../../shared/game-contract'
const { t, countryName, formatDay } = useI18n()
useSeoMeta({ title: () => 'GeoBingo · ' + t('Cartelas anteriores') })
const api = useGameApi()
const { games, storageError } = useGameHistory()
const query = ref('')
const dates = ref<string[]>([])
const selectedDate = ref('')
const selectedCell = ref(0)
const board = shallowRef<GameBoard | null>(null)
const loading = ref(true)
const previewLoading = ref(false)
const error = ref('')
const previewError = ref('')
let request: AbortController | undefined
let alive = true
const normalize = (v: string) => v.normalize('NFD').replace(/\p{Diacritic}/gu,'').toLowerCase()
const byCode = new Map(catalog.map(p => [p.code,p]))
const boards = computed(() => {
  const key = normalize(query.value.trim())
  return dates.value.filter(date => {
    const game = [...games.value].reverse().find(game => game.date === date)
    const clues = date === board.value?.date ? [...board.value.rows,...board.value.columns].map(c => t(c.label)) : []
    return normalize([date, formatDay(date), t('Geografia'), game?.player || '', ...clues,
      ...(game?.countries.flatMap(code => {const country = byCode.get(code); return country ? countryAliases(country) : []}) || [])].join(' ')).includes(key)
  })
})
const selectedGame = computed(() => [...games.value].reverse().find(game => game.date === selectedDate.value))
const countries = computed(() => selectedGame.value?.countries.map(code => byCode.get(code)) || [])
const country = computed(() => countries.value[selectedCell.value])
async function selectBoard(date: string) {
  selectedDate.value = date
  selectedCell.value = 0
  board.value = null
  previewError.value = ''
  previewLoading.value = true
  request?.abort()
  const controller = new AbortController()
  request = controller
  try {
    const value = await api.board(date, controller.signal)
    if (alive && !controller.signal.aborted) board.value = value
  } catch {
    if (alive && !controller.signal.aborted) previewError.value = 'Não foi possível carregar a cartela. Tente novamente.'
  } finally { if (alive && !controller.signal.aborted) previewLoading.value = false }
}
async function loadDates() {
  loading.value = true
  error.value = ''
  try {
    const value = await api.dates()
    if (!alive) return
    dates.value = value.dates
    if (value.dates[0]) await selectBoard(value.dates[0])
  } catch { if (alive) error.value = 'Não foi possível carregar as datas. Tente novamente.' }
  finally { if (alive) loading.value = false }
}
onMounted(loadDates)
onBeforeUnmount(() => { alive = false; request?.abort() })
</script>
<template>
  <main class="world-page">
    <NuxtLink class="world-back" to="/">‹ {{ t('Voltar ao menu') }}</NuxtLink>
    <div class="world-split archive-split">
      <section class="world-menu">
        <img class="world-logo" src="/images/group-6.svg" alt="GeoBingo" width="563" height="124">
        <h1 class="archive-title">{{ t('Pesquisar cartelas') }}</h1>
        <label class="archive-search"><UIcon name="i-lucide-search" aria-hidden="true"/><input v-model="query" :placeholder="t('País, tema ou data')" :aria-label="t('Pesquisar cartelas')"></label>
        <p v-if="loading" class="local-note" role="status">{{ t('Carregando cartelas…') }}</p>
        <div v-else-if="error"><p class="local-note" role="alert">{{ t(error) }}</p><button class="secondary-action" @click="loadDates">{{ t('Tentar novamente') }}</button></div>
        <ul v-else class="archive-list">
          <li v-for="date in boards" :key="date"><button :aria-pressed="selectedDate===date" :class="{ chosen:selectedDate===date }" @click="selectBoard(date)"><span>{{ formatDay(date) }}</span><strong>{{ t('Geografia') }}</strong><span aria-hidden="true">{{ selectedDate===date?'▸':'' }}</span></button></li>
        </ul>
        <p v-if="!loading && !error && !boards.length" class="local-note" role="status">{{ t('Nenhuma cartela encontrada.') }}</p>
        <p class="local-note">{{ t('Cartelas disponíveis no servidor') }}</p>
        <p v-if="storageError" role="status" class="local-note">{{ t('Não foi possível ler as cartelas salvas.') }}</p>
      </section>
      <section v-if="board" class="archive-card" :aria-label="t('Prévia da cartela')">
        <header><p>{{ t('Cartela') }} · {{ formatDay(board.date) }} {{ board.date.slice(0,4) }}</p><h2>{{ t('Geografia') }}</h2><img src="/images/globo.gif" alt="" width="100" height="100"></header>
        <div class="archive-board" :aria-label="t('Cartela do GeoBingo')">
          <span aria-hidden="true"/><strong v-for="column in board.columns" :key="column.slug">{{ t(column.label) }}</strong>
          <template v-for="(row,i) in board.rows" :key="row.slug"><strong>{{ t(row.label) }}</strong>
            <button v-for="j in 3" :key="j" :disabled="!countries.length" :aria-pressed="selectedCell===i*3+j-1" @click="selectedCell=i*3+j-1">
              {{ countries[i*3+j-1] ? countryName(countries[i*3+j-1]!.code) : '+' }}
            </button>
          </template>
        </div>
        <div v-if="selectedGame" class="archive-fact" aria-live="polite"><h3>{{ country ? countryName(country.code,country.name) : '' }}</h3><p>{{ country?.capital?t('A capital de {country} é {capital}.',{country:countryName(country.code,country.name),capital:country.capital}):t('Selecione um país para rever sua descoberta.') }}</p></div>
        <NuxtLink class="secondary-action archive-play" :to="{path:'/game',query:{date:board.date}}">{{ t('Jogar esta cartela') }}</NuxtLink>
      </section>
      <section v-else class="archive-card archive-placeholder" :aria-label="t('Prévia vazia')">
        <img src="/images/globo.gif" alt="" width="140" height="140">
        <p v-if="previewLoading" role="status">{{ t('Carregando cartela…') }}</p>
        <template v-else-if="previewError"><p role="alert">{{ t(previewError) }}</p><button class="secondary-action" @click="selectBoard(selectedDate)">{{ t('Tentar novamente') }}</button></template>
        <p v-else>{{ t('Escolha uma cartela para explorar os países.') }}</p>
      </section>
    </div>
  </main>
</template>
<style src="../assets/css/secondary.css"></style>
<style scoped>
.archive-board {display:grid;grid-template-columns:minmax(0,.85fr) repeat(3,minmax(0,1fr));gap:6px;align-items:stretch;font-size:clamp(14px,1.7vw,22px)}
.archive-board strong {font-weight:400;color:#7fc2cd;padding:6px 2px;text-align:center;overflow-wrap:anywhere;line-height:1.2}
.archive-board button {border:1px solid #494b65;border-radius:4px;background:#292a40;min-width:0;min-height:70px;padding:5px;overflow-wrap:anywhere;line-height:1.2;cursor:pointer}
.archive-board button:disabled {opacity:1;cursor:default}
.archive-play {margin-top:20px}
</style>
