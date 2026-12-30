<script setup lang="ts">
interface BeforeInstallPromptEvent extends Event {
  prompt: () => Promise<void>
  userChoice: Promise<{ outcome: 'accepted' | 'dismissed' }>
}

const DISMISS_KEY = 'geobingo-pwa-dismissed-v1'

const { t } = useI18n()
const { games } = useGameHistory()
const { track } = useFunnelMetrics()

const dismissed = ref(true)
const isStandalone = ref(false)
const isIosSafari = ref(false)
const deferredPrompt = shallowRef<BeforeInstallPromptEvent | null>(null)

const visible = computed(() =>
  !dismissed.value
  && !isStandalone.value
  && games.value.length >= 2
  && (Boolean(deferredPrompt.value) || isIosSafari.value),
)

function dismiss() {
  dismissed.value = true
  try { localStorage.setItem(DISMISS_KEY, '1') } catch { /* ignore */ }
}

async function install() {
  const promptEvent = deferredPrompt.value
  if (!promptEvent) return
  try {
    await promptEvent.prompt()
    const choice = await promptEvent.userChoice
    if (choice.outcome === 'accepted') {
      track('pwa_installed')
      dismiss()
    }
  } catch {
    // Ignore aborted prompts.
  } finally {
    deferredPrompt.value = null
  }
}

function onBeforeInstallPrompt(event: Event) {
  event.preventDefault()
  deferredPrompt.value = event as BeforeInstallPromptEvent
}

function onAppInstalled() {
  track('pwa_installed')
  dismiss()
}

onMounted(() => {
  if (!import.meta.client) return
  try {
    dismissed.value = localStorage.getItem(DISMISS_KEY) === '1'
  } catch {
    dismissed.value = false
  }
  const mq = window.matchMedia?.('(display-mode: standalone)')
  const nav = navigator as Navigator & { standalone?: boolean }
  isStandalone.value = Boolean(mq?.matches || nav.standalone)
  const ua = navigator.userAgent || ''
  isIosSafari.value = /iP(hone|ad|od)/.test(ua) && /Safari/.test(ua) && !/CriOS|FxiOS|OPiOS|EdgiOS/.test(ua)
  window.addEventListener('beforeinstallprompt', onBeforeInstallPrompt)
  window.addEventListener('appinstalled', onAppInstalled)
})

onBeforeUnmount(() => {
  if (!import.meta.client) return
  window.removeEventListener('beforeinstallprompt', onBeforeInstallPrompt)
  window.removeEventListener('appinstalled', onAppInstalled)
})
</script>

<template>
  <aside
    v-if="visible"
    class="mt-1 flex flex-wrap items-center justify-between gap-2 rounded-md border border-[var(--color-border-subtle)] bg-[var(--color-surface)]/80 px-3 py-2 text-[15px] text-[var(--color-ink-soft)]"
    :aria-label="t('Instalar GeoBingo')"
  >
    <div class="flex min-w-0 items-center gap-2 font-body text-[13px]">
      <UIcon name="i-pixelarticons-download" class="size-4 shrink-0 text-[var(--color-accent)]" aria-hidden="true" />
      <span v-if="deferredPrompt">{{ t('Instale o GeoBingo no celular para abrir direto da tela inicial.') }}</span>
      <span v-else>{{ t('No Safari, toque em Compartilhar e depois em Adicionar à Tela de Início.') }}</span>
    </div>
    <div class="flex shrink-0 items-center gap-1.5">
      <GameAction v-if="deferredPrompt" variant="board-primary" size="sm" @click="install">
        {{ t('Instalar') }}
      </GameAction>
      <UiIconButton
        icon="i-pixelarticons-close"
        :label="t('Fechar')"
        variant="ghost"
        size="sm"
        @click="dismiss"
      />
    </div>
  </aside>
</template>
