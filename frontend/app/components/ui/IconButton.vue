<script setup lang="ts">
import { NuxtLink } from '#components'
import type { RouteLocationRaw } from 'vue-router'

withDefaults(defineProps<{
  icon: string
  label: string
  to?: RouteLocationRaw
  variant?: 'ghost' | 'surface' | 'accent'
  size?: 'sm' | 'md'
  active?: boolean
}>(), {
  to: undefined,
  variant: 'ghost',
  size: 'md',
  active: false,
})

const el = ref<HTMLElement>()
defineExpose({
  el,
  focus: (options?: FocusOptions) => el.value?.focus(options),
})

const variants = {
  ghost: 'border-transparent bg-transparent text-[var(--color-ink-muted)] hover:bg-[var(--color-overlay-hover)] hover:text-white',
  surface: 'border-transparent bg-[var(--color-surface-hover)] text-[var(--color-ink)] hover:bg-[var(--color-surface-hover-strong)]',
  accent: 'border-transparent bg-transparent text-[var(--color-accent)] hover:bg-[var(--color-overlay-hover)] hover:text-[var(--color-accent-soft)]',
}

const sizes = {
  sm: 'size-9',
  md: 'size-11',
}
</script>

<template>
  <component
    :is="to ? NuxtLink : 'button'"
    ref="el"
    :to="to"
    :type="to ? undefined : 'button'"
    :aria-label="label"
    :title="label"
    class="grid shrink-0 cursor-pointer place-items-center rounded-md border-2 motion-safe:transition-[background-color,border-color,color] motion-safe:duration-150 focus-visible:outline-[3px] focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)] disabled:cursor-default disabled:opacity-40"
    :class="[
      sizes[size],
      variants[variant],
      active && '!border-[var(--color-accent)] !bg-[var(--color-accent-bg)] !text-[var(--color-accent-soft)]',
    ]"
  >
    <UIcon :name="icon" :class="size === 'sm' ? 'size-4' : 'size-5'" aria-hidden="true" />
  </component>
</template>
