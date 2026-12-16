<script setup lang="ts">
import offlineGlobe from '~/assets/offline-globe.webp?inline'
const { t } = useI18n()
const offline = ref(false)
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
    const response = await $fetch<{ available: boolean }>('/api/game/status', { signal: controller.signal, retry: 0, timeout: 5000 })
    if (!controller.signal.aborted) {
      if (!navigator.onLine) {
        offline.value = true
        message.value = 'Ainda sem conexão. Verifique sua rede.'
      } else if (!response.available) {
        offline.value = true
        message.value = 'Servidor temporariamente indisponível.'
      } else {
        offline.value = false
      }
    }
  } catch {
    if (!controller.signal.aborted || !navigator.onLine) {
      offline.value = true
      message.value = navigator.onLine
        ? 'Servidor temporariamente indisponível.'
        : 'Ainda sem conexão. Verifique sua rede.'
    }
  } finally {
    if (probe === controller) {
      clearProbe()
      checking.value = false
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
  <GameDialog v-model:open="offline" :title="t('Sem conexão')" :description="t('Verifique sua internet e tente novamente.')" :dismissible="false" flow>
    <section class="dialog-scroll grid min-h-0 grid-cols-[minmax(0,1fr)_auto] items-center gap-6 overflow-auto px-9 py-8 max-[480px]:grid-cols-1 max-[480px]:justify-items-center max-[480px]:gap-4 max-[480px]:px-5 max-[480px]:py-6 max-[480px]:text-center">
      <div class="grid min-w-0 gap-4">
        <h2 class="text-[clamp(38px,5vw,56px)] leading-[1] font-normal">{{ t('Sem conexão') }}</h2>
        <p aria-live="polite" class="font-[var(--font-body)] text-[16px] leading-[1.45] text-[var(--color-ink-soft)]">{{ t(message || 'Verifique sua internet e tente novamente.') }}</p>
        <div class="pt-1">
          <GameAction variant="dialog-primary" :disabled="checking" @click="retry">{{ t(checking ? 'Verificando…' : 'Tentar novamente') }}</GameAction>
        </div>
      </div>
      <img :src="offlineGlobe" width="124" height="133" alt="" class="w-[128px] shrink-0 [image-rendering:pixelated] max-[480px]:order-first max-[480px]:w-[92px]">
    </section>
    <AccessibilityTools />
  </GameDialog>
</template>
