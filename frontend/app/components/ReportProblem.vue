<script setup lang="ts">
const { t } = useI18n()
const open = ref(false)
const trigger = ref<HTMLButtonElement>()
</script>
<template>
  <button ref="trigger" type="button" class="report-link" @click="open = true">{{ t('Reportar problema') }}</button>
  <UModal v-model:open="open" :title="t('Reportar problema')" :description="t('Conte brevemente o que aconteceu.')" :close="false"
    :ui="{ content: 'report-dialog' }" :content="{ onCloseAutoFocus: (event: Event) => { event.preventDefault(); trigger?.focus() } }">
    <template #content>
      <div class="modal-navigation"><ModalDismiss :label="t('Fechar reporte')" close @dismiss="open = false" /></div>
      <section class="report-dialog-body">
      <h2>{{ t('Reportar problema') }}</h2>
      <ReportForm />
      <AccessibilityTools />
    </section></template>
  </UModal>
</template>
<style>
.report-link {display:inline-flex;align-items:center;justify-content:center;min-height:44px;padding:.45em 1em;border:0;border-radius:6px;background:#303247;color:#fff;font:inherit;line-height:1.15;cursor:pointer;text-align:center;overflow-wrap:anywhere;max-width:100%}
.report-link:hover {filter:brightness(1.15)}
.report-link:focus-visible {outline:3px solid #a6e7f3;outline-offset:3px}
.report-dialog {width:calc(100vw - 32px);max-width:640px;max-height:calc(100dvh - 32px);overflow:auto;border:2px solid #626b96;border-radius:12px;background:#16172a;color:white}
.report-dialog-body {padding:24px}
.report-dialog-body h2 {font:40px/1.1 'Jersey 15',sans-serif;margin-bottom:16px}
</style>
