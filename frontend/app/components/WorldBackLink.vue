<script setup lang="ts">
defineProps<{ chevron?: boolean }>()
const { t } = useI18n()
</script>

<template>
  <NuxtLink to="/" class="relative mb-6 flex min-h-11 w-fit items-center text-[26px] text-[#bcbcca] short-desktop:mb-4">{{ chevron ? '‹ ' : '' }}{{ t('Voltar ao menu') }}</NuxtLink>
</template>
