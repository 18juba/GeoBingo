<script setup lang="ts">
import { assistants, type AssistantName } from '~/utils/assistants'
import { gsap } from 'gsap'
import { buildShareText, categoryCriteriaKey, categoryHintKey, difficultyBadgeTone, difficultyLabelKey, rarestCellPick, reasoningHint } from '~/utils/game-rules'
import { formatLocaleShortDate } from '~/utils/share'
import type { ShareCardData } from '~/utils/share'
import { countryAliases, wikipediaUrl } from '~/utils/countries'
import { translateCategoryLabel } from '~/utils/game-display'
import { hasOpenOverlay, isEditableElement, shouldIgnoreGlobalEscape } from '~/utils/keyboard'
import type GameBoardComponent from '~/components/GameBoard.vue'
import type PostGamePanelComponent from '~/components/PostGamePanel.vue'
import type { BoardAnswer } from '~/components/GameBoard.vue'
import { isChallengeCode, isSessionSlot, sessionSlot } from '#shared/game-contract'
import type { ChallengeBoard, GameBoard, GameResult, GameSession, SessionReview, SessionSlot } from '#shared/game-contract'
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
const { read: readStoredName, write: writeStoredName, rememberPublished, publishedFor, maxLength: maxNameLength } = usePlayerName()
const shortcutsOpen = useState('shortcuts-open', () => false)
const api = useGameApi()
const audio = useGameAudio()
const passport = usePassport()
const { recordDifficultyWin } = useAchievements()
const { track } = useFunnelMetrics()
const { dailyDate, countdown: dailyCountdown, currentStreak } = useDailyBoardStatus()
const { record: recordDailyStreak } = useDailyStreak()
const route = useRoute()
const theme = ref<GameTheme>(isGameTheme(route.query.theme) ? route.query.theme : 'geography')
const football = computed(() => theme.value !== 'geography')
const chooseAnswer = computed(() => football.value ? 'Escolher clube' : 'Escolher país')
const resumeSlot: SessionSlot | undefined = isSessionSlot(route.query.session) ? route.query.session : undefined
const shouldResume = Boolean(resumeSlot)
const difficulty = isGameDifficulty(route.query.difficulty) ? route.query.difficulty : 'any'
const requestedDate = typeof route.query.date === 'string' ? route.query.date : undefined
const rawChallengeQuery = route.query.d ?? route.query.c ?? route.query.challenge
const rawChallenge = typeof rawChallengeQuery === 'string' ? rawChallengeQuery.trim().toUpperCase() : ''
const requestedChallenge = isChallengeCode(rawChallenge) ? rawChallenge : ''
const isChallengeRoute = Boolean(requestedChallenge)
const isPracticeRoute = route.query.modality === 'practice' && !requestedDate && !isChallengeRoute

const session = shallowRef<GameSession>()
const board = shallowRef<GameBoard | null>(null)
const loading = ref(shouldResume || isChallengeRoute)
const loadError = ref('')
const resumeUnavailable = ref(false)
const submitError = ref('')
const sessionConflict = ref(false)
const submitting = ref(false)
const rankingStatus = ref<'idle' | 'needs-name' | 'publishing' | 'published' | 'error'>('idle')
const rankingNameRefused = ref(false)
const phase = ref<'play' | 'reveal' | 'win' | 'loss'>('play')
const resultOpen = ref(false)
const won = ref(false)
const results = ref<boolean[] | null>(null)
const revealedCells = ref(0)
const isFinished = computed(() => phase.value === 'win' || phase.value === 'loss')
const { settings, load: loadSettings } = useGameSettings()
const character = computed<AssistantName>(() => settings.value.assistant ?? 'Guilherme')
const pickingAssistant = ref(false)
const pendingForceNew = ref(false)
const name = ref('')
const rankingNameInput = ref('')
const exitOpen = ref(false)
const allowLeave = ref(false)
const leaveTarget = ref('/')

let alive = true
let request: AbortController | undefined
let catalogRequest: AbortController | undefined
let catalogPromise: Promise<void> | undefined
const hasEphemeralQuery = computed(() => Boolean(
  requestedChallenge
  || shouldResume
  || requestedDate
  || route.query.theme
  || route.query.modality
  || route.query.difficulty
  || route.query.session,
))
const { data: challengeSeoData } = await useAsyncData(
  `challenge-seo-${requestedChallenge || 'none'}`,
  async () => {
    if (!requestedChallenge) return null
    try {
      return await $fetch<ChallengeBoard>(`/api/game/challenges/${encodeURIComponent(requestedChallenge)}`)
    } catch {
      return null
    }
  },
  { server: true, lazy: false },
)
const challengeHostName = computed(() => {
  const participants = challengeSeoData.value?.participants ?? []
  const host = participants.find(p => p.isHost) ?? participants[0]
  return host?.playerName || ''
})
usePageSeo({
  title: () => requestedChallenge
    ? (challengeHostName.value
        ? `${t('Desafio de {name}', { name: challengeHostName.value })} · #${requestedChallenge} · GeoBingo`
        : `${t('Desafio 1v1 #{code}', { code: requestedChallenge })} · GeoBingo`)
    : `${t('Cartela do dia')} · GeoBingo`,
  description: () => requestedChallenge
    ? (challengeHostName.value
        ? t('{name} te desafiou na mesma cartela 3×3 do GeoBingo! Quem acertar mais países no menor tempo vence.', { name: challengeHostName.value })
        : t('Aceite o desafio 1v1 no GeoBingo! Mesma cartela 3×3 de geografia — quem acertar mais países no menor tempo vence.'))
    : t('Jogue a cartela 3×3 de geografia no GeoBingo. Combine pistas de linha e coluna entre 258 países, sem repetir respostas.'),
  path: '/game',
  noindex: hasEphemeralQuery,
})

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
const initialSearchQuery = ref('')
watch(search, value => {
  if (!value) initialSearchQuery.value = ''
})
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
const shareOpen = ref(false)
const beatTimeCopied = ref(false)
let beatTimeTimer: ReturnType<typeof setTimeout> | undefined
const quickSettingsOpen = ref(false)
const helpOpen = ref(false)
const entityFacts = useEntityFacts()

