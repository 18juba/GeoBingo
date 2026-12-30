<script setup lang="ts">
import { hasOpenOverlay, isEditableElement } from '~/utils/keyboard'

useGameSettings(true)
const { settings } = useGameSettings()
const { t, locale } = useI18n()
const route = useRoute()
const runtimeConfig = useRuntimeConfig()
const shortcutsOpen = useState('shortcuts-open', () => false)
useHead(() => {
  const meta: Array<{ name: string; content: string }> = []
  const googleCode = String(runtimeConfig.public?.googleSiteVerification || '').trim()
  const bingCode = String(runtimeConfig.public?.bingSiteVerification || '').trim()
  if (googleCode) meta.push({ name: 'google-site-verification', content: googleCode })
  if (bingCode) meta.push({ name: 'msvalidate.01', content: bingCode })
  return {
    htmlAttrs: {
      lang: typeof route.meta.fixedLocale === 'string' ? route.meta.fixedLocale : locale.value,
      'data-reduced-motion': settings.value.reducedMotion ? 'true' : undefined,
    },
    meta,
  }
})

function onGlobalShortcut(event: KeyboardEvent) {
  if (event.ctrlKey || event.metaKey || event.altKey || event.key !== '?') return
  if (isEditableElement(event.target)) return
  if (shortcutsOpen.value) {
    event.preventDefault()
    shortcutsOpen.value = false
    return
  }
  if (hasOpenOverlay()) return
  event.preventDefault()
  shortcutsOpen.value = true
}

function skipToMain() {
  const main = document.querySelector<HTMLElement>('main')
  if (!main) return
  if (!main.hasAttribute('tabindex')) main.setAttribute('tabindex', '-1')
  main.focus()
}

onMounted(() => {
  window.addEventListener('keydown', onGlobalShortcut)
  if ('serviceWorker' in navigator && !import.meta.dev) {
    void navigator.serviceWorker.register('/sw.js').catch(() => {})
  }
})
onBeforeUnmount(() => {
  window.removeEventListener('keydown', onGlobalShortcut)
})
const pageEntered = useState('page-entered', () => true)
const pageTransition = {
  name: 'page-fade',
  mode: 'out-in' as const,
  onBeforeLeave: () => { pageEntered.value = false },
  onLeaveCancelled: () => { pageEntered.value = true },
  onEnterCancelled: () => { pageEntered.value = true },
  onAfterEnter: () => {
    pageEntered.value = true
    if (document.querySelector('[role="dialog"][data-state="open"],[role="alertdialog"][data-state="open"]')) return
    const heading = document.querySelector<HTMLElement>('main h1')
    heading?.setAttribute('tabindex', '-1')
    heading?.focus({ preventScroll: true })
  },
}
</script>
<template>
  <UApp>
    <a
      href="#main-content"
      class="sr-only rounded-md border-2 border-[var(--color-focus)] bg-[var(--color-surface-elevated)] px-3 py-2 text-[18px] text-white focus:not-sr-only focus:fixed focus:top-3 focus:left-3 focus:z-50 focus:outline-none"
      @click.prevent="skipToMain"
    >
      {{ t('Pular para o conteúdo') }}
    </a>
    <NuxtPage :transition="pageTransition" />
    <KeyboardShortcuts v-model:open="shortcutsOpen" />
    <OfflineNotice />
  </UApp>
</template>
