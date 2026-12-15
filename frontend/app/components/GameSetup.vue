<script setup lang="ts">
import { isChallengeCode } from '#shared/game-contract'
import type { GameModality } from '#shared/game-contract'
import { difficulties, themeLabels, visibleGameThemes } from '#shared/game-themes'
import type { GameDifficulty, GameTheme } from '#shared/game-themes'

const choiceStyle = 'flex min-h-14 cursor-pointer flex-col items-center justify-center rounded-lg border-2 border-[#42465e] bg-[#242639] px-4 py-3 text-center hover:border-[#626b96] focus-visible:outline-[3px] focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)] aria-checked:border-[var(--color-accent)] aria-checked:bg-[#273344] aria-checked:text-[var(--color-accent-soft)] motion-safe:transition-[background-color,border-color,color] motion-safe:duration-150 short-dialog:min-h-11 short-dialog:px-3 short-dialog:py-2'
const pillBase = 'min-h-11 cursor-pointer rounded-md border-2 px-3.5 py-1.5 text-[22px] leading-[1.1] focus-visible:outline-[3px] focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)] motion-safe:transition-[background-color,border-color,color] motion-safe:duration-150'
const difficultyStyles: Record<GameDifficulty, string> = {
  any: 'border-[#42465e] bg-[#242639] text-[var(--color-ink)] hover:border-[#626b96] aria-checked:border-[var(--color-accent)] aria-checked:bg-[#273344] aria-checked:text-[var(--color-accent-soft)]',
  easy: 'border-[#476640] bg-[#242639] text-[#cce6c1] hover:border-[#78ab59] aria-checked:border-[#78ab59] aria-checked:bg-[#223828] aria-checked:text-[#c5f1b4]',
  medium: 'border-[#786534] bg-[#242639] text-[#ebd999] hover:border-[#e0b84c] aria-checked:border-[#e0b84c] aria-checked:bg-[#3a311c] aria-checked:text-[#f6de8a]',
  hard: 'border-[#75434c] bg-[#242639] text-[#f0c0c4] hover:border-[#e57373] aria-checked:border-[#f29999] aria-checked:bg-[#512832] aria-checked:text-[#ffc7c7]',
}

const open = defineModel<boolean>('open', { required: true })
const { t } = useI18n()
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
const message = ref('')
const resumeModality = ref<GameModality | null>(null)
const resumeChallengeCode = ref('')
const api = useGameApi()
let sessionProbe: AbortController | undefined

