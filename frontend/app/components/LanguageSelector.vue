<script setup lang="ts">
import { locales } from '~/i18n/messages'
const props = withDefaults(defineProps<{ voice?: boolean; labelledby?: string; subtle?: boolean }>(), { voice: false, subtle: false })
const { settings } = useGameSettings()
const { t } = useI18n()
const names = ['Português (Brasil)', 'English (United States)', 'Español (España)']
const flags = ['br', 'us', 'es']
const groupEl = ref<HTMLElement>()
const settingKey = computed(() => props.voice ? 'language' : 'interfaceLanguage')

function onKeydown(event: KeyboardEvent, index: number) {
  let next = index
  if (event.key === 'ArrowRight' || event.key === 'ArrowDown') next = (index + 1) % locales.length
  else if (event.key === 'ArrowLeft' || event.key === 'ArrowUp') next = (index - 1 + locales.length) % locales.length
  else if (event.key === 'Home') next = 0
  else if (event.key === 'End') next = locales.length - 1
  else return
  event.preventDefault()
  const code = locales[next]!
  settings.value[settingKey.value] = code
  void nextTick(() => {
    groupEl.value?.querySelectorAll<HTMLButtonElement>('button')[next]?.focus()
  })
}
</script>
<template>
  <div ref="groupEl" class="inline-flex shrink-0 gap-1" role="group"
    :aria-labelledby="labelledby"
    :aria-label="labelledby ? undefined : t(voice ? 'Idioma da voz' : 'Idioma da interface')">
    <button v-for="(code, i) in locales" :key="code" type="button" :lang="code" :aria-label="names[i]" :title="names[i]"
      :aria-pressed="settings[settingKey] === code"
      :tabindex="settings[settingKey] === code ? 0 : -1"
      class="grid min-h-11 min-w-11 cursor-pointer place-items-center rounded-md border-2 motion-safe:transition-[background-color,border-color,opacity] motion-safe:duration-150 focus-visible:outline-[3px] focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)]"
      :class="[
        subtle ? 'border-transparent bg-transparent opacity-65 hover:bg-[var(--color-overlay-hover)] hover:opacity-100 aria-pressed:border-[var(--color-accent)] aria-pressed:bg-[var(--color-accent-bg)] aria-pressed:opacity-100'
          : 'border-transparent bg-[var(--color-surface-hover)] hover:bg-[var(--color-surface-hover-strong)] aria-pressed:border-[var(--color-focus)] aria-pressed:bg-[#3c4b62] aria-pressed:shadow-[inset_0_-3px_var(--color-focus)]',
      ]"
      @click="settings[settingKey] = code"
      @keydown="onKeydown($event, i)">
      <img :src="'/images/board/' + flags[i] + '.png'" alt="" width="28" height="19" class="block object-contain [image-rendering:pixelated]">
    </button>
  </div>
</template>
