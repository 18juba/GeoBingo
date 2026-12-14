<script setup lang="ts">
import { gsap } from 'gsap'
import { reasoningHint } from '~/utils/game-rules'
import { countryAliases } from '~/utils/countries'
import { durationLabel, translateCategoryLabel } from '~/utils/game-display'
import type { GameBoard, GameResult, GameSession } from '#shared/game-contract'
import { isGameDifficulty, isGameTheme, themeLabels } from '#shared/game-themes'
import type { GameOption } from '#shared/game-themes'

definePageMeta({
  key: route => [
    route.path,
    String(route.query.theme || 'geography'),
    String(route.query.modality || 'daily'),
    String(route.query.difficulty || 'any'),
    String(route.query.date || ''),
  ].join('|'),
})

const { t, locale, countryName } = useI18n()
const api = useGameApi()
const route = useRoute()
const theme = isGameTheme(route.query.theme) ? route.query.theme : 'geography'
const football = theme !== 'geography'
const chooseAnswer = football ? 'Escolher clube' : 'Escolher país'
const shouldResume = route.query.session === 'resume'
const difficulty = isGameDifficulty(route.query.difficulty) ? route.query.difficulty : 'any'
const session = shallowRef<GameSession>()
const resumeUnavailable = ref(false)
const requestedDate = typeof route.query.date === 'string' ? route.query.date : undefined
const board = shallowRef<GameBoard | null>(null)
const loading = ref(shouldResume)
const loadError = ref('')
const submitError = ref('')
const sessionConflict = ref(false)
const submitting = ref(false)
const rankingStatus = ref<'idle' | 'publishing' | 'published' | 'error'>('idle')
const isPracticeRoute = route.query.modality === 'practice' && !requestedDate
let alive = true
let request: AbortController | undefined
useSeoMeta({ title: () => 'GeoBingo · ' + t('Cartela') })
type Answer = GameOption & { id: string }
type RawCountry = { id: string; code: string; name: string; flag: boolean; continent: string; capital: string }
const rawCountries = shallowRef<RawCountry[]>([])
const teams = shallowRef<Answer[]>([])
const answerName = (answer: Answer) => football ? answer.name : countryName(answer.code, answer.name)
const rows = computed(() => board.value?.rows.map(category => translateCategoryLabel(category, t)) || [])
const columns = computed(() => board.value?.columns.map(category => translateCategoryLabel(category, t)) || [])
const countries = computed(() => {
  const list = football
    ? teams.value
    : rawCountries.value.map(p => ({ ...p, name: countryName(p.code, p.name), continent: t(p.continent), aliases: countryAliases(p) }))
  return [...list].sort((a, b) => a.name.localeCompare(b.name, locale.value))
})
const cells = ref<(Answer | null)[]>(Array(9).fill(null))
const current = ref(0)
const count = computed(() => cells.value.filter(Boolean).length)
const search = ref(false)
const taken = (p: Answer) => cells.value.some((v,i) => i !== current.value && v?.code === p.code)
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
const intro = ref(!shouldResume)
const name = ref('')
const draftKey = `geobingo-draft-${theme}`
function readDraft(match: string) {
  try {
    const value = JSON.parse(sessionStorage.getItem(draftKey) || 'null')
    if (value?.match === match && Array.isArray(value.answers) && value.answers.length === 9) {
      return { player: typeof value.player === 'string' ? value.player.slice(0, 32) : '', answers: value.answers as unknown[] }
    }
  } catch { /* Storage is optional. */ }
}
watch(cells, answers => {
  if (!session.value || phase.value !== 'play') return
  try {
    sessionStorage.setItem(draftKey, JSON.stringify({ match: session.value.match, player: name.value, answers: answers.map(answer => answer?.id ?? '') }))
  } catch { /* The current tab can keep playing. */ }
}, { deep: true })
const elapsed = ref(0)
const { save, storageError: historyStorageError } = useGameHistory()
const exitOpen = ref(false)
const allowLeave = ref(false)
const leaveTarget = ref('/')
const time = computed(() => durationLabel(elapsed.value))
let start = 0
let clock: ReturnType<typeof setInterval> | undefined
const root = ref<HTMLElement>()
const stars = ref<HTMLElement>()
const grid = ref<HTMLElement>()
let motion: ReturnType<typeof gsap.matchMedia> | undefined
let reveal: gsap.core.Tween | undefined
const reduced = () => window.matchMedia('(prefers-reduced-motion: reduce)').matches
function startClock() {
  if (intro.value || clock || !board.value) return
  start = Date.now() - (session.value?.durationMs ?? 0)
  resumeClock()
}
function updateClock() {
  elapsed.value = Math.max(0, Math.floor((Date.now() - start) / 1000))
}
function resumeClock() {
  if (document.hidden || !start || intro.value || !board.value || phase.value !== 'play') return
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
  void loadBoard()
}
function requestExit() {
  leaveTarget.value = '/'
  if (phase.value === 'play' && !!board.value && !intro.value) exitOpen.value = true
  else navigateTo('/')
}
async function leaveGame() {
  allowLeave.value = true
  try { await navigateTo(leaveTarget.value) }
  finally { allowLeave.value = false }
}
onBeforeRouteLeave(to => {
  if (phase.value === 'play' && !!board.value && !intro.value && !allowLeave.value) {
    leaveTarget.value = to.fullPath
    exitOpen.value = true
    return false
  }
})
onBeforeRouteUpdate(to => {
  const changed = to.query.date !== route.query.date
    || String(to.query.theme || 'geography') !== String(route.query.theme || 'geography')
    || String(to.query.modality || 'daily') !== String(route.query.modality || 'daily')
    || String(to.query.difficulty || 'any') !== String(route.query.difficulty || 'any')
  if (changed && phase.value === 'play' && !!board.value && !intro.value && !allowLeave.value) {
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
  if (phase.value !== 'play' || session.value?.matrix.flat()[i]) return
  hint.value=false
  hintAttempt.value=-1
  feedback.value=''
  search.value=true
}
function choose(p: Answer) {
  if (!search.value || phase.value !== 'play' || submitting.value || taken(p)) return
  cells.value[current.value]=p
  search.value=false
  feedback.value='Resposta registrada. Você pode alterá-la até enviar a cartela.'
}
function confirmCountry(code: string) {
  const country = countries.value.find(p => p.code === code)
  if (country) choose(country)
}
function requestHint() {
  feedback.value = ''
  hint.value = true
  hintAttempt.value++
}
async function loadBoard(forceNew = false) {
  if (board.value || intro.value) return
  loading.value = true
  loadError.value = ''
  resumeUnavailable.value = false
  request?.abort()
  const controller = new AbortController()
  request = controller
  try {
    if (football && !teams.value.length) {
      const { entities } = await api.entities(theme, controller.signal)
      teams.value = entities.map(entity => ({ ...entity, code: entity.id, flag: false, continent: '' }))
    } else if (!football && !rawCountries.value.length) {
      const mod = await import('~/utils/board-countries.json')
      rawCountries.value = mod.default
    }
    const data = shouldResume && !forceNew ? await api.session(theme, controller.signal) : await api.startSession(theme,
      route.query.modality === 'practice' && !requestedDate
        ? { modality: 'practice', difficulty }
        : { modality: 'daily', date: requestedDate }, controller.signal)
    if (controller.signal.aborted) return
    if (requestedDate && data.board.date !== requestedDate) {
      const mismatch = new Error('Different round') as Error & { resumeMismatch?: boolean }
      mismatch.resumeMismatch = shouldResume && !forceNew
      throw mismatch
    }
    session.value = data
    board.value = data.board
    const byId = new Map(countries.value.map(answer => [answer.id, answer]))
    const draft = readDraft(data.match)
    if (draft?.player && !name.value) name.value = draft.player
    const recorded = data.matrix.flat()
    const used = new Set(recorded.filter(Boolean))
    cells.value = recorded.map((id, index) => {
      if (id) return byId.get(id) ?? null
      const pending = draft?.answers[index]
      if (typeof pending !== 'string' || used.has(pending)) return null
      const answer = byId.get(pending)
      if (answer) used.add(pending)
      return answer ?? null
    })
    if (data.finished) {
      phase.value = data.won ? 'win' : 'loss'
      won.value = data.won
      results.value = data.cellResults ?? Array(9).fill(data.won)
      elapsed.value = Math.floor(data.durationMs / 1000)
      resultOpen.value = data.won
    }
    if (route.query.session !== 'resume' || route.query.modality !== data.modality) {
      await navigateTo({ path: '/game', query: { ...route.query, modality: data.modality, session: 'resume' } }, { replace: true })
    }
    if (pageEntered.value) startClock()
  } catch (error) {
    if (!controller.signal.aborted) {
      const status = (error as { statusCode?: number }).statusCode
      const missing = status === 404
      const mismatch = Boolean((error as { resumeMismatch?: boolean }).resumeMismatch)
      resumeUnavailable.value = (missing && shouldResume && !forceNew) || mismatch
      loadError.value = resumeUnavailable.value ? 'Não foi possível retomar a partida.' :
        missing ? 'Cartela indisponível para esta data.' : 'Não foi possível carregar a cartela. Tente novamente.'
    }
  } finally { if (!controller.signal.aborted) loading.value = false }
}
async function publishRanking() {
  if (!session.value || !won.value || session.value.modality !== 'daily' || rankingStatus.value === 'publishing' || rankingStatus.value === 'published') return
  rankingStatus.value = 'publishing'
  const playerName = (name.value.trim() || t('Jogador')).slice(0, 40)
  try {
    await api.publishResult(theme, session.value.match, playerName)
    if (alive) rankingStatus.value = 'published'
  } catch {
    if (alive) rankingStatus.value = 'error'
  }
}
async function submit() {
  if(!canSubmit.value || !board.value || !session.value) return
  submitting.value = true
  submitError.value = ''
  sessionConflict.value = false
  const matrix = [0, 1, 2].map(row => cells.value.slice(row * 3, row * 3 + 3).map(p => p!.id))
  request = new AbortController()
  let validation: GameResult & { durationMs: number; session: GameSession }
  try { validation = await api.submitSession(theme, session.value.match, matrix, request.signal) }
  catch (error) {
    if (alive) {
      const status = (error as { statusCode?: number }).statusCode
      if (status === 409) {
        sessionConflict.value = true
        submitError.value = 'Esta partida foi encerrada ou substituída em outra aba. Comece uma nova partida.'
      } else if (status === 429) {
        submitError.value = 'Muitas tentativas em sequência. Aguarde alguns segundos e tente novamente.'
      } else {
        submitError.value = 'Não foi possível conferir a cartela. Suas respostas foram mantidas.'
      }
      submitting.value = false
    }
    return
  }
  if (!alive) return
  try { sessionStorage.removeItem(draftKey) }
  catch { /* The submitted result is already confirmed. */ }
  session.value = validation.session
  results.value = validation.cells
  won.value = validation.won
  submitting.value = false
  clearInterval(clock)
  clock = undefined
  elapsed.value = Math.floor(validation.durationMs / 1000)
  if (!football && board.value.date) save({
    id: globalThis.crypto?.randomUUID?.() || String(start)+'-'+Math.random().toString(36).slice(2),
    date: board.value.date,
    player: name.value || t('Jogador'),
    seconds: elapsed.value,
    won: won.value,
    countries: cells.value.map(p => p!.code),
  })
  if (won.value && session.value.modality === 'daily') {
    void publishRanking()
  }
  phase.value='reveal'
  const finish=()=>{phase.value=won.value?'win':'loss';if (won.value) resultOpen.value=true}
  if(reduced() || !grid.value) {finish();return}
  reveal=gsap.fromTo(grid.value.querySelectorAll('button'),{scale:0.94},{scale:1,duration:.32,stagger:.055,ease:'back.out(1.5)',clearProps:'transform',onComplete:finish})
}
function retry() {
  reveal?.kill()
  clearInterval(clock)
  clock = undefined
  start = 0
  resultOpen.value = false
  cells.value = Array(9).fill(null)
  current.value = 0
  hint.value = false
  hintAttempt.value = -1
  results.value = null
  feedback.value = ''
  submitError.value = ''
  sessionConflict.value = false
  rankingStatus.value = 'idle'
  elapsed.value = 0
  phase.value = 'play'
  board.value = null
  session.value = undefined
  void loadBoard(true)
}
onMounted(()=>{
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
      <header><img src="/images/group-6.svg" alt="GeoBingo"><h1>{{ t(session?.modality === 'practice' ? 'Treino' : requestedDate ? 'Cartela' : 'Cartela do dia') }}<small v-if="requestedDate"> · {{ board?.date || requestedDate }}</small></h1><span>{{ name || t('Jogador') }} · {{ time }} <small v-if="football">· {{ t(themeLabels[theme]) }}</small></span><LanguageSelector class="game-language" /></header>
      <p v-if="loading" role="status" class="board-notice">{{ t('Carregando cartela…') }}</p>
      <div v-else-if="loadError" class="board-notice"><p role="alert">{{ t(loadError) }}</p><button type="button" class="action" @click="loadBoard(resumeUnavailable)">{{ t(resumeUnavailable ? 'Começar nova partida' : 'Tentar novamente') }}</button></div>
      <div v-else-if="board" class="layout"><div>
        <div ref="grid" class="board" :class="{ readonly: phase !== 'play' }"><div/>
          <strong v-for="(c,ci) in columns" :key="board.columns[ci]?.slug || ci">{{ c }}</strong>
          <template v-for="(r,l) in rows" :key="board.rows[l]?.slug || l"><strong>{{ r }}</strong>
            <button v-for="(p,k) in cells.slice(l*3,l*3+3)" :key="k" type="button" class="cell"
              :class="{active:current===l*3+k, correct:results?.[l*3+k] === true, wrong:results?.[l*3+k] === false}"
              :disabled="phase==='reveal' || submitting || (phase==='play' && !!session?.matrix[l]?.[k])"
              :aria-disabled="phase !== 'play' ? 'true' : undefined"
              :aria-pressed="current===l*3+k"
              :aria-label="[r,columns[k],p ? answerName(p) : t(chooseAnswer),results ? t(results[l*3+k] ? 'Correto' : 'Incorreto') : ''].filter(Boolean).join('. ')"
              @click="openCell(l*3+k)">
              <img v-if="p?.flag || p?.imageUrl" :src="p.imageUrl || ('/images/board/' + p.code + '.png')" alt="">
              {{ p ? answerName(p) : (current===l*3+k?t(chooseAnswer):'+') }}
              <small v-if="results">{{ results[l*3+k] ? '✓ ' + t('Correto') : '✕ ' + t('Incorreto') }}</small>
            </button></template>
        </div><footer><span role="status">{{ t('{count} de 9 casas preenchidas',{count}) }}</span><button type="button" class="action submit-board" :class="{ready:canSubmit}" :disabled="!canSubmit" :aria-busy="submitting || phase==='reveal'" @click="submit">{{ t(submitting || phase==='reveal'?'Conferindo…':'Enviar cartela') }}</button></footer>
        <div v-if="submitError" class="post-game">
          <p role="alert">{{ t(submitError) }}</p>
          <div v-if="sessionConflict" class="post-game-actions">
            <button type="button" class="action play-again" @click="retry">{{ t('Começar nova partida') }}</button>
          </div>
        </div>
        <div v-if="phase==='win' || phase==='loss'" class="post-game">
          <p v-if="results" role="status">{{ t('{count} de 9 respostas corretas.', {count:correctCount}) }}</p>
          <p v-if="rankingStatus==='publishing'" role="status">{{ t('Publicando resultado no ranking…') }}</p>
          <p v-else-if="rankingStatus==='published'" role="status">{{ t('Resultado publicado no ranking.') }}</p>
          <p v-else-if="rankingStatus==='error'" role="alert">{{ t('Não foi possível publicar o resultado no ranking.') }}</p>
          <div class="post-game-actions">
            <button type="button" class="action play-again" @click="retry">{{ t('Jogar novamente') }}</button>
            <button v-if="rankingStatus==='error'" type="button" class="action" @click="publishRanking">{{ t('Publicar no ranking') }}</button>
            <NuxtLink v-if="won && session?.modality==='daily'" class="action" to="/ranking">{{ t('Ver ranking') }}</NuxtLink>
            <NuxtLink class="action" to="/">{{ t('Voltar ao menu') }}</NuxtLink>
          </div>
        </div>
        <p v-if="historyStorageError" role="status">{{ t('Não foi possível salvar esta partida no histórico do navegador.') }}</p>
      </div><aside>
        <div class="bird"><img src="/images/board/assistant.png" alt=""><h2>{{ t('Assistente') }}</h2></div>
        <div class="bubble" aria-live="polite"><h3>{{ t(results?'Resultados':hint?'Uma pista…':'Quer uma dica?') }}</h3><p>{{ message }}</p></div>
        <button type="button" class="action" :disabled="phase!=='play'" @click="requestHint">{{ t(hint?'Outra dica':'Pedir uma dica') }} ▸</button>
        <AccessibilityTools class="assistant-reading" />
      </aside></div>
      <div class="game-report"><ReportProblem /></div>
    </section>
    <GameIntro v-model:open="intro" :cancellable="false" :football="football" :session="isPracticeRoute" @start="begin" />
    <CountrySearch v-model:open="search" :countries="countries" :football="football" :used-codes="usedCodes" @select="confirmCountry" />
    <ExitGame v-model:open="exitOpen" @leave="leaveGame" />
    <WinOrLose v-model:open="resultOpen" :variante="won?'vitoria':'derrota'"
      :titulo="t(won?'Bingo!':'Quase lá!')"
      :texto="won ? t('{name}, você completou a cartela em {time}.',{name:name||t('Jogador'),time}) : t('Você não completou a cartela em {time}.',{time})"
      imagem="/images/globo.gif" :alt="t('Globo terrestre em pixel art')"
      :primario="t(won?'Jogar novamente':'Tentar novamente')" :secundario="t('Voltar ao menu')"
      @primario="retry" @secundario="navigateTo('/')" />
  </main>
</template>
<style scoped src="../assets/css/game.css"></style>
