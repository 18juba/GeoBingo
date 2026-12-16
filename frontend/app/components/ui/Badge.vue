<script setup lang="ts">
withDefaults(defineProps<{
  tone?: 'neutral' | 'accent' | 'success' | 'warning' | 'danger'
  size?: 'xs' | 'sm' | 'md'
}>(), {
  tone: 'neutral',
  size: 'sm',
})

const tones = {
  neutral: 'border-[var(--color-border-subtle)] bg-[var(--color-surface-elevated)] text-[var(--color-ink-muted)]',
  accent: 'border-[var(--color-accent)]/60 bg-[var(--color-accent-bg)] text-[var(--color-accent-soft)]',
  success: 'border-[var(--color-success-border)]/70 bg-[var(--color-success-bg)] text-[var(--color-success-ink)]',
  warning: 'border-[var(--color-warning-border)]/70 bg-[var(--color-warning-bg)] text-[var(--color-warning-ink)]',
  danger: 'border-[var(--color-danger-border)]/70 bg-[var(--color-danger-bg)] text-[var(--color-danger-ink)]',
}

const sizes = {
  xs: 'rounded px-1.5 py-0.5 font-[var(--font-body)] text-[11px] leading-none',
  sm: 'rounded px-2 py-0.5 font-[var(--font-body)] text-[12px] leading-none',
  md: 'rounded-lg border-2 px-3.5 py-1.5 text-[22px] leading-none',
}
</script>

<template>
  <span class="inline-flex items-center gap-1 border tabular-nums" :class="[tones[tone], sizes[size]]">
    <slot />
  </span>
</template>
