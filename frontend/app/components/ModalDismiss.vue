<script setup lang="ts">
import { NuxtLink } from '#components'
defineProps<{ label: string; to?: string; close?: boolean }>()
const emit = defineEmits<{ dismiss: [] }>()
</script>
<template>
  <component :is="to ? NuxtLink : 'button'" :to="to" :type="to ? undefined : 'button'"
    class="modal-dismiss inline-flex min-h-11 min-w-11 max-w-full cursor-pointer items-center justify-center gap-1.5 rounded-md bg-[var(--color-surface-hover)] text-left font-sans text-[22px] leading-[1.2] text-[var(--color-ink-soft)] no-underline hover:bg-[var(--color-surface-hover-strong)] hover:text-white focus-visible:outline-[3px] focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)] motion-safe:transition-colors motion-safe:duration-150"
    :class="close ? 'modal-close shrink-0 p-2.5' : 'px-3 py-2'"
    :aria-label="label" @click="emit('dismiss')">
    <UIcon :name="close ? 'i-pixelarticons-close' : 'i-pixelarticons-chevron-left'" class="size-[22px] shrink-0" aria-hidden="true" />
    <span :class="{ 'sr-only': close }">{{ label }}</span>
  </component>
</template>
<style>
.modal-navigation {
  position: sticky;
  top: 0;
  z-index: 2;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 12px 16px;
  background: rgb(22 23 42 / 0.94);
  border-bottom: 1px solid var(--color-border-subtle);
}
.modal-navigation:has(>.modal-close:only-child) {
  justify-content: flex-end;
}
</style>
