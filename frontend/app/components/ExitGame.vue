<script setup lang="ts">
const { t } = useI18n()
const open = defineModel<boolean>('open', { required:true })
const { restoreFocus } = useDialogFocus(open)
const emit = defineEmits<{ leave: [] }>()
</script>
<template>
  <UModal v-model:open="open" :content="{ onCloseAutoFocus: restoreFocus }" :title="t('Sair da partida?')" :description="t('Quer voltar ao menu principal?')" :close="false"
    :ui="{content:'exit-dialog',overlay:'exit-overlay'}">
    <template #content><section class="exit-content"><h2>{{ t('Sair da partida?') }}</h2><p>{{ t('Quer voltar ao menu principal?') }}</p><div class="exit-actions"><button type="button" class="exit-continue" @click="open=false">{{ t('Continuar jogando') }}</button><button type="button" class="exit-leave" @click="emit('leave')">{{ t('Sair para o menu') }}</button></div><AccessibilityTools /></section></template>
  </UModal>
</template>
<style>
.exit-dialog {width:calc(100vw - 32px);max-width:510px;max-height:calc(100dvh - 32px);overflow:auto;border:2px solid #505674;border-radius:12px;background:#16172a;color:#fff}
.exit-overlay {background:rgb(6 7 18 / .79)}
.exit-content {padding:26px 36px 36px;font-family:'Jersey 15',sans-serif}
.exit-content h2 {font-size:52px;font-weight:400;line-height:1.1;margin-bottom:24px}
.exit-content p {font:20px/1.3 Arial,sans-serif;color:#dde0ea;margin-bottom:30px}
.exit-actions {display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:12px;margin-bottom:20px}
.exit-actions button {min-width:0;min-height:46px;padding:10px 8px;font:clamp(16px,4vw,25px)/1.1 'Jersey 15',sans-serif;border-radius:6px;cursor:pointer;white-space:nowrap}
.exit-continue {background:#59953b;color:#090f0b}
.exit-leave {background:#282a43;color:#fff}
.exit-content button:focus-visible {outline:3px solid #a6e7f3;outline-offset:3px}
@media(max-width:480px) {.exit-content {padding:20px 14px}.exit-content h2 {font-size:40px}.exit-actions {gap:6px}.exit-actions button {padding-inline:4px}}
</style>
