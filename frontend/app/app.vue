<script setup lang="ts">
useGameSettings(true)
const { locale } = useI18n()
useHead(() => ({ htmlAttrs: { lang: locale.value } }))
onMounted(() => {
  if ('serviceWorker' in navigator && !import.meta.dev) {
    void navigator.serviceWorker.register('/sw.js').catch(() => {})
  }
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
    <NuxtPage :transition="pageTransition" />
    <OfflineNotice />
    <ScreenReaderHost />
  </UApp>
</template>
