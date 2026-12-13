<script setup lang="ts">
import { NuxtLink } from '#components'
withDefaults(defineProps<{
  to?: string
  /** Variação de destaque, mantendo o mesmo hover dos demais itens. */
  primary?: boolean
}>(), {
  primary: false,
})
</script>

<template>
  <component
    :is="to ? NuxtLink : 'button'"
    :to="to"
    :type="to ? undefined : 'button'"
    class="group relative overflow-hidden flex items-center min-h-[64px] py-2 rounded-md
      bg-transparent font-sans text-[29px] tracking-[4px] leading-none no-underline cursor-pointer
      focus-visible:outline-2 focus-visible:outline-[#8ed9e4]
      transition-colors duration-200 hover:text-[#f1f0f3] focus-visible:text-[#f1f0f3]
      before:content-[''] before:absolute before:inset-0 before:rounded-md
      before:bg-[linear-gradient(90deg,transparent_0%,transparent_45%,rgba(255,255,255,.05)_70%,rgba(255,255,255,.12)_100%)]
      before:origin-right before:scale-x-0 before:transition-transform before:duration-500 before:ease-out
      hover:before:scale-x-100 focus-visible:before:scale-x-100
      max-[480px]:min-h-[54px] max-[480px]:text-[24px]"
    :class="primary
      ? 'justify-start pl-[150px] text-[#efedf2] max-[480px]:pl-[70px]'
      : 'justify-center px-6 text-[#c5c4c9]'"
  >
    <span class="relative z-10"><slot /></span>

    <span
      aria-hidden="true"
      class="pointer-events-none absolute right-8 top-1/2 z-10 -translate-y-1/2 translate-x-1 opacity-0
        transition-[opacity,transform] duration-200 ease-out
        group-hover:translate-x-0 group-hover:opacity-100
        group-focus-visible:translate-x-0 group-focus-visible:opacity-100
        w-0 h-0 border-solid border-y-[10px] border-y-transparent border-l-[17px] border-l-[#dedde1]
        max-[480px]:right-5"
    />
  </component>
</template>
