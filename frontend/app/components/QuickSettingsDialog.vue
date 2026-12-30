<script setup lang="ts">
const open = defineModel<boolean>('open', { required: true })
const { t } = useI18n()
const { storageError, load: loadSettings } = useGameSettings()

watch(open, value => {
  if (value) loadSettings()
})
</script>

<template>
  <GameDialog
    v-model:open="open"
    size="md"
    :title="t('Configurações rápidas')"
    :description="t('Ajuste som, idioma, assistente e visual dos países.')"
    flow
  >
    <section class="dialog-scroll grid min-h-0 gap-2 overflow-auto px-6 pt-5 pb-5 max-[480px]:px-4 max-[480px]:py-4">
      <h2 class="text-[clamp(28px,4vw,38px)] leading-none font-normal">{{ t('Configurações rápidas') }}</h2>
      <GameSettingsFields compact id-prefix="quick-" :show-bottom-border="false" />
      <UiNotice v-if="storageError" tone="danger" role="status">{{ t('Não foi possível salvar as preferências neste navegador.') }}</UiNotice>
    </section>
  </GameDialog>
</template>
