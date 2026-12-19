<script setup lang="ts">
import type { AssistantName, AssistantPose } from '~/utils/assistants'
const props = withDefaults(defineProps<{
  character: AssistantName
  pose?: AssistantPose
  showContent?: boolean
  message: string
  label?: string
  tone?: 'default' | 'fact' | 'error'
  showAction?: boolean
  actionLabel?: string
  canRequestAction?: boolean
  shortcut?: string
}>(), {
  pose: 'idle',
  showContent: true,
  label: '',
  tone: 'default',
  showAction: true,
  actionLabel: '',
  canRequestAction: true,
  shortcut: 'h',
})

const emit = defineEmits<{
  action: []
}>()

const { t } = useI18n()
const { settings } = useGameSettings()

const containerClass = computed(() => {
  if (props.tone === 'fact') return 'border-[var(--color-success-border)] bg-[var(--color-success-bg)]/55'
  if (props.tone === 'error') return 'border-[var(--color-danger-border)] bg-[var(--color-danger-bg)]/55'
  return 'border-[var(--color-border-subtle)] bg-[var(--color-surface-elevated)]'
})
</script>

<template>
  <aside
    v-if="showContent || settings.voice"
    class="mt-4 flex flex-col gap-2.5 rounded-lg border px-3.5 py-2.5 motion-safe:transition-[background-color,border-color] motion-safe:duration-150 short-game:mt-3 short-game:py-2"
    :class="containerClass"
    :aria-label="t('Assistente') + ' · ' + character"
  >
    <div v-if="showContent" class="flex flex-wrap items-center gap-3 max-[480px]:gap-2">
      <AssistantSprite :key="pose + message" :character="character" :pose="pose" class="size-10 max-[480px]:size-9" />
      <div class="min-w-0 flex-1" aria-live="polite">
        <span
          v-if="label"
          class="mb-0.5 block font-[var(--font-body)] text-[12px] tracking-[0.06em] uppercase"
          :class="tone === 'fact' ? 'text-[var(--color-success-ink)]' : tone === 'error' ? 'text-[var(--color-danger-ink)]' : 'text-[var(--color-accent)]'"
        >
          {{ label }}
        </span>
        <p class="bubble text-[clamp(17px,1.4vw,21px)] leading-[1.2] text-[var(--color-ink-soft)] [overflow-wrap:anywhere]">
          {{ message }}
        </p>
      </div>
      <GameAction
        v-if="showAction"
        class="action shrink-0 gap-1.5 text-[19px]"
        :disabled="!canRequestAction"
        :aria-keyshortcuts="shortcut || undefined"
        @click="emit('action')"
      >
        {{ actionLabel || t('Dica') }} ▸
        <UiKbd v-if="shortcut && canRequestAction" aria-hidden="true" class="ml-0.5">{{ shortcut.toUpperCase() }}</UiKbd>
      </GameAction>
    </div>
    <AccessibilityTools class="assistant-reading !border-t-0 !bg-transparent !p-0" :class="showContent && '!border-t !border-[var(--color-border-subtle)] !pt-2'" />
  </aside>
</template>
