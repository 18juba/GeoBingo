<script setup lang="ts">
withDefaults(defineProps<{
  to: string
  /** O "Jogar": mais largo, texto mais claro e com a setinha no final. */
  primary?: boolean
}>(), {
  primary: false,
})
</script>

<template>
  <NuxtLink
    :to="to"
    class="group relative overflow-hidden flex items-center min-h-[64px] py-2 rounded-md
      bg-transparent font-sans text-[29px] tracking-[4px] leading-none no-underline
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
  </NuxtLink>
</template>
