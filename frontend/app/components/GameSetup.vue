<script setup lang="ts">
import { isChallengeCode, sessionSlot } from '#shared/game-contract'
import type { GameModality, GameSession } from '#shared/game-contract'
import { difficulties, themeLabels, visibleGameThemes } from '#shared/game-themes'
import type { GameDifficulty, GameTheme } from '#shared/game-themes'
import { difficultyBadgeTone, difficultyLabelKey } from '~/utils/game-rules'
import { moveFocusByArrow } from '~/utils/keyboard'
import { formatLocaleShortDate } from '~/utils/share'

const choiceStyle = 'flex min-h-14 cursor-pointer flex-col items-center justify-center rounded-lg border-2 border-[#42465e] bg-[var(--color-surface-card)] px-4 py-3 text-center hover:border-[#626b96] focus-visible:outline-[3px] focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)] aria-checked:border-[var(--color-accent)] aria-checked:bg-[var(--color-accent-bg)] aria-checked:text-[var(--color-accent-soft)] motion-safe:transition-[background-color,border-color,color] motion-safe:duration-150 short-dialog:min-h-11 short-dialog:px-3 short-dialog:py-2'
const difficultyTones: Record<GameDifficulty, 'neutral' | 'success' | 'warning' | 'danger'> = {
  any: 'neutral',
  easy: 'success',
  medium: 'warning',
  hard: 'danger',
}

const open = defineModel<boolean>('open', { required: true })
const { t, locale } = useI18n()
const { read: readStoredName } = usePlayerName()
const hasMultipleThemes = visibleGameThemes.length > 1
const step = ref<'theme' | 'mode'>(hasMultipleThemes ? 'theme' : 'mode')
const theme = ref<GameTheme>(visibleGameThemes[0] ?? 'geography')
const modality = ref<GameModality>('daily')
const difficulty = ref<GameDifficulty>('any')
const challengeInput = ref('')
const modalities = ['daily', 'practice', 'challenge'] as const
const difficultyLabels = { any: 'Qualquer', easy: 'Fácil', medium: 'Média', hard: 'Difícil' }
const descriptions = { geography: 'Países do mundo', football_brasileirao: 'Clubes do Brasil', football_conmebol: 'Clubes sul-americanos' }
const title = computed(() => t(step.value === 'theme' ? 'Escolha um tema' : 'Nova partida'))
const description = computed(() => t(step.value === 'theme' ? 'Selecione o tema da partida.' : 'Escolha entre desafio diário, treino ou desafio entre amigos.'))
const pending = ref(false)
const heading = ref<HTMLElement>()
const contentEl = ref<HTMLElement>()
const themeActionsEl = ref<HTMLElement>()
const modeActionsEl = ref<HTMLElement>()
const message = ref('')
const activeSession = shallowRef<GameSession | null>(null)
const api = useGameApi()
const { track } = useFunnelMetrics()
const { dailyDate, dailyDifficulty, todayScore, countdown } = useDailyBoardStatus()
const formattedTodayDate = computed(() => formatLocaleShortDate(dailyDate.value, locale.value))
const dailyDifficultyText = computed(() => {
  const key = difficultyLabelKey(dailyDifficulty.value)
  return key ? t(key) : ''
})
const showsResult = computed(() => modality.value === 'daily' && theme.value === 'geography' && todayScore.value !== null)
const primaryLabel = computed(() => {
  if (modality.value === 'practice') return 'Começar treino'
  if (modality.value === 'challenge') return challengeInput.value.trim() ? 'Entrar no desafio' : 'Criar desafio'
  if (showsResult.value) return 'Ver resultado'
  return activeSession.value ? 'Retomar partida' : 'Começar partida'
})
let sessionProbe: AbortController | undefined

async function checkActiveSession() {
  sessionProbe?.abort()
  const controller = new AbortController()
  sessionProbe = controller
  activeSession.value = null
  try {
    const existing = await api.session(theme.value, modality.value, controller.signal)
    // Yesterday's unfinished board must not take the place of today's.
    const outdated = existing.official && existing.board.date !== dailyDate.value
    if (!controller.signal.aborted && !existing.finished && !outdated) activeSession.value = existing
  } catch {
    // 404 or offline simply hides the resume button.
  }
}

