<script setup lang="ts">
const { t } = useI18n()
useSeoMeta({ title: () => 'GeoBingo · ' + t('Configurações') })
const { settings, storageError, voiceSupported } = useGameSettings()
function voice() {
  settings.value.voice = !settings.value.voice
}
</script>
<template>
  <main class="world-page settings-page">
    <section class="settings-wrap">
      <NuxtLink class="world-back" to="/">{{ t('Voltar ao menu') }}</NuxtLink>
      <header class="settings-heading">
        <h1>{{ t('Configurações') }}</h1>
        <picture>
          <source srcset="/images/report-globe.webp" media="(prefers-reduced-motion: reduce)">
          <img src="/images/globo.gif" width="108" height="108" alt="">
        </picture>
      </header>
      <section class="settings-panel" aria-labelledby="access-title"><h2 id="access-title">{{ t('Acessibilidade e idioma') }}</h2>
        <div class="settings-row"><div><label for="voice-toggle">{{ t('Assistente de voz') }}</label><p>{{ t('Ler em voz alta as instruções e opções do jogo.') }}</p><p v-if="!voiceSupported" class="local-note">{{ t('Voz indisponível neste navegador.') }}</p></div>
          <button id="voice-toggle" type="button" class="voice-toggle" role="switch" :aria-checked="settings.voice" :disabled="!voiceSupported" @click="voice"><span>{{ t(settings.voice?'Ativado':'Desativado') }}</span><span class="toggle-track" :class="{ on:settings.voice }" aria-hidden="true"><i/></span></button>
        </div>
        <div class="settings-row"><span>{{ t('Idioma da interface') }}</span><LanguageSelector /></div>
        <div class="settings-row"><span>{{ t('Idioma da voz') }}</span><LanguageSelector voice /></div>
        <AccessibilityTools />
      </section>
      <p v-if="storageError" role="status" class="local-note">{{ t('Não foi possível salvar as preferências neste navegador.') }}</p>
    </section>
  </main>
</template>
<style src="../assets/css/secondary.css"></style>
