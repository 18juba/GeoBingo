<script setup lang="ts">
import { themeLabels, visibleGameThemes } from '#shared/game-themes'
import type { GameTheme } from '#shared/game-themes'

const theme = defineModel<GameTheme>({ required: true })
const { t } = useI18n()
</script>

<template>
  <div v-if="visibleGameThemes.length > 1" class="theme-buttons flex flex-wrap gap-2" role="group" :aria-label="t('Tema')">
    <button v-for="option in visibleGameThemes" :key="option" type="button"
      class="min-h-11 rounded-md border-2 border-transparent bg-[#202235] px-3 py-1.5 text-[22px] text-[#bcbcca] aria-pressed:border-[#7fc2cd] aria-pressed:bg-[#273344] aria-pressed:text-[#a6e7f3] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[#a6e7f3]" :aria-pressed="theme === option" @click="theme = option">
      {{ t(themeLabels[option]) }}
    </button>
  </div>
</template>