watch(open, value => {
  if (value) {
    step.value = hasMultipleThemes ? 'theme' : 'mode'
    message.value = ''
    challengeInput.value = ''
    if (step.value === 'mode') void checkActiveSession()
  } else {
    sessionProbe?.abort()
  }
})

watch([theme, modality], () => {
  if (open.value && step.value === 'mode') void checkActiveSession()
})

onBeforeUnmount(() => sessionProbe?.abort())

function focusCurrentChoice() {
  const target = contentEl.value?.querySelector<HTMLButtonElement>('[role="radio"][aria-checked="true"]')
  if (target) target.focus()
  else heading.value?.focus()
}

async function setStep(value: typeof step.value) {
  step.value = value
  if (value === 'mode') void checkActiveSession()
  await nextTick()
  focusCurrentChoice()
}

function focusRadioGroup(groupSelector: string): boolean {
  const target = contentEl.value?.querySelector<HTMLButtonElement>(`${groupSelector} [role="radio"][aria-checked="true"]`)
    ?? contentEl.value?.querySelector<HTMLButtonElement>(`${groupSelector} [role="radio"]`)
  if (!target) return false
  target.focus()
  return true
}

function focusChallengeInput(): boolean {
  const input = contentEl.value?.querySelector<HTMLInputElement>('#challenge-code-input')
  if (!input) return false
  input.focus()
  return true
}

function focusActions(container: HTMLElement | undefined): boolean {
  const primary = container?.querySelector<HTMLButtonElement>('button[type="submit"]:not(:disabled)')
    ?? container?.querySelector<HTMLButtonElement>('button:not(:disabled)')
  if (!primary) return false
  primary.focus()
  return true
}

function moveVertical(direction: 1 | -1, section: 'theme' | 'mode' | 'difficulty' | 'challenge' | 'actions') {
  if (step.value === 'theme') {
    if (section === 'theme' && direction === 1) focusActions(themeActionsEl.value)
    else if (section === 'actions' && direction === -1) focusRadioGroup('[data-group="theme"]')
    return
  }
  const order: ('mode' | 'difficulty' | 'challenge' | 'actions')[] = ['mode']
  if (contentEl.value?.querySelector('[data-group="difficulty"]')) order.push('difficulty')
  if (contentEl.value?.querySelector('#challenge-code-input')) order.push('challenge')
  order.push('actions')
  const idx = order.indexOf(section as 'mode' | 'difficulty' | 'challenge' | 'actions')
  const next = order[idx + direction]
  if (!next) return
  if (next === 'mode') focusRadioGroup('[data-group="mode"]')
  else if (next === 'difficulty') focusRadioGroup('[data-group="difficulty"]')
  else if (next === 'challenge') focusChallengeInput()
  else focusActions(modeActionsEl.value)
}

function moveThemeRadio(event: KeyboardEvent) {
  if (event.key === 'Enter') {
    event.preventDefault()
    void setStep('mode')
    return
  }
  const index = visibleGameThemes.indexOf(theme.value)
  if (event.key === 'ArrowDown') {
    event.preventDefault()
    if (index === visibleGameThemes.length - 1) {
      moveVertical(1, 'theme')
      return
    }
    theme.value = visibleGameThemes[index + 1]!
    void nextTick(() => focusRadioGroup('[data-group="theme"]'))
  } else if (event.key === 'ArrowUp') {
    event.preventDefault()
    if (index <= 0) return
    theme.value = visibleGameThemes[index - 1]!
    void nextTick(() => focusRadioGroup('[data-group="theme"]'))
  } else if (event.key === 'Home') {
    event.preventDefault()
    theme.value = visibleGameThemes[0]!
    void nextTick(() => focusRadioGroup('[data-group="theme"]'))
  } else if (event.key === 'End') {
    event.preventDefault()
    theme.value = visibleGameThemes[visibleGameThemes.length - 1]!
    void nextTick(() => focusRadioGroup('[data-group="theme"]'))
  }
}

