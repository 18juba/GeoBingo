<script setup lang="ts">
import { translate, type Locale } from '~/i18n/messages'

const props = withDefaults(defineProps<{
  pageLocale?: Locale
  compact?: boolean
  showAction?: boolean
}>(), {
  pageLocale: undefined,
  compact: false,
  showAction: false,
})

const emit = defineEmits<{ play: [] }>()
const { locale } = useI18n()
const tr = (key: string) => translate(props.pageLocale ?? locale.value, key)

const steps = [
  { icon: 'i-pixelarticons-grid', title: 'Cruze as pistas', note: 'Linha + coluna = 1 país' },
  { icon: 'i-pixelarticons-flag', title: 'Sem repetir', note: '9 países únicos' },
  { icon: 'i-pixelarticons-check', title: 'Envie e vença', note: 'Menor tempo vence' },
] as const

const modes = [
  { icon: 'i-pixelarticons-calendar', title: 'Desafio diário', note: '1 cartela por dia, com ranking' },
  { icon: 'i-pixelarticons-zap', title: 'Treino', note: 'Ilimitado, correção na hora' },
  { icon: 'i-pixelarticons-users', title: 'Desafiar amigo', note: 'Duelo 1v1 na mesma cartela' },
  { icon: 'i-pixelarticons-book-open', title: 'Passaporte', note: '258 países e curiosidades' },
] as const
</script>

<template>
  <div class="grid gap-0">
    <ol
      class="grid grid-cols-3 divide-x divide-[var(--color-border-subtle)]/70 max-[640px]:grid-cols-1 max-[640px]:divide-x-0 max-[640px]:divide-y"
    >
      <li
        v-for="step in steps"
        :key="step.title"
        class="flex flex-col items-center justify-center gap-2 text-center max-[640px]:flex-row max-[640px]:justify-start max-[640px]:gap-3.5 max-[640px]:px-5 max-[640px]:py-4 max-[640px]:text-left"
        :class="compact ? 'px-4 py-4' : 'px-6 py-6'"
      >
        <span class="grid size-10 shrink-0 place-items-center rounded-md border border-[var(--color-border-subtle)] bg-[var(--color-surface-elevated)] text-[var(--color-accent)]" aria-hidden="true">
          <UIcon :name="step.icon" class="size-5" />
        </span>
        <div class="grid gap-0.5">
          <strong class="leading-[1.1] font-normal text-white" :class="compact ? 'text-[21px]' : 'text-[23px]'">{{ tr(step.title) }}</strong>
          <span class="text-[17px] leading-[1.2] text-[var(--color-ink-muted)]">{{ tr(step.note) }}</span>
        </div>
      </li>
    </ol>

    <ul
      class="grid divide-x divide-[var(--color-border-subtle)]/70 border-t border-[var(--color-border-subtle)]"
      :class="compact
        ? 'grid-cols-2 divide-x-0 max-[480px]:grid-cols-1 max-[480px]:divide-y'
        : 'grid-cols-4 max-[900px]:grid-cols-2 max-[900px]:divide-x-0 max-[480px]:grid-cols-1 max-[480px]:divide-y'"
    >
      <li
        v-for="(mode, idx) in modes"
        :key="mode.title"
        class="flex flex-col items-center justify-center gap-2 text-center max-[480px]:flex-row max-[480px]:justify-start max-[480px]:gap-3.5 max-[480px]:border-0 max-[480px]:px-5 max-[480px]:py-4 max-[480px]:text-left"
        :class="[
          compact ? 'border-[var(--color-border-subtle)]/70 px-4 py-4' : 'px-5 py-6 max-[900px]:border-[var(--color-border-subtle)]/70',
          idx % 2 === 1 && (compact ? 'border-l' : 'max-[900px]:border-l'),
          idx >= 2 && (compact ? 'border-t' : 'max-[900px]:border-t'),
        ]"
      >
        <span class="grid size-10 shrink-0 place-items-center rounded-md border border-[var(--color-border-subtle)] bg-[var(--color-surface-elevated)] text-[var(--color-success-ink)]" aria-hidden="true">
          <UIcon :name="mode.icon" class="size-5" />
        </span>
        <div class="grid gap-0.5">
          <strong class="leading-[1.1] font-normal text-white" :class="compact ? 'text-[20px]' : 'text-[21px]'">{{ tr(mode.title) }}</strong>
          <span class="text-[17px] leading-[1.2] text-[var(--color-ink-muted)]">{{ tr(mode.note) }}</span>
        </div>
      </li>
    </ul>

    <div v-if="showAction" class="flex justify-center border-t border-[var(--color-border-subtle)] px-6 py-5">
      <GameAction variant="dialog-primary" to="/game" class="min-w-[180px] gap-2" @click="emit('play')">
        <UIcon name="i-pixelarticons-play" class="size-5 shrink-0" aria-hidden="true" />
        <span>{{ tr('Jogar') }}</span>
      </GameAction>
    </div>
  </div>
</template>
