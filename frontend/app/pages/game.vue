<script setup lang="ts">
import { gsap } from 'gsap'
import { reasoningHint } from '~/utils/game-rules'
import { countryAliases } from '~/utils/countries'
import { translateCategoryLabel } from '~/utils/game-display'
import type GameBoardComponent from '~/components/GameBoard.vue'
import type { BoardAnswer } from '~/components/GameBoard.vue'
import type { GameBoard, GameResult, GameSession } from '#shared/game-contract'
import { isGameDifficulty, isGameTheme, themeLabels } from '#shared/game-themes'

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
const requestedDate = typeof route.query.date === 'string' ? route.query.date : undefined
const isPracticeRoute = route.query.modality === 'practice' && !requestedDate

const session = shallowRef<GameSession>()
const board = shallowRef<GameBoard | null>(null)
const loading = ref(shouldResume)
const loadError = ref('')
const resumeUnavailable = ref(false)
const submitError = ref('')
const sessionConflict = ref(false)
const submitting = ref(false)
const rankingStatus = ref<'idle' | 'publishing' | 'published' | 'error'>('idle')
const phase = ref<'play' | 'reveal' | 'win' | 'loss'>('play')
const resultOpen = ref(false)
const won = ref(false)
const results = ref<boolean[] | null>(null)
const intro = ref(!shouldResume)
const name = ref('')
const exitOpen = ref(false)
const allowLeave = ref(false)
const leaveTarget = ref('/')

let alive = true
let request: AbortController | undefined
useSeoMeta({ title: () => 'GeoBingo · ' + t('Cartela') })

type RawCountry = { id: string; code: string; name: string; flag: boolean; continent: string; capital: string; imageUrl?: string }
const rawCountries = shallowRef<RawCountry[]>([])
let countryImagesLoaded = false
const teams = shallowRef<BoardAnswer[]>([])
const answerName = (answer: BoardAnswer) => football ? answer.name : countryName(answer.code, answer.name)
const rows = computed(() => board.value?.rows.map(category => translateCategoryLabel(category, t)) || [])
const columns = computed(() => board.value?.columns.map(category => translateCategoryLabel(category, t)) || [])
const rowKeys = computed(() => board.value?.rows.map(category => category.slug) || [])
const columnKeys = computed(() => board.value?.columns.map(category => category.slug) || [])
const countries = computed(() => {
  const list = football
    ? teams.value
    : rawCountries.value.map(p => ({ ...p, name: countryName(p.code, p.name), continent: t(p.continent), aliases: countryAliases(p) }))
  return [...list].sort((a, b) => a.name.localeCompare(b.name, locale.value))
})

const cells = ref<(BoardAnswer | null)[]>(Array(9).fill(null))
const current = ref(0)
const count = computed(() => cells.value.filter(Boolean).length)
const search = ref(false)
const taken = (p: BoardAnswer) => cells.value.some((v, i) => i !== current.value && v?.code === p.code)
const usedCodes = computed(() => cells.value.filter((p, i) => p && i !== current.value).map(p => p!.code))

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

const correctCount = computed(() => results.value?.filter(Boolean).length || 0)
const canSubmit = computed(() => Boolean(board.value) && count.value === 9 && phase.value === 'play' && !intro.value && !submitting.value)

const draft = useBoardDraft(theme)
watch(cells, answers => {
  if (!session.value || phase.value !== 'play') return
  draft.write(session.value.match, name.value, answers.map(answer => answer?.id ?? ''))
}, { deep: true })

const { elapsed, time, start: startTimer, stop: stopTimer, reset: resetTimer } = useGameClock(
  () => !intro.value && Boolean(board.value) && phase.value === 'play',
)
const { save, storageError: historyStorageError } = useGameHistory()

const root = ref<HTMLElement>()
const stars = ref<HTMLElement>()
const boardRef = ref<InstanceType<typeof GameBoardComponent> | null>(null)
let motion: ReturnType<typeof gsap.matchMedia> | undefined
let reveal: gsap.core.Tween | undefined
const reduced = () => window.matchMedia('(prefers-reduced-motion: reduce)').matches

