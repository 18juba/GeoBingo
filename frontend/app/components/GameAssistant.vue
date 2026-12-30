<script setup lang="ts">
import type { AssistantName, AssistantPose } from '~/utils/assistants'
const props = withDefaults(defineProps<{
  character: AssistantName
  pose?: AssistantPose
  showContent?: boolean
  message: string
  examples?: Array<{ label: string; url: string }>
  note?: string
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

const containerClass = computed(() => {
  if (props.tone === 'fact') return 'border-[var(--color-success-border)] bg-[var(--color-success-bg)]/55'
  if (props.tone === 'error') return 'border-[var(--color-danger-border)] bg-[var(--color-danger-bg)]/55'
  return 'border-[var(--color-border-subtle)] bg-[var(--color-surface-elevated)]'
})
</script>

<template>
  <aside
    v-if="showContent"
    class="mt-4 flex min-h-[72px] flex-col justify-center gap-2.5 rounded-lg border px-3.5 py-2.5 motion-safe:transition-[background-color,border-color] motion-safe:duration-150 max-[480px]:mt-3.5 max-[480px]:min-h-[104px] max-[480px]:px-3 max-[480px]:py-2.5 short-game:mt-2.5 short-game:min-h-[54px] short-game:py-1.5"
    :class="containerClass"
    :aria-label="t('Assistente') + ' · ' + character"
  >
    <div class="flex flex-wrap items-center gap-3 max-[480px]:grid max-[480px]:grid-cols-[auto_minmax(0,1fr)] max-[480px]:items-center max-[480px]:gap-x-2.5 max-[480px]:gap-y-2">
      <AssistantSprite :key="pose + message" :character="character" :pose="pose" class="size-10 max-[480px]:size-9" />
      <div class="min-w-0 flex-1" aria-live="polite">
        <span
          v-if="label"
          class="mb-0.5 block font-body text-[12px] tracking-[0.06em] uppercase"
          :class="tone === 'fact' ? 'text-[var(--color-success-ink)]' : tone === 'error' ? 'text-[var(--color-danger-ink)]' : 'text-[var(--color-accent)]'"
        >
          {{ label }}
        </span>
        <p class="bubble text-[clamp(17px,1.4vw,21px)] leading-[1.2] text-[var(--color-ink-soft)] [overflow-wrap:anywhere] max-[480px]:text-[16px] max-[480px]:leading-[1.24]">
          {{ message }}
        </p>
        <p v-if="examples?.length || note" class="mt-0.5 flex flex-wrap items-center gap-x-2 gap-y-0.5 font-body text-[12px] text-[var(--color-ink-muted)]">
          <template v-for="(example, idx) in examples" :key="example.url">
            <span v-if="idx > 0" aria-hidden="true" class="text-[var(--color-ink-subtle)]">·</span>
            <a
              :href="example.url"
              target="_blank"
              rel="noopener noreferrer"
              class="inline-flex items-center gap-0.5 text-[var(--color-accent-soft)] underline decoration-[var(--color-border-panel)] underline-offset-2 hover:text-white"
            >
              <span>{{ example.label }}</span>
              <UIcon name="i-pixelarticons-external-link" class="size-3 shrink-0 opacity-75" aria-hidden="true" />
            </a>
          </template>
          <span v-if="examples?.length && note" aria-hidden="true" class="text-[var(--color-ink-subtle)]">—</span>
          <span v-if="note" class="text-[var(--color-ink-subtle)]">{{ note }}</span>
        </p>
      </div>
      <GameAction
        v-if="showAction"
        class="action shrink-0 gap-1.5 text-[19px] max-[480px]:col-span-2 max-[480px]:min-h-10 max-[480px]:w-full max-[480px]:py-1.5 max-[480px]:text-[18px]"
        :disabled="!canRequestAction"
        :aria-keyshortcuts="shortcut || undefined"
        @click="emit('action')"
      >
        {{ actionLabel || t('Dica') }} ▸
        <UiKbd v-if="shortcut && canRequestAction" aria-hidden="true" class="ml-0.5">{{ shortcut.toUpperCase() }}</UiKbd>
      </GameAction>
    </div>
  </aside>
</template>
