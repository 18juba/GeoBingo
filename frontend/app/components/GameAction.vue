<script setup lang="ts">
import { NuxtLink } from '#components'
import type { RouteLocationRaw } from 'vue-router'

withDefaults(defineProps<{
  to?: RouteLocationRaw
  type?: 'button' | 'submit'
  variant?: 'dialog' | 'dialog-primary' | 'secondary' | 'board' | 'board-primary'
}>(), { type: 'button', variant: 'board' })

const styles = {
  dialog: 'min-h-[52px] rounded-md px-[18px] py-2 text-[30px] leading-[1.1] text-[#bcbcca] bg-transparent hover:bg-[#ffffff0b] hover:text-white max-[600px]:text-[25px] short-dialog:min-h-11 short-dialog:text-[clamp(24px,4.4svh,29px)] motion-safe:transition-[background,transform] motion-safe:duration-150',
  'dialog-primary': 'min-h-[52px] rounded-md px-[18px] py-2 text-[30px] leading-[1.1] bg-[#78ab59] text-[#10190f] disabled:opacity-[.45] enabled:hover:bg-[#91bf72] max-[600px]:text-[25px] short-dialog:min-h-11 short-dialog:text-[clamp(24px,4.4svh,29px)] motion-safe:transition-[background,transform] motion-safe:duration-150 motion-safe:enabled:active:scale-[.97]',
  secondary: 'min-h-[46px] px-[22px] py-[9px] rounded-[5px] bg-[#282a43] text-[26px] text-white hover:brightness-[1.15] motion-safe:transition-[background,transform] motion-safe:duration-150',
  board: 'min-h-11 rounded-md px-[1em] py-[.45em] bg-[#303247] disabled:opacity-[.55] enabled:hover:brightness-120 motion-safe:transition-[background-color,transform] motion-safe:duration-[160ms] motion-safe:enabled:active:scale-[.97]',
  'board-primary': 'min-h-11 rounded-md px-[1em] py-[.45em] bg-[#78ab59] text-[#10190f] disabled:opacity-[.55] hover:bg-[#91bf72] hover:brightness-120 motion-safe:transition-[background-color,transform] motion-safe:duration-[160ms] motion-safe:enabled:active:scale-[.97]',
}
</script>

<template>
  <component :is="to ? NuxtLink : 'button'" :to="to" :type="to ? undefined : type"
    class="inline-flex cursor-pointer items-center justify-center no-underline focus-visible:outline-3 focus-visible:outline-offset-2 focus-visible:outline-[#a6e7f3] disabled:cursor-default"
    :class="styles[variant]">
    <slot />
  </component>
</template>