async function checkActiveSession() {
  sessionProbe?.abort()
  const controller = new AbortController()
  sessionProbe = controller
  resumeModality.value = null
  resumeChallengeCode.value = ''
  try {
    const existing = await api.session(theme.value, controller.signal)
    if (!controller.signal.aborted && !existing.finished) {
      resumeModality.value = existing.modality
      resumeChallengeCode.value = existing.challengeCode || ''
    }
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

watch(theme, () => {
  if (open.value && step.value === 'mode') void checkActiveSession()
})

onBeforeUnmount(() => sessionProbe?.abort())

async function setStep(value: typeof step.value) {
  step.value = value
  if (value === 'mode') void checkActiveSession()
  await nextTick()
  heading.value?.focus()
}

function moveRadio<T extends string>(event: KeyboardEvent, items: readonly T[], current: T, set: (value: T) => void) {
  let delta = 0
  if (event.key === 'ArrowRight' || event.key === 'ArrowDown') delta = 1
  else if (event.key === 'ArrowLeft' || event.key === 'ArrowUp') delta = -1
  else return
  event.preventDefault()
  const index = items.indexOf(current)
  const next = items[(index + delta + items.length) % items.length]!
  set(next)
  const group = (event.currentTarget as HTMLElement).parentElement
  void nextTick(() => {
    group?.querySelector<HTMLButtonElement>('[aria-checked="true"]')?.focus()
  })
}

async function enter(resume = false) {
  if (pending.value) return
  pending.value = true
  message.value = ''
  try {
    const targetModality = resume ? (resumeModality.value ?? modality.value) : modality.value
    if (targetModality === 'challenge' && !resume) {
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
        code = created.code
        if (import.meta.client) {
          const shareUrl = `${window.location.origin}/game?theme=${encodeURIComponent(theme.value)}&challenge=${encodeURIComponent(code)}`
          void navigator.clipboard?.writeText(shareUrl).catch(() => {})
        }
      }
      open.value = false
      await navigateTo({
        path: '/game',
        query: { theme: theme.value, modality: 'challenge', challenge: code },
      })
      return
    }
    open.value = false
    await navigateTo({
      path: '/game',
      query: {
        theme: theme.value,
        session: resume ? 'resume' : 'new',
        modality: targetModality,
        ...(targetModality === 'practice' && !resume ? { difficulty: difficulty.value } : {}),
        ...(targetModality === 'challenge' && resume && resumeChallengeCode.value ? { challenge: resumeChallengeCode.value } : {}),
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
  <GameDialog v-model:open="open" :title="title" :description="description" flow>
    <div class="modal-navigation">
      <ModalDismiss :label="t('Voltar ao menu')" close @dismiss="open = false" />
    </div>
    <section class="dialog-scroll grid min-h-0 gap-5 overflow-auto px-9 pt-6 pb-7 max-[600px]:px-5 max-[600px]:py-5 short-dialog:gap-3.5 short-dialog:py-4">
      <div class="grid gap-1">
        <h2 ref="heading" tabindex="-1" class="text-[clamp(34px,4.2vw,50px)] leading-[1.05] font-normal focus:outline-none short-dialog:text-[clamp(30px,5.6svh,44px)]">{{ title }}</h2>
        <p v-if="hasMultipleThemes && step === 'mode'" class="text-[22px] text-[var(--color-accent)]">{{ t(themeLabels[theme]) }}</p>
      </div>

      <template v-if="step === 'theme'">
        <div class="grid gap-2.5" role="radiogroup" :aria-label="t('Tema')">
          <button v-for="option in visibleGameThemes" :key="option" :class="choiceStyle" type="button"
            role="radio" :aria-checked="theme === option" :tabindex="theme === option ? 0 : -1"
            @click="theme = option"
            @keydown="moveRadio($event, visibleGameThemes, theme, v => theme = v)">
            <span class="text-[27px] leading-[1.1] short-dialog:text-[24px]">{{ t(themeLabels[option]) }}</span>
            <span class="font-[var(--font-body)] text-[14px] text-[var(--color-ink-muted)]">{{ t(descriptions[option]) }}</span>
          </button>
        </div>
        <div class="flex flex-wrap items-center gap-3 pt-1">
          <GameAction variant="dialog-primary" type="button" @click="setStep('mode')">{{ t('Continuar') }}</GameAction>
          <GameAction variant="dialog" type="button" @click="open = false">{{ t('Cancelar') }}</GameAction>
        </div>
      </template>

      <template v-else>
        <div class="grid grid-cols-3 gap-2.5 max-[520px]:grid-cols-1" role="radiogroup" :aria-label="t('Modo de jogo')">
          <button :class="choiceStyle" type="button" role="radio"
            :aria-checked="modality === 'daily'" :tabindex="modality === 'daily' ? 0 : -1"
            @click="modality = 'daily'"
            @keydown="moveRadio($event, modalities, modality, v => modality = v)">
            <span class="text-[25px] leading-[1.1] short-dialog:text-[22px]">{{ t('Desafio diário') }}</span>
          </button>
          <button :class="choiceStyle" type="button" role="radio"
            :aria-checked="modality === 'practice'" :tabindex="modality === 'practice' ? 0 : -1"
            @click="modality = 'practice'"
            @keydown="moveRadio($event, modalities, modality, v => modality = v)">
            <span class="text-[25px] leading-[1.1] short-dialog:text-[22px]">{{ t('Treino') }}</span>
          </button>
          <button :class="choiceStyle" type="button" role="radio"
            :aria-checked="modality === 'challenge'" :tabindex="modality === 'challenge' ? 0 : -1"
            @click="modality = 'challenge'"
            @keydown="moveRadio($event, modalities, modality, v => modality = v)">
            <span class="text-[25px] leading-[1.1] short-dialog:text-[22px]">{{ t('Desafiar amigo') }}</span>
          </button>
        </div>

        <fieldset v-if="modality === 'practice' || (modality === 'challenge' && !challengeInput.trim())" class="grid gap-2">
          <legend class="text-[22px] text-[var(--color-accent)]">{{ t('Dificuldade') }}</legend>
          <div class="flex flex-wrap gap-2" role="radiogroup" :aria-label="t('Dificuldade')">
            <button v-for="option in difficulties" :key="option" :class="[pillBase, difficultyStyles[option]]" type="button"
              role="radio" :aria-checked="difficulty === option" :tabindex="difficulty === option ? 0 : -1"
              @click="difficulty = option"
              @keydown="moveRadio($event, difficulties, difficulty, v => difficulty = v)">
              {{ t(difficultyLabels[option]) }}
            </button>
          </div>
        </fieldset>

        <div v-if="modality === 'challenge'" class="grid gap-1.5">
          <label for="challenge-code-input" class="text-[20px] text-[var(--color-accent)]">{{ t('Código do amigo (opcional)') }}</label>
          <input
            id="challenge-code-input"
            v-model="challengeInput"
            maxlength="16"
            autocomplete="off"
            spellcheck="false"
            :placeholder="t('Deixe vazio para criar novo link')"
            class="min-h-11 rounded-md border-2 border-[#42465e] bg-[var(--color-surface-input)] px-3.5 py-1.5 text-[22px] tracking-[0.06em] text-white uppercase placeholder:normal-case placeholder:tracking-normal placeholder:text-[#9599af] focus:border-[var(--color-accent)] focus:outline-none focus-visible:outline-[3px] focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)]"
          >
        </div>

        <p v-if="message" role="alert" class="font-[var(--font-body)] text-[15px] text-[var(--color-danger-ink)]">{{ t(message) }}</p>

        <div class="flex flex-wrap items-center gap-3 pt-1 max-[600px]:gap-2">
          <GameAction variant="dialog-primary" type="button" :disabled="pending" @click="enter()">
            {{ t(modality === 'practice' ? 'Começar treino' : modality === 'challenge' ? (challengeInput.trim() ? 'Entrar no desafio' : 'Criar desafio') : 'Começar partida') }}
          </GameAction>
          <GameAction v-if="resumeModality" variant="secondary" type="button" :disabled="pending" @click="enter(true)">
            {{ t('Retomar partida') }}
          </GameAction>
          <GameAction v-if="hasMultipleThemes" variant="dialog" type="button" @click="setStep('theme')">{{ t('Voltar') }}</GameAction>
        </div>
      </template>
    </section>
    <AccessibilityTools />
  </GameDialog>
</template>
