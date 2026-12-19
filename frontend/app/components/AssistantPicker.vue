<script setup lang="ts">
import { assistants, type AssistantName } from '~/utils/assistants'

const props = defineProps<{ initial: AssistantName }>()
const emit = defineEmits<{ confirm: [name: AssistantName]; back: [] }>()
const selected = ref(props.initial)
const group = ref<HTMLElement>()
const audio = useGameAudio()
const { t } = useI18n()

onMounted(() => group.value?.querySelector<HTMLInputElement>('input:checked')?.focus({ preventScroll: true }))
</script>

<template>
  <section class="picker min-h-svh px-5 py-8 text-[var(--color-ink)] max-sm:px-3 max-sm:py-4">
    <div class="mx-auto max-w-[960px]">
      <header class="flex items-center justify-between border-b border-[var(--color-border-subtle)] pb-3">
        <span lang="en" class="text-[34px] leading-none">Geo<span class="text-[var(--color-accent)]">Bingo</span></span>
        <GameAction variant="subtle" class="text-[25px]" @click="emit('back')">‹ {{ t('Voltar') }}</GameAction>
      </header>
      <h1 id="picker-heading" class="mt-8 mb-5 text-[clamp(38px,6vw,64px)] leading-none">{{ t('Escolha seu assistente') }}</h1>
      <div ref="group" role="radiogroup" aria-labelledby="picker-heading" class="grid grid-cols-2 gap-5 max-sm:grid-cols-1 max-sm:gap-3">
        <UiPanel v-for="(bird, name) in assistants" :key="name" as="article" padding="none"
          class="card relative overflow-hidden" :class="{ chosen: selected === name }">
          <input :id="'pick-' + name" v-model="selected" type="radio" name="assistant" :value="name"
            class="sr-only" :aria-labelledby="'name-' + name" :aria-describedby="'bio-' + name" @change="audio.play('switch')">
          <label :for="'pick-' + name" class="flex h-full cursor-pointer flex-col max-sm:grid max-sm:grid-cols-[76px_1fr]">
            <span class="scene relative grid h-[186px] place-items-end justify-center overflow-hidden max-sm:h-full" :class="{ warm: name === 'Guilherme' }" aria-hidden="true">
              <svg viewBox="0 0 248 96" preserveAspectRatio="none" shape-rendering="crispEdges" class="absolute inset-0 size-full">
                <rect v-for="i in 46" :key="i" :x="((i - 1) * 73 + 15) % 248" :y="((i - 1) * 43 + 7) % 78" width="1" height="1" fill="currentColor" opacity=".45"/>
                <path class="moon" d="M190 13h8v2h3v3h2v8h-2v3h-3v2h-8v-2h-3v-3h-2v-8h2v-3h3z"/>
                <path class="ridge" d="M0 76h13v-5h11v-5h13v-6h17v4h10v6h17v6h12v4h36v-4h13v-4h18v-4h13v-6h14v-4h14v5h13v7h16v6h18v20H0z"/>
                <path class="hill" d="M0 83h26v-3h23v3h35v4h48v-4h31v-5h26v-3h21v3h18v3h20v15H0z"/>
              </svg>
              <span class="absolute bottom-3 left-1/2 h-2 w-[116px] -translate-x-1/2 rounded-[50%] bg-[var(--color-bg-deep)]/50 max-sm:hidden" />
              <AssistantSprite :character="name" :class="name === 'Edson' ? 'size-[146px]' : 'size-48'" class="relative max-sm:mb-4 max-sm:size-[74px]" />
            </span>
            <span class="flex flex-1 flex-col px-6 pt-4 pb-5 max-sm:p-3">
              <span class="font-body text-xs font-semibold tracking-widest text-[var(--color-accent-soft)] uppercase">{{ t(bird.species) }}</span>
              <span :id="'name-' + name" class="mt-1 mb-2 text-[48px] leading-none max-sm:text-3xl">{{ name }}</span>
              <span :id="'bio-' + name" class="mb-4 font-body text-[17px] leading-normal text-[var(--color-ink-soft)] max-sm:mb-2 max-sm:text-sm">{{ t(bird.personality) }}</span>
              <span class="mt-auto border-t border-[var(--color-border-subtle)] pt-3 text-[23px] leading-none max-sm:pt-2">{{ t('Origem') }}</span>
              <span class="mt-1 font-body text-[15px] leading-normal text-[var(--color-ink-muted)] max-sm:text-sm">{{ t(bird.origin) }}</span>
            </span>
            <span class="marker" aria-hidden="true">{{ selected === name ? '✓' : '' }}</span>
          </label>
        </UiPanel>
      </div>
      <UiPanel padding="sm" class="mt-5 flex flex-wrap items-center justify-between gap-3 !border">
        <span aria-live="polite" class="flex items-center gap-3 text-2xl text-[var(--color-ink-soft)]">
          <AssistantSprite :character="selected" class="size-10" />“{{ t(assistants[selected].greeting) }}”
        </span>
        <GameAction variant="dialog-primary" class="max-sm:w-full" @click="emit('confirm', selected)">{{ t('Jogar com {name}', { name: selected }) }} ▸</GameAction>
      </UiPanel>
    </div>
  </section>
</template>

<style scoped>
.picker { background: linear-gradient(#080912bc, #080912e0), url('/images/game-starfield.webp') center / cover; }
.card.chosen { border-color: var(--color-accent-soft); }
.card:has(input:focus-visible) { outline: 3px solid var(--color-focus); outline-offset: 3px; }
.marker { position: absolute; top: 14px; right: 14px; display: grid; place-items: center; width: 23px; height: 23px; border: 2px solid var(--color-ink-subtle); border-radius: 50%; background: var(--color-surface); font: bold 16px/1 system-ui; }
.chosen .marker { background: var(--color-accent-soft); border-color: var(--color-accent-soft); color: var(--color-bg-deep); }
.scene { background: linear-gradient(#172039, #283b51); --moon: #44617b; --ridge: #263c56; --hill: #203348; }
.warm { background: linear-gradient(#302630, #504137); --moon: #926043; --ridge: #4b493c; --hill: #303f34; }
.moon { fill: var(--moon); } .ridge { fill: var(--ridge); } .hill { fill: var(--hill); }
@media (max-width: 639px) {
  .marker { left: 8px; top: 8px; }
  .scene svg { inset: auto auto 0 -100px; width: 288px; height: 112px; }
}
</style>
