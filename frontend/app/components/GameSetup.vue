<script setup lang="ts">
import { difficulties, themeLabels, visibleGameThemes } from '#shared/game-themes'
import type { GameDifficulty, GameTheme } from '#shared/game-themes'

const open = defineModel<boolean>('open', { required: true })
const { t } = useI18n()
const { restoreFocus } = useDialogFocus(open)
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
  <UModal v-model:open="open" :content="{ onCloseAutoFocus: restoreFocus }" :title="title"
    :description="title" :close="false" :ui="{ content: 'intro-shell', overlay: 'intro-overlay' }">
    <template #content>
      <section class="intro-content setup">
        <h2 ref="heading" tabindex="-1">{{ title }}</h2>
        <template v-if="step === 'theme'">
          <div class="choices" role="group" :aria-label="t('Tema')">
            <button v-for="option in visibleGameThemes" :key="option" class="choice" type="button"
              :aria-pressed="theme === option" @click="theme = option">
              <strong>{{ t(themeLabels[option]) }}</strong><span>{{ t(descriptions[option]) }}</span>
            </button>
          </div>
          <div class="intro-actions">
            <button class="intro-primary" type="button" @click="setStep('mode')">{{ t('Continuar') }}</button>
            <button class="intro-secondary" type="button" @click="open = false">{{ t('Voltar ao menu') }}</button>
          </div>
        </template>
        <template v-else>
          <p v-if="hasMultipleThemes" class="theme-label">{{ t(themeLabels[theme]) }}</p>
          <div class="choices modes" role="group" :aria-label="t('Modo de jogo')">
            <button class="choice" type="button" :aria-pressed="modality === 'daily'" @click="modality = 'daily'">
              <strong>{{ t('Desafio diário') }}</strong><span>{{ t('Jogue a cartela de hoje') }}</span>
            </button>
            <button class="choice" type="button" :aria-pressed="modality === 'practice'" @click="modality = 'practice'">
              <strong>{{ t('Treino') }}</strong><span>{{ t('Escolha a dificuldade') }}</span>
            </button>
          </div>
          <fieldset v-if="modality === 'practice'">
            <legend>{{ t('Dificuldade') }}</legend>
            <div class="difficulty">
              <button v-for="option in difficulties" :key="option" class="choice" type="button"
                :aria-pressed="difficulty === option" @click="difficulty = option">{{ t(difficultyLabels[option]) }}</button>
            </div>
          </fieldset>
          <p v-if="message" role="alert">{{ t(message) }}</p>
          <div class="intro-actions">
            <button class="intro-primary" type="button" :disabled="pending" @click="enter()">{{ t(modality === 'practice' ? 'Começar treino' : 'Começar partida') }}</button>
            <button class="intro-secondary" type="button" :disabled="pending" @click="enter(true)">{{ t('Retomar partida') }}</button>
            <button v-if="hasMultipleThemes" class="intro-secondary" type="button" @click="setStep('theme')">{{ t('Voltar') }}</button>
            <button v-else class="intro-secondary" type="button" @click="open = false">{{ t('Voltar ao menu') }}</button>
          </div>
        </template>
        <AccessibilityTools />
      </section>
    </template>
  </UModal>
</template>

<style scoped>
.setup {display:grid;gap:18px}
.setup h2 {margin:0}
.theme-label, legend {color:#7fc2cd;font-size:26px}
.choices {display:grid;gap:10px}
.modes {grid-template-columns:repeat(2,minmax(0,1fr))}
.choice {display:flex;flex-wrap:wrap;justify-content:space-between;align-items:center;gap:8px;min-height:48px;padding:10px 14px;border:2px solid #42465e;border-radius:6px;background:#242639;text-align:left;font-size:24px}
.choice[aria-pressed=true] {background:#273344;border-color:#7fc2cd;color:#a6e7f3}
.choice strong {font-size:29px;font-weight:400}
.choice span {color:#bcbcca;font-size:21px}
.difficulty {display:flex;gap:8px;flex-wrap:wrap}
@media(max-width:450px) {.modes {grid-template-columns:1fr}}
@media(max-height:760px) {
  .setup {gap:clamp(8px,2svh,16px)}
  .setup h2 {margin-bottom:0}
  .choices {gap:8px}
  .choice {padding:7px 12px;min-height:44px}
  .choice strong {font-size:26px}
}
</style>
