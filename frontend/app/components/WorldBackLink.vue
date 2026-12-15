<script setup lang="ts">
defineProps<{ chevron?: boolean }>()
const { t } = useI18n()
</script>

<template>
  <NuxtLink to="/" class="relative mb-6 inline-flex min-h-11 w-fit items-center gap-1 rounded-md px-1 text-[26px] text-[var(--color-ink-muted)] hover:text-white focus-visible:outline-[3px] focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)] motion-safe:transition-colors motion-safe:duration-150 short-desktop:mb-4">{{ chevron ? '‹ ' : '' }}{{ t('Voltar ao menu') }}</NuxtLink>
</template>
