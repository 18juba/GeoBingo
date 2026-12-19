<script setup lang="ts">
import { assistants, type AssistantName } from '~/utils/assistants'
import { countryName } from '~/utils/countries'
import { localTodayISO, parseLocalBackup, serializeLocalBackup } from '~/utils/game-rules'
import { moveFocusByArrow } from '~/utils/keyboard'

const { t, locale } = useI18n()
useSeoMeta({ title: () => 'GeoBingo · ' + t('Configurações') })
const { settings, storageError, voiceSupported, load: loadSettings } = useGameSettings()
const audio = useGameAudio()
const passport = usePassport()
const history = useGameHistory()
const assistantNames = Object.keys(assistants) as AssistantName[]
const assistantGroupEl = ref<HTMLElement>()
const lastNonZeroEffects = ref(settings.value.effects > 0 ? settings.value.effects : 75)
const fileInput = ref<HTMLInputElement>()
const backupActionsEl = ref<HTMLElement>()
const backupStatus = ref<{ tone: 'success' | 'danger'; message: string } | null>(null)

const effectsEnabled = computed(() => settings.value.effects > 0)

onMounted(loadSettings)

function selectAssistant(name: AssistantName) {
  if (settings.value.assistant === name) return
  settings.value.assistant = name
  audio.play('switch')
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

function toggleEffects() {
  if (effectsEnabled.value) {
    lastNonZeroEffects.value = settings.value.effects
    settings.value.effects = 0
  } else {
    settings.value.effects = lastNonZeroEffects.value || 75
    audio.play('accept')
  }
}

function onEffectsInput(event: Event) {
  const target = event.target as HTMLInputElement
  const next = Number(target.value)
  if (!Number.isFinite(next)) return
  settings.value.effects = Math.max(0, Math.min(100, Math.round(next)))
  if (settings.value.effects > 0) lastNonZeroEffects.value = settings.value.effects
}

function exportBackup() {
  if (!import.meta.client) return
  passport.load()
  history.load()
  const content = serializeLocalBackup(passport.entries.value, history.games.value)
  const blob = new Blob([content], { type: 'application/json' })
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = `geobingo-backup-${localTodayISO()}.json`
  document.body.appendChild(link)
  link.click()
  link.remove()
  URL.revokeObjectURL(url)
  backupStatus.value = { tone: 'success', message: t('Backup exportado.') }
}

function triggerImport() {
  fileInput.value?.click()
}

async function onImportFile(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) return
  if (file.size > 512 * 1024) {
    backupStatus.value = { tone: 'danger', message: t('Arquivo de backup inválido.') }
    return
  }
  try {
    const raw = await file.text()
    const parsed = parseLocalBackup(raw)
    if (!parsed) {
      backupStatus.value = { tone: 'danger', message: t('Arquivo de backup inválido.') }
      return
    }
    const addedCountries = passport.mergeEntries(parsed.passport)
    const addedGames = history.mergeGames(parsed.history)
    backupStatus.value = {
      tone: 'success',
      message: t('Backup importado: +{countries} países e +{games} partidas.', {
        countries: addedCountries,
        games: addedGames,
      }),
    }
  } catch {
    backupStatus.value = { tone: 'danger', message: t('Arquivo de backup inválido.') }
  }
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
      <UiPanel as="section" padding="none" class="overflow-hidden" aria-labelledby="access-title">
        <div class="px-8 py-5 max-[900px]:px-5 max-[480px]:px-4">
          <h2 id="access-title" class="mb-2 text-[28px] leading-[1.1] font-normal text-[var(--color-accent)] max-[480px]:text-[25px]">{{ t('Acessibilidade e idioma') }}</h2>

          <div class="flex min-h-[76px] items-center justify-between gap-6 border-b border-[var(--color-border-subtle)] py-4 max-[900px]:flex-wrap max-[900px]:gap-3.5">
            <span id="ui-lang-label" class="text-[28px] max-[480px]:text-[25px]">{{ t('Idioma da interface') }}</span>
            <LanguageSelector labelledby="ui-lang-label" />
          </div>

          <div class="flex min-h-[84px] items-center justify-between gap-6 border-b border-[var(--color-border-subtle)] py-4 max-[900px]:flex-wrap max-[900px]:gap-3.5">
            <span id="assistant-label" class="text-[28px] max-[480px]:text-[25px]">{{ t('Assistente') }}</span>
            <div ref="assistantGroupEl" role="radiogroup" aria-labelledby="assistant-label" class="flex flex-wrap gap-2">
              <UiChip
                v-for="(bird, name, index) in assistants"
                :key="name"
                :data-assistant="name"
                :active="settings.assistant === name"
                tone="accent"
                role="radio"
                :aria-checked="settings.assistant === name"
                :aria-labelledby="'cfg-assistant-name-' + name"
                :aria-describedby="'cfg-assistant-meta-' + name"
                :tabindex="(settings.assistant ? settings.assistant === name : index === 0) ? 0 : -1"
                class="gap-2 pr-3 pl-2"
                @click="selectAssistant(name)"
                @keydown="moveAssistantRadio($event, name)"
              >
                <span class="grid size-8 shrink-0 place-items-end justify-center overflow-hidden" aria-hidden="true">
                  <AssistantSprite :character="name" :class="name === 'Edson' ? 'size-7' : 'size-8'" />
                </span>
                <span :id="'cfg-assistant-name-' + name" class="leading-none">{{ name }}</span>
                <img
                  :src="'/images/board/' + bird.originFlag + '.png'"
                  alt=""
                  :title="countryName(bird.originFlag, locale)"
                  width="20"
                  height="14"
                  class="block shrink-0 rounded-[2px] border border-white/10 object-contain [image-rendering:pixelated]"
                >
                <span :id="'cfg-assistant-meta-' + name" class="sr-only">{{ t(bird.species) }} · {{ t('Origem') }}: {{ countryName(bird.originFlag, locale) }}</span>
              </UiChip>
            </div>
          </div>

          <div class="flex min-h-[88px] items-center justify-between gap-6 border-b border-[var(--color-border-subtle)] py-4 max-[900px]:flex-wrap max-[900px]:gap-3.5">
            <div>
              <label class="text-[28px] max-[480px]:text-[25px]" for="effects-toggle">{{ t('Efeitos sonoros') }}</label>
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
                  @change="audio.play('volume')"
                >
                <span class="w-10 text-right font-[var(--font-body)] text-[14px] text-[var(--color-ink-muted)]">{{ settings.effects }}%</span>
              </div>
              <UiSwitch
                id="effects-toggle"
                :model-value="effectsEnabled"
                :label-on="t('Ativado')"
                :label-off="t('Desativado')"
                @update:model-value="toggleEffects"
              />
            </div>
          </div>

          <div class="flex min-h-[88px] items-center justify-between gap-6 border-b border-[var(--color-border-subtle)] py-4 max-[900px]:flex-wrap max-[900px]:gap-3.5">
            <div>
              <label class="text-[28px] max-[480px]:text-[25px]" for="voice-toggle">{{ t('Assistente de voz') }}</label>
              <WorldNotice v-if="!voiceSupported" class="!mt-2">{{ t('Voz indisponível neste navegador.') }}</WorldNotice>
            </div>
            <UiSwitch
              id="voice-toggle"
              v-model="settings.voice"
              :disabled="!voiceSupported"
              :label-on="t('Ativado')"
              :label-off="t('Desativado')"
            />
          </div>

          <div v-if="settings.voice && voiceSupported" class="flex min-h-[72px] items-center justify-between gap-6 border-b border-[var(--color-border-subtle)] py-4 max-[900px]:flex-wrap max-[900px]:gap-3.5">
            <span id="voice-lang-label" class="text-[28px] max-[480px]:text-[25px]">{{ t('Idioma da voz') }}</span>
            <LanguageSelector voice labelledby="voice-lang-label" />
          </div>

          <div class="flex min-h-[88px] items-center justify-between gap-6 py-4 max-[900px]:flex-wrap max-[900px]:gap-3.5">
            <div>
              <h2 class="text-[28px] leading-[1.1] font-normal max-[480px]:text-[25px]">{{ t('Backup local') }}</h2>
              <UiNotice v-if="backupStatus" :tone="backupStatus.tone" class="mt-2">{{ backupStatus.message }}</UiNotice>
            </div>
            <div ref="backupActionsEl" class="flex flex-wrap gap-2" @keydown="moveFocusByArrow($event, backupActionsEl, { orientation: 'horizontal' })">
              <GameAction variant="board" type="button" @click="exportBackup">
                <UIcon name="i-pixelarticons-download" class="mr-1.5 size-4" aria-hidden="true" />
                {{ t('Exportar') }}
              </GameAction>
              <GameAction variant="board" type="button" @click="triggerImport">
                <UIcon name="i-pixelarticons-upload" class="mr-1.5 size-4" aria-hidden="true" />
                {{ t('Importar') }}
              </GameAction>
              <input
                ref="fileInput"
                type="file"
                accept="application/json,.json"
                class="sr-only"
                :aria-label="t('Importar backup')"
                @change="onImportFile"
              >
            </div>
          </div>
        </div>
        <AccessibilityTools />
      </UiPanel>
      <WorldNotice v-if="storageError" role="status">{{ t('Não foi possível salvar as preferências neste navegador.') }}</WorldNotice>
    </section>
  </WorldPage>
</template>
