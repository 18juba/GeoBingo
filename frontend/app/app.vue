<script setup lang="ts">
useGameSettings(true)
const { t, locale } = useI18n()
const shortcutsOpen = useState('shortcuts-open', () => false)
useHead(() => ({ htmlAttrs: { lang: locale.value } }))

function onGlobalShortcut(event: KeyboardEvent) {
  if (event.ctrlKey || event.metaKey || event.altKey || event.key !== '?') return
  const target = event.target as HTMLElement | null
  if (target && (target.matches('input,textarea,select') || target.isContentEditable)) return
  if (shortcutsOpen.value) {
    event.preventDefault()
    shortcutsOpen.value = false
    return
  }
  if (document.querySelector('[role="dialog"][data-state="open"],[role="alertdialog"][data-state="open"]')) return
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
    <ScreenReaderHost />
  </UApp>
</template>
