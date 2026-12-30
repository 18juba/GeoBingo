<script setup lang="ts">
import { assistants, type AssistantName } from '~/utils/assistants'
import { countryName } from '~/utils/countries'
import type { FlagStyle } from '~/utils/game-display'

const props = withDefaults(defineProps<{
  compact?: boolean
  idPrefix?: string
  showBottomBorder?: boolean
}>(), {
  compact: false,
  idPrefix: '',
  showBottomBorder: true,
})

const { t, locale } = useI18n()
const { settings } = useGameSettings()

const assistantNames = Object.keys(assistants) as AssistantName[]
const flagStyles: readonly FlagStyle[] = ['real', 'pixelated']
const assistantGroupEl = ref<HTMLElement>()
const flagStyleGroupEl = ref<HTMLElement>()
const lastNonZeroEffects = ref(settings.value.effects > 0 ? settings.value.effects : 75)

const effectsEnabled = computed(() => settings.value.effects > 0)
const rowClass = computed(() => props.compact
  ? 'flex min-h-[64px] items-center justify-between gap-4 py-3 max-[600px]:flex-wrap max-[600px]:gap-2.5'
  : 'flex min-h-[76px] items-center justify-between gap-6 py-4 max-[900px]:flex-wrap max-[900px]:gap-3.5')
const labelClass = computed(() => props.compact
  ? 'text-[23px] leading-tight max-[480px]:text-[21px]'
  : 'text-[28px] max-[480px]:text-[25px]')

function selectAssistant(name: AssistantName) {
  if (settings.value.assistant === name) return
  settings.value.assistant = name
}

function selectFlagStyle(style: FlagStyle) {
  if (settings.value.flagStyle === style) return
  settings.value.flagStyle = style
}

function moveAssistantRadio(event: KeyboardEvent, current: AssistantName) {
  const index = assistantNames.indexOf(current)
  let nextIndex = -1
  if (event.key === 'ArrowRight' || event.key === 'ArrowDown') nextIndex = (index + 1) % assistantNames.length
  else if (event.key === 'ArrowLeft' || event.key === 'ArrowUp') nextIndex = (index - 1 + assistantNames.length) % assistantNames.length
  else if (event.key === 'Home') nextIndex = 0
  else if (event.key === 'End') nextIndex = assistantNames.length - 1
  else return
  event.preventDefault()
  const next = assistantNames[nextIndex]!
  selectAssistant(next)
  void nextTick(() => {
    assistantGroupEl.value?.querySelector<HTMLButtonElement>(`[data-assistant="${next}"]`)?.focus()
  })
}

function moveFlagStyleRadio(event: KeyboardEvent, current: FlagStyle) {
  const index = flagStyles.indexOf(current)
  let nextIndex = -1
  if (event.key === 'ArrowRight' || event.key === 'ArrowDown') nextIndex = (index + 1) % flagStyles.length
  else if (event.key === 'ArrowLeft' || event.key === 'ArrowUp') nextIndex = (index - 1 + flagStyles.length) % flagStyles.length
  else if (event.key === 'Home') nextIndex = 0
  else if (event.key === 'End') nextIndex = flagStyles.length - 1
  else return
  event.preventDefault()
  const next = flagStyles[nextIndex]!
  selectFlagStyle(next)
  void nextTick(() => {
    flagStyleGroupEl.value?.querySelector<HTMLButtonElement>(`[data-flag-style="${next}"]`)?.focus()
  })
}

function toggleEffects() {
  if (effectsEnabled.value) {
    lastNonZeroEffects.value = settings.value.effects
    settings.value.effects = 0
  } else {
    settings.value.effects = lastNonZeroEffects.value || 75
  }
}

function onEffectsInput(event: Event) {
  const target = event.target as HTMLInputElement
  const next = Number(target.value)
  if (!Number.isFinite(next)) return
  settings.value.effects = Math.max(0, Math.min(100, Math.round(next)))
  if (settings.value.effects > 0) lastNonZeroEffects.value = settings.value.effects
}
</script>

