<script setup lang="ts">
const route = useRoute()
const { settings } = useGameSettings()
const { locale } = useI18n()
const { readScreen, read, stop, visible, describe, scope } = useScreenReader()
let observer: MutationObserver | undefined
let timer: ReturnType<typeof setTimeout> | undefined
let previousScope: Element | null | undefined
let heading = ''
let attached = false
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
function detach() {
  clearTimeout(timer)
  observer?.disconnect()
  observer = undefined
  if (attached) {
    document.removeEventListener('focusin', focused)
    document.removeEventListener('change', changed)
    attached = false
  }
}
function attach() {
  if (!import.meta.client || attached) return
  attached = true
  previousScope = scope()
  heading = previousScope?.querySelector('h1,h2')?.textContent || ''
  document.addEventListener('focusin', focused)
  document.addEventListener('change', changed)
  observer = new MutationObserver(mutations => {
    if (!settings.value.voice) return
    const relevant = mutations.some(mutation => {
      const target = mutation.target instanceof Element ? mutation.target : mutation.target.parentElement
      return !target?.closest('[data-live-ignore]')
    })
    if (!relevant) return
    const root = scope()
    const title = root?.querySelector('h1,h2')?.textContent || ''
    if (root !== previousScope || title !== heading) {
      previousScope = root; heading = title; scheduleRead(); return
    }
    const batch: string[] = []
    root?.querySelectorAll('[role="status"],[role="alert"],[aria-live="polite"],[aria-live="assertive"]').forEach(element => {
      if (!visible(element)) return
      const text = element.textContent?.trim() || ''
      if (text === announcements.get(element)) return
      announcements.set(element, text)
      if (text) batch.push(text)
    })
    if (batch.length) read(batch)
  })
  observer.observe(document.body, { childList: true, subtree: true, characterData: true, attributes: true, attributeFilter: ['data-state', 'aria-hidden'] })
}
watch(() => route.fullPath, () => { if (settings.value.voice) scheduleRead() })
watch([locale, () => settings.value.language], () => { if (settings.value.voice) scheduleRead() })
watch(() => settings.value.voice, enabled => {
  if (!import.meta.client) return
  if (enabled) { attach(); scheduleRead() }
  else { detach(); stop() }
})
onMounted(() => {
  if (settings.value.voice) { attach(); scheduleRead() }
})
onBeforeUnmount(() => {
  stop()
  detach()
})
</script>
<template>
  <span hidden aria-hidden="true" />
</template>
