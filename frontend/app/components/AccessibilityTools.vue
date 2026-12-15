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
      <button type="button" class="min-h-11 cursor-pointer rounded-md bg-[var(--color-surface-hover)] px-2.5 py-1.5 text-[18px] leading-[1.2] hover:bg-[#343750] focus-visible:outline-[3px] focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)] disabled:cursor-default disabled:opacity-50 max-[600px]:px-2" :disabled="!voiceSupported" @click="readScreen">{{ t('Ler tela') }}</button>
      <button type="button" class="min-h-11 cursor-pointer rounded-md bg-[var(--color-surface-hover)] px-2.5 py-1.5 text-[18px] leading-[1.2] hover:bg-[#343750] focus-visible:outline-[3px] focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)] disabled:cursor-default disabled:opacity-50 max-[600px]:px-2" :disabled="!active" :aria-pressed="paused" @click="togglePause">{{ t(paused ? 'Continuar leitura' : 'Pausar') }}</button>
      <button type="button" class="min-h-11 cursor-pointer rounded-md bg-[var(--color-surface-hover)] px-2.5 py-1.5 text-[18px] leading-[1.2] hover:bg-[#343750] focus-visible:outline-[3px] focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)] disabled:cursor-default disabled:opacity-50 max-[600px]:px-2" :disabled="!active" @click="stop">{{ t('Parar') }}</button>
      <button type="button" class="min-h-11 cursor-pointer rounded-md bg-[var(--color-surface-hover)] px-2.5 py-1.5 text-[18px] leading-[1.2] hover:bg-[#343750] focus-visible:outline-[3px] focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)] disabled:cursor-default disabled:opacity-50 max-[600px]:px-2" :disabled="!voiceSupported || !last.length" @click="repeat">{{ t('Repetir') }}</button>
    </div>
    <span v-if="!voiceSupported" class="font-[var(--font-body)] text-[13px] text-[var(--color-ink-muted)]">{{ t('Voz indisponível neste navegador.') }}</span>
  </div>
</template>
