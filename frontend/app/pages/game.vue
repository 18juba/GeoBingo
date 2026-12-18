<script setup lang="ts">
import { gsap } from 'gsap'
import { buildShareText, categoryHintKey, reasoningHint, resolveChallengeDuel } from '~/utils/game-rules'
import { countryAliases } from '~/utils/countries'
import { durationLabel, translateCategoryLabel } from '~/utils/game-display'
import type GameBoardComponent from '~/components/GameBoard.vue'
import type { BoardAnswer } from '~/components/GameBoard.vue'
import { isChallengeCode } from '#shared/game-contract'
import type { ChallengeBoard, GameBoard, GameResult, GameSession, SessionReview } from '#shared/game-contract'
import { isGameDifficulty, isGameTheme, themeLabels } from '#shared/game-themes'
import type { GameTheme } from '#shared/game-themes'

definePageMeta({
  key: route => {
    const code = String(route.query.d || route.query.c || route.query.challenge || '').trim().toUpperCase()
    if (code) return `${route.path}|d|${code}`
    return [
      route.path,
      String(route.query.theme || 'geography'),
      String(route.query.modality || 'daily'),
      String(route.query.difficulty || 'any'),
      String(route.query.date || ''),
    ].join('|')
  },
})

const { t, locale, countryName, formatDay } = useI18n()
const { read: readStoredName, write: writeStoredName, maxLength: maxNameLength } = usePlayerName()
const api = useGameApi()
const audio = useGameAudio()
const passport = usePassport()
const route = useRoute()
const theme = ref<GameTheme>(isGameTheme(route.query.theme) ? route.query.theme : 'geography')
const football = computed(() => theme.value !== 'geography')
const chooseAnswer = computed(() => football.value ? 'Escolher clube' : 'Escolher país')
const shouldResume = route.query.session === 'resume'
const difficulty = isGameDifficulty(route.query.difficulty) ? route.query.difficulty : 'any'
const requestedDate = typeof route.query.date === 'string' ? route.query.date : undefined
const rawChallengeQuery = route.query.d ?? route.query.c ?? route.query.challenge
const rawChallenge = typeof rawChallengeQuery === 'string' ? rawChallengeQuery.trim().toUpperCase() : ''
const requestedChallenge = isChallengeCode(rawChallenge) ? rawChallenge : ''
const isChallengeRoute = Boolean(requestedChallenge)
const isPracticeRoute = route.query.modality === 'practice' && !requestedDate && !isChallengeRoute

const session = shallowRef<GameSession>()
const board = shallowRef<GameBoard | null>(null)
const challengeRoom = shallowRef<ChallengeBoard | null>(null)
const challengeActionPending = ref(false)
const challengeActionError = ref('')
const loading = ref(shouldResume || isChallengeRoute)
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
const intro = ref(!shouldResume && !isChallengeRoute)
const name = ref('')
const rankingNameInput = ref('')
const exitOpen = ref(false)
const allowLeave = ref(false)
const leaveTarget = ref('/')

let alive = true
let request: AbortController | undefined
let challengeRequest: AbortController | undefined
let challengePollTimer: ReturnType<typeof setInterval> | undefined
let challengePollInFlight = false
let catalogRequest: AbortController | undefined
let catalogPromise: Promise<void> | undefined
useSeoMeta({ title: () => 'GeoBingo · ' + t('Cartela') })

