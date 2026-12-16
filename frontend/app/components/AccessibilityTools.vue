<script setup lang="ts">
const { t } = useI18n()
const { settings, voiceSupported } = useGameSettings()
const { active, paused, last, readScreen, togglePause, stop, repeat } = useScreenReader()
</script>
<template>
  <div v-if="settings.voice"
    class="accessibility-tools flex flex-wrap items-center justify-center gap-2 border-t border-[var(--color-border-subtle)] bg-[var(--color-surface)] p-2 font-sans text-[18px] leading-[1.2] text-[var(--color-ink)] max-[600px]:gap-1.5"
    data-reader-tools>
    <div class="flex flex-wrap justify-center gap-1.5" role="group" :aria-label="t('Leitura da tela')">
      <GameAction variant="secondary" size="sm" :disabled="!voiceSupported" @click="readScreen">{{ t('Ler tela') }}</GameAction>
      <GameAction variant="secondary" size="sm" :disabled="!active" :aria-pressed="paused" @click="togglePause">{{ t(paused ? 'Continuar leitura' : 'Pausar') }}</GameAction>
      <GameAction variant="secondary" size="sm" :disabled="!active" @click="stop">{{ t('Parar') }}</GameAction>
      <GameAction variant="secondary" size="sm" :disabled="!voiceSupported || !last.length" @click="repeat">{{ t('Repetir') }}</GameAction>
    </div>
    <span v-if="!voiceSupported" class="font-[var(--font-body)] text-[13px] text-[var(--color-ink-muted)]">{{ t('Voz indisponível neste navegador.') }}</span>
  </div>
</template>
