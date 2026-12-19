<script setup lang="ts">
import { assistants, type AssistantName } from '~/utils/assistants'
import { countryName } from '~/utils/countries'

const open = defineModel<boolean>('open', { required: true })
const props = withDefaults(defineProps<{
  initial: AssistantName
  cancellable?: boolean
}>(), { cancellable: true })
const emit = defineEmits<{ confirm: [name: AssistantName]; back: [] }>()

const selected = ref<AssistantName>(props.initial)
const confirming = ref(false)
const group = ref<HTMLElement>()
const audio = useGameAudio()
const { t, locale } = useI18n()

watch(open, value => {
  if (value) {
    selected.value = props.initial
    confirming.value = false
  }
})

function focusSelected() {
  group.value?.querySelector<HTMLInputElement>('input:checked')?.focus({ preventScroll: true })
}

function confirm() {
  if (confirming.value) return
  confirming.value = true
  emit('confirm', selected.value)
}

function handleEscape(event: KeyboardEvent) {
  event.preventDefault()
  if (confirming.value) return
  emit('back')
}
</script>

<template>
  <GameDialog
    v-model:open="open"
    size="md"
    :dismiss-on-outside="false"
    :on-escape="handleEscape"
    :title="t('Escolha seu assistente')"
    :description="t(assistants[selected].description)"
    flow
    @after:enter="focusSelected"
  >
    <div class="modal-navigation">
      <ModalDismiss :label="t(cancellable ? 'Voltar' : 'Voltar ao menu')" close @dismiss="emit('back')" />
    </div>
    <form
      id="assistant-picker-form"
      class="dialog-scroll grid min-h-0 gap-4 overflow-auto px-7 pt-5 pb-5 max-[600px]:px-4 max-[600px]:py-4"
      @submit.prevent="confirm"
    >
      <h2 id="picker-heading" class="text-[clamp(30px,4vw,38px)] leading-[1.05] font-normal text-white">
        {{ t('Escolha seu assistente') }}
      </h2>

      <div ref="group" role="radiogroup" aria-labelledby="picker-heading" class="grid grid-cols-2 gap-4 max-[480px]:grid-cols-1 max-[480px]:gap-2.5">
        <label
          v-for="(bird, name) in assistants"
          :key="name"
          :for="'pick-' + name"
          class="relative flex cursor-pointer flex-col items-center gap-3 rounded-lg border-2 px-4 pt-5 pb-4 text-center motion-safe:transition-[background-color,border-color,color] motion-safe:duration-150 has-[input:focus-visible]:outline-[3px] has-[input:focus-visible]:outline-offset-2 has-[input:focus-visible]:outline-[var(--color-focus)] max-[480px]:flex-row max-[480px]:gap-3.5 max-[480px]:px-3.5 max-[480px]:py-3 max-[480px]:text-left"
          :class="selected === name
            ? 'border-[var(--color-accent)] bg-[var(--color-accent-bg)] text-[var(--color-accent-soft)]'
            : 'border-[var(--color-border-subtle)] bg-[var(--color-surface-card)] text-[var(--color-ink)] hover:border-[var(--color-border-strong)] hover:bg-[var(--color-surface-hover)]'"
        >
          <input
            :id="'pick-' + name"
            v-model="selected"
            type="radio"
            name="assistant"
            :value="name"
            class="sr-only"
            :aria-labelledby="'pick-name-' + name"
            :aria-describedby="'pick-meta-' + name"
            @change="audio.play('switch')"
          >
          <span
            aria-hidden="true"
            class="absolute top-2.5 right-2.5 grid size-5 place-items-center rounded-full border"
            :class="selected === name
              ? 'border-[var(--color-accent-soft)] bg-[var(--color-accent-soft)] text-[var(--color-bg-deep)]'
              : 'border-[var(--color-border-strong)] bg-[var(--color-surface)]'"
          >
            <UIcon v-if="selected === name" name="i-pixelarticons-check" class="size-3.5" />
          </span>

          <span class="grid h-[120px] shrink-0 place-items-end justify-center max-[480px]:h-[76px] max-[480px]:w-[82px]" aria-hidden="true">
            <AssistantSprite
              :character="name"
              :pose="selected === name ? 'celebrate' : 'idle'"
              :class="name === 'Edson' ? 'size-[94px] max-[480px]:size-[66px]' : 'size-[116px] max-[480px]:size-[80px]'"
            />
          </span>

          <span class="flex w-full min-w-0 flex-1 flex-col items-center gap-1.5 max-[480px]:items-start max-[480px]:pr-6">
            <span class="grid gap-0.5 text-center max-[480px]:text-left">
              <span class="text-[26px] leading-[1.05] max-[480px]:text-[24px]">
                <span :id="'pick-name-' + name">{{ name }}</span>,
              </span>
              <span
                class="text-[20px] leading-[1.1] max-[480px]:text-[19px]"
                :class="selected === name ? 'text-[var(--color-accent-soft)]/90' : 'text-[var(--color-ink-muted)]'"
              >
                {{ t(bird.presentation) }}
              </span>
            </span>
            <img
              :src="'/images/board/' + bird.originFlag + '.png'"
              alt=""
              :title="countryName(bird.originFlag, locale)"
              width="26"
              height="17"
              class="mt-auto block shrink-0 rounded-[2px] border border-white/10 object-contain [image-rendering:pixelated]"
            >
            <span :id="'pick-meta-' + name" class="sr-only">
              {{ t(bird.species) }} · {{ t('Origem') }}: {{ countryName(bird.originFlag, locale) }} · {{ t(bird.description) }}
            </span>
          </span>
        </label>
      </div>

      <p aria-live="polite" class="min-h-[2.8em] border-t border-[var(--color-border-subtle)] pt-3 font-[var(--font-body)] text-[14px] leading-[1.4] text-[var(--color-ink-soft)]">
        {{ t(assistants[selected].description) }}
      </p>
    </form>

    <div class="border-t border-[var(--color-border-subtle)] px-7 py-4 max-[600px]:px-4">
      <GameAction type="submit" form="assistant-picker-form" variant="dialog-primary" class="w-full gap-2 whitespace-nowrap">
        {{ t('Jogar com {name}', { name: selected }) }}
        <UiKbd aria-hidden="true" tone="accent">↵</UiKbd>
      </GameAction>
    </div>
  </GameDialog>
</template>
