<script setup lang="ts">
const route = useRoute()
const { settings } = useGameSettings()
const { locale } = useI18n()
const { readScreen, read, stop, visible, describe, scope } = useScreenReader()
let observer: MutationObserver | undefined
let timer: ReturnType<typeof setTimeout> | undefined
let previousScope: Element | null | undefined
let heading = ''
const announcements = new WeakMap<Element, string>()
function scheduleRead() {
  clearTimeout(timer)
  stop()
  if (settings.value.voice) timer = setTimeout(readScreen, 180)
}
function focused(event: FocusEvent) {
  const target = event.target
  if (settings.value.voice && target instanceof Element && visible(target)) read([describe(target)])
}
function changed(event: Event) {
  const target = event.target
  if (settings.value.voice && target instanceof Element && visible(target)) read([describe(target)])
}
watch(() => route.fullPath, scheduleRead)
watch([locale, () => settings.value.language, () => settings.value.voice], scheduleRead)
onMounted(() => {
  document.addEventListener('focusin', focused)
  document.addEventListener('change', changed)
  observer = new MutationObserver(() => {
    const root = scope()
    const title = root?.querySelector('h1,h2')?.textContent || ''
    if (root !== previousScope || title !== heading) {
      previousScope = root; heading = title; scheduleRead(); return
    }
    root?.querySelectorAll('[role="status"],[role="alert"],[aria-live="polite"],[aria-live="assertive"]').forEach(element => {
      if (!visible(element)) return
      const text = element.textContent?.trim() || ''
      if (text === announcements.get(element)) return
      announcements.set(element, text)
      if (text && settings.value.voice) read([text])
    })
  })
  observer.observe(document.body, { childList: true, subtree: true, characterData: true, attributes: true, attributeFilter: ['data-state', 'aria-hidden'] })
  scheduleRead()
})
onBeforeUnmount(() => {
  stop(); clearTimeout(timer); observer?.disconnect()
  document.removeEventListener('focusin', focused)
  document.removeEventListener('change', changed)
})
</script>
<template>
  <span hidden aria-hidden="true" />
</template>