const isPracticeSession = computed(() => session.value?.modality === 'practice')
const isOfficialDaily = computed(() => Boolean(session.value?.official))
const challenge = useChallengeRoom({
  requestedChallenge,
  shouldResume,
  theme,
  playerName: name,
  session,
  board,
  phase,
  loading,
  loadError,
  resumeUnavailable,
  isAlive: () => alive,
  preloadCatalog,
  loadBoard,
  isLobbyOpen: () => showChallengeLobby.value,
})
const showChallengeLobby = computed(() =>
  isChallengeRoute
  && !board.value
  && Boolean(challenge.challengeRoom.value)
  && (challenge.challengeRoom.value!.status === 'waiting' || !challenge.challengeRoom.value!.joined),
)
const {
  challengeRoom,
  challengeActionPending,
  challengeActionError,
  copiedChallengeCode,
  copiedChallengeLink,
  rematchPending,
  rematchCode,
  challengeShareUrl,
  challengeDuel,
  challengeScoreboard,
  opponentProgress,
  startChallengePolling,
  stopChallengePolling,
  onChallengeVisibilityChange,
  scheduleProgressSync,
  resetProgressTracking,
  initChallengeRoute,
  handleJoinChallenge,
  handleStartChallenge,
  handleRematchChallenge,
  refreshChallengeScoreboard,
  copyChallengeCode,
  copyChallengeLink,
} = challenge
const boardResults = computed<(boolean | null)[] | null>(() => {
  if (results.value && phase.value === 'reveal') return results.value.map((ok, index) => index < revealedCells.value ? ok : null)
  if (results.value) return results.value
  if (isPracticeSession.value && session.value && phase.value === 'play') {
    const flat = session.value.matrix.flat()
    return flat.some(Boolean) ? flat.map(id => (id ? true : null)) : null
  }
  return null
})
// Past the first attempt of the day, the same board is only practice.
const isReplay = computed(() => session.value?.modality === 'daily' && !session.value.official && session.value.board.date === dailyDate.value)
const boardReviewable = computed(() => phase.value === 'win' || phase.value === 'loss' || (isPracticeSession.value && !football.value))

const boardDifficultyText = computed(() => {
  const key = difficultyLabelKey(board.value?.difficulty)
  return key ? t(key) : ''
})
const currentRow = computed(() => Math.floor(current.value / 3))
const currentCol = computed(() => current.value % 3)
const correctCount = computed(() => results.value?.filter(Boolean).length || 0)
const canSubmit = computed(() => Boolean(board.value) && !isPracticeSession.value && count.value === 9 && phase.value === 'play' && !submitting.value)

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

const rarestPickLabel = computed(() => {
  if (!isOfficialDaily.value) return ''
  const rarest = rarestCellPick(sessionReview.value?.rarity)
  if (!rarest) return ''
  const match = countries.value.find(item => item.id === rarest.entityId)
  const label = match ? answerName(match) : rarest.entityId
  return t('Escolha mais rara: {country} · {pct}%', { country: label, pct: rarest.percentage })
})

const shareCardData = computed<ShareCardData | null>(() => {
  if (!isFinished.value || !results.value) return null
  const modality = session.value?.modality
  const activeCode = session.value?.challengeCode || requestedChallenge
  const boardDate = board.value?.date || requestedDate || ''
  const formattedBoardDate = boardDate ? formatLocaleShortDate(boardDate, locale.value) : ''
  const subtitle = modality === 'challenge' && activeCode
    ? `${t('Desafio')} #${activeCode}`
    : modality === 'practice' || isReplay.value
      ? t('Treino')
      : formattedBoardDate
  const origin = import.meta.client ? window.location.origin : ''
  const url = origin
    ? (modality === 'challenge' && activeCode
        ? `${origin}/game?d=${encodeURIComponent(activeCode)}`
        : origin)
    : ''
  const title = football.value ? `GeoBingo · ${t(themeLabels[theme.value])}` : 'GeoBingo'
  const streakCount = isOfficialDaily.value ? currentStreak.value : 0
  const streakLabel = streakCount > 0
    ? t(streakCount === 1 ? '1 dia seguido' : '{count} dias seguidos', { count: streakCount })
    : ''
  const scoreText = `${correctCount.value}/9`
  const text = buildShareText({
    title,
    subtitle,
    timeText: time.value,
    scoreText,
    cells: results.value,
    rarityAvg: modality === 'daily' ? averageRarity.value : null,
    rarityLabel: t('Raridade média'),
    streakText: streakLabel || undefined,
    url,
  })
  const answers = cells.value.map(answer => answer
    ? {
        code: answer.code,
        name: answerName(answer),
        flag: answer.flag,
        imageUrl: answer.imageUrl,
      }
    : null)
  const subtitleIcon = subtitle === formattedBoardDate && subtitle
    ? ('calendar' as const)
    : undefined
  const selfName = name.value.trim() || challengeDuel.value.self?.playerName || ''
  const opponentName = modality === 'challenge'
    ? (challengeDuel.value.opponent?.playerName || challengeRoom.value?.participants.find(p => !p.isSelf)?.playerName || '')
    : ''
  const displayPlayerName = modality === 'challenge' && selfName && opponentName
    ? `${selfName} × ${opponentName}`
    : (selfName || undefined)
  return {
    title,
    subtitle,
    subtitleIcon,
    headline: won.value ? t('Bingo!') : scoreText,
    results: results.value,
    playerName: displayPlayerName,
    answers,
    answersToggleLabel: t(football.value ? 'Mostrar clubes' : 'Mostrar países'),
    timeText: time.value,
    scoreText,
    streakCount: streakCount || undefined,
    streakLabel: streakLabel || undefined,
    character: character.value,
    url,
    text,
  }
})

