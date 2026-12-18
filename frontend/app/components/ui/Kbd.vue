<script setup lang="ts">
withDefaults(defineProps<{
  size?: 'xs' | 'sm'
  tone?: 'muted' | 'accent'
  alwaysVisible?: boolean
}>(), {
  size: 'xs',
  tone: 'muted',
  alwaysVisible: false,
})
</script>

<template>
  <kbd
    class="inline-flex shrink-0 items-center justify-center rounded border border-b-2 font-[var(--font-body)] leading-none font-medium tracking-[0.02em] whitespace-nowrap select-none"
    :class="[
      !alwaysVisible && 'max-[600px]:hidden',
      size === 'sm' ? 'min-h-[22px] min-w-[22px] px-1.5 py-0.5 text-[12px]' : 'min-h-[18px] min-w-[18px] px-1 py-0.5 text-[11px]',
      tone === 'accent'
        ? 'border-[var(--color-border-strong)] bg-[var(--color-surface)] text-[var(--color-accent-soft)]'
        : 'border-[var(--color-border-subtle)] bg-[var(--color-surface-elevated)]/90 text-[var(--color-ink-muted)]',
    ]"
  >
    <slot />
  </kbd>
</template>