function moveRadio<T extends string>(
  event: KeyboardEvent,
  items: readonly T[],
  current: T,
  set: (value: T) => void,
  section: 'mode' | 'difficulty',
) {
  if (event.key === 'Enter') {
    event.preventDefault()
    void enter()
    return
  }
  if (event.key === 'ArrowDown') {
    event.preventDefault()
    moveVertical(1, section)
    return
  }
  if (event.key === 'ArrowUp') {
    event.preventDefault()
    moveVertical(-1, section)
    return
  }
  let nextIndex = -1
  const index = items.indexOf(current)
  if (event.key === 'ArrowRight') nextIndex = (index + 1) % items.length
  else if (event.key === 'ArrowLeft') nextIndex = (index - 1 + items.length) % items.length
  else if (event.key === 'Home') nextIndex = 0
  else if (event.key === 'End') nextIndex = items.length - 1
  else return
  event.preventDefault()
  set(items[nextIndex]!)
  const group = (event.currentTarget as HTMLElement).parentElement
  void nextTick(() => {
    group?.querySelector<HTMLButtonElement>('[aria-checked="true"]')?.focus()
  })
}

function onChallengeInputKeydown(event: KeyboardEvent) {
  if (event.key === 'ArrowDown') {
    event.preventDefault()
    moveVertical(1, 'challenge')
  } else if (event.key === 'ArrowUp') {
    event.preventDefault()
    moveVertical(-1, 'challenge')
  }
}

function onActionsKeydown(event: KeyboardEvent, container: HTMLElement | undefined) {
  if (event.key === 'ArrowUp') {
    event.preventDefault()
    moveVertical(-1, 'actions')
    return
  }
  moveFocusByArrow(event, container, { orientation: 'horizontal' })
}

async function enter(resume = false) {
  if (pending.value) return
  pending.value = true
  message.value = ''
  try {
    if (modality.value === 'challenge' && !resume) {
      const typed = challengeInput.value.trim().toUpperCase().replace(/[^A-Z0-9]/g, '')
      let code = typed
      if (code) {
        if (!isChallengeCode(code)) {
          message.value = 'Código de desafio inválido.'
          return
        }
      } else {
        const storedName = readStoredName()
        const created = await api.createChallenge(theme.value, difficulty.value, storedName || undefined)
        track('challenge_created', { theme: theme.value, modality: 'challenge' })
        code = created.code
        if (import.meta.client) {
          const shareUrl = `${window.location.origin}/game?d=${encodeURIComponent(code)}`
          const inviteText = storedName
            ? t('{name} te desafiou no GeoBingo! Aceita a mesma cartela 3×3? #{code}', { name: storedName, code })
            : t('Te desafio no GeoBingo! Aceita a mesma cartela 3×3? #{code}', { code })
          void navigator.clipboard?.writeText(`${inviteText}\n${shareUrl}`).catch(() => {})
        }
      }
      open.value = false
      await navigateTo({
        path: '/game',
        query: { d: code },
      })
      return
    }
    open.value = false
    const existing = resume || modality.value === 'daily' ? activeSession.value : null
    if (existing?.challengeCode) {
      await navigateTo({ path: '/game', query: { d: existing.challengeCode, session: 'challenge' } })
      return
    }
    await navigateTo({
      path: '/game',
      query: {
        theme: theme.value,
        modality: existing?.modality ?? modality.value,
        ...(existing ? { session: sessionSlot(existing) } : showsResult.value ? { session: 'daily' } : {}),
        ...(existing && !existing.official && existing.board.date ? { date: existing.board.date } : {}),
        ...(modality.value === 'practice' && !existing ? { difficulty: difficulty.value } : {}),
      },
    })
  } catch {
    message.value = modality.value === 'challenge' && !resume
      ? 'Não foi possível criar o desafio agora.'
      : 'Não foi possível retomar a partida.'
  } finally {
    pending.value = false
  }
}
</script>

