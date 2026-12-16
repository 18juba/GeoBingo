<script setup lang="ts">
const { t } = useI18n()
const open = defineModel<boolean>('open', { required: true })
const emit = defineEmits<{ leave: [] }>()
const continueBtn = ref<{ focus: () => void }>()

function focusContinue() {
  continueBtn.value?.focus()
}
</script>
<template>
  <GameDialog v-model:open="open" size="sm"
    :title="t('Sair da partida?')"
    :description="t('Seu progresso fica salvo.')"
    flow @after:enter="focusContinue">
    <section class="dialog-scroll grid gap-4 px-8 pt-7 pb-6 max-[480px]:px-4 max-[480px]:pt-5 max-[480px]:pb-5">
      <h2 class="text-[clamp(36px,5vw,48px)] leading-[1.05] font-normal">{{ t('Sair da partida?') }}</h2>
      <p class="font-[var(--font-body)] text-[16px] leading-[1.45] text-[var(--color-ink-soft)]">{{ t('Seu progresso fica salvo.') }}</p>
      <div class="exit-actions mt-2 grid grid-cols-2 gap-2.5 max-[480px]:gap-2">
        <GameAction ref="continueBtn" variant="dialog-primary" class="min-w-0 !px-2.5 !text-[clamp(17px,4vw,24px)] whitespace-nowrap max-[480px]:!px-1.5" @click="open = false">
          {{ t('Continuar jogando') }}
        </GameAction>
        <GameAction variant="secondary" class="min-w-0 !px-2.5 !text-[clamp(17px,4vw,24px)] whitespace-nowrap max-[480px]:!px-1.5" @click="emit('leave')">
          {{ t('Sair para o menu') }}
        </GameAction>
      </div>
    </section>
    <AccessibilityTools />
  </GameDialog>
</template>
