<script setup lang="ts">
const props = withDefaults(defineProps<{
  active?: boolean
  tone?: 'accent' | 'success' | 'warning' | 'danger' | 'neutral'
  size?: 'xs' | 'sm' | 'md'
}>(), {
  active: false,
  tone: 'accent',
  size: 'md',
})

const toneClasses = {
  accent: {
    idle: 'border-[var(--color-border-subtle)] bg-[var(--color-surface)] text-[var(--color-ink-muted)] hover:border-[var(--color-border-strong)] hover:text-white',
    active: 'border-[var(--color-accent)] bg-[var(--color-accent-bg)] text-[var(--color-accent-soft)]',
  },
  neutral: {
    idle: 'border-[#42465e] bg-[var(--color-surface-card)] text-[var(--color-ink)] hover:border-[#626b96]',
    active: 'border-[var(--color-accent)] bg-[var(--color-accent-bg)] text-[var(--color-accent-soft)]',
  },
  success: {
    idle: 'border-[#476640] bg-[var(--color-surface-card)] text-[#cce6c1] hover:border-[var(--color-primary)]',
    active: 'border-[var(--color-primary)] bg-[var(--color-success-bg)] text-[var(--color-success-ink)]',
  },
  warning: {
    idle: 'border-[#786534] bg-[var(--color-surface-card)] text-[#ebd999] hover:border-[var(--color-warning-border)]',
    active: 'border-[var(--color-warning-border)] bg-[var(--color-warning-bg)] text-[var(--color-warning-ink)]',
  },
  danger: {
    idle: 'border-[#75434c] bg-[var(--color-surface-card)] text-[#f0c0c4] hover:border-[var(--color-danger-border)]',
    active: 'border-[var(--color-danger-border)] bg-[var(--color-danger-bg)] text-[var(--color-danger-ink)]',
  },
}

const sizeClasses = {
  xs: 'min-h-9 px-2.5 py-1 text-[17px] leading-[1.1]',
  sm: 'min-h-10 px-3 py-1 text-[19px] leading-[1.1]',
  md: 'min-h-11 px-3.5 py-1.5 text-[22px] leading-[1.1]',
}

const styleClass = computed(() => (props.active ? toneClasses[props.tone].active : toneClasses[props.tone].idle))
</script>

<template>
  <button
    type="button"
    class="inline-flex cursor-pointer items-center justify-center gap-1.5 rounded-md border-2 motion-safe:transition-[background-color,border-color,color] motion-safe:duration-150 focus-visible:outline-[3px] focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)] disabled:cursor-default disabled:opacity-50"
    :class="[sizeClasses[size], styleClass]"
  >
    <slot />
  </button>
</template>