<template>
  <GameDialog v-model:open="open" :title="title" :description="description" :close-label="t('Voltar ao menu')" size="lg" flow @after:enter="focusCurrentChoice">
    <section ref="contentEl" class="dialog-scroll grid min-h-0 gap-5 overflow-auto px-9 pt-6 pb-7 max-[600px]:px-5 max-[600px]:py-5 short-dialog:gap-3.5 short-dialog:py-4">
      <div class="grid gap-1">
        <h2 ref="heading" tabindex="-1" class="text-[clamp(34px,4.2vw,50px)] leading-[1.05] font-normal focus:outline-none short-dialog:text-[clamp(30px,5.6svh,44px)]">{{ title }}</h2>
        <p v-if="hasMultipleThemes && step === 'mode'" class="text-[22px] text-[var(--color-accent)]">{{ t(themeLabels[theme]) }}</p>
      </div>

      <form v-if="step === 'theme'" class="grid gap-5 short-dialog:gap-3.5" @submit.prevent="setStep('mode')">
        <div data-group="theme" class="grid gap-2.5" role="radiogroup" :aria-label="t('Tema')">
          <button v-for="option in visibleGameThemes" :key="option" :class="choiceStyle" type="button"
            role="radio" :aria-checked="theme === option" :tabindex="theme === option ? 0 : -1"
            @click="theme = option"
            @keydown="moveThemeRadio">
            <span class="text-[27px] leading-[1.1] short-dialog:text-[24px]">{{ t(themeLabels[option]) }}</span>
            <span class="font-body text-[14px] text-[var(--color-ink-muted)]">{{ t(descriptions[option]) }}</span>
          </button>
        </div>
        <div ref="themeActionsEl" class="flex flex-wrap items-center gap-3 pt-1" @keydown="onActionsKeydown($event, themeActionsEl)">
          <GameAction variant="dialog-primary" type="submit" class="gap-2 whitespace-nowrap">
            {{ t('Continuar') }}
            <UiKbd aria-hidden="true" tone="accent">↵</UiKbd>
          </GameAction>
          <GameAction variant="dialog" type="button" class="gap-2 whitespace-nowrap" @click="open = false">
            {{ t('Cancelar') }}
            <UiKbd aria-hidden="true">Esc</UiKbd>
          </GameAction>
        </div>
      </form>

      <form v-else class="grid gap-5 short-dialog:gap-3.5" @submit.prevent="enter()">
        <div data-group="mode" class="grid grid-cols-3 gap-2.5 max-[520px]:grid-cols-1" role="radiogroup" :aria-label="t('Modo de jogo')">
          <button :class="choiceStyle" type="button" role="radio"
            :aria-checked="modality === 'daily'" :tabindex="modality === 'daily' ? 0 : -1"
            @click="modality = 'daily'"
            @keydown="moveRadio($event, modalities, modality, v => modality = v, 'mode')">
            <span class="text-[25px] leading-[1.1] short-dialog:text-[22px]">{{ t('Desafio diário') }}</span>
          </button>
          <button :class="choiceStyle" type="button" role="radio"
            :aria-checked="modality === 'practice'" :tabindex="modality === 'practice' ? 0 : -1"
            @click="modality = 'practice'"
            @keydown="moveRadio($event, modalities, modality, v => modality = v, 'mode')">
            <span class="text-[25px] leading-[1.1] short-dialog:text-[22px]">{{ t('Treino') }}</span>
          </button>
          <button :class="choiceStyle" type="button" role="radio"
            :aria-checked="modality === 'challenge'" :tabindex="modality === 'challenge' ? 0 : -1"
            @click="modality = 'challenge'"
            @keydown="moveRadio($event, modalities, modality, v => modality = v, 'mode')">
            <span class="text-[25px] leading-[1.1] short-dialog:text-[22px]">{{ t('Desafiar amigo') }}</span>
          </button>
        </div>

        <div
          v-if="modality === 'daily'"
          class="flex flex-wrap items-center gap-x-3 gap-y-2 text-[22px] leading-none text-[var(--color-ink-soft)] tabular-nums"
        >
          <span class="inline-flex items-center gap-1.5">
            <UIcon name="i-pixelarticons-calendar" class="size-5 shrink-0 text-[var(--color-accent)]" aria-hidden="true" />
            <span>{{ formattedTodayDate }}</span>
          </span>
          <UiBadge
            v-if="dailyDifficultyText"
            :tone="difficultyBadgeTone(dailyDifficulty)"
            size="md"
            class="!px-2.5 !py-1 !text-[20px] !leading-none"
          >
            {{ dailyDifficultyText }}
          </UiBadge>
          <span
            v-if="countdown"
            class="inline-flex items-center gap-1.5 text-[var(--color-ink-muted)]"
            :title="t('Próxima em {time}', { time: countdown })"
            :aria-label="t('Próxima em {time}', { time: countdown })"
          >
            <UIcon name="i-pixelarticons-clock" class="size-5 shrink-0 text-[var(--color-accent)]" aria-hidden="true" />
            <span>{{ countdown }}</span>
          </span>
          <span
            v-if="showsResult"
            class="inline-flex items-center gap-1 text-[var(--color-success-ink)]"
            :title="t('Cartela de hoje concluída')"
          >
            <UIcon name="i-pixelarticons-check" class="size-5 shrink-0" aria-hidden="true" />
            <span>{{ todayScore }}/9</span>
          </span>
        </div>

        <fieldset v-if="modality === 'practice' || (modality === 'challenge' && !challengeInput.trim())" class="grid gap-2">
          <legend class="text-[22px] text-[var(--color-accent)]">{{ t('Dificuldade') }}</legend>
          <div data-group="difficulty" class="flex flex-wrap gap-2" role="radiogroup" :aria-label="t('Dificuldade')">
            <UiChip
              v-for="option in difficulties"
              :key="option"
              :tone="difficultyTones[option]"
              :active="difficulty === option"
              role="radio"
              :aria-checked="difficulty === option"
              :tabindex="difficulty === option ? 0 : -1"
              @click="difficulty = option"
              @keydown="moveRadio($event, difficulties, difficulty, v => difficulty = v, 'difficulty')"
            >
              {{ t(difficultyLabels[option]) }}
            </UiChip>
          </div>
        </fieldset>

        <div v-if="modality === 'challenge'" class="grid gap-1.5">
          <label for="challenge-code-input" class="text-[20px] text-[var(--color-accent)]">{{ t('Código do amigo (opcional)') }}</label>
          <UiInput
            id="challenge-code-input"
            v-model="challengeInput"
            size="sm"
            maxlength="16"
            autocomplete="off"
            spellcheck="false"
            :placeholder="t('Deixe vazio para criar novo link')"
            wrapper-class="!border-[#42465e] focus-within:!border-[var(--color-accent)]"
            class="tracking-[0.06em] uppercase placeholder:normal-case placeholder:tracking-normal"
            @keydown="onChallengeInputKeydown"
          />
        </div>

        <UiNotice v-if="message" tone="danger">{{ t(message) }}</UiNotice>

        <div ref="modeActionsEl" class="flex flex-wrap items-center gap-3 pt-1 max-[600px]:gap-2" @keydown="onActionsKeydown($event, modeActionsEl)">
          <GameAction variant="dialog-primary" type="submit" class="gap-2 whitespace-nowrap" :disabled="pending">
            {{ t(primaryLabel) }}
            <UiKbd aria-hidden="true" tone="accent">↵</UiKbd>
          </GameAction>
          <GameAction v-if="activeSession && modality !== 'daily'" variant="secondary" type="button" class="whitespace-nowrap" :disabled="pending" @click="enter(true)">
            {{ t('Retomar partida') }}
          </GameAction>
          <GameAction v-if="hasMultipleThemes" variant="dialog" type="button" class="whitespace-nowrap" @click="setStep('theme')">{{ t('Voltar') }}</GameAction>
        </div>
      </form>
    </section>
  </GameDialog>
</template>
