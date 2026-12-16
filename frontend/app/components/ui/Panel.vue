<script setup lang="ts">
withDefaults(defineProps<{
  as?: 'section' | 'div' | 'article' | 'aside'
  variant?: 'default' | 'strong' | 'elevated' | 'subtle' | 'showcase'
  padding?: 'none' | 'sm' | 'md' | 'lg'
}>(), {
  as: 'div',
  variant: 'default',
  padding: 'md',
})

const variants = {
  default: 'rounded-xl border-2 border-[var(--color-border-panel)] bg-[var(--color-surface)]',
  strong: 'rounded-xl border-2 border-[var(--color-border-strong)] bg-[var(--color-surface)]',
  elevated: 'rounded-lg border border-[var(--color-border-subtle)] bg-[var(--color-surface-elevated)]',
  subtle: 'rounded-lg border border-[var(--color-border-subtle)] bg-[var(--color-surface-card)]',
  showcase: 'rounded-xl border-2 border-[var(--color-border-panel)] bg-[linear-gradient(115deg,var(--color-surface-elevated),var(--color-surface))] shadow-[0_18px_50px_#0005]',
}

const paddings = {
  none: '',
  sm: 'px-4 py-3',
  md: 'p-5 max-[600px]:p-4',
  lg: 'p-8 max-[900px]:p-5 max-[480px]:p-4',
}
</script>

<template>
  <component :is="as" :class="[variants[variant], paddings[padding]]">
    <slot />
  </component>
</template>
