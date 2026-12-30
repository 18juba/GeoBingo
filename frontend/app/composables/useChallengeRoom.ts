import { resolveChallengeDuel } from '~/utils/game-rules'
import type { ChallengeBoard, GameSession } from '#shared/game-contract'
import type { GameTheme } from '#shared/game-themes'

export interface UseChallengeRoomOptions {
  requestedChallenge: string
  shouldResume: boolean
  theme: Ref<GameTheme>
  playerName: Ref<string>
  session: ShallowRef<GameSession | undefined>
  board: ShallowRef<unknown>
  phase: Ref<'play' | 'reveal' | 'win' | 'loss'>
  loading: Ref<boolean>
  loadError: Ref<string>
  resumeUnavailable: Ref<boolean>
  isAlive: () => boolean
  preloadCatalog: () => Promise<void>
  loadBoard: (forceNew?: boolean) => Promise<void>
  isLobbyOpen: () => boolean
}

export function useChallengeRoom(options: UseChallengeRoomOptions) {
  const { t } = useI18n()
  const api = useGameApi()
  const { read: readStoredName, write: writeStoredName } = usePlayerName()

  const challengeRoom = shallowRef<ChallengeBoard | null>(null)
  const challengeActionPending = ref(false)
  const challengeActionError = ref('')
  const copiedChallengeCode = ref(false)
  const copiedChallengeLink = ref(false)
  const rematchPending = ref(false)

  let challengeRequest: AbortController | undefined
  let challengePollTimer: ReturnType<typeof setInterval> | undefined
  let challengePollInFlight = false
  let scoreboardIdlePolls = 0
  let progressTimer: ReturnType<typeof setTimeout> | undefined
  let lastSentProgress = -1
  let copyCodeTimer: ReturnType<typeof setTimeout> | undefined
  let copyLinkTimer: ReturnType<typeof setTimeout> | undefined

  const activeCode = computed(() =>
    options.session.value?.challengeCode || challengeRoom.value?.code || options.requestedChallenge,
  )

  const rematchCode = computed(() => challengeRoom.value?.rematchCode || '')

  const challengeShareUrl = computed(() => {
    const code = activeCode.value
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

  const opponentProgress = computed(() => {
    const opponent = challengeRoom.value?.participants.find(p => !p.isSelf)
    if (!opponent) return null
    return {
      name: opponent.playerName,
      filledCount: opponent.filledCount ?? 0,
      finished: opponent.finished,
    }
  })

  function stopChallengePolling() {
    if (challengePollTimer) {
      clearInterval(challengePollTimer)
      challengePollTimer = undefined
    }
  }

  function syncFromChallenge(room: ChallengeBoard) {
    if (room.theme !== options.theme.value) {
      options.theme.value = room.theme
    }
    const self = room.participants.find(p => p.isSelf)
    if (self?.playerName) {
      options.playerName.value = self.playerName
    } else if (!options.playerName.value) {
      options.playerName.value = readStoredName()
    }
  }

  async function pollChallengeTick(mode: 'lobby' | 'play' | 'scoreboard') {
    const code = activeCode.value
    if (!options.isAlive() || !code || challengePollInFlight) return
    if (typeof document !== 'undefined' && document.hidden) return
    challengePollInFlight = true
    try {
      const updated = await api.challenge(code)
      if (!options.isAlive()) return
      challengeRoom.value = updated
      syncFromChallenge(updated)
      if (mode === 'lobby') {
        if (updated.status === 'started') {
          stopChallengePolling()
          if (updated.joined && !options.board.value && !options.loading.value) {
            void options.loadBoard(true)
          }
        }
      } else if (mode === 'scoreboard') {
        if (updated.rematchCode) {
          stopChallengePolling()
        } else if (updated.participants.length >= 2 && updated.participants.every(p => p.finished)) {
          scoreboardIdlePolls++
          if (scoreboardIdlePolls >= 20) stopChallengePolling()
        }
      }
    } catch {
      // Transient network error: keep polling on next interval.
    } finally {
      challengePollInFlight = false
    }
  }

  function startChallengePolling(mode: 'lobby' | 'play' | 'scoreboard') {
    stopChallengePolling()
    if (!activeCode.value) return
    if (mode === 'scoreboard') scoreboardIdlePolls = 0
    const intervalMs = mode === 'lobby' ? 1500 : mode === 'play' ? 4000 : 3500
    challengePollTimer = setInterval(() => {
      void pollChallengeTick(mode)
    }, intervalMs)
  }

  function onChallengeVisibilityChange() {
    if (typeof document === 'undefined' || document.hidden || !activeCode.value || !challengeRoom.value) return
    if (options.isLobbyOpen() && challengeRoom.value.status === 'waiting') {
      void pollChallengeTick('lobby')
    } else if (options.phase.value === 'play' && options.session.value?.modality === 'challenge') {
      void pollChallengeTick('play')
    } else if ((options.phase.value === 'win' || options.phase.value === 'loss') && challengeRoom.value.participants.some(p => !p.finished)) {
      void pollChallengeTick('scoreboard')
    }
  }

  function scheduleProgressSync(filledCount: number) {
    const code = activeCode.value
    if (!code || options.session.value?.modality !== 'challenge' || options.phase.value !== 'play') return
    if (filledCount === lastSentProgress) return
    clearTimeout(progressTimer)
    progressTimer = setTimeout(() => {
      if (!options.isAlive() || options.phase.value !== 'play') return
      const bounded = Math.max(0, Math.min(9, filledCount))
      lastSentProgress = bounded
      void api.updateChallengeProgress(code, bounded).catch(() => {
        if (lastSentProgress === bounded) lastSentProgress = -1
      })
    }, 400)
  }

  async function initChallengeRoute() {
    if (!options.requestedChallenge) return
    stopChallengePolling()
    options.loading.value = true
    options.loadError.value = ''
    options.resumeUnavailable.value = false
    challengeActionError.value = ''
    challengeRequest?.abort()
    const controller = new AbortController()
    challengeRequest = controller
    try {
      const room = await api.challenge(options.requestedChallenge, controller.signal)
      if (!options.isAlive() || controller.signal.aborted) return
      challengeRoom.value = room
      syncFromChallenge(room)
      void options.preloadCatalog().catch(() => {})
      if (room.status === 'waiting') {
        options.loading.value = false
        startChallengePolling('lobby')
        return
      }
      if (options.shouldResume) {
        options.loading.value = false
        await options.loadBoard(false)
        return
      }
      if (room.joined) {
        options.loading.value = false
        await options.loadBoard(true)
        return
      }
      options.loading.value = false
    } catch (error) {
      if (!controller.signal.aborted) {
        const status = (error as { statusCode?: number }).statusCode
        options.loadError.value = status === 404
          ? 'Desafio não encontrado ou expirado.'
          : 'Não foi possível carregar a sala. Tente novamente.'
        options.loading.value = false
      }
    }
  }

  async function handleJoinChallenge(name: string) {
    if (!options.requestedChallenge || challengeActionPending.value) return
    challengeActionPending.value = true
    challengeActionError.value = ''
    try {
      writeStoredName(name)
      options.playerName.value = name
      const updated = await api.joinChallenge(options.requestedChallenge, name)
      if (!options.isAlive()) return
      challengeRoom.value = updated
      syncFromChallenge(updated)
      if (updated.status === 'started') {
        stopChallengePolling()
        void options.loadBoard(true)
      } else {
        startChallengePolling('lobby')
      }
    } catch (error) {
      if (options.isAlive()) {
        const status = (error as { statusCode?: number }).statusCode
        challengeActionError.value = status === 409
          ? 'Este desafio já tem dois jogadores.'
          : status === 400
            ? 'Informe um nome válido.'
            : 'Não foi possível entrar no desafio agora.'
      }
    } finally {
      if (options.isAlive()) challengeActionPending.value = false
    }
  }

  async function handleStartChallenge() {
    if (!options.requestedChallenge || challengeActionPending.value) return
    challengeActionPending.value = true
    challengeActionError.value = ''
    try {
      const updated = await api.startChallenge(options.requestedChallenge)
      if (!options.isAlive()) return
      challengeRoom.value = updated
      syncFromChallenge(updated)
      if (updated.status === 'started') {
        stopChallengePolling()
        void options.loadBoard(true)
      }
    } catch (error) {
      if (options.isAlive()) {
        const status = (error as { statusCode?: number }).statusCode
        challengeActionError.value = status === 409
          ? 'Aguarde outro jogador entrar na sala para iniciar.'
          : 'Não foi possível iniciar o desafio agora.'
      }
    } finally {
      if (options.isAlive()) challengeActionPending.value = false
    }
  }

  async function refreshChallengeScoreboard() {
    const code = activeCode.value
    if (!code) return
    try {
      const updated = await api.challenge(code)
      if (!options.isAlive()) return
      challengeRoom.value = updated
      syncFromChallenge(updated)
      if (!updated.rematchCode) {
        startChallengePolling('scoreboard')
      } else {
        stopChallengePolling()
      }
    } catch {
      // Non-blocking enhancement.
    }
  }

  async function handleRematchChallenge() {
    const code = activeCode.value
    if (!code || rematchPending.value) return
    rematchPending.value = true
    challengeActionError.value = ''
    try {
      const nextRoom = await api.rematchChallenge(code)
      if (!options.isAlive()) return
      stopChallengePolling()
      await navigateTo({ path: '/game', query: { d: nextRoom.code } })
    } catch {
      if (options.isAlive()) {
        challengeActionError.value = 'Não foi possível iniciar a revanche agora.'
      }
    } finally {
      if (options.isAlive()) rematchPending.value = false
    }
  }

  async function copyChallengeCode() {
    const code = activeCode.value
    if (!code || !import.meta.client) return
    try {
      await navigator.clipboard.writeText(code)
      copiedChallengeCode.value = true
      copiedChallengeLink.value = false
      clearTimeout(copyCodeTimer)
      clearTimeout(copyLinkTimer)
      copyCodeTimer = setTimeout(() => { copiedChallengeCode.value = false }, 2400)
    } catch {
      // Clipboard unavailable.
    }
  }

  async function copyChallengeLink() {
    const link = challengeShareUrl.value
    const code = activeCode.value
    if (!link || !code || !import.meta.client) return
    const host = (
      challengeRoom.value?.participants.find(p => p.isHost)?.playerName
      || challengeRoom.value?.participants.find(p => p.isSelf)?.playerName
      || options.playerName.value
    ).trim()
    const message = host
      ? t('{name} te desafiou no GeoBingo! Aceita a mesma cartela 3×3? #{code}', { name: host, code })
      : t('Te desafio no GeoBingo! Aceita a mesma cartela 3×3? #{code}', { code })
    try {
      await navigator.clipboard.writeText(`${message}\n${link}`)
      copiedChallengeLink.value = true
      copiedChallengeCode.value = false
      clearTimeout(copyLinkTimer)
      clearTimeout(copyCodeTimer)
      copyLinkTimer = setTimeout(() => { copiedChallengeLink.value = false }, 2400)
    } catch {
      if (navigator.share) {
        void navigator.share({ text: message, url: link }).catch(() => {})
      }
    }
  }

  function resetProgressTracking() {
    clearTimeout(progressTimer)
    lastSentProgress = -1
  }

  function dispose() {
    stopChallengePolling()
    challengeRequest?.abort()
    clearTimeout(progressTimer)
    clearTimeout(copyCodeTimer)
    clearTimeout(copyLinkTimer)
  }

  return {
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
    activeCode,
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
    dispose,
  }
}
