<script setup lang="ts">
const { t } = useI18n()
useSeoMeta({ title: () => 'GeoBingo · ' + t('Configurações') })
const { settings, storageError, voiceSupported } = useGameSettings()
const audio = useGameAudio()
const lastNonZeroEffects = ref(settings.value.effects > 0 ? settings.value.effects : 75)

const effectsEnabled = computed(() => settings.value.effects > 0)

function toggleVoice() {
  settings.value.voice = !settings.value.voice
}

function toggleEffects() {
  if (effectsEnabled.value) {
    lastNonZeroEffects.value = settings.value.effects
    settings.value.effects = 0
  } else {
    settings.value.effects = lastNonZeroEffects.value || 75
    audio.play('correct')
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
  <WorldPage settings>
    <section class="mx-auto max-w-[900px]">
      <WorldBackLink chevron />
      <header class="mb-6 flex items-center justify-between gap-5 max-[480px]:gap-2">
        <h1 class="text-[clamp(40px,6vw,64px)] leading-[1.08] font-normal">{{ t('Configurações') }}</h1>
        <PixelGlobe width="100" height="100" alt="" class="size-[100px] max-[480px]:size-[72px]" />
      </header>
      <section class="overflow-hidden rounded-xl border-2 border-[var(--color-border-panel)] bg-[var(--color-surface)]" aria-labelledby="access-title">
        <div class="px-8 py-5 max-[900px]:px-5 max-[480px]:px-4">
          <h2 id="access-title" class="mb-2 text-[28px] leading-[1.1] font-normal text-[var(--color-accent)] max-[480px]:text-[25px]">{{ t('Acessibilidade e idioma') }}</h2>

          <div class="flex min-h-[76px] items-center justify-between gap-6 border-b border-[var(--color-border-subtle)] py-4 max-[900px]:flex-wrap max-[900px]:gap-3.5">
            <span id="ui-lang-label" class="text-[28px] max-[480px]:text-[25px]">{{ t('Idioma da interface') }}</span>
            <LanguageSelector labelledby="ui-lang-label" />
          </div>

          <div class="flex min-h-[88px] items-center justify-between gap-6 border-b border-[var(--color-border-subtle)] py-4 max-[900px]:flex-wrap max-[900px]:gap-3.5">
            <div>
              <label class="text-[28px] max-[480px]:text-[25px]" for="effects-toggle">{{ t('Efeitos sonoros') }}</label>
              <p class="mt-1 font-[var(--font-body)] text-[14px] leading-[1.4] text-[var(--color-ink-muted)]">{{ t('Sons sutis em 8-bit ao escolher, acertar ou concluir a cartela.') }}</p>
            </div>
            <div class="flex flex-wrap items-center gap-4">
              <div v-if="effectsEnabled" class="flex items-center gap-2.5">
                <label class="sr-only" for="effects-volume">{{ t('Volume dos efeitos') }}</label>
                <input
                  id="effects-volume"
                  type="range"
                  min="10"
                  max="100"
                  step="5"
                  :value="settings.effects"
                  class="w-28 cursor-pointer accent-[var(--color-accent)] focus-visible:outline-[3px] focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)]"
                  @input="onEffectsInput"
                  @change="audio.play('select')"
                >
                <span class="w-10 text-right font-[var(--font-body)] text-[14px] text-[var(--color-ink-muted)]">{{ settings.effects }}%</span>
              </div>
              <button
                id="effects-toggle"
                type="button"
                class="flex cursor-pointer items-center gap-4 text-[22px] leading-normal aria-checked:[&>span:first-child]:text-[#a6d88c]"
                role="switch"
                :aria-checked="effectsEnabled"
                @click="toggleEffects"
              >
                <span>{{ t(effectsEnabled ? 'Ativado' : 'Desativado') }}</span>
                <span class="h-8 w-[58px] shrink-0 rounded-2xl p-1" :class="effectsEnabled ? 'bg-[var(--color-primary)]' : 'bg-[#474a64]'" aria-hidden="true">
                  <i class="block size-6 rounded-full bg-white motion-safe:transition-transform motion-safe:duration-150" :class="{ 'translate-x-[26px]': effectsEnabled }" />
                </span>
              </button>
            </div>
          </div>

          <div class="flex min-h-[88px] items-center justify-between gap-6 py-4 max-[900px]:flex-wrap max-[900px]:gap-3.5">
            <div>
              <label class="text-[28px] max-[480px]:text-[25px]" for="voice-toggle">{{ t('Assistente de voz') }}</label>
              <p class="mt-1 font-[var(--font-body)] text-[14px] leading-[1.4] text-[var(--color-ink-muted)]">{{ t('Ler em voz alta as instruções e opções do jogo.') }}</p>
              <WorldNotice v-if="!voiceSupported" class="!mt-2">{{ t('Voz indisponível neste navegador.') }}</WorldNotice>
            </div>
            <button
              id="voice-toggle"
              type="button"
              class="flex cursor-pointer items-center gap-4 text-[22px] leading-normal aria-checked:[&>span:first-child]:text-[#a6d88c]"
              role="switch"
              :aria-checked="settings.voice"
              :disabled="!voiceSupported"
              @click="toggleVoice"
            >
              <span>{{ t(settings.voice ? 'Ativado' : 'Desativado') }}</span>
              <span class="h-8 w-[58px] shrink-0 rounded-2xl p-1" :class="settings.voice ? 'bg-[var(--color-primary)]' : 'bg-[#474a64]'" aria-hidden="true">
                <i class="block size-6 rounded-full bg-white motion-safe:transition-transform motion-safe:duration-150" :class="{ 'translate-x-[26px]': settings.voice }" />
              </span>
            </button>
          </div>

          <div v-if="settings.voice && voiceSupported" class="flex min-h-[72px] items-center justify-between gap-6 border-t border-[var(--color-border-subtle)] py-4 max-[900px]:flex-wrap max-[900px]:gap-3.5">
            <span id="voice-lang-label" class="text-[28px] max-[480px]:text-[25px]">{{ t('Idioma da voz') }}</span>
            <LanguageSelector voice labelledby="voice-lang-label" />
          </div>
        </div>
        <AccessibilityTools />
      </section>
      <WorldNotice v-if="storageError" role="status">{{ t('Não foi possível salvar as preferências neste navegador.') }}</WorldNotice>
    </section>
  </WorldPage>
</template>