function startClock() {
  startTimer(session.value?.durationMs ?? 0)
}

function begin(player: string) {
  name.value = player
  intro.value = false
  void loadBoard()
}

function requestExit() {
  leaveTarget.value = '/'
  if (phase.value === 'play' && Boolean(board.value) && !intro.value) exitOpen.value = true
  else navigateTo('/')
}

async function leaveGame() {
  allowLeave.value = true
  try { await navigateTo(leaveTarget.value) }
  finally { allowLeave.value = false }
}

onBeforeRouteLeave(to => {
  if (phase.value === 'play' && Boolean(board.value) && !intro.value && !allowLeave.value) {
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
  if (changed && phase.value === 'play' && Boolean(board.value) && !intro.value && !allowLeave.value) {
    leaveTarget.value = to.fullPath
    exitOpen.value = true
    return false
  }
})

async function focusBoardCell(index = current.value) {
  if (!alive || !board.value || intro.value || phase.value !== 'play' || search.value || exitOpen.value || resultOpen.value) return
  await nextTick()
  if (!alive || intro.value || phase.value !== 'play' || search.value || exitOpen.value || resultOpen.value) return
  if (document.querySelector('[role="dialog"][data-state="open"],[role="alertdialog"][data-state="open"]')) return
  boardRef.value?.focusCell(index)
}

const pageEntered = useState('page-entered', () => true)
watch(pageEntered, ready => {
  if (ready) {
    startClock()
    void focusBoardCell()
  }
})

function moveCell(index: number) {
  if (phase.value !== 'play' || submitting.value) return
  current.value = index
}

function openCell(index: number) {
  if (intro.value || submitting.value || !board.value) return
  current.value = index
  if (phase.value !== 'play' || session.value?.matrix.flat()[index]) return
  hint.value = false
  hintAttempt.value = -1
  feedback.value = ''
  search.value = true
}

function choose(answer: BoardAnswer) {
  if (!search.value || phase.value !== 'play' || submitting.value || taken(answer)) return
  cells.value[current.value] = answer
  search.value = false
  feedback.value = 'Resposta registrada. Você pode alterá-la até enviar a cartela.'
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
    } else if (!football && (!rawCountries.value.length || !countryImagesLoaded)) {
      const [mod, entitiesResult] = await Promise.all([
        rawCountries.value.length ? Promise.resolve(null) : import('~/utils/board-countries.json'),
        api.entities(theme, controller.signal)
          .then(result => result.entities)
          .catch(() => null),
      ])
      if (controller.signal.aborted) return
      const baseCountries: RawCountry[] = mod ? mod.default : rawCountries.value
      const entityImages = entitiesResult
        ? new Map(entitiesResult.map(entity => [entity.id, entity.imageUrl]))
        : null
      if (entityImages) countryImagesLoaded = true
      rawCountries.value = baseCountries.map(country => ({
        ...country,
        flag: false,
        imageUrl: entityImages ? entityImages.get(country.id) : country.imageUrl,
      }))
    }
    const data = shouldResume && !forceNew
      ? await api.session(theme, controller.signal)
      : await api.startSession(
          theme,
          isPracticeRoute
            ? { modality: 'practice', difficulty }
            : { modality: 'daily', date: requestedDate },
          controller.signal,
        )
    if (controller.signal.aborted) return
    if (requestedDate && data.board.date !== requestedDate) {
      const mismatch = new Error('Different round') as Error & { resumeMismatch?: boolean }
      mismatch.resumeMismatch = shouldResume && !forceNew
      throw mismatch
    }
    session.value = data
    board.value = data.board
    const byId = new Map(countries.value.map(answer => [answer.id, answer]))
    const savedDraft = draft.read(data.match)
    if (savedDraft?.player && !name.value) name.value = savedDraft.player
    const recorded = data.matrix.flat()
    const used = new Set(recorded.filter(Boolean))
    cells.value = recorded.map((id, index) => {
      if (id) return byId.get(id) ?? null
      const pending = savedDraft?.answers[index]
      if (typeof pending !== 'string' || used.has(pending)) return null
      const answer = byId.get(pending)
      if (answer) used.add(pending)
      return answer ?? null
    })
    if (data.finished) {
      phase.value = data.won ? 'win' : 'loss'
      won.value = data.won
      results.value = data.cellResults ?? Array(9).fill(data.won)
      stopTimer(data.durationMs)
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
      loadError.value = resumeUnavailable.value
        ? 'Não foi possível retomar a partida.'
        : missing
          ? 'Cartela indisponível para esta data.'
          : 'Não foi possível carregar a cartela. Tente novamente.'
    }
  } finally {
    if (!controller.signal.aborted) {
      loading.value = false
      if (board.value && phase.value === 'play') void focusBoardCell(current.value)
    }
  }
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
  if (!canSubmit.value || !board.value || !session.value) return
  submitting.value = true
  submitError.value = ''
  sessionConflict.value = false
  const matrix = [0, 1, 2].map(row => cells.value.slice(row * 3, row * 3 + 3).map(p => p!.id))
  request = new AbortController()
  let validation: GameResult & { durationMs: number; session: GameSession }
  try {
    validation = await api.submitSession(theme, session.value.match, matrix, request.signal)
  } catch (error) {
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
  draft.clear()
  session.value = validation.session
  results.value = validation.cells
  won.value = validation.won
  submitting.value = false
  stopTimer(validation.durationMs)
  if (!football && board.value.date) {
    save({
      id: globalThis.crypto?.randomUUID?.() || `${Date.now()}-${Math.random().toString(36).slice(2)}`,
      date: board.value.date,
      player: name.value || t('Jogador'),
      seconds: elapsed.value,
      won: won.value,
      countries: cells.value.map(p => p!.code),
    })
  }
  if (won.value && session.value.modality === 'daily') {
    void publishRanking()
  }
  phase.value = 'reveal'
  const finish = () => {
    phase.value = won.value ? 'win' : 'loss'
    if (won.value) resultOpen.value = true
  }
  const gridEl = boardRef.value?.grid
  if (reduced() || !gridEl) {
    finish()
    return
  }
  reveal = gsap.fromTo(
    gridEl.querySelectorAll('button'),
    { scale: 0.94 },
    { scale: 1, duration: 0.32, stagger: 0.055, ease: 'back.out(1.5)', clearProps: 'transform', onComplete: finish },
  )
}

