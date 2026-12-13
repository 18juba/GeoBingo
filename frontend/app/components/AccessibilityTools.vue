<script setup lang="ts">
const { t } = useI18n()
const { settings, voiceSupported } = useGameSettings()
const { active, paused, last, readScreen, togglePause, stop, repeat } = useScreenReader()
</script>
<template>
  <div v-if="settings.voice" class="accessibility-tools" data-reader-tools>
    <div class="reader-buttons" role="group" :aria-label="t('Leitura da tela')">
      <button type="button" :disabled="!voiceSupported" @click="readScreen">{{ t('Ler tela') }}</button>
      <button type="button" :disabled="!active" :aria-pressed="paused" @click="togglePause">{{ t(paused ? 'Continuar leitura' : 'Pausar') }}</button>
      <button type="button" :disabled="!active" @click="stop">{{ t('Parar') }}</button>
      <button type="button" :disabled="!voiceSupported || !last.length" @click="repeat">{{ t('Repetir') }}</button>
    </div>
    <span v-if="!voiceSupported" class="reader-note">{{ t('Voz indisponível neste navegador.') }}</span>
  </div>
</template>
<style>
.accessibility-tools {display:flex;align-items:center;justify-content:center;flex-wrap:wrap;gap:8px;padding:8px;font:18px/1.2 'Jersey 15',sans-serif;color:#f7f7fb;background:#16172a;border-top:1px solid #505674}
.reader-buttons {display:flex;gap:5px;flex-wrap:wrap;justify-content:center}
.reader-buttons button {min-height:44px;padding:6px 10px;background:#282a43;border-radius:6px;cursor:pointer;font:inherit}
.reader-buttons button:disabled {opacity:.5;cursor:default}
.reader-buttons button:focus-visible {outline:3px solid #a6e7f3;outline-offset:2px}
.reader-note {font-size:16px}
@media(max-width:600px) {.accessibility-tools {gap:5px}.reader-buttons button {padding-inline:8px}}
</style>
