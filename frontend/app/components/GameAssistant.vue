<script setup lang="ts">
defineProps<{
  hasResults: boolean
  hintActive: boolean
  message: string
  canRequestHint: boolean
}>()

const emit = defineEmits<{
  requestHint: []
}>()

const { t } = useI18n()
</script>

<template>
  <aside class="grid min-w-0 content-center gap-[1.2rem] border-l-2 border-[#35374d] pl-[clamp(16px,2vw,32px)] max-[800px]:grid-cols-[auto_1fr] max-[800px]:items-center max-[800px]:gap-3 max-[800px]:border-l-0 max-[800px]:border-t max-[800px]:border-[#44475b] max-[800px]:pt-4 max-[800px]:pl-0 max-[480px]:grid-cols-[64px_minmax(0,1fr)] short-game:gap-3">
    <div class="bird flex min-w-0 items-center gap-[clamp(12px,2vw,32px)] max-[800px]:max-w-[88px] max-[800px]:flex-col max-[800px]:gap-0">
      <img src="/images/board/assistant.png" alt="" class="h-24 w-[clamp(65px,7vw,106px)] object-contain [image-rendering:pixelated] max-[800px]:h-16 max-[480px]:w-[60px] short-game:h-[clamp(50px,10svh,79px)]">
      <h2 class="text-[clamp(1.6rem,2.8vw,2.65rem)] font-normal max-[800px]:text-[22px] max-[480px]:text-[20px]">{{ t('Assistente') }}</h2>
    </div>
    <div class="bubble relative min-w-0 rounded-lg border border-[#494d67] bg-[#202237] p-[1em] [overflow-wrap:anywhere] before:absolute before:top-[-8px] before:left-[30px] before:size-3.5 before:rotate-45 before:border-t before:border-l before:border-[#494d67] before:bg-inherit before:content-[''] max-[800px]:before:hidden max-[480px]:p-2.5 short-game:p-3" aria-live="polite">
      <h3 class="mb-[.4em] text-[1.28em] font-normal text-[#91d1dc]">{{ t(hasResults ? 'Resultados' : hintActive ? 'Uma pista…' : 'Quer uma dica?') }}</h3>
      <p>{{ message }}</p>
    </div>
    <GameAction class="action max-[800px]:col-start-2" :disabled="!canRequestHint" @click="emit('requestHint')">
      {{ t(hintActive ? 'Outra dica' : 'Pedir uma dica') }} ▸
    </GameAction>
    <AccessibilityTools class="assistant-reading col-span-full min-w-0" />
  </aside>
</template>
