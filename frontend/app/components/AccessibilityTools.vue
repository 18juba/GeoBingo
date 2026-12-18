<script setup lang="ts">
import { moveFocusByArrow } from '~/utils/keyboard'

const { t } = useI18n()
const { settings, voiceSupported } = useGameSettings()
const { active, paused, last, readScreen, togglePause, stop, repeat } = useScreenReader()
const groupEl = ref<HTMLElement>()
type ToolKey = 'read' | 'pause' | 'stop' | 'repeat'
const focusedKey = ref<ToolKey>('read')

const enabledKeys = computed<ToolKey[]>(() => {
  const keys: ToolKey[] = []
  if (voiceSupported.value) keys.push('read')
  if (active.value) keys.push('pause', 'stop')
  if (voiceSupported.value && last.value.length) keys.push('repeat')
  return keys
})

const activeTabKey = computed<ToolKey | null>(() => {
  if (enabledKeys.value.includes(focusedKey.value)) return focusedKey.value
  return enabledKeys.value[0] ?? null
})

function onGroupKeydown(event: KeyboardEvent) {
  const moved = moveFocusByArrow(event, groupEl.value, { orientation: 'horizontal' })
  const key = moved?.dataset.tool as ToolKey | undefined
  if (key) focusedKey.value = key
}
</script>
<template>
  <div v-if="settings.voice"
    class="accessibility-tools flex flex-wrap items-center justify-center gap-2 border-t border-[var(--color-border-subtle)] bg-[var(--color-surface)] p-2 font-sans text-[18px] leading-[1.2] text-[var(--color-ink)] max-[600px]:gap-1.5"
    data-reader-tools>
    <div ref="groupEl" class="flex flex-wrap justify-center gap-1.5" role="group" :aria-label="t('Leitura da tela')" @keydown="onGroupKeydown">
      <GameAction data-tool="read" variant="secondary" size="sm" :disabled="!voiceSupported" :tabindex="!voiceSupported ? undefined : (activeTabKey === 'read' ? 0 : -1)" @focus="focusedKey = 'read'" @click="readScreen">{{ t('Ler tela') }}</GameAction>
      <GameAction data-tool="pause" variant="secondary" size="sm" :disabled="!active" :aria-pressed="paused" :tabindex="!active ? undefined : (activeTabKey === 'pause' ? 0 : -1)" @focus="focusedKey = 'pause'" @click="togglePause">{{ t(paused ? 'Continuar leitura' : 'Pausar') }}</GameAction>
      <GameAction data-tool="stop" variant="secondary" size="sm" :disabled="!active" :tabindex="!active ? undefined : (activeTabKey === 'stop' ? 0 : -1)" @focus="focusedKey = 'stop'" @click="stop">{{ t('Parar') }}</GameAction>
      <GameAction data-tool="repeat" variant="secondary" size="sm" :disabled="!voiceSupported || !last.length" :tabindex="!voiceSupported || !last.length ? undefined : (activeTabKey === 'repeat' ? 0 : -1)" @focus="focusedKey = 'repeat'" @click="repeat">{{ t('Repetir') }}</GameAction>
    </div>
    <span v-if="!voiceSupported" class="font-[var(--font-body)] text-[13px] text-[var(--color-ink-muted)]">{{ t('Voz indisponível neste navegador.') }}</span>
  </div>
</template>
