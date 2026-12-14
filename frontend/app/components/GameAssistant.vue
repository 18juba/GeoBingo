<script setup lang="ts">
defineProps<{
  hasResults: boolean
  hintActive: boolean
  message: string
  canRequestHint: boolean
}>()

const emit = defineEmits<{
  requestHint: []
}>()

const { t } = useI18n()
</script>

<template>
  <aside>
    <div class="bird">
      <img src="/images/board/assistant.png" alt="">
      <h2>{{ t('Assistente') }}</h2>
    </div>
    <div class="bubble" aria-live="polite">
      <h3>{{ t(hasResults ? 'Resultados' : hintActive ? 'Uma pista…' : 'Quer uma dica?') }}</h3>
      <p>{{ message }}</p>
    </div>
    <button type="button" class="action" :disabled="!canRequestHint" @click="emit('requestHint')">
      {{ t(hintActive ? 'Outra dica' : 'Pedir uma dica') }} ▸
    </button>
    <AccessibilityTools class="assistant-reading" />
  </aside>
</template>

<style scoped>
aside {border-left:2px solid #35374d;padding-left:clamp(16px,2vw,32px);display:grid;align-content:center;gap:1.2rem;min-width:0}
.bird {display:flex;align-items:center;gap:clamp(12px,2vw,32px);min-width:0}
.bird img {width:clamp(65px,7vw,106px);height:96px;object-fit:contain;image-rendering:pixelated}
h2,h3 {font-weight:normal}
h2 {font-size:clamp(1.6rem,2.8vw,2.65rem)}
h3 {color:#91d1dc;margin-bottom:.4em;font-size:1.28em}
.bubble {position:relative;padding:1em;border-radius:8px;border:1px solid #494d67;background:#202237;min-width:0;overflow-wrap:anywhere}
.bubble:before {content:'';position:absolute;top:-8px;left:30px;width:14px;height:14px;transform:rotate(45deg);border:solid #494d67;border-width:1px 0 0 1px;background:inherit}
.action {display:inline-flex;align-items:center;justify-content:center;min-height:44px;padding:.45em 1em;background:#303247;border-radius:6px;cursor:pointer}
.action:disabled {opacity:.55;cursor:default}
button:focus-visible {outline:3px solid #a6e7f3;outline-offset:2px}
.assistant-reading {min-width:0;grid-column:1/-1}
@media(hover:hover) {button:not(:disabled):hover {filter:brightness(1.2)}}
@media(prefers-reduced-motion:no-preference) {
  .action {transition:transform .16s ease,background-color .16s ease}
  .action:not(:disabled):active {transform:scale(.97)}
}
@media(max-width:800px) {
  aside {border:0;border-top:1px solid #44475b;padding:16px 0 0;grid-template-columns:auto 1fr;align-items:center;gap:12px}
  .bird {flex-direction:column;gap:0;max-width:88px}
  .bird img {height:64px}
  .bird h2 {font-size:22px}
  aside .action {grid-column:2}
  .bubble:before {display:none}
}
@media(max-width:480px) {
  .bubble {padding:10px}
  aside {grid-template-columns:64px minmax(0,1fr)}
  .bird img {width:60px;height:64px}
  .bird h2 {font-size:20px}
}
@media (min-width: 801px) and (max-height: 800px) {
  aside {gap:12px}
  .bird img {height:clamp(50px,10svh,79px)}
  .bubble {padding:12px}
}
</style>
