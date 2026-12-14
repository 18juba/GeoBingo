<script setup lang="ts">
import { themeLabels, visibleGameThemes } from '#shared/game-themes'
import type { GameTheme } from '#shared/game-themes'

const theme = defineModel<GameTheme>({ required: true })
const { t } = useI18n()
</script>

<template>
  <div v-if="visibleGameThemes.length > 1" class="theme-buttons" role="group" :aria-label="t('Tema')">
    <button v-for="option in visibleGameThemes" :key="option" type="button"
      :aria-pressed="theme === option" @click="theme = option">
      {{ t(themeLabels[option]) }}
    </button>
  </div>
</template>

<style scoped>
.theme-buttons {display:flex;gap:8px;flex-wrap:wrap}
button {min-height:44px;padding:6px 12px;border:2px solid transparent;border-radius:6px;background:#202235;color:#bcbcca;font-size:22px}
button[aria-pressed=true] {border-color:#7fc2cd;background:#273344;color:#a6e7f3}
button:focus-visible {outline:2px solid #a6e7f3;outline-offset:2px}
</style>