watch(shareCardData, value => {
  if (!value) shareOpen.value = false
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
            examples: [] as Array<{ label: string; url: string }>,
            note: '',
            showAction: entityFacts.hasMultiple(match, answer.id),
            actionLabel: t('Outra curiosidade'),
            canRequestAction: true,
            shortcut: 'f',
          }
        }
      }
      if (results.value[idx] === false && answer) {
        const examples = exampleLabelsForCell(idx)
        const revealed = Boolean(showExamples.value[idx])
        const rIdx = Math.floor(idx / 3)
        const cIdx = idx % 3
        const baseReason = t('{country} não atende: {row} e {col}.', {
          country: answerName(answer),
          row: rows.value[rIdx] || '',
          col: columns.value[cIdx] || '',
        })
        const rowCriteria = categoryCriteriaKey(rowKeys.value[rIdx] || '')
        const colCriteria = categoryCriteriaKey(columnKeys.value[cIdx] || '')
        const criteriaNotes = [...new Set([rowCriteria, colCriteria].filter((k): k is string => Boolean(k)))]
          .map(key => t(key))
          .join(' · ')
        const exampleLinks = revealed && !football.value && examples.length > 0
          ? examples.map(label => ({ label, url: wikipediaUrl(label, locale.value) }))
          : []
        return {
          showContent: true,
          label: '',
          tone: 'error' as const,
          message: revealed && football.value && examples.length > 0
            ? `${baseReason} ${t('Exemplos válidos: {examples}.', { examples: examples.join(', ') })}`
            : baseReason,
          examples: exampleLinks,
          note: criteriaNotes,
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
        examples: [] as Array<{ label: string; url: string }>,
        note: '',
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
        examples: [] as Array<{ label: string; url: string }>,
        note: '',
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
      examples: [] as Array<{ label: string; url: string }>,
      note: '',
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
        examples: [] as Array<{ label: string; url: string }>,
        note: '',
        showAction: entityFacts.hasMultiple(match, factEntityId.value),
        actionLabel: t('Outra curiosidade'),
        canRequestAction: true,
        shortcut: 'f',
      }
    }
  }

  if (assistantMode.value === 'error' && practiceError.value) {
    return {
      showContent: true,
      label: '',
      tone: 'error' as const,
      message: practiceError.value,
      examples: [] as Array<{ label: string; url: string }>,
      note: '',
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
      : t(assistants[character.value].greeting)

  return {
    showContent: true,
    label: '',
    tone: 'default' as const,
    message: text,
    examples: [] as Array<{ label: string; url: string }>,
    note: '',
    showAction: true,
    actionLabel: t(hint.value ? 'Outra dica' : 'Dica'),
    canRequestAction: phase.value === 'play',
    shortcut: 'h',
  }
})
const assistantPose = computed(() => {
  if (assistantState.value.tone === 'error') return 'encourage'
  if (phase.value === 'play') {
    if (assistantMode.value === 'fact' && isPracticeSession.value) return 'celebrate'
    if (assistantState.value.shortcut === 'f') return 'explain'
    if (hint.value && !feedback.value) return 'hint'
  }
  if (assistantState.value.tone === 'fact') return 'explain'
  if (phase.value === 'win') return 'celebrate'
  if (phase.value === 'loss') return 'encourage'
  return 'idle'
})

const displayDate = computed(() => {
  const raw = board.value?.date || requestedDate
  return raw ? formatDay(raw, true) : ''
})
const hasActiveDialog = computed(() => pickingAssistant.value || search.value || exitOpen.value || resultOpen.value || shareOpen.value || quickSettingsOpen.value || helpOpen.value)

const draft = useBoardDraft()
watch(cells, answers => {
  if (!session.value || phase.value !== 'play') return
  draft.write(theme.value, sessionSlot(session.value), session.value.match, answers.map(answer => answer?.id ?? ''))
}, { deep: true })

const { elapsed, time, start: startTimer, stop: stopTimer, reset: resetTimer } = useGameClock(
  () => Boolean(board.value) && phase.value === 'play',
)
const { save, storageError: historyStorageError } = useGameHistory()

const boardRef = ref<InstanceType<typeof GameBoardComponent> | null>(null)
const postGameRef = ref<InstanceType<typeof PostGamePanelComponent> | null>(null)
let reveal: gsap.core.Timeline | undefined
const REVEAL_STEP_SECONDS = 0.28
const reduced = () => settings.value.reducedMotion || window.matchMedia('(prefers-reduced-motion: reduce)').matches

function startClock() {
  startTimer(session.value?.durationMs ?? 0)
}

