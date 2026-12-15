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
const { settings } = useGameSettings()
</script>

<template>
  <aside
    v-if="!hasResults || settings.voice"
    class="mt-4 flex flex-col gap-2.5 rounded-lg border border-[var(--color-border-subtle)] bg-[var(--color-surface-elevated)] px-3.5 py-2.5 short-game:mt-3 short-game:py-2"
    :aria-label="t('Assistente')"
  >
    <div v-if="!hasResults" class="flex flex-wrap items-center gap-3 max-[480px]:gap-2">
      <img src="/images/board/assistant.png" alt="" class="size-10 shrink-0 object-contain [image-rendering:pixelated] max-[480px]:size-9">
      <p class="bubble min-w-0 flex-1 text-[clamp(17px,1.4vw,21px)] leading-[1.2] text-[#dde0ea] [overflow-wrap:anywhere]" aria-live="polite">
        {{ message }}
      </p>
      <GameAction
        class="action shrink-0 text-[19px]"
        :disabled="!canRequestHint"
        :aria-keyshortcuts="'h'"
        @click="emit('requestHint')"
      >
        {{ t(hintActive ? 'Outra dica' : 'Dica') }} ▸
      </GameAction>
    </div>
    <AccessibilityTools class="assistant-reading !border-t-0 !bg-transparent !p-0" :class="!hasResults && '!border-t !border-[var(--color-border-subtle)] !pt-2'" />
  </aside>
</template>
