<script setup lang="ts">
import { gsap } from 'gsap'
useGameSettings(true)
const { locale } = useI18n()
useHead(() => ({ htmlAttrs: { lang: locale.value } }))
const pageEntered = useState('page-entered', () => true)
const duration = () => window.matchMedia('(prefers-reduced-motion: reduce)').matches ? 0 : 0.4
const pageTransition = {
  css: false,
  mode: 'out-in' as const,
  onBeforeLeave: () => { pageEntered.value = false },
  onLeave: (el: Element, done: () => void) => {
    gsap.to(el, { opacity: 0, duration: duration(), ease: 'power1.inOut', onComplete: done })
  },
  onBeforeEnter: (el: Element) => { gsap.set(el, { opacity: 0 }) },
  onEnter: (el: Element, done: () => void) => {
    gsap.to(el, { opacity: 1, duration: duration(), ease: 'power1.inOut', clearProps: 'opacity', onComplete: done })
  },
  onAfterEnter: () => {
    pageEntered.value = true
    const heading = document.querySelector<HTMLElement>('main h1')
    heading?.setAttribute('tabindex', '-1')
    heading?.focus({ preventScroll: true })
  },
}
</script>
<template>
  <UApp>
    <NuxtPage :transition="pageTransition" />
    <ScreenReaderHost />
  </UApp>
</template>
