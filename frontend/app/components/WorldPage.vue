<script setup lang="ts">
defineProps<{ settings?: boolean }>()
</script>

<template>
  <main class="relative isolate min-h-svh bg-[linear-gradient(112deg,#080a12,#10121e_48%,#17192c)] px-[clamp(20px,7vw,104px)] pb-[88px] font-sans text-[24px] text-[#fafafc] before:pointer-events-none before:absolute before:inset-0 before:-z-10 before:bg-[radial-gradient(#40445d_1px,transparent_1px),radial-gradient(#25293f_1px,transparent_1px)] before:[background-size:143px_131px,193px_173px] before:[background-position:70%_48%,80%_21%] before:content-[''] max-[900px]:pb-6 max-[480px]:px-4 max-[480px]:pt-[30px] short-desktop:pt-[clamp(16px,4svh,34px)] short-desktop:pb-6 [&_button:disabled]:cursor-default [&_button:disabled]:opacity-50 [&_:focus-visible]:outline-3 [&_:focus-visible]:outline-offset-3 [&_:focus-visible]:outline-[#a6e7f3] [&_button:enabled:hover]:brightness-[1.15] motion-safe:[&_button]:transition-[background,transform] motion-safe:[&_button]:duration-150 motion-safe:[&_button:enabled:active]:scale-[.98]"
    :class="settings ? 'pt-[34px]' : 'pt-[clamp(60px,9vh,105px)]'">
    <slot />
  </main>
</template>
