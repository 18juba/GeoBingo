<script setup lang="ts">
const { t } = useI18n()
useSeoMeta({ title: () => 'GeoBingo · ' + t('Configurações') })
const { settings, storageError, voiceSupported } = useGameSettings()
function voice() {
  settings.value.voice = !settings.value.voice
}
function adjust(key: 'music' | 'effects', delta: number) {
  settings.value[key] = Math.max(0, Math.min(100, settings.value[key]+delta))
}
</script>
<template>
  <main class="world-page settings-page">
    <section class="settings-wrap">
      <NuxtLink class="world-back" to="/">{{ t('Voltar ao menu') }}</NuxtLink>
      <header class="settings-heading"><h1>{{ t('Configurações') }}</h1><img src="/images/globo.gif" width="108" height="108" alt=""></header>
      <section class="settings-panel" aria-labelledby="access-title"><h2 id="access-title">{{ t('Acessibilidade e idioma') }}</h2>
        <div class="settings-row"><div><label for="voice-toggle">{{ t('Assistente de voz') }}</label><p>{{ t('Ler em voz alta as instruções e opções do jogo.') }}</p><p v-if="!voiceSupported" class="local-note">{{ t('Voz indisponível neste navegador.') }}</p></div>
          <button id="voice-toggle" class="voice-toggle" role="switch" :aria-checked="settings.voice" :disabled="!voiceSupported" @click="voice"><span>{{ t(settings.voice?'Ativado':'Desativado') }}</span><span class="toggle-track" :class="{ on:settings.voice }" aria-hidden="true"><i/></span></button>
        </div>
        <div class="settings-row"><span>{{ t('Idioma da interface') }}</span><LanguageSelector /></div>
        <div class="settings-row"><span>{{ t('Idioma da voz') }}</span><LanguageSelector voice /></div>
        <AccessibilityTools />
      </section>
      <section class="settings-panel audio-panel" aria-labelledby="audio-title"><h2 id="audio-title">{{ t('Áudio') }}</h2>
        <div v-for="channel in [{key:'music' as const,label:'Música'},{key:'effects' as const,label:'Efeitos sonoros'}]" :key="channel.key" class="settings-row">
          <label :for="'volume-'+channel.key">{{ t(channel.label) }}</label>
          <div class="volume-control"><button :aria-label="t('Diminuir {label}',{label:t(channel.label)})" :disabled="settings[channel.key]===0" @click="adjust(channel.key,-5)">−</button><input :id="'volume-'+channel.key" v-model.number="settings[channel.key]" type="range" min="0" max="100" step="5" :aria-label="t('Volume de {label}',{label:t(channel.label)})"><output :for="'volume-'+channel.key">{{ settings[channel.key] }}%</output><button :aria-label="t('Aumentar {label}',{label:t(channel.label)})" :disabled="settings[channel.key]===100" @click="adjust(channel.key,5)">+</button></div>
        </div>
      </section>
      <p v-if="storageError" role="status" class="local-note">{{ t('Não foi possível salvar as preferências neste navegador.') }}</p>
    </section>
  </main>
</template>
<style src="../assets/css/secondary.css"></style>
