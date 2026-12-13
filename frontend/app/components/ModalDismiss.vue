<script setup lang="ts">
import { NuxtLink } from '#components'
defineProps<{ label: string; to?: string; close?: boolean }>()
const emit = defineEmits<{ dismiss: [] }>()
</script>
<template>
  <component :is="to ? NuxtLink : 'button'" :to="to" :type="to ? undefined : 'button'"
    class="modal-dismiss" :class="{ 'modal-close': close }" :aria-label="label" @click="emit('dismiss')">
    <UIcon :name="close ? 'i-lucide-x' : 'i-lucide-chevron-left'" aria-hidden="true" />
    <span :class="{ 'sr-only': close }">{{ label }}</span>
  </component>
</template>
<style>
.modal-navigation {position:sticky;top:0;z-index:2;display:flex;align-items:center;justify-content:space-between;gap:12px;padding:12px 16px;background:inherit}
.modal-navigation:has(>.modal-close:only-child) {justify-content:flex-end}
.modal-dismiss {display:inline-flex;align-items:center;justify-content:center;gap:6px;min-width:44px;min-height:44px;max-width:100%;padding:8px 12px;border-radius:6px;background:#282a43;color:#dde0ea;font:22px/1.2 'Jersey 15',sans-serif;text-decoration:none;cursor:pointer;text-align:left}
.modal-dismiss .iconify {width:22px;height:22px;flex-shrink:0}
.modal-close {padding:10px;flex-shrink:0}
.modal-dismiss:focus-visible {outline:3px solid #a6e7f3;outline-offset:2px}
@media(hover:hover) {.modal-dismiss:hover {background:#343750;color:#fff}}
</style>
