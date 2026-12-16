<script setup lang="ts">
const props = withDefaults(defineProps<{
  tone?: 'muted' | 'accent' | 'success' | 'danger'
  role?: 'status' | 'alert'
}>(), {
  tone: 'muted',
  role: undefined,
})

const tones = {
  muted: 'text-[var(--color-ink-subtle)]',
  accent: 'text-[var(--color-accent-soft)]',
  success: 'text-[var(--color-success-ink)]',
  danger: 'text-[var(--color-danger-ink)]',
}

const resolvedRole = computed(() => props.role ?? (props.tone === 'danger' ? 'alert' : 'status'))
</script>

<template>
  <p
    :role="resolvedRole"
    class="font-[var(--font-body)] text-[15px] leading-[1.4]"
    :class="tones[tone]"
  >
    <slot />
  </p>
</template>
