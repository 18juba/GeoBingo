<script setup lang="ts">
import { gsap } from 'gsap'
import { categoryHintKey, reasoningHint } from '~/utils/game-rules'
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

const { t, locale, countryName, formatDay } = useI18n()
const { read: readStoredName, write: writeStoredName, maxLength: maxNameLength } = usePlayerName()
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
const rankingStatus = ref<'idle' | 'needs-name' | 'publishing' | 'published' | 'error'>('idle')
const phase = ref<'play' | 'reveal' | 'win' | 'loss'>('play')
const resultOpen = ref(false)
const won = ref(false)
const results = ref<boolean[] | null>(null)
const intro = ref(!shouldResume)
const name = ref('')
const rankingNameInput = ref('')
const exitOpen = ref(false)
const allowLeave = ref(false)
const leaveTarget = ref('/')

let alive = true
let request: AbortController | undefined
let catalogRequest: AbortController | undefined
let catalogPromise: Promise<void> | undefined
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
const assistantMode = ref<'default' | 'fact' | 'error'>('default')
const factEntityId = ref('')
const practiceError = ref('')
const reviewCell = ref<number | null>(null)
const victoryCuriosity = ref('')
const entityFacts = useEntityFacts()

const isPracticeSession = computed(() => session.value?.modality === 'practice')
const practiceCorrectCount = computed(() => session.value?.matrix.flat().filter(Boolean).length || 0)
const boardResults = computed<(boolean | null)[] | null>(() => {
  if (results.value) return results.value
  if (isPracticeSession.value && session.value && phase.value === 'play') {
    const flat = session.value.matrix.flat()
    return flat.some(Boolean) ? flat.map(id => (id ? true : null)) : null
  }
  return null
})
const boardReviewable = computed(() => phase.value === 'win' || phase.value === 'loss' || (isPracticeSession.value && !football))

const currentRow = computed(() => Math.floor(current.value / 3))
const currentCol = computed(() => current.value % 3)
const correctCount = computed(() => results.value?.filter(Boolean).length || 0)
const canSubmit = computed(() => Boolean(board.value) && !isPracticeSession.value && count.value === 9 && phase.value === 'play' && !intro.value && !submitting.value)

function playHintMessage(): string {
  const step = ((hintAttempt.value % 3) + 3) % 3
  if (step === 0) {
    const rowSlug = rowKeys.value[currentRow.value] || ''
    const conceptual = categoryHintKey(rowSlug)
    if (conceptual) return t('Dica sobre a linha: {hint}', { hint: t(conceptual) })
  } else if (step === 1) {
    const colSlug = columnKeys.value[currentCol.value] || ''
    const conceptual = categoryHintKey(colSlug)
    if (conceptual) return t('Dica sobre a coluna: {hint}', { hint: t(conceptual) })
  }
  const [key, clue] = reasoningHint(current.value, hintAttempt.value, rows.value, columns.value)
  return t(key!, { clue: clue! })
}

