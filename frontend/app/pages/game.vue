<script setup lang="ts">
import { gsap } from 'gsap'
import catalog from '~/utils/board-countries.json'
import { reasoningHint } from '~/utils/game-rules'
import { countryAliases } from '~/utils/countries'
import type { GameBoard, GameResult } from '../../shared/game-contract'

definePageMeta({ key: route => route.path + '?date=' + String(route.query.date || '') })

const { t, locale, countryName } = useI18n()
const api = useGameApi()
const route = useRoute()
const requestedDate = typeof route.query.date === 'string' ? route.query.date : undefined
const board = shallowRef<GameBoard | null>(null)
const loading = ref(true)
const loadError = ref('')
const submitError = ref('')
const submitting = ref(false)
let alive = true
let request: AbortController | undefined
useSeoMeta({ title: () => 'GeoBingo · ' + t('Cartela') })
type Country = typeof catalog[number]
const rows = computed(() => board.value?.rows.map(category => t(category.label)) || [])
const columns = computed(() => board.value?.columns.map(category => t(category.label)) || [])
const countries = computed(() => catalog.map(p => ({ ...p, name: countryName(p.code, p.name), continent: t(p.continent), aliases: countryAliases(p) })).sort((a,b) => a.name.localeCompare(b.name,locale.value)))
const cells = ref<(Country | null)[]>(Array(9).fill(null))
const current = ref(0)
const count = computed(() => cells.value.filter(Boolean).length)
const search = ref(false)
const taken = (p: Country) => cells.value.some((v,i) => i !== current.value && v?.code === p.code)
const usedCodes = computed(() => cells.value.filter((p,i) => p && i !== current.value).map(p => p!.code))
const hint = ref(false)
const hintAttempt = ref(-1)
const feedback = ref('')
const message = computed(() => {
  if (results.value) return t('Cartela enviada. Confira os resultados nas casas.')
  if (feedback.value) return t(feedback.value)
  if (hint.value) {
    const [key, clue] = reasoningHint(current.value, hintAttempt.value, rows.value, columns.value)
    return t(key!, { clue: clue! })
  }
  return t('Escolha uma casa. Posso ajudar você a cruzar as pistas, sem avaliar sua resposta.')
})
const phase = ref<'play'|'reveal'|'win'|'loss'>('play')
const resultOpen = ref(false)
const won = ref(false)
const results = ref<boolean[] | null>(null)
const correctCount = computed(() => results.value?.filter(Boolean).length || 0)
const canSubmit = computed(() => board.value && count.value === 9 && phase.value === 'play' && !intro.value && !submitting.value)
const nextPlayer = useState<string | null>('next-player', () => null)
const intro = ref(!nextPlayer.value)
const name = ref(nextPlayer.value || '')
const elapsed = ref(0)
const { save, storageError: historyStorageError } = useGameHistory()
const exitOpen = ref(false)
const allowLeave = ref(false)
const leaveTarget = ref('/')
const time = computed(() => [Math.floor(elapsed.value/60),elapsed.value%60].map(v => String(v).padStart(2,'0')).join(':'))
let start = 0
let clock: ReturnType<typeof setInterval> | undefined
const root = ref<HTMLElement>()
const stars = ref<HTMLElement>()
const grid = ref<HTMLElement>()
let motion: ReturnType<typeof gsap.matchMedia> | undefined
let reveal: gsap.core.Tween | undefined
const reduced = () => window.matchMedia('(prefers-reduced-motion: reduce)').matches
function startClock() {
  if (intro.value || clock || !name.value || !board.value) return
  start=Date.now()
  resumeClock()
}
function updateClock() {
  elapsed.value = Math.floor((Date.now() - start) / 1000)
}
function resumeClock() {
  if (document.hidden || !start || intro.value || phase.value !== 'play') return
  updateClock()
  if (!clock) clock = setInterval(updateClock, 1000)
}
function onVisibilityChange() {
  if (document.hidden) {
    clearInterval(clock)
    clock = undefined
  } else {
    resumeClock()
  }
}
function begin(player: string) {
  name.value = player
  intro.value = false
  startClock()
}
function requestExit() {
  leaveTarget.value = '/'
  if (phase.value === 'play' && !intro.value) exitOpen.value = true
  else navigateTo('/')
}
function leaveGame() {
  allowLeave.value = true
  navigateTo(leaveTarget.value)
}
onBeforeRouteLeave(to => {
  if (phase.value === 'play' && !intro.value && !allowLeave.value) {
    leaveTarget.value = to.fullPath
    exitOpen.value = true
    return false
  }
})
onBeforeRouteUpdate(to => {
  if (to.query.date !== route.query.date && phase.value === 'play' && !intro.value && !allowLeave.value) {
    leaveTarget.value = to.fullPath
    exitOpen.value = true
    return false
  }
})
const pageEntered = useState('page-entered', () => true)
watch(pageEntered, ready => { if (ready) startClock() })
function openCell(i: number) {
  if (intro.value || submitting.value || !board.value) return
  current.value=i
  if (phase.value !== 'play') return
  hint.value=false
  hintAttempt.value=-1
  feedback.value=''
  search.value=true
}
function choose(p: Country) {
  if (!search.value || phase.value !== 'play' || submitting.value || taken(p)) return
  cells.value[current.value]=p
  search.value=false
  feedback.value='Resposta registrada. Você pode alterá-la até enviar a cartela.'
}
function confirmCountry(code: string) {
  const country = catalog.find(p => p.code === code)
  if (country) choose(country)
}
function requestHint() {
  feedback.value = ''
  hint.value = true
  hintAttempt.value++
}
async function loadBoard() {
  if (board.value) return
  loading.value = true
  loadError.value = ''
  request = new AbortController()
  try {
    const data = await api.board(requestedDate, request.signal)
    if (!alive) return
    board.value = data
    if (pageEntered.value) startClock()
  } catch (error) {
    if (alive) loadError.value = (error as { statusCode?: number }).statusCode === 404 ? 'Cartela indisponível para esta data.' : 'Não foi possível carregar a cartela. Tente novamente.'
  } finally { if (alive) loading.value = false }
}
async function submit() {
  if(!canSubmit.value || !board.value) return
  submitting.value = true
  submitError.value = ''
  const matrix = [0, 1, 2].map(row => cells.value.slice(row * 3, row * 3 + 3).map(p => p!.id))
  const finishedSeconds = Math.floor((Date.now() - start) / 1000)
  request = new AbortController()
  let validation: GameResult
  try { validation = await api.submit(board.value.date, matrix, request.signal) }
  catch {
    if (alive) { submitError.value = 'Não foi possível conferir a cartela. Suas respostas foram mantidas.'; submitting.value = false }
    return
  }
  if (!alive) return
  results.value = validation.cells
  won.value = validation.won
  submitting.value = false
  clearInterval(clock)
  clock = undefined
  elapsed.value=finishedSeconds
  save({
    id: globalThis.crypto?.randomUUID?.() || String(start)+'-'+Math.random().toString(36).slice(2),
    date: board.value.date,
    player: name.value,
    seconds: elapsed.value,
    won: won.value,
    countries: cells.value.map(p => p!.code),
  })
  phase.value='reveal'
  const finish=()=>{phase.value=won.value?'win':'loss';resultOpen.value=true}
  if(reduced() || !grid.value) {finish();return}
  reveal=gsap.fromTo(grid.value.querySelectorAll('button'),{scale:0.94},{scale:1,duration:.32,stagger:.055,ease:'back.out(1.5)',clearProps:'transform',onComplete:finish})
}
function retry() {
  reveal?.kill()
  resultOpen.value = false
  cells.value = Array(9).fill(null)
  current.value = 0
  hint.value = false
  hintAttempt.value = -1
  results.value = null
  feedback.value = ''
  submitError.value = ''
  elapsed.value = 0
  phase.value = 'play'
  startClock()
}
onMounted(()=>{
  nextPlayer.value = null
  loadBoard()
  document.addEventListener('visibilitychange', onVisibilityChange)
  motion=gsap.matchMedia()
  motion.add('(prefers-reduced-motion: no-preference) and (hover: hover) and (pointer: fine)',()=>{
    const area=root.value, sky=stars.value
    if(!area || !sky) return
    const x=gsap.quickTo(sky,'x',{duration:.45}), y=gsap.quickTo(sky,'y',{duration:.45})
    const move=(e:PointerEvent)=>{if(document.hidden)return;x((.5-e.clientX/window.innerWidth)*16); y((.5-e.clientY/window.innerHeight)*12)}
    const reset=()=>{x(0);y(0)}
    area.addEventListener('pointermove',move);area.addEventListener('pointerleave',reset)
    return ()=>{area.removeEventListener('pointermove',move);area.removeEventListener('pointerleave',reset)}
  })
})
onBeforeUnmount(()=>{alive=false;request?.abort();if ('speechSynthesis' in window) window.speechSynthesis.cancel();document.removeEventListener('visibilitychange',onVisibilityChange);clearInterval(clock);reveal?.kill();motion?.revert()})
</script>
<template>
  <main ref="root" class="game">
    <div class="sky" aria-hidden="true"><div ref="stars" class="stars"/><div class="earth"/></div>
    <button type="button" class="back" @click="requestExit">‹ {{ t('Voltar') }}</button>
    <section class="panel" :aria-label="t('Cartela do GeoBingo')">
      <header><img src="/images/group-6.svg" alt="GeoBingo"><h1>{{ t(requestedDate ? 'Cartela' : 'Cartela do dia') }}<small v-if="requestedDate"> · {{ board?.date || requestedDate }}</small></h1><span>{{ name || t('Jogador') }} · {{ time }}</span><LanguageSelector class="game-language" /></header>
      <p v-if="loading" role="status" class="board-notice">{{ t('Carregando cartela…') }}</p>
      <div v-else-if="loadError" class="board-notice"><p role="alert">{{ t(loadError) }}</p><button type="button" class="action" @click="loadBoard">{{ t('Tentar novamente') }}</button></div>
      <div v-else-if="board" class="layout"><div>
        <div ref="grid" class="board"><div/>
          <strong v-for="c in columns" :key="c">{{ c }}</strong>
          <template v-for="(r,l) in rows" :key="l"><strong>{{ r }}</strong>
            <button v-for="(p,k) in cells.slice(l*3,l*3+3)" :key="k" type="button" class="cell"
              :class="{active:current===l*3+k, correct:results?.[l*3+k] === true, wrong:results?.[l*3+k] === false}"
              :disabled="phase==='reveal' || submitting" :aria-pressed="current===l*3+k"
              :aria-label="[r,columns[k],p ? countryName(p.code,p.name) : t('Escolher país'),results ? t(results[l*3+k] ? 'Correto' : 'Incorreto') : ''].filter(Boolean).join('. ')"
              @click="openCell(l*3+k)">
              <img v-if="p?.flag" :src="'/images/board/'+p.code+'.png'" alt="">
              {{ p ? countryName(p.code,p.name) : (current===l*3+k?t('Escolher país'):'+') }}
              <small v-if="results">{{ results[l*3+k] ? '✓ ' + t('Correto') : '✕ ' + t('Incorreto') }}</small>
            </button></template>
        </div><footer><span role="status">{{ t('{count} de 9 casas preenchidas',{count}) }}</span><button type="button" class="action submit-board" :class="{ready:canSubmit}" :disabled="!canSubmit" :aria-busy="submitting || phase==='reveal'" @click="submit">{{ t(submitting || phase==='reveal'?'Conferindo…':'Enviar cartela') }}</button></footer>
        <p v-if="submitError" role="alert">{{ t(submitError) }}</p>
        <p v-if="results" role="status">{{ t('{count} de 9 respostas corretas.', {count:correctCount}) }}</p>
        <button v-if="phase==='win' || phase==='loss'" type="button" class="action" @click="retry">{{ t('Jogar novamente') }}</button>
        <p v-if="historyStorageError" role="status">{{ t('Não foi possível salvar esta partida no histórico do navegador.') }}</p>
      </div><aside>
        <div class="bird"><img src="/images/board/assistant.png" alt=""><h2>{{ t('Assistente') }}</h2></div>
        <div class="bubble" aria-live="polite"><h3>{{ t(results?'Resultados':hint?'Uma pista…':'Quer uma dica?') }}</h3><p>{{ message }}</p></div>
        <button type="button" class="action" :disabled="phase!=='play'" @click="requestHint">{{ t(hint?'Outra dica':'Pedir uma dica') }} ▸</button>
        <AccessibilityTools class="assistant-reading" />
      </aside></div>
      <div class="game-report"><ReportProblem /></div>
    </section>
    <GameIntro v-model:open="intro" :cancellable="false" @start="begin" />
    <CountrySearch v-model:open="search" :countries="countries" :used-codes="usedCodes" @select="confirmCountry" />
    <ExitGame v-model:open="exitOpen" @leave="leaveGame" />
    <WinOrLose v-model:open="resultOpen" :variante="won?'vitoria':'derrota'"
      :titulo="t(won?'Bingo!':'Quase lá!')"
      :texto="won ? t('{name}, você completou a cartela em {time}.',{name,time}) : t('Você não completou a cartela em {time}.',{time})"
      imagem="/images/globo.gif" :alt="t('Globo terrestre em pixel art')"
      :primario="t(won?'Jogar novamente':'Tentar novamente')" :secundario="t('Voltar ao menu')"
      @primario="retry" @secundario="navigateTo('/')" />
  </main>
</template>
<style scoped src="../assets/css/game.css"></style>