function retry() {
  reveal?.kill()
  resetTimer()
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
  phase.value = 'play'
  board.value = null
  session.value = undefined
  void loadBoard(true)
}

onMounted(() => {
  void loadBoard()
  motion = gsap.matchMedia()
  motion.add('(prefers-reduced-motion: no-preference) and (hover: hover) and (pointer: fine)', () => {
    const area = root.value
    const sky = stars.value
    if (!area || !sky) return
    const x = gsap.quickTo(sky, 'x', { duration: 0.45 })
    const y = gsap.quickTo(sky, 'y', { duration: 0.45 })
    const move = (e: PointerEvent) => {
      if (document.hidden) return
      x((0.5 - e.clientX / window.innerWidth) * 16)
      y((0.5 - e.clientY / window.innerHeight) * 12)
    }
    const reset = () => { x(0); y(0) }
    area.addEventListener('pointermove', move)
    area.addEventListener('pointerleave', reset)
    return () => {
      area.removeEventListener('pointermove', move)
      area.removeEventListener('pointerleave', reset)
    }
  })
})

onBeforeUnmount(() => {
  alive = false
  request?.abort()
  if ('speechSynthesis' in window) window.speechSynthesis.cancel()
  reveal?.kill()
  motion?.revert()
})
</script>

<template>
  <main ref="root" class="game relative isolate grid min-h-svh content-center px-[clamp(12px,6vw,108px)] py-[clamp(76px,10vh,105px)] text-[clamp(1.08rem,1.75vw,1.65rem)] leading-[1.15] text-[#f7f7fb] max-[480px]:px-[max(8px,env(safe-area-inset-left))] max-[480px]:pt-[76px] max-[480px]:pb-[max(20px,env(safe-area-inset-bottom))] short-game:pt-[clamp(64px,10svh,76px)] short-game:pb-4 short-game:text-[clamp(18px,1.6vw,23px)]">
    <div class="pointer-events-none fixed inset-0 -z-10 overflow-hidden bg-[#03040a]" aria-hidden="true"><div ref="stars" class="pointer-events-none fixed -inset-3 bg-[url(/images/game-starfield.webp)] bg-cover bg-center" /><div class="pointer-events-none fixed bottom-0 left-[-4%] aspect-[752/444] w-[48%] bg-[url(/images/globo-tile.webp)] bg-contain bg-left-bottom bg-no-repeat [image-rendering:pixelated]" /></div>
    <GameAction class="back absolute top-[max(12px,env(safe-area-inset-top))] left-[max(16px,env(safe-area-inset-left))]" @click="requestExit">‹ {{ t('Voltar') }}</GameAction>
    <section class="panel mx-auto min-w-0 w-full max-w-[min(1240px,100%)] rounded-[11px] border-2 border-[#404460] bg-[#16172a] p-[clamp(16px,2.7vw,40px)] max-[480px]:px-[9px] max-[480px]:py-3 short-game:p-[clamp(16px,2.5svh,28px)]" :aria-label="t('Cartela do GeoBingo')">
      <header class="flex flex-wrap items-center gap-[clamp(12px,2vw,32px)] border-b-2 border-[#37394f] pb-4 max-[480px]:gap-2 short-game:gap-3 short-game:pb-2.5">
        <img src="/images/group-6.svg" alt="GeoBingo" class="w-[clamp(150px,20vw,292px)] max-[480px]:w-[135px] short-game:w-[clamp(150px,17vw,245px)]">
        <h1 class="text-[clamp(1.6rem,2.8vw,2.65rem)] font-normal">
          {{ t(session?.modality === 'practice' ? 'Treino' : requestedDate ? 'Cartela' : 'Cartela do dia') }}
          <small v-if="requestedDate"> · {{ board?.date || requestedDate }}</small>
        </h1>
        <span class="ml-auto text-[#85c8d4] tabular-nums [overflow-wrap:anywhere] max-[480px]:m-0 max-[480px]:w-full">{{ name || t('Jogador') }} · {{ time }} <small v-if="football">· {{ t(themeLabels[theme]) }}</small></span>
        <LanguageSelector class="game-language" />
      </header>
      <p v-if="loading" role="status" class="board-notice mt-6 grid justify-items-start gap-4 leading-[1.4]">{{ t('Carregando cartela…') }}</p>
      <div v-else-if="loadError" class="board-notice mt-6 grid justify-items-start gap-4 leading-[1.4]">
        <p role="alert">{{ t(loadError) }}</p>
        <GameAction class="action" @click="loadBoard(resumeUnavailable)">
          {{ t(resumeUnavailable ? 'Começar nova partida' : 'Tentar novamente') }}
        </GameAction>
      </div>
      <div v-else-if="board" class="layout mt-6 grid grid-cols-[minmax(0,1.95fr)_minmax(0,1fr)] gap-[clamp(16px,2.8vw,42px)] max-[800px]:grid-cols-1 max-[480px]:mt-[18px] short-game:mt-3.5 short-game:gap-[clamp(16px,2.5vw,32px)]">
        <div class="min-w-0">
          <GameBoard
            ref="boardRef"
            :rows="rows"
            :columns="columns"
            :row-keys="rowKeys"
            :column-keys="columnKeys"
            :cells="cells"
            :current="current"
            :results="results"
            :phase="phase"
            :submitting="submitting"
            :locked-matrix="session?.matrix"
            :choose-answer="chooseAnswer"
            :answer-name="answerName"
            @select="openCell"
            @move="moveCell"
          />
          <div v-if="submitError" class="post-game mt-4 grid gap-3">
            <p role="alert">{{ t(submitError) }}</p>
            <div v-if="sessionConflict" class="post-game-actions flex flex-wrap gap-2.5">
              <GameAction variant="board-primary" class="action play-again" @click="retry">{{ t('Começar nova partida') }}</GameAction>
            </div>
          </div>
          <div v-if="phase === 'win' || phase === 'loss'" class="post-game mt-4 grid gap-3">
            <p v-if="results" role="status">{{ t('{count} de 9 respostas corretas.', { count: correctCount }) }}</p>
            <p v-if="rankingStatus === 'publishing'" role="status">{{ t('Publicando resultado no ranking…') }}</p>
            <p v-else-if="rankingStatus === 'published'" role="status">{{ t('Resultado publicado no ranking.') }}</p>
            <p v-else-if="rankingStatus === 'error'" role="alert">{{ t('Não foi possível publicar o resultado no ranking.') }}</p>
            <div class="post-game-actions flex flex-wrap gap-2.5">
              <GameAction variant="board-primary" class="action play-again" @click="retry">{{ t('Jogar novamente') }}</GameAction>
              <GameAction v-if="rankingStatus === 'error'" class="action" @click="publishRanking">{{ t('Publicar no ranking') }}</GameAction>
              <GameAction v-if="won && session?.modality === 'daily'" class="action" to="/ranking">{{ t('Ver ranking') }}</GameAction>
              <GameAction class="action" to="/">{{ t('Voltar ao menu') }}</GameAction>
            </div>
          </div>
          <p v-if="historyStorageError" role="status">{{ t('Não foi possível salvar esta partida no histórico do navegador.') }}</p>
        </div>
        <GameAssistant
          :has-results="Boolean(results)"
          :hint-active="hint"
          :message="message"
          :can-request-hint="phase === 'play'"
          @request-hint="requestHint"
        />
      </div>
      <footer class="game-actions mt-5 flex flex-wrap items-center justify-between gap-3 border-t border-[#37394f] pt-4 max-[480px]:flex-col-reverse max-[480px]:items-stretch short-game:mt-2.5 short-game:pt-2 [&_.report-link]:min-h-11 [&_.report-link]:border [&_.report-link]:border-transparent [&_.report-link]:bg-transparent [&_.report-link]:px-[.65em] [&_.report-link]:py-[.35em] [&_.report-link]:text-[.78em] [&_.report-link]:text-[#9da6b9] [&_.report-link:hover]:border-[#404460] [&_.report-link:hover]:bg-[#ffffff0d] [&_.report-link:hover]:text-[#dce1ec] [&_.report-link:hover]:filter-none max-[480px]:[&_.report-link]:w-full">
        <ReportProblem />
        <GameAction
          v-if="board"
          class="action submit-board max-w-full text-center [overflow-wrap:anywhere] max-[480px]:w-full"
          :variant="canSubmit ? 'board-primary' : 'board'"
          :class="{ ready: canSubmit }"
          :disabled="!canSubmit"
          :aria-busy="submitting || phase === 'reveal'"
          @click="submit"
        >
          {{ t(submitting || phase === 'reveal' ? 'Conferindo…' : 'Enviar cartela') }}
        </GameAction>
      </footer>
    </section>
    <GameIntro v-model:open="intro" :cancellable="false" :football="football" :session="isPracticeRoute" @start="begin" />
    <CountrySearch v-model:open="search" :countries="countries" :football="football" :used-codes="usedCodes" @select="confirmCountry" />
    <ExitGame v-model:open="exitOpen" @leave="leaveGame" />
    <WinOrLose
      v-model:open="resultOpen"
      :variante="won ? 'vitoria' : 'derrota'"
      :titulo="t(won ? 'Bingo!' : 'Quase lá!')"
      :texto="won ? t('{name}, você completou a cartela em {time}.', { name: name || t('Jogador'), time }) : t('Você não completou a cartela em {time}.', { time })"
      imagem="/images/globo.gif"
      :alt="t('Globo terrestre em pixel art')"
      :primario="t(won ? 'Jogar novamente' : 'Tentar novamente')"
      :secundario="t('Voltar ao menu')"
      @primario="retry"
      @secundario="navigateTo('/')"
    />
  </main>
</template>