const assistantState = computed(() => {
  const match = session.value?.match
  if (phase.value === 'win' || phase.value === 'loss') {
    const idx = reviewCell.value
    if (idx !== null && results.value) {
      const answer = cells.value[idx]
      if (results.value[idx] === true && answer) {
        const fact = entityFacts.activeFact(match, answer.id)
        if (fact) {
          return {
            showContent: true,
            label: `${t('Você sabia?')} · ${answerName(answer)}`,
            tone: 'fact' as const,
            message: fact.text,
            showAction: entityFacts.hasMultiple(match, answer.id),
            actionLabel: t('Outra curiosidade'),
            canRequestAction: true,
            shortcut: '',
          }
        }
      }
      if (results.value[idx] === false && answer) {
        return {
          showContent: true,
          label: '',
          tone: 'error' as const,
          message: t('{country} não atende: {row} e {col}.', {
            country: answerName(answer),
            row: rows.value[Math.floor(idx / 3)] || '',
            col: columns.value[idx % 3] || '',
          }),
          showAction: false,
          actionLabel: '',
          canRequestAction: false,
          shortcut: '',
        }
      }
    }
    if (!football) {
      return {
        showContent: true,
        label: '',
        tone: 'default' as const,
        message: t(won.value ? 'Clique em uma casa verde para ver curiosidades sobre o país.' : 'Clique em uma casa para ver a curiosidade ou o motivo.'),
        showAction: false,
        actionLabel: '',
        canRequestAction: false,
        shortcut: '',
      }
    }
    return {
      showContent: false,
      label: '',
      tone: 'default' as const,
      message: '',
      showAction: false,
      actionLabel: '',
      canRequestAction: false,
      shortcut: '',
    }
  }

  if (assistantMode.value === 'fact' && factEntityId.value) {
    const fact = entityFacts.activeFact(match, factEntityId.value)
    if (fact) {
      const answer = countries.value.find(item => item.id === factEntityId.value)
      return {
        showContent: true,
        label: answer ? `${t('Você sabia?')} · ${answerName(answer)}` : t('Você sabia?'),
        tone: 'fact' as const,
        message: fact.text,
        showAction: entityFacts.hasMultiple(match, factEntityId.value),
        actionLabel: t('Outra curiosidade'),
        canRequestAction: true,
        shortcut: '',
      }
    }
  }

  if (assistantMode.value === 'error' && practiceError.value) {
    return {
      showContent: true,
      label: '',
      tone: 'error' as const,
      message: practiceError.value,
      showAction: phase.value === 'play',
      actionLabel: t('Dica'),
      canRequestAction: phase.value === 'play',
      shortcut: 'h',
    }
  }

  const text = feedback.value
    ? t(feedback.value)
    : hint.value
      ? playHintMessage()
      : t('Cruze a linha e a coluna.')

  return {
    showContent: true,
    label: '',
    tone: 'default' as const,
    message: text,
    showAction: true,
    actionLabel: t(hint.value ? 'Outra dica' : 'Dica'),
    canRequestAction: phase.value === 'play',
    shortcut: 'h',
  }
})
const displayDate = computed(() => {
  const raw = board.value?.date || requestedDate
  return raw ? formatDay(raw, true) : ''
})
const hasActiveDialog = computed(() => intro.value || search.value || exitOpen.value || resultOpen.value)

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
const playAgainRef = ref<{ $el?: HTMLElement } | null>(null)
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

function needsExitConfirm() {
  return phase.value === 'play' && Boolean(board.value) && !intro.value && count.value > 0
}

function requestExit() {
  leaveTarget.value = '/'
  if (needsExitConfirm()) exitOpen.value = true
  else navigateTo('/')
}

async function leaveGame() {
  allowLeave.value = true
  try { await navigateTo(leaveTarget.value) }
  finally { allowLeave.value = false }
}