function needsExitConfirm() {
  return phase.value === 'play' && Boolean(board.value) && count.value > 0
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
  if (!alive || !board.value || phase.value !== 'play' || search.value || exitOpen.value || resultOpen.value) return
  await nextTick()
  if (!alive || phase.value !== 'play' || search.value || exitOpen.value || resultOpen.value) return
  if (document.querySelector('[role="dialog"][data-state="open"],[role="alertdialog"][data-state="open"]')) return
  boardRef.value?.focusCell(index)
}

async function focusPostGameAction() {
  await nextTick()
  if (!alive || resultOpen.value) return
  postGameRef.value?.focusPrimary()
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

function openCell(index: number, preset = '') {
  if (submitting.value || !board.value || phase.value === 'reveal') return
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
  initialSearchQuery.value = preset
  search.value = true
}

function onTypeSearch(index: number, char: string) {
  openCell(index, char)
}

function jumpEmptyCell(direction: 1 | -1) {
  for (let offset = 1; offset <= 8; offset++) {
    const idx = (current.value + offset * direction + 9) % 9
    if (!cells.value[idx] && !session.value?.matrix.flat()[idx]) {
      current.value = idx
      void focusBoardCell(idx)
      return
    }
  }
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
  if (!football.value && session.value) {
    const match = session.value.match
    factEntityId.value = answer.id
    assistantMode.value = 'fact'
    void entityFacts.loadPreviewFacts(theme.value, match, answer.id).then(bucket => {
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

function openShareDialog() {
  if (!shareCardData.value) return
  track('share_clicked', { theme: theme.value, modality: session.value?.modality })
  shareOpen.value = true
}

async function beatTimeChallenge() {
  const boardDate = board.value?.date
  if (!boardDate || !import.meta.client) return
  const link = `${window.location.origin}/game?date=${encodeURIComponent(boardDate)}`
  const formattedDate = formatLocaleShortDate(boardDate, locale.value)
  const shareText = t('Consegue bater meu tempo de {time} na cartela de {date} no GeoBingo?', { time: time.value, date: formattedDate })
  track('share_clicked', { theme: theme.value, modality: session.value?.modality })
  try {
    await navigator.clipboard.writeText(`${shareText}\n${link}`)
    beatTimeCopied.value = true
    clearTimeout(beatTimeTimer)
    beatTimeTimer = setTimeout(() => { beatTimeCopied.value = false }, 2400)
  } catch {
    if (navigator.share) {
      void navigator.share({ text: shareText, url: link }).catch(() => {})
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
        recordDifficultyWin(board.value?.difficulty)
        track('session_won', { theme: theme.value, modality: 'practice' })
        draft.clear(theme.value, 'practice')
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
      return
    }
    const answer = idx !== null ? cells.value[idx] : null
    if (answer && session.value) {
      entityFacts.rotateFact(theme.value, session.value.match, answer.id)
    }
    return
  }
  if (assistantMode.value === 'fact' && factEntityId.value && session.value) {
    entityFacts.rotateFact(theme.value, session.value.match, factEntityId.value)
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
    void entityFacts.loadPreviewFacts(theme.value, match, entityId).then(bucket => {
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

watch(count, value => {
  if (session.value?.modality === 'challenge' && phase.value === 'play') {
    scheduleProgressSync(value)
  }
})

function confirmAssistant(choice: AssistantName) {
  settings.value.assistant = choice
  pickingAssistant.value = false
  void loadBoard(pendingForceNew.value)
}

function leavePicker() {
  pickingAssistant.value = false
  void navigateTo('/')
}

async function loadBoard(forceNew = false) {
  if (board.value) return
  loadSettings()
  if ((!shouldResume || forceNew) && !settings.value.assistant) {
    pendingForceNew.value = forceNew
    pickingAssistant.value = true
    return
  }
  loading.value = true
  loadError.value = ''
  resumeUnavailable.value = false
  request?.abort()
  const controller = new AbortController()
  request = controller
  try {
    await preloadCatalog()
    if (controller.signal.aborted) return
    const data = resumeSlot && !forceNew
      ? await api.session(theme.value, resumeSlot, controller.signal)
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
    if (!shouldResume || forceNew) {
      track('session_started', { theme: theme.value, modality: data.modality })
    }
    const byId = new Map(countries.value.map(answer => [answer.id, answer]))
    const slot = sessionSlot(data)
    const savedAnswers = draft.read(theme.value, slot, data.match)
    const recorded = data.matrix.flat()
    const used = new Set(recorded.filter(Boolean))
    cells.value = recorded.map((id, index) => {
      if (id) return byId.get(id) ?? null
      const pending = savedAnswers[index]
      if (typeof pending !== 'string' || used.has(pending)) return null
      const answer = byId.get(pending)
      if (answer) used.add(pending)
      return answer ?? null
    })
    if (data.finished) {
      phase.value = data.won ? 'win' : 'loss'
      won.value = data.won
      results.value = data.cellResults ?? Array(9).fill(data.won)
      if (data.official && !football.value) recordDailyStreak(data.board.date, results.value.filter(Boolean).length)
      stopTimer(data.durationMs)
      resultOpen.value = data.won
      if (data.official && data.won) {
        if (publishedFor(data.board.date)) rankingStatus.value = 'published'
        else void publishRanking()
      }
      void loadSessionFacts(data, data.won)
      void loadSessionReview(data)
      if (data.modality === 'challenge') {
        void refreshChallengeScoreboard()
      }
    } else if (data.modality === 'challenge') {
      startChallengePolling('play')
      scheduleProgressSync(count.value)
    } else if (data.modality === 'practice' && !football.value && used.size > 0) {
      void entityFacts.loadFacts(theme.value, data.match)
    }
    if (data.modality === 'challenge' && data.challengeCode) {
      if (route.query.session !== slot || route.query.d !== data.challengeCode || route.query.challenge !== undefined || route.query.theme !== undefined || route.query.modality !== undefined) {
        await navigateTo({
          path: '/game',
          query: { d: data.challengeCode, session: slot },
        }, { replace: true })
      }
    } else if (route.query.session !== slot || route.query.modality !== data.modality) {
      await navigateTo({
        path: '/game',
        query: {
          ...route.query,
          modality: data.modality,
          session: slot,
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
  if (!session.value || !won.value || !session.value.official || rankingStatus.value === 'publishing' || rankingStatus.value === 'published') return
  const candidate = (customName ?? name.value).trim()
  if (!candidate) {
    rankingNameInput.value = readStoredName()
    rankingStatus.value = 'needs-name'
    return
  }
  rankingNameRefused.value = false
  rankingStatus.value = 'publishing'
  try {
    const { playerName } = await api.publishResult(theme.value, session.value.match, candidate.slice(0, maxNameLength))
    name.value = playerName
    writeStoredName(playerName)
    if (board.value?.date) rememberPublished(board.value.date, playerName)
    if (alive) rankingStatus.value = 'published'
  } catch (error) {
    if (!alive) return
    rankingNameRefused.value = (error as { statusCode?: number }).statusCode === 422
    rankingStatus.value = rankingNameRefused.value ? 'needs-name' : 'error'
    if (rankingNameRefused.value) void focusPostGameAction()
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
  draft.clear(theme.value, sessionSlot(validation.session))
  session.value = validation.session
  results.value = validation.cells
  won.value = validation.won
  submitting.value = false
  stopTimer(validation.durationMs)
  track('session_submitted', { theme: theme.value, modality: validation.session.modality })
  track(won.value ? 'session_won' : 'session_lost', { theme: theme.value, modality: validation.session.modality })
  if (won.value) recordDifficultyWin(board.value.difficulty)
  if (validation.session.official && !football.value) recordDailyStreak(board.value.date, correctCount.value)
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
  void publishRanking()
  revealedCells.value = 0
  phase.value = 'reveal'
  void loadSessionFacts(validation.session, won.value)
  void loadSessionReview(validation.session)
  if (validation.session.modality === 'challenge') {
    void refreshChallengeScoreboard()
  }
  const finish = () => {
    phase.value = won.value ? 'win' : 'loss'
    if (won.value) {
      audio.play('win')
      resultOpen.value = true
    } else {
      void focusPostGameAction()
    }
  }
  const gridEl = boardRef.value?.grid
  if (reduced() || !gridEl) {
    finish()
    return
  }
  reveal = gsap.timeline({ delay: 0.2, onComplete: finish })
  gridEl.querySelectorAll('button').forEach((cell, index) => {
    reveal!.call(() => {
      revealedCells.value = index + 1
      audio.play(validation.cells[index] ? 'correct' : 'wrong', 0.6)
    }, undefined, index * REVEAL_STEP_SECONDS)
    reveal!.fromTo(cell, { scale: 0.86 }, { scale: 1, duration: 0.3, ease: 'back.out(1.8)', clearProps: 'transform', immediateRender: false }, index * REVEAL_STEP_SECONDS)
  })
}

async function retry() {
  if (session.value?.modality === 'challenge' || isChallengeRoute) {
    resultOpen.value = false
    stopChallengePolling()
    try {
      const playerName = (name.value || readStoredName()).trim()
      const created = await api.createChallenge(theme.value, challengeRoom.value?.difficulty || 'any', playerName || undefined)
      track('challenge_created', { theme: theme.value, modality: 'challenge' })
      if (!alive) return
      if (import.meta.client) {
        const shareUrl = `${window.location.origin}/game?d=${encodeURIComponent(created.code)}`
        const inviteText = playerName
          ? t('{name} te desafiou no GeoBingo! Aceita a mesma cartela 3×3? #{code}', { name: playerName, code: created.code })
          : t('Te desafio no GeoBingo! Aceita a mesma cartela 3×3? #{code}', { code: created.code })
        void navigator.clipboard?.writeText(`${inviteText}\n${shareUrl}`).catch(() => {})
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
  shareOpen.value = false
  entityFacts.reset()
  resetProgressTracking()
  submitError.value = ''
  sessionConflict.value = false
  rankingStatus.value = 'idle'
  rankingNameRefused.value = false
  phase.value = 'play'
  board.value = null
  session.value = undefined
  void loadBoard(true)
}

function onGlobalKeydown(event: KeyboardEvent) {
  if (hasActiveDialog.value || submitting.value || hasOpenOverlay()) return
  if (!shouldIgnoreGlobalEscape(event)) {
    event.preventDefault()
    requestExit()
    return
  }
  if (!board.value || isEditableElement(event.target)) return

  if ((phase.value === 'win' || phase.value === 'loss') && !event.ctrlKey && !event.metaKey && !event.altKey && (event.key === 'f' || event.key === 'F')) {
    if (assistantState.value.showAction && assistantState.value.tone === 'fact') {
      event.preventDefault()
      onAssistantAction()
    }
    return
  }
  if (phase.value !== 'play') return

  if ((event.ctrlKey || event.metaKey) && event.key === 'Enter' && canSubmit.value) {
    event.preventDefault()
    void submit()
    return
  }
  if (!event.ctrlKey && !event.metaKey && !event.altKey) {
    const lower = event.key.toLowerCase()
    if (lower === 'h') {
      event.preventDefault()
      requestHint()
    } else if (lower === 'n') {
      event.preventDefault()
      jumpEmptyCell(event.shiftKey ? -1 : 1)
    } else if (lower === 'f') {
      if (assistantMode.value === 'fact' && assistantState.value.showAction) {
        event.preventDefault()
        onAssistantAction()
      } else {
        event.preventDefault()
        openCell(current.value, event.key)
      }
    }
  }
}

onMounted(() => {
  name.value = readStoredName()
  if (isChallengeRoute) {
    void initChallengeRoute()
  } else {
    void preloadCatalog().catch(() => {})
    void loadBoard()
  }
  document.addEventListener('visibilitychange', onChallengeVisibilityChange)
  window.addEventListener('keydown', onGlobalKeydown)
})

onBeforeUnmount(() => {
  alive = false
  challenge.dispose()
  clearTimeout(beatTimeTimer)
  request?.abort()
  catalogRequest?.abort()
  document.removeEventListener('visibilitychange', onChallengeVisibilityChange)
  window.removeEventListener('keydown', onGlobalKeydown)
  reveal?.kill()
})
</script>

<template>
  <main id="main-content" tabindex="-1" class="game relative isolate grid min-h-svh grid-cols-[minmax(0,1fr)] content-center px-[clamp(12px,3.5vw,56px)] py-[clamp(60px,6vh,80px)] text-[clamp(1.08rem,1.75vw,1.65rem)] leading-[1.15] text-[#f7f7fb] focus:outline-none max-[600px]:p-0 short-game:pt-[54px] short-game:pb-3 short-game:text-[clamp(18px,1.6vw,23px)]">
    <div class="pointer-events-none fixed inset-0 -z-10 overflow-hidden bg-[linear-gradient(135deg,#04050c_0%,#090c18_48%,#101326_100%)] max-[600px]:bg-[radial-gradient(#40445d_1px,transparent_1px),radial-gradient(#25293f_1px,transparent_1px),linear-gradient(112deg,#080a12,#10121e_48%,#17192c)] max-[600px]:[background-size:143px_131px,193px_173px,100%_100%]" aria-hidden="true">
      <div class="pointer-events-none fixed inset-0 bg-[url(/images/game-starfield.webp)] bg-cover bg-center opacity-65 max-[600px]:hidden" />
      <div class="pointer-events-none fixed inset-0 bg-[radial-gradient(ellipse_at_84%_16%,rgba(130,198,210,0.06)_0%,transparent_42%),radial-gradient(ellipse_at_12%_94%,rgba(120,171,89,0.06)_0%,rgba(130,198,210,0.04)_26%,transparent_54%)] max-[600px]:hidden" />
      <div class="pointer-events-none fixed bottom-[-30%] left-[-12%] h-[min(78vw,86svh,820px)] w-[min(78vw,86svh,820px)] opacity-[0.18] max-[600px]:hidden">
        <PixelGlobe still alt="" width="820" height="820" class="size-full object-contain" />
      </div>
      <div class="pointer-events-none fixed inset-0 bg-[radial-gradient(ellipse_at_50%_48%,transparent_46%,rgb(3_4_10/0.55)_100%)] max-[600px]:hidden" />
    </div>
    <UiPanel as="section" padding="none" class="panel mx-auto flex min-h-[clamp(768px,calc(100svh-124px),784px)] w-full max-w-[min(1180px,100%)] min-w-0 flex-col p-[clamp(20px,3vw,42px)] max-[600px]:min-h-svh max-[600px]:rounded-none max-[600px]:border-0 max-[600px]:px-2 max-[600px]:pt-[max(14px,env(safe-area-inset-top))] max-[600px]:pb-0 short-game:min-h-[clamp(508px,calc(100svh-84px),640px)] short-game:p-[clamp(16px,2.4svh,26px)]" :aria-label="t('Cartela do GeoBingo')">
      <header class="flex flex-wrap items-center gap-[clamp(12px,2vw,28px)] border-b-2 border-[var(--color-border-subtle)] pb-4 min-[601px]:min-h-[52px] max-[600px]:gap-x-1.5 max-[600px]:gap-y-2 max-[600px]:pb-3 short-game:gap-2.5 short-game:pb-2.5">
        <div class="inline-flex shrink-0 items-center gap-1.5 min-[601px]:absolute min-[601px]:top-[max(12px,env(safe-area-inset-top))] min-[601px]:left-[max(16px,env(safe-area-inset-left))]">
          <GameAction class="back shrink-0 max-[600px]:min-h-9 max-[600px]:px-2 max-[600px]:py-1 max-[600px]:text-[16px]" aria-keyshortcuts="Escape" @click="requestExit">‹ {{ t('Voltar') }}</GameAction>
          <UiKbd aria-hidden="true">Esc</UiKbd>
        </div>
        <img src="/images/group-6.svg" alt="" width="563" height="124" class="w-[clamp(140px,17vw,230px)] max-[600px]:hidden short-game:w-[clamp(135px,15vw,200px)]">
        <h1 class="min-w-0 text-[clamp(1.45rem,2.4vw,2.2rem)] leading-none font-normal max-[600px]:truncate max-[600px]:text-[19px]">
          {{ t(session?.modality === 'practice' || isReplay ? 'Treino' : (session?.modality === 'challenge' || isChallengeRoute) ? 'Desafio' : requestedDate ? 'Cartela' : 'Cartela do dia') }}
          <small v-if="session?.challengeCode || requestedChallenge" class="text-[.68em] tracking-[0.04em] text-[var(--color-accent)]"> · #{{ session?.challengeCode || requestedChallenge }}</small>
          <small v-else-if="requestedDate && displayDate" class="text-[.7em] text-[var(--color-ink-muted)]"> · {{ displayDate }}</small>
        </h1>
        <UiBadge
          v-if="board && boardDifficultyText && !showChallengeLobby"
          :tone="difficultyBadgeTone(board.difficulty)"
          size="sm"
          class="shrink-0 whitespace-nowrap !px-2.5 !py-1 !font-body !text-[15px] max-[480px]:!px-2 max-[480px]:!py-0.5 max-[480px]:!text-[12px]"
        >
          {{ boardDifficultyText }}
        </UiBadge>
        <div
          v-if="(session?.challengeCode || requestedChallenge) && !showChallengeLobby && (challengeRoom?.participants.length ?? 0) < 2"
          class="flex flex-wrap gap-1.5"
        >
          <GameAction
            variant="board-primary"
            size="sm"
            class="gap-1.5"
            @click="copyChallengeLink"
          >
            <UIcon :name="copiedChallengeLink ? 'i-pixelarticons-check' : 'i-pixelarticons-link'" class="size-4" aria-hidden="true" />
            {{ t(copiedChallengeLink ? 'Link copiado!' : 'Copiar link') }}
          </GameAction>
          <GameAction
            variant="board"
            size="sm"
            class="gap-1.5 border border-[var(--color-border-panel)] !bg-[var(--color-surface-elevated)] !text-[var(--color-accent-soft)] hover:!bg-[var(--color-surface-hover)]"
            @click="copyChallengeCode"
          >
            <UIcon :name="copiedChallengeCode ? 'i-pixelarticons-check' : 'i-pixelarticons-copy'" class="size-4" aria-hidden="true" />
            {{ t(copiedChallengeCode ? 'Código copiado!' : 'Copiar código') }}
          </GameAction>
        </div>
        <UiBadge
          v-if="session?.modality === 'challenge' && phase === 'play' && opponentProgress && !opponentProgress.finished"
          tone="neutral"
          size="sm"
          class="gap-1 !font-body !text-[13px] tabular-nums"
        >
          {{ opponentProgress.name }}: {{ opponentProgress.filledCount }}/9
        </UiBadge>
        <div class="ml-auto flex min-w-0 shrink items-center gap-x-2 text-[clamp(18px,1.5vw,22px)] text-[var(--color-accent)] tabular-nums max-[600px]:gap-x-1.5 max-[600px]:text-[16px]">
          <span v-if="name" class="max-[480px]:max-w-[72px] max-[480px]:truncate [overflow-wrap:anywhere]">{{ name }}</span>
          <span v-if="football" class="text-[var(--color-ink-muted)] max-[600px]:hidden">{{ name ? '· ' : '' }}{{ t(themeLabels[theme]) }}</span>
          <template v-if="!showChallengeLobby">
            <span v-if="name || football" class="text-[var(--color-ink-subtle)]" aria-hidden="true">·</span>
            <span class="shrink-0 text-white">{{ time }}</span>
          </template>
        </div>
        <div class="flex shrink-0 items-center gap-0.5">
          <UiIconButton
            icon="i-pixelarticons-circle-question"
            :label="t('Como jogar')"
            variant="ghost"
            size="md"
            class="max-[600px]:size-9"
            @click="helpOpen = true"
          />
          <UiIconButton
            icon="i-pixelarticons-settings-cog"
            :label="t('Configurações rápidas')"
            variant="ghost"
            size="md"
            class="max-[600px]:size-9"
            @click="quickSettingsOpen = true"
          />
        </div>
      </header>
      <div class="flex min-w-0 flex-1 flex-col pb-5 max-[600px]:justify-center max-[600px]:py-3 short-game:pb-2.5">
      <p v-if="loading" role="status" class="board-notice my-auto grid justify-items-center gap-4 py-8 text-center leading-[1.4]">{{ t(isChallengeRoute && !challengeRoom ? 'Carregando sala…' : 'Carregando cartela…') }}</p>
      <div v-else-if="loadError" class="board-notice my-auto grid justify-items-center gap-4 py-8 text-center leading-[1.4]">
        <p role="alert">{{ t(loadError) }}</p>
        <div class="flex flex-wrap justify-center gap-2.5">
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
      <div v-else-if="board" class="mt-6 min-w-0 max-[600px]:mt-0 short-game:mt-3">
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
          @type-search="onTypeSearch"
        />
        <p class="sr-only" aria-live="polite">
          {{ !isPracticeSession && count === 9 && phase === 'play' ? t('Cartela completa. Pressione Ctrl+Enter para enviar.') : '' }}
        </p>
        <GameAssistant
          :character="character"
          :pose="assistantPose"
          :show-content="assistantState.showContent"
          :label="assistantState.label"
          :tone="assistantState.tone"
          :message="assistantState.message"
          :examples="assistantState.examples"
          :note="assistantState.note"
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
        <PostGamePanel
          v-if="phase === 'win' || phase === 'loss'"
          ref="postGameRef"
          v-model:ranking-name-input="rankingNameInput"
          :results="results"
          :correct-count="correctCount"
          :won="won"
          :modality="session?.modality"
          :official="isOfficialDaily"
          :football="football"
          :ranking-status="rankingStatus"
          :ranking-name-refused="rankingNameRefused"
          :max-name-length="maxNameLength"
          :can-share="Boolean(shareCardData)"
          :better-than="sessionReview?.betterThan"
          :rarest-pick-label="rarestPickLabel"
          :current-streak="currentStreak"
          :rematch-code="rematchCode"
          :rematch-pending="rematchPending"
          :next-board-countdown="session?.modality === 'daily' ? dailyCountdown : ''"
          :can-beat-time="session?.modality === 'daily' && Boolean(board?.date)"
          :beat-time-copied="beatTimeCopied"
          :challenge-duel="challengeDuel"
          :challenge-scoreboard="challengeScoreboard"
          @retry="retry"
          @rematch="handleRematchChallenge"
          @beat-time="beatTimeChallenge"
          @share="openShareDialog"
          @publish-ranking="publishRanking()"
          @submit-ranking-name="submitRankingName"
        />
        <UiNotice v-if="historyStorageError" class="mt-2 !text-[14px]">{{ t('Não foi possível salvar esta partida no histórico do navegador.') }}</UiNotice>
      </div>
      </div>
      <footer :class="isFinished && 'max-[480px]:!static'" class="game-actions mt-auto flex flex-wrap items-center justify-between gap-3 border-t border-[var(--color-border-subtle)] pt-4 max-[600px]:pb-[max(12px,env(safe-area-inset-bottom))] max-[480px]:sticky max-[480px]:bottom-0 max-[480px]:z-10 max-[480px]:-mx-2 max-[480px]:flex-col max-[480px]:items-stretch max-[480px]:gap-1.5 max-[480px]:rounded-none max-[480px]:bg-[rgb(22_23_42/0.96)] max-[480px]:px-2 max-[480px]:pt-3 max-[480px]:pb-[max(12px,env(safe-area-inset-bottom))] max-[480px]:backdrop-blur-sm short-game:pt-2.5">
        <div class="flex items-center gap-1 max-[480px]:order-2 max-[480px]:justify-center">
          <ReportProblem subtle class="text-[18px] max-[480px]:min-h-9 max-[480px]:shrink-0 max-[480px]:px-2 max-[480px]:text-[15px] max-[480px]:tracking-normal" />
          <GameAction
            variant="subtle"
            size="sm"
            class="gap-1.5 max-[600px]:hidden"
            :aria-label="t('Atalhos de teclado')"
            :title="t('Atalhos de teclado')"
            @click="shortcutsOpen = true"
          >
            <UIcon name="i-pixelarticons-keyboard" class="size-4 shrink-0" aria-hidden="true" />
            <UiKbd aria-hidden="true">?</UiKbd>
          </GameAction>
        </div>
        <GameAction
          v-if="board && !isPracticeSession && !isFinished"
          class="action submit-board max-w-full gap-2 text-center [overflow-wrap:anywhere] max-[480px]:order-1 max-[480px]:min-h-11 max-[480px]:w-full"
          :variant="canSubmit ? 'board-primary' : 'board'"
          :class="{ ready: canSubmit }"
          :disabled="!canSubmit"
          :aria-busy="submitting || phase === 'reveal'"
          :aria-keyshortcuts="'Control+Enter Meta+Enter'"
          @click="submit"
        >
          {{ t(submitting || phase === 'reveal' ? 'Conferindo…' : 'Enviar cartela') }}
          <span v-if="!submitting && phase === 'play' && count < 9" class="ml-1.5 opacity-75 tabular-nums">({{ count }}/9)</span>
          <UiKbd v-if="canSubmit" aria-hidden="true" tone="accent">Ctrl+↵</UiKbd>
        </GameAction>
      </footer>
    </UiPanel>
    <AssistantPicker
      v-model:open="pickingAssistant"
      :initial="character"
      @confirm="confirmAssistant"
      @back="leavePicker"
    />
    <CountrySearch
      v-model:open="search"
      :countries="countries"
      :football="football"
      :used-codes="usedCodes"
      :row-clue="rows[currentRow]"
      :column-clue="columns[currentCol]"
      :has-current-answer="Boolean(cells[current])"
      :initial-query="initialSearchQuery"
      :on-close-focus="onSearchCloseFocus"
      @select="confirmCountry"
      @clear="clearCell(current)"
    />
    <ExitGame v-model:open="exitOpen" @leave="leaveGame" />
    <WinOrLose
      v-model:open="resultOpen"
      :titulo="t('Bingo!')"
      :texto="name ? t('{name}, você completou a cartela em {time}.', { name, time }) : t('Você completou a cartela em {time}.', { time })"
      :character="character"
      :primario="t(session?.modality === 'challenge' ? 'Novo desafio' : 'Jogar novamente')"
      :secundario="t('Voltar ao menu')"
      :ranking-to="rankingStatus === 'published' ? '/ranking' : undefined"
      :can-publish="rankingStatus === 'needs-name'"
      :curiosidade="victoryCuriosity"
      :can-share="Boolean(shareCardData)"
      :passport-note="passportVictoryNote"
      @primario="retry"
      @secundario="navigateTo('/')"
      @share="openShareDialog"
      @publish="resultOpen = false"
    />
    <ShareResultDialog v-model:open="shareOpen" :card="shareCardData" />
    <QuickSettingsDialog v-model:open="quickSettingsOpen" />
    <HowToPlayDialog v-model:open="helpOpen" />
  </main>
</template>
