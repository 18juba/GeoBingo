<script setup lang="ts">
import { themeLabels, visibleGameThemes } from '#shared/game-themes'
import type { GameTheme } from '#shared/game-themes'

const theme = defineModel<GameTheme>({ required: true })
const { t } = useI18n()
const groupEl = ref<HTMLElement>()

function onKeydown(event: KeyboardEvent, index: number) {
  let next = index
  if (event.key === 'ArrowRight' || event.key === 'ArrowDown') next = (index + 1) % visibleGameThemes.length
  else if (event.key === 'ArrowLeft' || event.key === 'ArrowUp') next = (index - 1 + visibleGameThemes.length) % visibleGameThemes.length
  else if (event.key === 'Home') next = 0
  else if (event.key === 'End') next = visibleGameThemes.length - 1
  else return
  event.preventDefault()
  const option = visibleGameThemes[next]
  if (!option) return
  theme.value = option
  void nextTick(() => {
    groupEl.value?.querySelectorAll<HTMLButtonElement>('button')[next]?.focus()
  })
}
</script>

<template>
  <div v-if="visibleGameThemes.length > 1" ref="groupEl" class="theme-buttons flex flex-wrap gap-2" role="group" :aria-label="t('Tema')">
    <UiChip
      v-for="(option, index) in visibleGameThemes"
      :key="option"
      :active="theme === option"
      :aria-pressed="theme === option"
      :tabindex="theme === option ? 0 : -1"
      @click="theme = option"
      @keydown="onKeydown($event, index)"
    >
      {{ t(themeLabels[option]) }}
    </UiChip>
  </div>
</template>