<template>
  <div>
    <div class="border-b border-[var(--color-border-subtle)]" :class="rowClass">
      <span :id="idPrefix + 'ui-lang-label'" :class="labelClass">{{ t(compact ? 'Idioma' : 'Idioma da interface') }}</span>
      <LanguageSelector :labelledby="idPrefix + 'ui-lang-label'" />
    </div>

    <div class="border-b border-[var(--color-border-subtle)]" :class="rowClass">
      <span :id="idPrefix + 'assistant-label'" :class="labelClass">{{ t('Assistente') }}</span>
      <div ref="assistantGroupEl" role="radiogroup" :aria-labelledby="idPrefix + 'assistant-label'" class="flex flex-wrap gap-2">
        <UiChip
          v-for="(bird, name, index) in assistants"
          :key="name"
          :data-assistant="name"
          :active="settings.assistant === name"
          tone="accent"
          :size="compact ? 'sm' : 'md'"
          role="radio"
          :aria-checked="settings.assistant === name"
          :aria-labelledby="idPrefix + 'cfg-assistant-name-' + name"
          :aria-describedby="idPrefix + 'cfg-assistant-meta-' + name"
          :tabindex="(settings.assistant ? settings.assistant === name : index === 0) ? 0 : -1"
          class="gap-2 pr-3 pl-2"
          @click="selectAssistant(name)"
          @keydown="moveAssistantRadio($event, name)"
        >
          <span class="grid size-8 shrink-0 place-items-end justify-center overflow-hidden" :class="compact && '!size-7'" aria-hidden="true">
            <AssistantSprite :character="name" :class="name === 'Edson' ? (compact ? 'size-6' : 'size-7') : (compact ? 'size-7' : 'size-8')" />
          </span>
          <span :id="idPrefix + 'cfg-assistant-name-' + name" class="leading-none">{{ name }}</span>
          <img
            :src="'/images/board/' + bird.originFlag + '.png'"
            alt=""
            :title="countryName(bird.originFlag, locale)"
            width="20"
            height="14"
            class="block shrink-0 rounded-[2px] border border-white/10 object-contain [image-rendering:pixelated]"
          >
          <span :id="idPrefix + 'cfg-assistant-meta-' + name" class="sr-only">{{ t(bird.species) }} · {{ t('Origem') }}: {{ countryName(bird.originFlag, locale) }}</span>
        </UiChip>
      </div>
    </div>

    <div class="border-b border-[var(--color-border-subtle)]" :class="rowClass">
      <span :id="idPrefix + 'flag-style-label'" :class="labelClass">{{ t('Visual dos países') }}</span>
      <div ref="flagStyleGroupEl" role="radiogroup" :aria-labelledby="idPrefix + 'flag-style-label'" class="flex flex-wrap gap-2">
        <UiChip
          v-for="style in flagStyles"
          :key="style"
          :data-flag-style="style"
          :active="settings.flagStyle === style"
          tone="accent"
          :size="compact ? 'sm' : 'md'"
          role="radio"
          :aria-checked="settings.flagStyle === style"
          :tabindex="settings.flagStyle === style ? 0 : -1"
          @click="selectFlagStyle(style)"
          @keydown="moveFlagStyleRadio($event, style)"
        >
          {{ t(style === 'real' ? 'Bandeiras reais' : 'Pixelizadas') }}
        </UiChip>
      </div>
    </div>

    <div class="border-b border-[var(--color-border-subtle)]" :class="rowClass">
      <div>
        <label :class="labelClass" :for="idPrefix + 'effects-toggle'">{{ t('Efeitos sonoros') }}</label>
      </div>
      <div class="flex flex-wrap items-center gap-4" :class="compact && '!gap-3'">
        <div v-if="effectsEnabled" class="flex items-center gap-2.5">
          <label class="sr-only" :for="idPrefix + 'effects-volume'">{{ t('Volume dos efeitos') }}</label>
          <input
            :id="idPrefix + 'effects-volume'"
            type="range"
            min="10"
            max="100"
            step="5"
            :value="settings.effects"
            class="w-28 cursor-pointer accent-[var(--color-accent)] focus-visible:outline-[3px] focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)]"
            :class="compact && '!w-24'"
            @input="onEffectsInput"
          >
          <span class="w-10 text-right font-body text-[14px] text-[var(--color-ink-muted)]">{{ settings.effects }}%</span>
        </div>
        <UiSwitch
          :id="idPrefix + 'effects-toggle'"
          :model-value="effectsEnabled"
          :size="compact ? 'sm' : 'md'"
          :label-on="t('Ativado')"
          :label-off="t('Desativado')"
          @update:model-value="toggleEffects"
        />
      </div>
    </div>

    <div :class="[rowClass, showBottomBorder && 'border-b border-[var(--color-border-subtle)]']">
      <div>
        <label :class="labelClass" :for="idPrefix + 'reduced-motion-toggle'">{{ t('Animações reduzidas') }}</label>
      </div>
      <UiSwitch
        :id="idPrefix + 'reduced-motion-toggle'"
        v-model="settings.reducedMotion"
        :size="compact ? 'sm' : 'md'"
        :label-on="t('Ativado')"
        :label-off="t('Desativado')"
      />
    </div>
  </div>
</template>