onBeforeRouteLeave(to => {
  if (needsExitConfirm() && !allowLeave.value) {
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
  if (changed && needsExitConfirm() && !allowLeave.value) {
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

async function focusPostGameAction() {
  await nextTick()
  if (!alive || resultOpen.value) return
  const el = playAgainRef.value?.$el
  if (el instanceof HTMLElement) el.focus({ preventScroll: true })
}

watch(resultOpen, value => {
  if (!value && (phase.value === 'win' || phase.value === 'loss')) {
    void focusPostGameAction()
  }
})

const pageEntered = useState('page-entered', () => true)
watch(pageEntered, ready => {
  if (ready) {
    startClock()
    void focusBoardCell()
  }
})

function moveCell(index: number) {
  if (submitting.value || phase.value === 'reveal') return
  if (phase.value !== 'play' && !boardReviewable.value) return
  current.value = index
}

async function showCellFact(entityId: string, rotate = false) {
  if (football || !session.value) return
  const match = session.value.match
  if (entityFacts.factsFor(match, entityId).length === 0) {
    await entityFacts.loadFacts(theme, match, entityId)
  }
  if (!alive || session.value?.match !== match) return
  if (rotate) entityFacts.rotateFact(theme, match, entityId)
  else entityFacts.ensureFact(theme, match, entityId)
}

function openCell(index: number) {
  if (intro.value || submitting.value || !board.value || phase.value === 'reveal') return
  current.value = index
  if (phase.value === 'win' || phase.value === 'loss') {
    const sameCell = reviewCell.value === index
    reviewCell.value = index
    const answer = cells.value[index]
    if (results.value?.[index] === true && answer && !football) {
      void showCellFact(answer.id, sameCell)
    }
    return
  }
  const lockedId = session.value?.matrix.flat()[index]
  if (lockedId) {
    if (isPracticeSession.value && !football) {
      const rotate = assistantMode.value === 'fact' && factEntityId.value === lockedId
      hint.value = false
      feedback.value = ''
      practiceError.value = ''
      assistantMode.value = 'fact'
      factEntityId.value = lockedId
      void showCellFact(lockedId, rotate)
    }
    return
  }
  hint.value = false
  hintAttempt.value = -1
  feedback.value = ''
  practiceError.value = ''
  assistantMode.value = 'default'
  search.value = true
}

function nextEmptyCell(from: number): number | null {
  for (let offset = 1; offset <= 8; offset++) {
    const idx = (from + offset) % 9
    if (!cells.value[idx] && !session.value?.matrix.flat()[idx]) return idx
  }
  return null
}

function choose(answer: BoardAnswer) {
  if (!search.value || phase.value !== 'play' || submitting.value) return
  if (isPracticeSession.value) {
    void submitPracticeGuess(answer)
    return
  }
  if (taken(answer)) return
  const wasEmpty = !cells.value[current.value]
  cells.value[current.value] = answer
  search.value = false
  feedback.value = 'Resposta registrada.'
  assistantMode.value = 'default'
  if (wasEmpty) {
    const next = nextEmptyCell(current.value)
    if (next !== null) current.value = next
  }
  void focusBoardCell(current.value)
}

async function loadSessionFacts(targetSession: GameSession, pickVictory = false) {
  if (football) return
  const bucket = await entityFacts.loadFacts(theme, targetSession.match)
  if (!alive || session.value?.match !== targetSession.match) return
  if (pickVictory && targetSession.won) {
    const firstId = targetSession.matrix.flat().find(id => id && (bucket[id]?.length ?? 0) > 0)
    if (firstId) {
      const fact = entityFacts.rotateFact(theme, targetSession.match, firstId)
      if (fact) victoryCuriosity.value = fact.text
    }
  }
}

async function submitPracticeGuess(answer: BoardAnswer) {
  if (!session.value || !board.value) return
  const cellIndex = current.value
  const row = Math.floor(cellIndex / 3)
  const column = cellIndex % 3
  search.value = false
  submitting.value = true
  submitError.value = ''
  sessionConflict.value = false
  feedback.value = ''
  hint.value = false
  practiceError.value = ''
  try {
    const res = await api.guess(theme, session.value.match, { row, column, answer_id: answer.id })
    if (!alive) return
    session.value = res.session
    if (res.correct) {
      cells.value[cellIndex] = answer
      factEntityId.value = answer.id
      assistantMode.value = 'fact'
      if (res.session.finished && res.session.won) {
        draft.clear()
        results.value = res.session.cellResults ?? Array(9).fill(true)
        won.value = true
        phase.value = 'win'
        stopTimer(res.session.durationMs)
        reviewCell.value = cellIndex
        resultOpen.value = true
        void loadSessionFacts(res.session, true)
        return
      }
      if (!football) {
        void entityFacts.loadFacts(theme, res.session.match, answer.id).then(() => {
          if (alive && session.value?.match === res.session.match && factEntityId.value === answer.id) {
            entityFacts.rotateFact(theme, res.session.match, answer.id)
          }
        })
      }
      const next = nextEmptyCell(cellIndex)
      if (next !== null) current.value = next
    } else {
      cells.value[cellIndex] = null
      assistantMode.value = 'error'
      practiceError.value = res.reason === 'repeated'
        ? t('{country} já foi usado nesta cartela.', { country: answerName(answer) })
        : t('{country} não atende: {row} e {col}.', {
            country: answerName(answer),
            row: rows.value[row] || '',
            col: columns.value[column] || '',
          })
      current.value = cellIndex
    }
  } catch (error) {
    if (alive) {
      const status = (error as { statusCode?: number }).statusCode
      if (status === 409) {
        sessionConflict.value = true
        submitError.value = 'Esta partida foi encerrada ou substituída em outra aba. Comece uma nova partida.'
      } else if (status === 429) {
        submitError.value = 'Muitas tentativas em sequência. Aguarde alguns segundos e tente novamente.'
      } else {
        assistantMode.value = 'error'
        practiceError.value = t('Não foi possível verificar esta resposta agora. Tente novamente.')
      }
    }
  } finally {
    if (alive) {
      submitting.value = false
      if (phase.value === 'play') void focusBoardCell(current.value)
    }
  }
}

function onSearchCloseFocus(event: Event) {
  if (!alive || !board.value || phase.value !== 'play') return
  event.preventDefault()
  void nextTick(() => {
    if (alive && board.value && phase.value === 'play' && !exitOpen.value && !resultOpen.value) {
      boardRef.value?.focusCell(current.value)
    }
  })
}

function clearCell(index: number) {
  if (phase.value !== 'play' || submitting.value || session.value?.matrix.flat()[index]) return
  if (!cells.value[index]) return
  cells.value[index] = null
  search.value = false
  feedback.value = 'Resposta removida.'
  void focusBoardCell(index)
}

function confirmCountry(code: string) {
  const country = countries.value.find(p => p.code === code)
  if (country) choose(country)
}

function requestHint() {
  if (phase.value !== 'play' || !board.value) return
  feedback.value = ''
  practiceError.value = ''
  assistantMode.value = 'default'
  hint.value = true
  hintAttempt.value++
}

function onAssistantAction() {
  if (phase.value === 'win' || phase.value === 'loss') {
    const idx = reviewCell.value
    const answer = idx !== null ? cells.value[idx] : null
    if (answer && session.value) {
      entityFacts.rotateFact(theme, session.value.match, answer.id)
    }
    return
  }
  if (assistantMode.value === 'fact' && factEntityId.value && session.value) {
    entityFacts.rotateFact(theme, session.value.match, factEntityId.value)
    return
  }
  requestHint()
}

watch(locale, () => {
  if (!session.value || football) return
  if (phase.value === 'win' || phase.value === 'loss') {
    void loadSessionFacts(session.value, won.value)
  } else if (isPracticeSession.value && factEntityId.value) {
    void entityFacts.loadFacts(theme, session.value.match, factEntityId.value).then(() => {
      if (alive && session.value && factEntityId.value) {
        entityFacts.rotateFact(theme, session.value.match, factEntityId.value)
      }
    })
  }
})

function preloadCatalog() {
  if (football && teams.value.length) return Promise.resolve()
  if (!football && rawCountries.value.length && countryImagesLoaded) return Promise.resolve()
  if (catalogPromise) return catalogPromise
  catalogRequest?.abort()
  const controller = new AbortController()
  catalogRequest = controller
  catalogPromise = (async () => {
    try {
      if (football && !teams.value.length) {
        const { entities } = await api.entities(theme, controller.signal)
        if (controller.signal.aborted) return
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
          imageUrl: entityImages ? entityImages.get(country.id) : country.imageUrl,
        }))
      }
    } finally {
      if (catalogRequest === controller) catalogPromise = undefined
    }
  })()
  return catalogPromise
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
    await preloadCatalog()
    if (controller.signal.aborted) return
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
      void loadSessionFacts(data, data.won)
    } else if (data.modality === 'practice' && !football && used.size > 0) {
      void entityFacts.loadFacts(theme, data.match)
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

async function publishRanking(customName?: string) {
  if (!session.value || !won.value || session.value.modality !== 'daily' || rankingStatus.value === 'publishing' || rankingStatus.value === 'published') return
  const candidate = (customName ?? name.value).trim()
  if (!candidate) {
    rankingNameInput.value = readStoredName()
    rankingStatus.value = 'needs-name'
    return
  }
  name.value = candidate.slice(0, maxNameLength)
  writeStoredName(name.value)
  rankingStatus.value = 'publishing'
  try {
    await api.publishResult(theme, session.value.match, name.value)
    if (alive) rankingStatus.value = 'published'
  } catch {
    if (alive) rankingStatus.value = 'error'
  }
}

function submitRankingName() {
  if (!rankingNameInput.value.trim()) return
  void publishRanking(rankingNameInput.value)
}

async function submit() {
  if (!canSubmit.value || !board.value || !session.value) return
  submitting.value = true
  submitError.value = ''
  sessionConflict.value = false
  const matrix = [0, 1, 2].map(row => cells.value.slice(row * 3, row * 3 + 3).map(p => p!.id))
  request?.abort()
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
  void loadSessionFacts(validation.session, won.value)
  const finish = () => {
    phase.value = won.value ? 'win' : 'loss'
    if (won.value) resultOpen.value = true
    else void focusPostGameAction()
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
  assistantMode.value = 'default'
  factEntityId.value = ''
  practiceError.value = ''
  reviewCell.value = null
  victoryCuriosity.value = ''
  entityFacts.reset()
  submitError.value = ''
  sessionConflict.value = false
  rankingStatus.value = 'idle'
  phase.value = 'play'
  board.value = null
  session.value = undefined
  void loadBoard(true)
}

function onGlobalKeydown(event: KeyboardEvent) {
  if (hasActiveDialog.value || phase.value !== 'play' || !board.value || submitting.value) return
  if (document.querySelector('[role="dialog"][data-state="open"],[role="alertdialog"][data-state="open"]')) return
  const target = event.target as HTMLElement | null
  if (target && (target.matches('input,textarea,select') || target.isContentEditable)) return

  if ((event.ctrlKey || event.metaKey) && event.key === 'Enter' && canSubmit.value) {
    event.preventDefault()
    void submit()
    return
  }
  if (!event.ctrlKey && !event.metaKey && !event.altKey && (event.key === 'h' || event.key === 'H')) {
    event.preventDefault()
    requestHint()
  }
}

onMounted(() => {
  void preloadCatalog().catch(() => {})
  void loadBoard()
  window.addEventListener('keydown', onGlobalKeydown)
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
  catalogRequest?.abort()
  window.removeEventListener('keydown', onGlobalKeydown)
  if ('speechSynthesis' in window) window.speechSynthesis.cancel()
  reveal?.kill()
  motion?.revert()
})
</script>

<template>
  <main ref="root" class="game relative isolate grid min-h-svh content-center px-[clamp(12px,3.5vw,56px)] py-[clamp(76px,9vh,100px)] text-[clamp(1.08rem,1.75vw,1.65rem)] leading-[1.15] text-[#f7f7fb] max-[600px]:content-start max-[600px]:pt-[max(10px,env(safe-area-inset-top))] max-[600px]:pr-[max(6px,env(safe-area-inset-right))] max-[600px]:pb-[max(12px,env(safe-area-inset-bottom))] max-[600px]:pl-[max(6px,env(safe-area-inset-left))] short-game:pt-[clamp(60px,9svh,72px)] short-game:pb-3 short-game:text-[clamp(18px,1.6vw,23px)]">
    <div class="pointer-events-none fixed inset-0 -z-10 overflow-hidden bg-[#03040a] max-[600px]:bg-[radial-gradient(#40445d_1px,transparent_1px),radial-gradient(#25293f_1px,transparent_1px),linear-gradient(112deg,#080a12,#10121e_48%,#17192c)] max-[600px]:[background-size:143px_131px,193px_173px,100%_100%]" aria-hidden="true">
      <div ref="stars" class="pointer-events-none fixed -inset-3 bg-[url(/images/game-starfield.webp)] bg-cover bg-center max-[600px]:hidden" />
      <div class="pointer-events-none fixed bottom-0 left-[-4%] aspect-[752/444] w-[48%] bg-[url(/images/globo-tile.webp)] bg-contain bg-left-bottom bg-no-repeat [image-rendering:pixelated] max-[600px]:hidden" />
    </div>
    <section class="panel mx-auto w-full max-w-[min(1180px,100%)] min-w-0 rounded-xl border-2 border-[var(--color-border-panel)] bg-[var(--color-surface)] p-[clamp(20px,3vw,42px)] max-[600px]:px-2.5 max-[600px]:py-3 max-[480px]:px-2 max-[480px]:pt-2.5 max-[480px]:pb-0 short-game:p-[clamp(16px,2.4svh,26px)]" :aria-label="t('Cartela do GeoBingo')">
      <header class="flex flex-wrap items-center gap-[clamp(12px,2vw,28px)] border-b-2 border-[var(--color-border-subtle)] pb-4 max-[600px]:gap-x-2 max-[600px]:gap-y-1.5 max-[600px]:pb-2.5 short-game:gap-2.5 short-game:pb-2.5">
        <GameAction class="back shrink-0 min-[601px]:absolute min-[601px]:top-[max(12px,env(safe-area-inset-top))] min-[601px]:left-[max(16px,env(safe-area-inset-left))] max-[600px]:min-h-10 max-[600px]:px-2.5 max-[600px]:py-1 max-[600px]:text-[18px]" @click="requestExit">‹ {{ t('Voltar') }}</GameAction>
        <img src="/images/group-6.svg" alt="" class="w-[clamp(140px,17vw,230px)] max-[600px]:hidden short-game:w-[clamp(135px,15vw,200px)]">
        <h1 class="text-[clamp(1.45rem,2.4vw,2.2rem)] leading-none font-normal max-[600px]:text-[24px]">
          {{ t(session?.modality === 'practice' ? 'Treino' : requestedDate ? 'Cartela' : 'Cartela do dia') }}
          <small v-if="requestedDate && displayDate" class="text-[.7em] text-[var(--color-ink-muted)]"> · {{ displayDate }}</small>
        </h1>
        <div class="ml-auto flex min-w-0 flex-wrap items-center gap-x-2.5 gap-y-1 text-[clamp(18px,1.5vw,22px)] text-[var(--color-accent)] tabular-nums max-[600px]:ml-0 max-[600px]:w-full max-[600px]:text-[18px]">
          <span class="max-[480px]:max-w-[140px] max-[480px]:truncate [overflow-wrap:anywhere]">{{ name || t('Jogador') }}</span>
          <span v-if="football" class="text-[var(--color-ink-muted)]">· {{ t(themeLabels[theme]) }}</span>
          <span class="text-[var(--color-ink-subtle)]" aria-hidden="true">·</span>
          <span data-live-ignore class="text-white">{{ time }}</span>
          <span v-if="board && phase === 'play'" class="rounded bg-[var(--color-surface-elevated)] px-2 py-0.5 text-[0.88em] text-[var(--color-accent-soft)]" :aria-label="t(isPracticeSession ? '{count} de 9 corretas' : '{count} de 9 casas preenchidas', { count: isPracticeSession ? practiceCorrectCount : count })">{{ isPracticeSession ? practiceCorrectCount : count }}/9</span>
        </div>
      </header>
      <p v-if="loading" role="status" class="board-notice mt-6 grid justify-items-start gap-4 leading-[1.4]">{{ t('Carregando cartela…') }}</p>
      <div v-else-if="loadError" class="board-notice mt-6 grid justify-items-start gap-4 leading-[1.4]">
        <p role="alert">{{ t(loadError) }}</p>
        <GameAction class="action" @click="loadBoard(resumeUnavailable)">
          {{ t(resumeUnavailable ? 'Começar nova partida' : 'Tentar novamente') }}
        </GameAction>
      </div>
      <div v-else-if="board" class="mt-6 min-w-0 max-[480px]:mt-4 short-game:mt-3">
        <GameBoard
          ref="boardRef"
          :rows="rows"
          :columns="columns"
          :row-keys="rowKeys"
          :column-keys="columnKeys"
          :cells="cells"
          :current="current"
          :results="boardResults"
          :phase="phase"
          :submitting="submitting"
          :locked-matrix="session?.matrix"
          :reviewable="boardReviewable"
          :choose-answer="chooseAnswer"
          :answer-name="answerName"
          @select="openCell"
          @move="moveCell"
          @clear="clearCell"
        />
        <GameAssistant
          :show-content="assistantState.showContent"
          :label="assistantState.label"
          :tone="assistantState.tone"
          :message="assistantState.message"
          :show-action="assistantState.showAction"
          :action-label="assistantState.actionLabel"
          :can-request-action="assistantState.canRequestAction"
          :shortcut="assistantState.shortcut"
          @action="onAssistantAction"
        />
        <div v-if="submitError" class="post-game mt-4 grid gap-3">
          <p role="alert" class="font-[var(--font-body)] text-[15px] text-[var(--color-danger-ink)]">{{ t(submitError) }}</p>
          <div v-if="sessionConflict" class="post-game-actions flex flex-wrap gap-2.5">
            <GameAction variant="board-primary" class="action play-again" @click="retry">{{ t('Começar nova partida') }}</GameAction>
          </div>
        </div>
        <div v-if="phase === 'win' || phase === 'loss'" class="post-game mt-4 grid gap-3 rounded-lg border border-[var(--color-border-subtle)] bg-[var(--color-surface-elevated)] p-4">
          <p v-if="results" role="status" class="text-[clamp(20px,1.8vw,25px)]">{{ t('{count} de 9 respostas corretas.', { count: correctCount }) }}</p>
          <form v-if="rankingStatus === 'needs-name'" class="flex flex-wrap items-center gap-2" @submit.prevent="submitRankingName">
            <label for="ranking-player-name" class="sr-only">{{ t('Nome ou apelido') }}</label>
            <input
              id="ranking-player-name"
              v-model="rankingNameInput"
              :maxlength="maxNameLength"
              required
              :placeholder="t('Seu nome ou apelido')"
              class="min-h-11 min-w-[180px] flex-1 rounded-md border-2 border-[var(--color-accent)] bg-[var(--color-surface-input)] px-3 py-1.5 text-[22px] text-white placeholder:text-[#9599af] focus:outline-none focus-visible:outline-[3px] focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)]"
            >
            <GameAction variant="board-primary" type="submit" :disabled="!rankingNameInput.trim()">{{ t('Publicar no ranking') }}</GameAction>
          </form>
          <p v-else-if="rankingStatus === 'publishing'" role="status" class="font-[var(--font-body)] text-[15px] text-[var(--color-ink-muted)]">{{ t('Publicando resultado no ranking…') }}</p>
          <p v-else-if="rankingStatus === 'published'" role="status" class="font-[var(--font-body)] text-[15px] text-[var(--color-success-ink)]">{{ t('Resultado publicado no ranking.') }}</p>
          <p v-else-if="rankingStatus === 'error'" role="alert" class="font-[var(--font-body)] text-[15px] text-[var(--color-danger-ink)]">{{ t('Não foi possível publicar o resultado no ranking.') }}</p>
          <div class="post-game-actions flex flex-wrap gap-2.5">
            <GameAction ref="playAgainRef" variant="board-primary" class="action play-again" @click="retry">{{ t('Jogar novamente') }}</GameAction>
            <GameAction v-if="rankingStatus === 'error'" class="action" @click="publishRanking()">{{ t('Publicar no ranking') }}</GameAction>
            <GameAction v-if="won && session?.modality === 'daily'" class="action" to="/ranking">{{ t('Ver ranking') }}</GameAction>
            <GameAction class="action" to="/">{{ t('Voltar ao menu') }}</GameAction>
          </div>
        </div>
        <p v-if="historyStorageError" role="status" class="mt-2 font-[var(--font-body)] text-[14px] text-[var(--color-ink-subtle)]">{{ t('Não foi possível salvar esta partida no histórico do navegador.') }}</p>
      </div>
      <footer class="game-actions mt-5 flex flex-wrap items-center justify-between gap-3 border-t border-[var(--color-border-subtle)] pt-4 max-[480px]:sticky max-[480px]:bottom-0 max-[480px]:z-10 max-[480px]:-mx-2 max-[480px]:mt-4 max-[480px]:flex-nowrap max-[480px]:gap-2 max-[480px]:rounded-b-[10px] max-[480px]:bg-[rgb(22_23_42/0.96)] max-[480px]:px-2 max-[480px]:pt-2.5 max-[480px]:pb-[max(10px,env(safe-area-inset-bottom))] max-[480px]:backdrop-blur-sm short-game:mt-2.5 short-game:pt-2.5">
        <ReportProblem subtle class="text-[18px] max-[480px]:shrink-0 max-[480px]:px-2 max-[480px]:text-[15px] max-[480px]:tracking-normal" />
        <p v-if="board && isPracticeSession && phase === 'play'" role="status" class="text-[18px] text-[var(--color-accent-soft)] tabular-nums">
          {{ t('{count} de 9 corretas', { count: practiceCorrectCount }) }}
        </p>
        <GameAction
          v-else-if="board"
          class="action submit-board max-w-full text-center [overflow-wrap:anywhere] max-[480px]:flex-1"
          :variant="canSubmit ? 'board-primary' : 'board'"
          :class="{ ready: canSubmit }"
          :disabled="!canSubmit"
          :aria-busy="submitting || phase === 'reveal'"
          :aria-keyshortcuts="'Control+Enter Meta+Enter'"
          @click="submit"
        >
          {{ t(submitting || phase === 'reveal' ? 'Conferindo…' : 'Enviar cartela') }}
          <span v-if="!submitting && phase === 'play' && count < 9" class="ml-1.5 opacity-75 tabular-nums">({{ count }}/9)</span>
        </GameAction>
      </footer>
    </section>
    <GameIntro v-model:open="intro" :cancellable="false" :football="football" :session="isPracticeRoute" @start="begin" />
    <CountrySearch
      v-model:open="search"
      :countries="countries"
      :football="football"
      :used-codes="usedCodes"
      :row-clue="rows[currentRow]"
      :column-clue="columns[currentCol]"
      :has-current-answer="Boolean(cells[current])"
      :on-close-focus="onSearchCloseFocus"
      @select="confirmCountry"
      @clear="clearCell(current)"
    />
    <ExitGame v-model:open="exitOpen" @leave="leaveGame" />
    <WinOrLose
      v-model:open="resultOpen"
      :titulo="t('Bingo!')"
      :texto="t('{name}, você completou a cartela em {time}.', { name: name || t('Jogador'), time })"
      imagem="/images/globo.gif"
      :alt="t('Globo terrestre em pixel art')"
      :primario="t('Jogar novamente')"
      :secundario="t('Voltar ao menu')"
      :ranking-to="won && session?.modality === 'daily' ? '/ranking' : undefined"
      :curiosidade="victoryCuriosity"
      @primario="retry"
      @secundario="navigateTo('/')"
    />
  </main>
</template>
