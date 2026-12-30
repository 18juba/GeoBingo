<script setup lang="ts">
import { NuxtLink } from '#components'
import type { RouteLocationRaw } from 'vue-router'

withDefaults(defineProps<{
  to?: RouteLocationRaw
  href?: string
  type?: 'button' | 'submit'
  variant?: 'dialog' | 'dialog-primary' | 'secondary' | 'board' | 'board-primary' | 'subtle'
  size?: 'sm' | 'md'
}>(), {
  type: 'button',
  variant: 'board',
  size: 'md',
})

const el = ref<HTMLElement | { $el?: HTMLElement }>()
defineExpose({
  el,
  focus: (options?: FocusOptions) => {
    const target = el.value instanceof HTMLElement ? el.value : el.value?.$el
    if (target instanceof HTMLElement) target.focus(options)
  },
})

const styles = {
  dialog: 'min-h-12 rounded-md px-4 py-2 text-[26px] leading-[1.1] text-[var(--color-ink-muted)] bg-transparent hover:bg-[var(--color-overlay-hover)] hover:text-white max-[600px]:text-[23px] short-dialog:min-h-11 short-dialog:text-[clamp(22px,4svh,26px)] motion-safe:transition-[background-color,color,transform] motion-safe:duration-150',
  'dialog-primary': 'min-h-12 rounded-md px-5 py-2 text-[26px] leading-[1.1] bg-[var(--color-primary)] text-[var(--color-ink-primary)] disabled:opacity-45 enabled:hover:bg-[var(--color-primary-hover)] max-[600px]:text-[23px] short-dialog:min-h-11 short-dialog:text-[clamp(22px,4svh,26px)] motion-safe:transition-[background-color,transform] motion-safe:duration-150 motion-safe:enabled:active:scale-[.97]',
  secondary: 'min-h-[46px] px-[22px] py-[9px] rounded-md bg-[var(--color-surface-hover)] text-[26px] leading-[1.1] text-white enabled:hover:bg-[var(--color-surface-hover-strong)] disabled:opacity-50 motion-safe:transition-[background-color,transform] motion-safe:duration-150 motion-safe:enabled:active:scale-[.97]',
  board: 'min-h-11 rounded-md px-[1em] py-[.45em] bg-[#303247] text-[var(--color-ink)] disabled:opacity-50 enabled:hover:bg-[#3c3f59] motion-safe:transition-[background-color,transform] motion-safe:duration-150 motion-safe:enabled:active:scale-[.97]',
  'board-primary': 'min-h-11 rounded-md px-[1em] py-[.45em] bg-[var(--color-primary)] text-[var(--color-ink-primary)] disabled:opacity-50 enabled:hover:bg-[var(--color-primary-hover)] motion-safe:transition-[background-color,transform] motion-safe:duration-150 motion-safe:enabled:active:scale-[.97]',
  subtle: 'min-h-11 rounded-md px-2.5 py-1.5 bg-transparent text-[var(--color-ink-subtle)] hover:bg-[var(--color-overlay-hover)] hover:text-[#e6e9f2] motion-safe:transition-[background-color,color] motion-safe:duration-150',
}

const compactOverrides = {
  dialog: '!min-h-9 !px-2.5 !py-1 !text-[18px]',
  'dialog-primary': '!min-h-9 !px-3 !py-1 !text-[18px]',
  secondary: '!min-h-11 !px-2.5 !py-1.5 !text-[18px] !leading-[1.2] max-[600px]:!px-2',
  board: '!min-h-9 !px-2.5 !py-1 !text-[16px]',
  'board-primary': '!min-h-9 !px-3 !py-1 !text-[16px]',
  subtle: '!min-h-11 !px-3 !py-1.5 !text-[18px] tracking-[2px]',
}
</script>

<template>
  <component
    :is="to ? NuxtLink : href ? 'a' : 'button'"
    ref="el"
    :to="to"
    :href="to ? undefined : href"
    :type="to || href ? undefined : type"
    class="inline-flex cursor-pointer items-center justify-center no-underline focus-visible:outline-[3px] focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)] disabled:cursor-default"
    :class="[styles[variant], size === 'sm' && compactOverrides[variant]]"
  >
    <slot />
  </component>
</template>
