<script setup lang="ts">
const open = defineModel<boolean>('open', { required: true })
const { t } = useI18n()
</script>

<template>
  <GameDialog
    v-model:open="open"
    size="lg"
    :title="t('Como jogar')"
    :description="t('Cruze as pistas')"
    flow
  >
    <section class="dialog-scroll grid min-h-0 gap-3 overflow-auto px-6 pt-5 pb-6 max-[480px]:px-4">
      <h2 class="text-[clamp(28px,3.6vw,38px)] leading-none font-normal">{{ t('Como jogar') }}</h2>
      <UiPanel variant="elevated" padding="none" class="overflow-hidden">
        <HowToPlayGrid compact />
      </UiPanel>
    </section>
  </GameDialog>
</template>
