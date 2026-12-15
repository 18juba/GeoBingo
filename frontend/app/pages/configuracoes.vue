<script setup lang="ts">
const { t } = useI18n()
useSeoMeta({ title: () => 'GeoBingo · ' + t('Configurações') })
const { settings, storageError, voiceSupported } = useGameSettings()
function voice() {
  settings.value.voice = !settings.value.voice
}
</script>
<template>
  <WorldPage settings>
    <section class="mx-auto max-w-[900px]">
      <WorldBackLink />
      <header class="mb-[22px] flex items-center justify-between gap-5 max-[480px]:gap-2">
        <h1 class="text-[68px] leading-[1.1] max-[900px]:text-[52px] max-[480px]:text-[40px]">{{ t('Configurações') }}</h1>
        <PixelGlobe width="108" height="108" alt="" class="size-[108px] max-[480px]:size-[76px]" />
      </header>
      <section class="mb-[22px] rounded-xl border border-[#40445d] bg-[#16172a] px-8 py-5 max-[900px]:p-5 max-[480px]:p-4" aria-labelledby="access-title"><h2 id="access-title" class="mb-1.5 text-[30px] leading-[1.1] text-[#a8dfea] max-[480px]:text-[27px]">{{ t('Acessibilidade e idioma') }}</h2>
        <div class="flex items-center justify-between max-[900px]:flex-wrap max-[900px]:gap-3.5 max-[900px]:py-5 min-h-24 gap-6"><div class="max-[900px]:max-w-full"><label class="text-[31px] max-[480px]:text-[28px]" for="voice-toggle">{{ t('Assistente de voz') }}</label><p class="mt-3 [font:16px/1.3_Arial,sans-serif] text-[#c8cad8]">{{ t('Ler em voz alta as instruções e opções do jogo.') }}</p><WorldNotice v-if="!voiceSupported">{{ t('Voz indisponível neste navegador.') }}</WorldNotice></div>
          <button id="voice-toggle" type="button" class="flex cursor-pointer items-center gap-5 text-[23px] leading-normal aria-checked:[&>span:first-child]:text-[#a6d88c]" role="switch" :aria-checked="settings.voice" :disabled="!voiceSupported" @click="voice"><span>{{ t(settings.voice?'Ativado':'Desativado') }}</span><span class="h-8 w-[58px] shrink-0 rounded-2xl p-1" :class="settings.voice ? 'bg-[#59953b]' : 'bg-[#474a64]'" aria-hidden="true"><i class="block size-6 rounded-full bg-white motion-safe:transition-transform motion-safe:duration-150" :class="{ 'translate-x-[26px]': settings.voice }" /></span></button>
        </div>
        <div class="flex items-center justify-between max-[900px]:flex-wrap max-[900px]:gap-3.5 max-[900px]:py-5 min-h-[72px] gap-6 border-t border-[#36394f]"><span>{{ t('Idioma da interface') }}</span><LanguageSelector /></div>
        <div class="flex items-center justify-between max-[900px]:flex-wrap max-[900px]:gap-3.5 max-[900px]:py-5 min-h-[72px] gap-6 border-t border-[#36394f]"><span>{{ t('Idioma da voz') }}</span><LanguageSelector voice /></div>
        <AccessibilityTools />
      </section>
      <WorldNotice v-if="storageError" role="status">{{ t('Não foi possível salvar as preferências neste navegador.') }}</WorldNotice>
    </section>
  </WorldPage>
</template>
