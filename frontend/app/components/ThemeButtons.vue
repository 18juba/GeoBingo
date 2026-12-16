<script setup lang="ts">
import { themeLabels, visibleGameThemes } from '#shared/game-themes'
import type { GameTheme } from '#shared/game-themes'

const theme = defineModel<GameTheme>({ required: true })
const { t } = useI18n()
</script>

<template>
  <div v-if="visibleGameThemes.length > 1" class="theme-buttons flex flex-wrap gap-2" role="group" :aria-label="t('Tema')">
    <UiChip
      v-for="option in visibleGameThemes"
      :key="option"
      :active="theme === option"
      :aria-pressed="theme === option"
      @click="theme = option"
    >
      {{ t(themeLabels[option]) }}
    </UiChip>
  </div>
</template>
