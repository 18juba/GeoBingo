<script setup lang="ts">
import { locales } from '~/i18n/messages'
withDefaults(defineProps<{ voice?: boolean }>(), { voice: false })
const { settings } = useGameSettings()
const { t } = useI18n()
const names = ['Português (Brasil)', 'English (United States)', 'Español (España)']
const flags = ['br', 'us', 'es']
</script>
<template>
  <div class="language-flags" role="group" :aria-label="t(voice ? 'Idioma da voz' : 'Idioma da interface')">
    <button v-for="(code, i) in locales" :key="code" type="button" :lang="code" :aria-label="names[i]" :title="names[i]"
      :aria-pressed="settings[voice ? 'language' : 'interfaceLanguage'] === code"
      @click="settings[voice ? 'language' : 'interfaceLanguage'] = code"><img :src="'/images/board/' + flags[i] + '.png'" alt="" width="30" height="20"></button>
  </div>
</template>
<style>
.language-flags {display:inline-flex;gap:5px;flex-shrink:0}
.language-flags button {min-width:44px;min-height:44px;border:2px solid transparent;border-radius:6px;background:#282a43;cursor:pointer;font:25px/1.1 system-ui}
.language-flags button[aria-pressed=true] {border-color:#a6e7f3;background:#3c4b62;box-shadow:inset 0 -3px #a6e7f3}
.language-flags img {display:block;margin:auto;image-rendering:pixelated;object-fit:contain}
.language-flags button:focus-visible {outline:3px solid #a6e7f3;outline-offset:2px}
</style>