type RawCountry = { id: string; code: string; name: string; flag: boolean; continent: string; capital: string; imageUrl?: string }
const rawCountries = shallowRef<RawCountry[]>([])
let countryImagesLoaded = false
const teams = shallowRef<BoardAnswer[]>([])
let loadedTeamsTheme: GameTheme | null = null
const answerName = (answer: BoardAnswer) => football.value ? answer.name : countryName(answer.code, answer.name)
const rows = computed(() => board.value?.rows.map(category => translateCategoryLabel(category, t)) || [])
const columns = computed(() => board.value?.columns.map(category => translateCategoryLabel(category, t)) || [])
const rowKeys = computed(() => board.value?.rows.map(category => category.slug) || [])
const columnKeys = computed(() => board.value?.columns.map(category => category.slug) || [])
const countries = computed(() => {
  const list = football.value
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
const sessionReview = shallowRef<SessionReview | null>(null)
const showExamples = ref<Record<number, boolean>>({})
const newlyUnlockedCount = ref(0)
const copiedShare = ref(false)
const copiedChallenge = ref(false)
let copyShareTimer: ReturnType<typeof setTimeout> | undefined
let copyChallengeTimer: ReturnType<typeof setTimeout> | undefined
const entityFacts = useEntityFacts()

const isPracticeSession = computed(() => session.value?.modality === 'practice')
const showChallengeLobby = computed(() =>
  isChallengeRoute
  && !board.value
  && Boolean(challengeRoom.value)
  && (challengeRoom.value!.status === 'waiting' || !challengeRoom.value!.joined),
)
const challengeShareUrl = computed(() => {
  const code = session.value?.challengeCode || challengeRoom.value?.code || requestedChallenge
  if (!code) return ''
  const path = `/game?d=${encodeURIComponent(code)}`
  return import.meta.client ? `${window.location.origin}${path}` : path
})
const challengeDuel = computed(() => resolveChallengeDuel(challengeRoom.value?.participants || []))
const challengeScoreboard = computed(() => {
  const { self, opponent } = challengeDuel.value
  const players = [self, opponent].filter((p): p is NonNullable<typeof p> => Boolean(p))
  return [...players].sort((a, b) => {
    if (a.finished !== b.finished) return a.finished ? -1 : 1
    if (a.finished && b.finished) {
      const scoreDiff = (b.correctCount ?? 0) - (a.correctCount ?? 0)
      if (scoreDiff !== 0) return scoreDiff
      return (a.durationMs ?? Number.MAX_SAFE_INTEGER) - (b.durationMs ?? Number.MAX_SAFE_INTEGER)
    }
    return a.id - b.id
  })
})
const practiceCorrectCount = computed(() => session.value?.matrix.flat().filter(Boolean).length || 0)
const boardResults = computed<(boolean | null)[] | null>(() => {
  if (results.value) return results.value
  if (isPracticeSession.value && session.value && phase.value === 'play') {
    const flat = session.value.matrix.flat()
    return flat.some(Boolean) ? flat.map(id => (id ? true : null)) : null
  }
  return null
})
const boardReviewable = computed(() => phase.value === 'win' || phase.value === 'loss' || (isPracticeSession.value && !football.value))

const currentRow = computed(() => Math.floor(current.value / 3))
const currentCol = computed(() => current.value % 3)
const correctCount = computed(() => results.value?.filter(Boolean).length || 0)
const canSubmit = computed(() => Boolean(board.value) && !isPracticeSession.value && count.value === 9 && phase.value === 'play' && !intro.value && !submitting.value)

function playHintMessage(): string {
  const step = ((hintAttempt.value % 3) + 3) % 3
  const cycle = Math.floor(Math.max(0, hintAttempt.value) / 3)
  if (step === 0) {
    const rowSlug = rowKeys.value[currentRow.value] || ''
    const conceptual = categoryHintKey(rowSlug, cycle)
    if (conceptual) return t('Dica sobre a linha: {hint}', { hint: t(conceptual) })
  } else if (step === 1) {
    const colSlug = columnKeys.value[currentCol.value] || ''
    const conceptual = categoryHintKey(colSlug, cycle)
    if (conceptual) return t('Dica sobre a coluna: {hint}', { hint: t(conceptual) })
  }
  const [key, clue] = reasoningHint(current.value, hintAttempt.value, rows.value, columns.value)
  return t(key!, { clue: clue! })
}

function exampleLabelsForCell(idx: number): string[] {
  const ids = sessionReview.value?.examples?.[idx] || []
  if (!ids.length) return []
  const byId = new Map(countries.value.map(item => [item.id, item]))
  return ids.map(id => {
    const found = byId.get(id)
    return found ? answerName(found) : id
  })
}

const averageRarity = computed<number | null>(() => {
  const list = sessionReview.value?.rarity?.filter((item): item is NonNullable<typeof item> => Boolean(item)) || []
  if (list.length === 0) return null
  return Math.round(list.reduce((sum, item) => sum + item.percentage, 0) / list.length)
})

const shareText = computed(() => {
  if ((phase.value !== 'win' && phase.value !== 'loss') || !results.value) return ''
  const modality = session.value?.modality
  const activeCode = session.value?.challengeCode || requestedChallenge
  const subtitle = modality === 'challenge' && activeCode
    ? `${t('Desafio')} #${activeCode}`
    : modality === 'practice'
      ? t('Treino')
      : (board.value?.date || requestedDate || '')
  const origin = import.meta.client ? window.location.origin : ''
  const url = origin
    ? (modality === 'challenge' && activeCode
        ? `${origin}/game?d=${encodeURIComponent(activeCode)}`
        : origin)
    : ''
  return buildShareText({
    title: football.value ? `GeoBingo · ${t(themeLabels[theme.value])}` : 'GeoBingo',
    subtitle,
    cells: results.value,
    timeText: time.value,
    scoreText: `${correctCount.value}/9`,
    rarityAvg: modality === 'daily' ? averageRarity.value : null,
    rarityLabel: t('Raridade média'),
    url,
  })
})

const passportVictoryNote = computed(() => {
  if (football.value || newlyUnlockedCount.value <= 0) return ''
  return t(
    newlyUnlockedCount.value === 1
      ? '+1 país novo carimbado no seu Passaporte.'
      : '+{count} países novos carimbados no seu Passaporte.',
    { count: newlyUnlockedCount.value },
  )
})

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
        const examples = exampleLabelsForCell(idx)
        const revealed = Boolean(showExamples.value[idx])
        const baseReason = t('{country} não atende: {row} e {col}.', {
          country: answerName(answer),
          row: rows.value[Math.floor(idx / 3)] || '',
          col: columns.value[idx % 3] || '',
        })
        return {
          showContent: true,
          label: '',
          tone: 'error' as const,
          message: revealed && examples.length > 0
            ? `${baseReason} ${t('Exemplos válidos: {examples}.', { examples: examples.join(', ') })}`
            : baseReason,
          showAction: examples.length > 0 && !revealed,
          actionLabel: t('Ver respostas possíveis'),
          canRequestAction: examples.length > 0 && !revealed,
          shortcut: '',
        }
      }
    }
    if (!football.value) {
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
    if (!won.value) {
      return {
        showContent: true,
        label: '',
        tone: 'default' as const,
        message: t('Clique em uma casa vermelha para ver o motivo e exemplos válidos.'),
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
      const verifiedCorrect = isPracticeSession.value && Boolean(session.value?.matrix.flat().includes(factEntityId.value))
      return {
        showContent: true,
        label: answer ? `${t('Você sabia?')} · ${answerName(answer)}` : t('Você sabia?'),
        tone: verifiedCorrect ? ('fact' as const) : ('default' as const),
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
  const nextCode = String(to.query.d || to.query.c || to.query.challenge || '').trim().toUpperCase()
  const currCode = String(route.query.d || route.query.c || route.query.challenge || '').trim().toUpperCase()
  const changed = nextCode !== currCode
    || (!currCode && (
      to.query.date !== route.query.date
      || String(to.query.theme || 'geography') !== String(route.query.theme || 'geography')
      || String(to.query.modality || 'daily') !== String(route.query.modality || 'daily')
      || String(to.query.difficulty || 'any') !== String(route.query.difficulty || 'any')
    ))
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
  if (football.value || !session.value) return
  const match = session.value.match
  if (entityFacts.factsFor(match, entityId).length === 0) {
    await entityFacts.loadFacts(theme.value, match, entityId)
  }
  if (!alive || session.value?.match !== match) return
  if (rotate) entityFacts.rotateFact(theme.value, match, entityId)
  else entityFacts.ensureFact(theme.value, match, entityId)
}

function openCell(index: number) {
  if (intro.value || submitting.value || !board.value || phase.value === 'reveal') return
  current.value = index
  if (phase.value === 'win' || phase.value === 'loss') {
    const sameCell = reviewCell.value === index
    reviewCell.value = index
    const answer = cells.value[index]
    if (results.value?.[index] === true && answer && !football.value) {
      void showCellFact(answer.id, sameCell)
    }
    return
  }
  const lockedId = session.value?.matrix.flat()[index]
  if (lockedId) {
    if (isPracticeSession.value && !football.value) {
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
  audio.play('select')
  const wasEmpty = !cells.value[current.value]
  cells.value[current.value] = answer
  search.value = false
  feedback.value = 'Resposta registrada.'
  if (!football.value && session.value) {
    const match = session.value.match
    factEntityId.value = answer.id
    assistantMode.value = 'fact'
    void entityFacts.loadCatalogFacts(theme.value, match, answer.id).then(bucket => {
      if (alive && session.value?.match === match && phase.value === 'play' && !isPracticeSession.value && assistantMode.value === 'fact' && factEntityId.value === answer.id) {
        if ((bucket[answer.id]?.length ?? 0) > 0) {
          entityFacts.rotateFact(theme.value, match, answer.id)
        } else {
          assistantMode.value = 'default'
        }
      }
    })
  } else {
    assistantMode.value = 'default'
  }
  if (wasEmpty) {
    const next = nextEmptyCell(current.value)
    if (next !== null) current.value = next
  }
  void focusBoardCell(current.value)
}

async function loadSessionReview(targetSession: GameSession) {
  if (!targetSession.finished) return
  try {
    const reviewData = await api.review(theme.value, targetSession.match)
    if (alive && session.value?.match === targetSession.match) {
      sessionReview.value = reviewData
    }
  } catch {
    // Non-blocking enhancement: board still works without review payload.
  }
}

async function copyShareResult() {
  if (!shareText.value) return
  try {
    await navigator.clipboard.writeText(shareText.value)
    copiedShare.value = true
    clearTimeout(copyShareTimer)
    copyShareTimer = setTimeout(() => { copiedShare.value = false }, 2400)
  } catch {
    if (navigator.share) {
      void navigator.share({ text: shareText.value }).catch(() => {})
    }
  }
}

async function copyChallengeLink() {
  const link = challengeShareUrl.value
  if (!link || !import.meta.client) return
  try {
    await navigator.clipboard.writeText(link)
    copiedChallenge.value = true
    clearTimeout(copyChallengeTimer)
    copyChallengeTimer = setTimeout(() => { copiedChallenge.value = false }, 2400)
  } catch {
    if (navigator.share) {
      void navigator.share({ url: link }).catch(() => {})
    }
  }
}

async function loadSessionFacts(targetSession: GameSession, pickVictory = false) {
  if (football.value) return
  const bucket = await entityFacts.loadFacts(theme.value, targetSession.match)
  if (!alive || session.value?.match !== targetSession.match) return
  if (pickVictory && targetSession.won) {
    const firstId = targetSession.matrix.flat().find(id => id && (bucket[id]?.length ?? 0) > 0)
    if (firstId) {
      const fact = entityFacts.rotateFact(theme.value, targetSession.match, firstId)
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
    const res = await api.guess(theme.value, session.value.match, { row, column, answer_id: answer.id })
    if (!alive) return
    session.value = res.session
    if (res.correct) {
      cells.value[cellIndex] = answer
      factEntityId.value = answer.id
      assistantMode.value = 'fact'
      if (!football.value) {
        const unlocked = passport.recordDiscovery([answer.id])
        newlyUnlockedCount.value += unlocked.length
      }
      if (res.session.finished && res.session.won) {
        audio.play('win')
        draft.clear()
        results.value = res.session.cellResults ?? Array(9).fill(true)
        won.value = true
        phase.value = 'win'
        stopTimer(res.session.durationMs)
        reviewCell.value = cellIndex
        resultOpen.value = true
        void loadSessionFacts(res.session, true)
        void loadSessionReview(res.session)
        return
      }
      audio.play('correct')
      if (!football.value) {
        void entityFacts.loadFacts(theme.value, res.session.match, answer.id).then(() => {
          if (alive && session.value?.match === res.session.match && factEntityId.value === answer.id) {
            entityFacts.rotateFact(theme.value, res.session.match, answer.id)
          }
        })
      }
      const next = nextEmptyCell(cellIndex)
      if (next !== null) current.value = next
    } else {
      audio.play('wrong')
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
  const removed = cells.value[index]
  if (!removed) return
  cells.value[index] = null
  search.value = false
  if (factEntityId.value === removed.id) {
    factEntityId.value = ''
    assistantMode.value = 'default'
  }
  feedback.value = 'Resposta removida.'
  void focusBoardCell(index)
}

function confirmCountry(code: string) {
  const country = countries.value.find(p => p.code === code)
  if (country) choose(country)
}

function requestHint() {
  if (phase.value !== 'play' || !board.value) return
  audio.play('hint')
  feedback.value = ''
  practiceError.value = ''
  assistantMode.value = 'default'
  hint.value = true
  hintAttempt.value++
}

function onAssistantAction() {
  if (phase.value === 'win' || phase.value === 'loss') {
    const idx = reviewCell.value
    if (idx !== null && results.value?.[idx] === false) {
      showExamples.value = { ...showExamples.value, [idx]: true }
      audio.play('hint')
      return
    }
    const answer = idx !== null ? cells.value[idx] : null
    if (answer && session.value) {
      entityFacts.rotateFact(theme.value, session.value.match, answer.id)
      audio.play('fact')
    }
    return
  }
  if (assistantMode.value === 'fact' && factEntityId.value && session.value) {
    entityFacts.rotateFact(theme.value, session.value.match, factEntityId.value)
    audio.play('fact')
    return
  }
  requestHint()
}

watch(locale, () => {
  if (!session.value || football.value) return
  if (phase.value === 'win' || phase.value === 'loss') {
    void loadSessionFacts(session.value, won.value)
  } else if (isPracticeSession.value && factEntityId.value) {
    void entityFacts.loadFacts(theme.value, session.value.match, factEntityId.value).then(() => {
      if (alive && session.value && factEntityId.value) {
        entityFacts.rotateFact(theme.value, session.value.match, factEntityId.value)
      }
    })
  } else if (assistantMode.value === 'fact' && factEntityId.value) {
    const match = session.value.match
    const entityId = factEntityId.value
    void entityFacts.loadCatalogFacts(theme.value, match, entityId).then(bucket => {
      if (alive && session.value?.match === match && phase.value === 'play' && assistantMode.value === 'fact' && factEntityId.value === entityId) {
        if ((bucket[entityId]?.length ?? 0) > 0) {
          entityFacts.rotateFact(theme.value, match, entityId)
        } else {
          assistantMode.value = 'default'
        }
      }
    })
  }
})

function preloadCatalog() {
  const activeTheme = theme.value
  const isFootball = activeTheme !== 'geography'
  if (isFootball && teams.value.length && loadedTeamsTheme === activeTheme) return Promise.resolve()
  if (!isFootball && rawCountries.value.length && countryImagesLoaded) return Promise.resolve()
  if (catalogPromise) return catalogPromise
  catalogRequest?.abort()
  const controller = new AbortController()
  catalogRequest = controller
  catalogPromise = (async () => {
    try {
      if (isFootball && (!teams.value.length || loadedTeamsTheme !== activeTheme)) {
        const { entities } = await api.entities(activeTheme, controller.signal)
        if (controller.signal.aborted) return
        teams.value = entities.map(entity => ({ ...entity, code: entity.id, flag: false, continent: '' }))
        loadedTeamsTheme = activeTheme
      } else if (!isFootball && (!rawCountries.value.length || !countryImagesLoaded)) {
        const [mod, entitiesResult] = await Promise.all([
          rawCountries.value.length ? Promise.resolve(null) : import('~/utils/board-countries.json'),
          api.entities(activeTheme, controller.signal)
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

function stopChallengePolling() {
  if (challengePollTimer) {
    clearInterval(challengePollTimer)
    challengePollTimer = undefined
  }
}

function syncFromChallenge(room: ChallengeBoard) {
  if (room.theme !== theme.value) {
    theme.value = room.theme
  }
  const self = room.participants.find(p => p.isSelf)
  if (self?.playerName) {
    name.value = self.playerName
  } else if (!name.value) {
    name.value = readStoredName()
  }
}

async function pollChallengeTick(mode: 'lobby' | 'scoreboard') {
  if (!alive || !requestedChallenge || challengePollInFlight) return
  if (typeof document !== 'undefined' && document.hidden) return
  challengePollInFlight = true
  try {
    const updated = await api.challenge(requestedChallenge)
    if (!alive) return
    challengeRoom.value = updated
    syncFromChallenge(updated)
    if (mode === 'lobby') {
      if (updated.status === 'started') {
        stopChallengePolling()
        if (updated.joined && !board.value && !loading.value) {
          void loadBoard(true)
        }
      }
    } else if (updated.participants.length >= 2 && updated.participants.every(p => p.finished)) {
      stopChallengePolling()
    }
  } catch {
    // Transient network error: keep polling on next interval.
  } finally {
    challengePollInFlight = false
  }
}

function startChallengePolling(mode: 'lobby' | 'scoreboard') {
  stopChallengePolling()
  if (!requestedChallenge) return
  const intervalMs = mode === 'lobby' ? 1500 : 3000
  challengePollTimer = setInterval(() => {
    void pollChallengeTick(mode)
  }, intervalMs)
}

function onChallengeVisibilityChange() {
  if (typeof document === 'undefined' || document.hidden || !isChallengeRoute || !challengeRoom.value) return
  if (showChallengeLobby.value && challengeRoom.value.status === 'waiting') {
    void pollChallengeTick('lobby')
  } else if ((phase.value === 'win' || phase.value === 'loss') && challengeRoom.value.participants.some(p => !p.finished)) {
    void pollChallengeTick('scoreboard')
  }
}

async function initChallengeRoute() {
  if (!requestedChallenge) return
  stopChallengePolling()
  loading.value = true
  loadError.value = ''
  resumeUnavailable.value = false
  challengeActionError.value = ''
  challengeRequest?.abort()
  const controller = new AbortController()
  challengeRequest = controller
  try {
    const room = await api.challenge(requestedChallenge, controller.signal)
    if (!alive || controller.signal.aborted) return
    challengeRoom.value = room
    syncFromChallenge(room)
    void preloadCatalog().catch(() => {})
    if (room.status === 'waiting') {
      loading.value = false
      startChallengePolling('lobby')
      return
    }
    if (shouldResume) {
      loading.value = false
      await loadBoard(false)
      return
    }
    if (room.joined) {
      loading.value = false
      await loadBoard(true)
      return
    }
    loading.value = false
  } catch (error) {
    if (!controller.signal.aborted) {
      const status = (error as { statusCode?: number }).statusCode
      loadError.value = status === 404
        ? 'Desafio não encontrado ou expirado.'
        : 'Não foi possível carregar a sala. Tente novamente.'
      loading.value = false
    }
  }
}

async function handleJoinChallenge(playerName: string) {
  if (!requestedChallenge || challengeActionPending.value) return
  challengeActionPending.value = true
  challengeActionError.value = ''
  try {
    writeStoredName(playerName)
    name.value = playerName
    const updated = await api.joinChallenge(requestedChallenge, playerName)
    if (!alive) return
    challengeRoom.value = updated
    syncFromChallenge(updated)
    if (updated.status === 'started') {
      stopChallengePolling()
      void loadBoard(true)
    } else {
      startChallengePolling('lobby')
    }
  } catch (error) {
    if (alive) {
      const status = (error as { statusCode?: number }).statusCode
      challengeActionError.value = status === 409
        ? 'Este desafio já tem dois jogadores.'
        : status === 400
          ? 'Informe um nome válido.'
          : 'Não foi possível entrar no desafio agora.'
    }
  } finally {
    if (alive) challengeActionPending.value = false
  }
}

async function handleStartChallenge() {
  if (!requestedChallenge || challengeActionPending.value) return
  challengeActionPending.value = true
  challengeActionError.value = ''
  try {
    const updated = await api.startChallenge(requestedChallenge)
    if (!alive) return
    challengeRoom.value = updated
    syncFromChallenge(updated)
    if (updated.status === 'started') {
      stopChallengePolling()
      void loadBoard(true)
    }
  } catch (error) {
    if (alive) {
      const status = (error as { statusCode?: number }).statusCode
      challengeActionError.value = status === 409
        ? 'Aguarde outro jogador entrar na sala para iniciar.'
        : 'Não foi possível iniciar o desafio agora.'
    }
  } finally {
    if (alive) challengeActionPending.value = false
  }
}

async function refreshChallengeScoreboard() {
  if (!requestedChallenge) return
  try {
    const updated = await api.challenge(requestedChallenge)
    if (!alive) return
    challengeRoom.value = updated
    syncFromChallenge(updated)
    if (updated.participants.length < 2 || updated.participants.some(p => !p.finished)) {
      startChallengePolling('scoreboard')
    } else {
      stopChallengePolling()
    }
  } catch {
    // Non-blocking enhancement.
  }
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
      ? await api.session(theme.value, controller.signal)
      : await api.startSession(
          theme.value,
          isChallengeRoute
            ? { modality: 'challenge', challenge_code: requestedChallenge }
            : isPracticeRoute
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
    if (requestedChallenge && (data.modality !== 'challenge' || data.challengeCode !== requestedChallenge)) {
      const mismatch = new Error('Different challenge') as Error & { resumeMismatch?: boolean }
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
      void loadSessionReview(data)
      if (data.modality === 'challenge') {
        void refreshChallengeScoreboard()
      }
    } else if (data.modality === 'practice' && !football.value && used.size > 0) {
      void entityFacts.loadFacts(theme.value, data.match)
    }
    if (data.modality === 'challenge' && data.challengeCode) {
      if (route.query.session !== 'resume' || route.query.d !== data.challengeCode || route.query.challenge !== undefined || route.query.theme !== undefined || route.query.modality !== undefined) {
        await navigateTo({
          path: '/game',
          query: { d: data.challengeCode, session: 'resume' },
        }, { replace: true })
      }
    } else if (route.query.session !== 'resume' || route.query.modality !== data.modality) {
      await navigateTo({
        path: '/game',
        query: {
          ...route.query,
          modality: data.modality,
          session: 'resume',
        },
      }, { replace: true })
    }
    if (pageEntered.value) startClock()
  } catch (error) {
    if (!controller.signal.aborted) {
      const status = (error as { statusCode?: number }).statusCode
      if (isChallengeRoute && status === 409) {
        loading.value = false
        void initChallengeRoute()
        return
      }
      const missing = status === 404
      const mismatch = Boolean((error as { resumeMismatch?: boolean }).resumeMismatch)
      resumeUnavailable.value = (missing && shouldResume && !forceNew) || mismatch
      loadError.value = resumeUnavailable.value
        ? 'Não foi possível retomar a partida.'
        : missing
          ? (isChallengeRoute ? 'Desafio não encontrado ou expirado.' : 'Cartela indisponível para esta data.')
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
    await api.publishResult(theme.value, session.value.match, name.value)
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
    validation = await api.submitSession(theme.value, session.value.match, matrix, request.signal)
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
  if (!football.value) {
    const correctIds = cells.value
      .filter((answer, index): answer is BoardAnswer => Boolean(answer) && validation.cells[index] === true)
      .map(answer => answer.id)
    const unlocked = passport.recordDiscovery(correctIds)
    newlyUnlockedCount.value = unlocked.length
    if (board.value.date) {
      save({
        id: globalThis.crypto?.randomUUID?.() || `${Date.now()}-${Math.random().toString(36).slice(2)}`,
        date: board.value.date,
        player: name.value || t('Jogador'),
        seconds: elapsed.value,
        won: won.value,
        countries: cells.value.map(p => p!.code),
      })
    }
  }
  if (won.value && session.value.modality === 'daily') {
    void publishRanking()
  }
  audio.play(won.value ? 'win' : 'loss')
  phase.value = 'reveal'
  void loadSessionFacts(validation.session, won.value)
  void loadSessionReview(validation.session)
  if (validation.session.modality === 'challenge') {
    void refreshChallengeScoreboard()
  }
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

async function retry() {
  if (session.value?.modality === 'challenge' || isChallengeRoute) {
    resultOpen.value = false
    stopChallengePolling()
    try {
      const playerName = (name.value || readStoredName()).trim()
      const created = await api.createChallenge(theme.value, challengeRoom.value?.difficulty || 'any', playerName || undefined)
      if (!alive) return
      if (import.meta.client) {
        const shareUrl = `${window.location.origin}/game?d=${encodeURIComponent(created.code)}`
        void navigator.clipboard?.writeText(shareUrl).catch(() => {})
      }
      await navigateTo({
        path: '/game',
        query: { d: created.code },
      })
    } catch {
      if (alive) submitError.value = 'Não foi possível criar o desafio agora.'
    }
    return
  }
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
  sessionReview.value = null
  showExamples.value = {}
  newlyUnlockedCount.value = 0
  copiedShare.value = false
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
  if (isChallengeRoute) {
    void initChallengeRoute()
  } else {
    void preloadCatalog().catch(() => {})
    void loadBoard()
  }
  document.addEventListener('visibilitychange', onChallengeVisibilityChange)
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
  stopChallengePolling()
  challengeRequest?.abort()
  request?.abort()
  catalogRequest?.abort()
  clearTimeout(copyShareTimer)
  clearTimeout(copyChallengeTimer)
  document.removeEventListener('visibilitychange', onChallengeVisibilityChange)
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
    <UiPanel as="section" padding="none" class="panel mx-auto w-full max-w-[min(1180px,100%)] min-w-0 p-[clamp(20px,3vw,42px)] max-[600px]:px-2.5 max-[600px]:py-3 max-[480px]:px-2 max-[480px]:pt-2.5 max-[480px]:pb-0 short-game:p-[clamp(16px,2.4svh,26px)]" :aria-label="t('Cartela do GeoBingo')">
      <header class="flex flex-wrap items-center gap-[clamp(12px,2vw,28px)] border-b-2 border-[var(--color-border-subtle)] pb-4 max-[600px]:gap-x-2 max-[600px]:gap-y-1.5 max-[600px]:pb-2.5 short-game:gap-2.5 short-game:pb-2.5">
        <GameAction class="back shrink-0 min-[601px]:absolute min-[601px]:top-[max(12px,env(safe-area-inset-top))] min-[601px]:left-[max(16px,env(safe-area-inset-left))] max-[600px]:min-h-10 max-[600px]:px-2.5 max-[600px]:py-1 max-[600px]:text-[18px]" @click="requestExit">‹ {{ t('Voltar') }}</GameAction>
        <img src="/images/group-6.svg" alt="" class="w-[clamp(140px,17vw,230px)] max-[600px]:hidden short-game:w-[clamp(135px,15vw,200px)]">
        <h1 class="text-[clamp(1.45rem,2.4vw,2.2rem)] leading-none font-normal max-[600px]:text-[24px]">
          {{ t(session?.modality === 'practice' ? 'Treino' : (session?.modality === 'challenge' || isChallengeRoute) ? 'Desafio' : requestedDate ? 'Cartela' : 'Cartela do dia') }}
          <small v-if="session?.challengeCode || requestedChallenge" class="text-[.68em] tracking-[0.04em] text-[var(--color-accent)]"> · #{{ session?.challengeCode || requestedChallenge }}</small>
          <small v-else-if="requestedDate && displayDate" class="text-[.7em] text-[var(--color-ink-muted)]"> · {{ displayDate }}</small>
        </h1>
        <GameAction
          v-if="(session?.challengeCode || requestedChallenge) && !showChallengeLobby && (challengeRoom?.participants.length ?? 0) < 2"
          variant="board"
          size="sm"
          class="gap-1.5 border border-[var(--color-border-panel)] !bg-[var(--color-surface-elevated)] !text-[var(--color-accent-soft)] hover:!bg-[var(--color-surface-hover)]"
          @click="copyChallengeLink"
        >
          <UIcon :name="copiedChallenge ? 'i-pixelarticons-check' : 'i-pixelarticons-link'" class="size-4" aria-hidden="true" />
          {{ t(copiedChallenge ? 'Link copiado!' : 'Copiar link') }}
        </GameAction>
        <div class="ml-auto flex min-w-0 flex-wrap items-center gap-x-2.5 gap-y-1 text-[clamp(18px,1.5vw,22px)] text-[var(--color-accent)] tabular-nums max-[600px]:ml-0 max-[600px]:w-full max-[600px]:text-[18px]">
          <span class="max-[480px]:max-w-[140px] max-[480px]:truncate [overflow-wrap:anywhere]">{{ name || t('Jogador') }}</span>
          <span v-if="football" class="text-[var(--color-ink-muted)]">· {{ t(themeLabels[theme]) }}</span>
          <template v-if="!showChallengeLobby">
            <span class="text-[var(--color-ink-subtle)]" aria-hidden="true">·</span>
            <span data-live-ignore class="text-white">{{ time }}</span>
          </template>
          <UiBadge v-if="board && phase === 'play'" tone="accent" size="sm" class="!border-transparent !bg-[var(--color-surface-elevated)] !font-sans !text-[0.88em]" :aria-label="t(isPracticeSession ? '{count} de 9 corretas' : '{count} de 9 casas preenchidas', { count: isPracticeSession ? practiceCorrectCount : count })">{{ isPracticeSession ? practiceCorrectCount : count }}/9</UiBadge>
        </div>
      </header>
      <p v-if="loading" role="status" class="board-notice mt-6 grid justify-items-start gap-4 leading-[1.4]">{{ t(isChallengeRoute && !challengeRoom ? 'Carregando sala…' : 'Carregando cartela…') }}</p>
      <div v-else-if="loadError" class="board-notice mt-6 grid justify-items-start gap-4 leading-[1.4]">
        <p role="alert">{{ t(loadError) }}</p>
        <div class="flex flex-wrap gap-2.5">
          <GameAction class="action" @click="isChallengeRoute && !challengeRoom ? initChallengeRoute() : loadBoard(resumeUnavailable)">
            {{ t(resumeUnavailable ? 'Começar nova partida' : 'Tentar novamente') }}
          </GameAction>
          <GameAction class="action" to="/">{{ t('Voltar ao menu') }}</GameAction>
        </div>
      </div>
      <ChallengeLobby
        v-else-if="showChallengeLobby && challengeRoom"
        :challenge="challengeRoom"
        :share-url="challengeShareUrl"
        :initial-name="name"
        :pending="challengeActionPending"
        :error="challengeActionError"
        @join="handleJoinChallenge"
        @start="handleStartChallenge"
      />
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
          :rarity="sessionReview?.rarity"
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
          <UiNotice tone="danger">{{ t(submitError) }}</UiNotice>
          <div v-if="sessionConflict" class="post-game-actions flex flex-wrap gap-2.5">
            <GameAction variant="board-primary" class="action play-again" @click="retry">{{ t('Começar nova partida') }}</GameAction>
          </div>
        </div>
        <UiPanel v-if="phase === 'win' || phase === 'loss'" variant="elevated" padding="sm" class="post-game mt-4 grid gap-3 !p-4">
          <p v-if="results" role="status" class="text-[clamp(20px,1.8vw,25px)]">{{ t('{count} de 9 respostas corretas.', { count: correctCount }) }}</p>
          <form v-if="rankingStatus === 'needs-name'" class="flex flex-wrap items-center gap-2" @submit.prevent="submitRankingName">
            <label for="ranking-player-name" class="sr-only">{{ t('Nome ou apelido') }}</label>
            <UiInput
              id="ranking-player-name"
              v-model="rankingNameInput"
              variant="accent"
              size="sm"
              :maxlength="maxNameLength"
              required
              :placeholder="t('Seu nome ou apelido')"
              wrapper-class="min-w-[180px] flex-1"
            />
            <GameAction variant="board-primary" type="submit" :disabled="!rankingNameInput.trim()">{{ t('Publicar no ranking') }}</GameAction>
          </form>
          <UiNotice v-else-if="rankingStatus === 'publishing'">{{ t('Publicando resultado no ranking…') }}</UiNotice>
          <UiNotice v-else-if="rankingStatus === 'published'" tone="success">{{ t('Resultado publicado no ranking.') }}</UiNotice>
          <UiNotice v-else-if="rankingStatus === 'error'" tone="danger">{{ t('Não foi possível publicar o resultado no ranking.') }}</UiNotice>
          <UiPanel v-if="session?.modality === 'challenge' && challengeScoreboard.length > 0" variant="default" padding="sm" class="grid gap-2.5 !rounded-md !border !border-[var(--color-border-subtle)] !p-3.5" aria-live="polite">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <p
                v-if="challengeDuel.state === 'self-won'"
                class="flex items-center gap-1.5 text-[22px] leading-none text-[var(--color-success-ink)]"
              >
                <UIcon name="i-pixelarticons-trophy" class="size-4 shrink-0" aria-hidden="true" />
                <span>{{ t('Você venceu o desafio!') }}</span>
              </p>
              <p
                v-else-if="challengeDuel.state === 'opponent-won' && challengeDuel.opponent"
                class="flex items-center gap-1.5 text-[22px] leading-none text-white"
              >
                <UIcon name="i-pixelarticons-trophy" class="size-4 shrink-0 text-[var(--color-accent)]" aria-hidden="true" />
                <span>{{ t('{name} venceu o desafio.', { name: challengeDuel.opponent.playerName }) }}</span>
              </p>
              <p
                v-else-if="challengeDuel.state === 'draw'"
                class="text-[22px] leading-none text-[var(--color-accent-soft)]"
              >
                {{ t('Empate!') }}
              </p>
              <p
                v-else
                class="flex items-center gap-1.5 font-[var(--font-body)] text-[14px] text-[var(--color-ink-muted)]"
              >
                <UIcon name="i-pixelarticons-clock" class="size-4 shrink-0 text-[var(--color-accent)] motion-safe:animate-pulse" aria-hidden="true" />
                <span>
                  {{ challengeDuel.opponent
                    ? t('Aguardando {name} terminar…', { name: challengeDuel.opponent.playerName })
                    : t('Aguardando o outro jogador terminar…') }}
                </span>
              </p>
              <UiBadge v-if="challengeDuel.reason" tone="neutral" size="sm">
                {{ t(challengeDuel.reason === 'score' ? 'Mais acertos' : 'Desempate por tempo') }}
              </UiBadge>
            </div>
            <ol class="grid gap-1.5">
              <li
                v-for="participant in challengeScoreboard"
                :key="participant.id"
                class="flex flex-wrap items-center justify-between gap-2 rounded border px-3 py-1.5 text-[18px]"
                :class="participant.id === challengeDuel.winnerId
                  ? 'border-[var(--color-success-border)] bg-[var(--color-success-bg)]'
                  : participant.isSelf
                    ? 'border-[var(--color-accent)] bg-[var(--color-accent-bg)]'
                    : 'border-[var(--color-border-subtle)] bg-[var(--color-surface-elevated)]'"
              >
                <span class="flex min-w-0 items-center gap-1.5 text-white">
                  <UIcon
                    v-if="participant.id === challengeDuel.winnerId"
                    name="i-pixelarticons-trophy"
                    class="size-4 shrink-0 text-[var(--color-success-ink)]"
                    aria-hidden="true"
                  />
                  <span class="truncate">{{ participant.playerName }}</span>
                  <span v-if="participant.isSelf" class="font-[var(--font-body)] text-[12px] text-[var(--color-accent)]">({{ t('Você') }})</span>
                </span>
                <span
                  v-if="participant.finished"
                  class="tabular-nums"
                  :class="participant.id === challengeDuel.winnerId ? 'text-[var(--color-success-ink)]' : 'text-[var(--color-ink-muted)]'"
                >
                  {{ participant.correctCount ?? 0 }}/9 · {{ durationLabel(Math.floor((participant.durationMs ?? 0) / 1000)) }}
                </span>
                <span v-else class="font-[var(--font-body)] text-[13px] text-[var(--color-ink-muted)]">
                  {{ t('Jogando…') }}
                </span>
              </li>
            </ol>
          </UiPanel>
          <div class="post-game-actions flex flex-wrap gap-2.5">
            <GameAction ref="playAgainRef" variant="board-primary" class="action play-again" @click="retry">{{ t(session?.modality === 'challenge' ? 'Novo desafio' : 'Jogar novamente') }}</GameAction>
            <GameAction v-if="shareText" class="action" type="button" @click="copyShareResult">
              <UIcon :name="copiedShare ? 'i-pixelarticons-check' : 'i-pixelarticons-share'" class="mr-1.5 size-4" aria-hidden="true" />
              {{ t(copiedShare ? 'Resultado copiado!' : 'Compartilhar') }}
            </GameAction>
            <GameAction v-if="rankingStatus === 'error'" class="action" @click="publishRanking()">{{ t('Publicar no ranking') }}</GameAction>
            <GameAction v-if="won && session?.modality === 'daily'" class="action" to="/ranking">{{ t('Ver ranking') }}</GameAction>
            <GameAction v-if="!football" class="action" to="/passaporte">{{ t('Passaporte') }}</GameAction>
            <GameAction class="action" to="/">{{ t('Voltar ao menu') }}</GameAction>
          </div>
        </UiPanel>
        <UiNotice v-if="historyStorageError" class="mt-2 !text-[14px]">{{ t('Não foi possível salvar esta partida no histórico do navegador.') }}</UiNotice>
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
    </UiPanel>
    <GameIntro v-model:open="intro" :cancellable="false" :football="football" :session="isPracticeRoute || isChallengeRoute" @start="begin" />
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
      :primario="t(session?.modality === 'challenge' ? 'Novo desafio' : 'Jogar novamente')"
      :secundario="t('Voltar ao menu')"
      :ranking-to="won && session?.modality === 'daily' ? '/ranking' : undefined"
      :curiosidade="victoryCuriosity"
      :share-text="shareText"
      :passport-note="passportVictoryNote"
      @primario="retry"
      @secundario="navigateTo('/')"
    />
  </main>
</template>
