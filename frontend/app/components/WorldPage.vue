<script setup lang="ts">
defineProps<{ settings?: boolean }>()
</script>

<template>
  <main id="main-content" tabindex="-1" class="relative isolate min-h-svh bg-[linear-gradient(112deg,#080a12,#10121e_48%,#17192c)] px-[clamp(20px,7vw,104px)] pb-[88px] font-sans text-[24px] text-[var(--color-ink)] before:pointer-events-none before:absolute before:inset-0 before:-z-10 before:bg-[radial-gradient(#40445d_1px,transparent_1px),radial-gradient(#25293f_1px,transparent_1px)] before:[background-size:143px_131px,193px_173px] before:[background-position:70%_48%,80%_21%] before:content-[''] focus:outline-none max-[900px]:pb-6 max-[480px]:px-4 max-[480px]:pt-[30px] short-desktop:pt-[clamp(16px,4svh,34px)] short-desktop:pb-6 [&_button:disabled]:cursor-default [&_button:disabled]:opacity-50 [&_:focus-visible]:outline-[3px] [&_:focus-visible]:outline-offset-2 [&_:focus-visible]:outline-[var(--color-focus)]"
    :class="settings ? 'pt-[34px]' : 'pt-[clamp(60px,9vh,105px)]'">
    <slot />
  </main>
</template>
