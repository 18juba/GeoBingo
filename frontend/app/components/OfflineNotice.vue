<script setup lang="ts">
const { t } = useI18n()
import offlineGlobe from '~/assets/offline-globe.webp?inline'
const offline = ref(false)
const { restoreFocus } = useDialogFocus(offline)
const message = ref('')
const checking = ref(false)
let probe: AbortController | undefined
let timer: number | undefined
function clearProbe() {
  if (timer !== undefined) {
    window.clearTimeout(timer)
    timer = undefined
  }
  probe?.abort()
  probe = undefined
}
function updateNetwork() {
  const isOffline = !navigator.onLine
  if (!isOffline) clearProbe()
  offline.value = isOffline
  message.value = ''
}
async function retry() {
  if (checking.value) return
  checking.value = true
  clearProbe()
  const controller = new AbortController()
  probe = controller
  timer = window.setTimeout(() => controller.abort(), 5000)
  try {
    const response = await $fetch<{available:boolean}>('/api/game/status', { signal: controller.signal, retry: 0, timeout: 5000 })
    if (!controller.signal.aborted) offline.value = !response.available || !navigator.onLine
  } catch {
    if (!controller.signal.aborted || !navigator.onLine) offline.value = true
  } finally {
    if (probe === controller) {
      clearProbe()
      checking.value = false
      if (offline.value) message.value = 'Ainda sem conexão. Verifique sua rede.'
    }
  }
}
onMounted(() => {
  updateNetwork()
  window.addEventListener('offline', updateNetwork)
  window.addEventListener('online', updateNetwork)
})
onBeforeUnmount(() => {
  clearProbe()
  window.removeEventListener('offline', updateNetwork)
  window.removeEventListener('online', updateNetwork)
})
</script>
<template>
  <UModal :open="offline" :content="{ onCloseAutoFocus: restoreFocus }" :title="t('Sem conexão')" :description="t('Verifique sua internet e tente novamente.')" :dismissible="false" :close="false"
    :ui="{content:'offline-dialog',overlay:'offline-overlay'}">
    <template #content><section class="offline-body">
      <h2>{{ t('Sem conexão') }}</h2>
      <img :src="offlineGlobe" width="124" height="133" alt="">
      <p aria-live="polite">{{ t(message || 'Verifique sua internet e tente novamente.') }}</p>
      <button type="button" :disabled="checking" @click="retry">{{ t(checking ? 'Verificando…' : 'Tentar novamente') }}</button>
      <AccessibilityTools />
    </section></template>
  </UModal>
</template>
<style>
.offline-dialog {width:min(620px,calc(100vw - 32px));max-width:none;max-height:calc(100dvh - 32px);overflow:auto;background:#16172a;color:white;border:2px solid #626b96;border-radius:12px}
.offline-overlay {background:rgb(6 7 18 / .76)}
.offline-body {position:relative;padding:clamp(22px,4vw,48px);font-family:'Jersey 15',sans-serif}
.offline-body h2 {font-size:clamp(42px,5vw,62px);line-height:1;margin-bottom:22px}
.offline-body p {max-width:65%;font-size:clamp(22px,2.3vw,27px);line-height:1.2}
.offline-body img {position:absolute;right:3%;top:24%;width:30%;height:auto;image-rendering:pixelated}
.offline-body button {margin-top:24px;min-height:46px;padding:8px 25px;border-radius:6px;background:#66a537;color:#090f0b;font-size:26px;cursor:pointer}
.offline-body button:focus-visible {outline:3px solid #a8dfea}
</style>
