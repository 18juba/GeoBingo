<script setup lang="ts">
withDefaults(defineProps<{
  as?: 'div' | 'p' | 'li'
  tone?: 'default' | 'accent' | 'success' | 'warning' | 'danger'
  label?: string
}>(), {
  as: 'div',
  tone: 'default',
  label: '',
})

const tones = {
  default: 'border-[var(--color-border-subtle)] bg-[var(--color-surface-elevated)] text-[var(--color-ink-soft)]',
  accent: 'border-[var(--color-accent)]/70 bg-[var(--color-accent-bg)]/70 text-[var(--color-accent-soft)]',
  success: 'border-[var(--color-success-border)]/70 bg-[var(--color-success-bg)]/55 text-[#e8f5ec]',
  warning: 'border-[var(--color-warning-border)]/70 bg-[var(--color-warning-bg)]/55 text-[var(--color-warning-ink)]',
  danger: 'border-[var(--color-danger-border)]/70 bg-[var(--color-danger-bg)]/55 text-[var(--color-danger-ink)]',
}

const labelTones = {
  default: 'text-[var(--color-accent)]',
  accent: 'text-[var(--color-accent-soft)]',
  success: 'text-[var(--color-success-ink)]',
  warning: 'text-[var(--color-warning-ink)]',
  danger: 'text-[var(--color-danger-ink)]',
}
</script>

<template>
  <component
    :is="as"
    class="rounded-lg border px-3.5 py-2.5 text-[18px] leading-[1.25] [overflow-wrap:anywhere] max-[480px]:text-[16px]"
    :class="tones[tone]"
  >
    <span
      v-if="label"
      class="mb-0.5 block font-[var(--font-body)] text-[11px] tracking-[0.06em] uppercase"
      :class="labelTones[tone]"
    >
      {{ label }}
    </span>
    <slot />
  </component>
</template>
