<script setup lang="ts">
withDefaults(defineProps<{ subtle?: boolean }>(), { subtle: false })
const { t } = useI18n()
const open = ref(false)
</script>
<template>
  <button type="button"
    class="report-link inline-flex min-h-11 max-w-full cursor-pointer items-center justify-center rounded-md text-center leading-[1.15] [overflow-wrap:anywhere] focus-visible:outline-[3px] focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)] motion-safe:transition-[background-color,color] motion-safe:duration-150"
    :class="subtle
      ? 'bg-transparent px-3 py-1.5 text-[18px] tracking-[2px] text-[var(--color-ink-subtle)] hover:bg-[#ffffff0b] hover:text-[#e6e9f2]'
      : 'bg-[#303247] px-[1em] py-[.45em] text-white hover:bg-[#3c3f59]'"
    @click="open = true">
    {{ t('Reportar problema') }}
  </button>
  <GameDialog v-model:open="open" size="lg" :title="t('Reportar problema')" :description="t('Conte brevemente o que aconteceu.')" flow>
    <div class="modal-navigation">
      <ModalDismiss :label="t('Fechar reporte')" close @dismiss="open = false" />
    </div>
    <section class="dialog-scroll grid min-h-0 gap-4 overflow-auto px-8 pt-6 pb-7 max-[600px]:px-5 max-[600px]:py-5">
      <h2 class="text-[clamp(34px,4.5vw,44px)] leading-[1.05] font-normal">{{ t('Reportar problema') }}</h2>
      <ReportForm />
    </section>
    <AccessibilityTools />
  </GameDialog>
</template>
