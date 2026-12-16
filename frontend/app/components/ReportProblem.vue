<script setup lang="ts">
withDefaults(defineProps<{ subtle?: boolean }>(), { subtle: false })
const { t } = useI18n()
const open = ref(false)
</script>
<template>
  <GameAction
    class="report-link max-w-full text-center leading-[1.15] [overflow-wrap:anywhere]"
    :variant="subtle ? 'subtle' : 'board'"
    :size="subtle ? 'sm' : 'md'"
    @click="open = true"
  >
    {{ t('Reportar problema') }}
  </GameAction>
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
