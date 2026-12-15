<script setup lang="ts">
const { t } = useI18n()
const open = defineModel<boolean>('open', { required: true })
const emit = defineEmits<{ leave: [] }>()
const continueBtn = ref<HTMLButtonElement>()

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
      <p class="font-[var(--font-body)] text-[16px] leading-[1.45] text-[#dde0ea]">{{ t('Seu progresso fica salvo.') }}</p>
      <div class="exit-actions mt-2 grid grid-cols-2 gap-2.5 max-[480px]:gap-2">
        <button ref="continueBtn" type="button"
          class="min-h-12 min-w-0 cursor-pointer rounded-md bg-[var(--color-primary)] px-2.5 py-2 text-[clamp(17px,4vw,24px)] leading-[1.1] whitespace-nowrap text-[var(--color-ink-primary)] hover:bg-[var(--color-primary-hover)] focus-visible:outline-[3px] focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)] motion-safe:transition-[background-color,transform] motion-safe:duration-150 motion-safe:active:scale-[.97] max-[480px]:px-1.5"
          @click="open = false">
          {{ t('Continuar jogando') }}
        </button>
        <button type="button"
          class="min-h-12 min-w-0 cursor-pointer rounded-md bg-[var(--color-surface-hover)] px-2.5 py-2 text-[clamp(17px,4vw,24px)] leading-[1.1] whitespace-nowrap text-white hover:bg-[#343750] focus-visible:outline-[3px] focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)] motion-safe:transition-[background-color,transform] motion-safe:duration-150 motion-safe:active:scale-[.97] max-[480px]:px-1.5"
          @click="emit('leave')">
          {{ t('Sair para o menu') }}
        </button>
      </div>
    </section>
    <AccessibilityTools />
  </GameDialog>
</template>
