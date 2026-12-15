<script setup lang="ts">
const choiceStyle = 'flex min-h-12 flex-wrap items-center justify-between gap-2 rounded-md border-2 border-[#42465e] bg-[#242639] px-3.5 py-2.5 text-left text-[24px] aria-pressed:border-[#7fc2cd] aria-pressed:bg-[#273344] aria-pressed:text-[#a6e7f3] short-dialog:min-h-11 short-dialog:px-3 short-dialog:py-[7px]'
import { difficulties, themeLabels, visibleGameThemes } from '#shared/game-themes'
import type { GameDifficulty, GameTheme } from '#shared/game-themes'

const open = defineModel<boolean>('open', { required: true })
const { t } = useI18n()
const hasMultipleThemes = visibleGameThemes.length > 1
const step = ref<'theme' | 'mode'>(hasMultipleThemes ? 'theme' : 'mode')
const theme = ref<GameTheme>(visibleGameThemes[0] ?? 'geography')
const modality = ref<'daily' | 'practice'>('daily')
const difficulty = ref<GameDifficulty>('any')
const difficultyLabels = { any: 'Qualquer', easy: 'Fácil', medium: 'Média', hard: 'Difícil' }
const descriptions = { geography: 'Países do mundo', football_brasileirao: 'Clubes do Brasil', football_conmebol: 'Clubes sul-americanos' }
const title = computed(() => t(step.value === 'theme' ? 'Escolha um tema' : 'Como você quer jogar?'))
const pending = ref(false)
const heading = ref<HTMLElement>()
const message = ref('')
const api = useGameApi()

watch(open, value => {
  if (value) {
    step.value = hasMultipleThemes ? 'theme' : 'mode'
    message.value = ''
  }
})

async function setStep(value: typeof step.value) {
  step.value = value
  await nextTick()
  heading.value?.focus()
}

async function enter(resume = false) {
  if (pending.value) return
  pending.value = true
  message.value = ''
  try {
    const existing = resume ? await api.session(theme.value) : null
    const targetModality = existing?.modality ?? modality.value
    open.value = false
    await navigateTo({ path: '/game', query: {
      theme: theme.value, session: resume ? 'resume' : 'new', modality: targetModality,
      ...(targetModality === 'practice' && !resume ? { difficulty: difficulty.value } : {}),
    } })
  } catch {
    message.value = 'Não foi possível retomar a partida.'
  } finally {
    pending.value = false
  }
}
</script>

<template>
  <GameDialog v-model:open="open" :title="title"
    :description="title" >
    <section class="p-11 max-[600px]:px-[22px] max-[600px]:py-[26px] short-dialog:py-[clamp(16px,3.6svh,34px)] [&_:focus-visible]:outline-[3px] [&_:focus-visible]:outline-offset-[3px] [&_:focus-visible]:outline-[#a6e7f3] grid gap-[18px] short-dialog:gap-[clamp(8px,2svh,16px)]">
      <h2 class="text-[clamp(32px,4.1vw,57px)] leading-[1.05] font-normal short-dialog:text-[clamp(32px,6svh,48px)]" ref="heading" tabindex="-1">{{ title }}</h2>
      <template v-if="step === 'theme'">
        <div class="grid gap-2.5 short-dialog:gap-2" role="group" :aria-label="t('Tema')">
          <button v-for="option in visibleGameThemes" :key="option" :class="choiceStyle" type="button"
            :aria-pressed="theme === option" @click="theme = option">
            <strong class="text-[29px] font-normal short-dialog:text-[26px]">{{ t(themeLabels[option]) }}</strong><span class="text-[21px] text-[#bcbcca]">{{ t(descriptions[option]) }}</span>
          </button>
        </div>
        <div class="flex flex-wrap items-center gap-[18px] max-[600px]:gap-2 short-dialog:gap-x-3 short-dialog:gap-y-2">
          <GameAction variant="dialog-primary" type="button" @click="setStep('mode')">{{ t('Continuar') }}</GameAction>
          <GameAction variant="dialog" type="button" @click="open = false">{{ t('Voltar ao menu') }}</GameAction>
        </div>
      </template>
      <template v-else>
        <p v-if="hasMultipleThemes" class="text-[26px] text-[#7fc2cd]">{{ t(themeLabels[theme]) }}</p>
        <div class="grid grid-cols-2 gap-2.5 max-[450px]:grid-cols-1 short-dialog:gap-2" role="group" :aria-label="t('Modo de jogo')">
          <button :class="choiceStyle" type="button" :aria-pressed="modality === 'daily'" @click="modality = 'daily'">
            <strong class="text-[29px] font-normal short-dialog:text-[26px]">{{ t('Desafio diário') }}</strong><span class="text-[21px] text-[#bcbcca]">{{ t('Jogue a cartela de hoje') }}</span>
          </button>
          <button :class="choiceStyle" type="button" :aria-pressed="modality === 'practice'" @click="modality = 'practice'">
            <strong class="text-[29px] font-normal short-dialog:text-[26px]">{{ t('Treino') }}</strong><span class="text-[21px] text-[#bcbcca]">{{ t('Escolha a dificuldade') }}</span>
          </button>
        </div>
        <fieldset v-if="modality === 'practice'">
          <legend class="text-[26px] text-[#7fc2cd]">{{ t('Dificuldade') }}</legend>
          <div class="flex flex-wrap gap-2">
            <button v-for="option in difficulties" :key="option" :class="choiceStyle" type="button"
              :aria-pressed="difficulty === option" @click="difficulty = option">{{ t(difficultyLabels[option]) }}</button>
          </div>
        </fieldset>
        <p v-if="message" role="alert">{{ t(message) }}</p>
        <div class="flex flex-wrap items-center gap-[18px] max-[600px]:gap-2 short-dialog:gap-x-3 short-dialog:gap-y-2">
          <GameAction variant="dialog-primary" type="button" :disabled="pending" @click="enter()">{{ t(modality === 'practice' ? 'Começar treino' : 'Começar partida') }}</GameAction>
          <GameAction variant="dialog" type="button" :disabled="pending" @click="enter(true)">{{ t('Retomar partida') }}</GameAction>
          <GameAction v-if="hasMultipleThemes" variant="dialog" type="button" @click="setStep('theme')">{{ t('Voltar') }}</GameAction>
          <GameAction v-else variant="dialog" type="button" @click="open = false">{{ t('Voltar ao menu') }}</GameAction>
        </div>
      </template>
      <AccessibilityTools />
    </section>
  </GameDialog>
</template>
