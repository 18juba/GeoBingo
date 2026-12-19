<script setup lang="ts">
import { buildBackupPayload, isBackupCode } from '#shared/game-contract'
import { assistants, type AssistantName } from '~/utils/assistants'
import { countryName } from '~/utils/countries'
import { moveFocusByArrow } from '~/utils/keyboard'

const { t, locale } = useI18n()
useSeoMeta({ title: () => 'GeoBingo · ' + t('Configurações') })
const { settings, storageError, voiceSupported, load: loadSettings } = useGameSettings()
const api = useGameApi()
const audio = useGameAudio()
const passport = usePassport()
const history = useGameHistory()
const assistantNames = Object.keys(assistants) as AssistantName[]
const assistantGroupEl = ref<HTMLElement>()
const lastNonZeroEffects = ref(settings.value.effects > 0 ? settings.value.effects : 75)
const backupActionsEl = ref<HTMLElement>()
const exportCodeInput = ref<{ select: () => void }>()
const importCodeInput = ref<{ focus: () => void }>()
const backupPending = ref(false)
const exportedCode = ref('')
const copiedExportCode = ref(false)
const importOpen = ref(false)
const importCode = ref('')
const importInvalid = ref(false)
const backupStatus = ref<{ tone: 'muted' | 'success' | 'danger'; message: string } | null>(null)
let copyExportTimer: ReturnType<typeof setTimeout> | undefined

const effectsEnabled = computed(() => settings.value.effects > 0)

onMounted(loadSettings)
onBeforeUnmount(() => clearTimeout(copyExportTimer))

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

function httpStatusOf(error: unknown): number | undefined {
  if (!error || typeof error !== 'object') return undefined
  const record = error as { statusCode?: number; status?: number; response?: { status?: number } }
  return record.statusCode ?? record.status ?? record.response?.status
}

function selectExportCode() {
  exportCodeInput.value?.select()
}

async function copyExportCode() {
  if (!exportedCode.value || !import.meta.client) return
  try {
    await navigator.clipboard.writeText(exportedCode.value)
    copiedExportCode.value = true
    clearTimeout(copyExportTimer)
    copyExportTimer = setTimeout(() => { copiedExportCode.value = false }, 2400)
  } catch {
    selectExportCode()
  }
}

async function exportBackup() {
  if (!import.meta.client || backupPending.value) return
  passport.load()
  history.load()
  const payload = buildBackupPayload(passport.entries.value, history.games.value)
  importOpen.value = false
  importInvalid.value = false
  if (Object.keys(payload.passport).length === 0 && payload.history.length === 0) {
    exportedCode.value = ''
    backupStatus.value = { tone: 'muted', message: t('Nenhum dado local para exportar.') }
    return
  }
  backupPending.value = true
  backupStatus.value = null
  copiedExportCode.value = false
  try {
    const created = await api.createBackup(payload)
    exportedCode.value = created.code
    backupStatus.value = { tone: 'success', message: t('Código válido por 24 horas.') }
    void nextTick(selectExportCode)
  } catch (error) {
    const status = httpStatusOf(error)
    backupStatus.value = {
      tone: 'danger',
      message: status === 429
        ? t('Muitas tentativas em sequência. Aguarde alguns segundos e tente novamente.')
        : t('Não foi possível exportar agora.'),
    }
  } finally {
    backupPending.value = false
  }
}

function toggleImport() {
  if (backupPending.value) return
  importOpen.value = !importOpen.value
  importInvalid.value = false
  if (importOpen.value) {
    exportedCode.value = ''
    copiedExportCode.value = false
    backupStatus.value = null
    void nextTick(() => importCodeInput.value?.focus())
  }
}

function closeImport() {
  if (backupPending.value) return
  importOpen.value = false
  importInvalid.value = false
}

async function submitImport() {
  if (!import.meta.client || backupPending.value) return
  const code = importCode.value.trim().toUpperCase()
  if (!isBackupCode(code)) {
    importInvalid.value = true
    backupStatus.value = { tone: 'danger', message: t('Código de backup inválido.') }
    return
  }
  backupPending.value = true
  importInvalid.value = false
  backupStatus.value = null
  try {
    const record = await api.getBackup(code)
    const addedCountries = passport.mergeEntries(record.passport)
    const addedGames = history.mergeGames(record.history)
    importCode.value = ''
    importOpen.value = false
    backupStatus.value = {
      tone: 'success',
      message: t('Backup importado: +{countries} países e +{games} partidas.', {
        countries: addedCountries,
        games: addedGames,
      }),
    }
  } catch (error) {
    const status = httpStatusOf(error)
    importInvalid.value = status === 400 || status === 404
    backupStatus.value = {
      tone: 'danger',
      message: status === 404
        ? t('Código não encontrado ou expirado.')
        : status === 400
          ? t('Código de backup inválido.')
          : status === 429
            ? t('Muitas tentativas em sequência. Aguarde alguns segundos e tente novamente.')
            : t('Não foi possível importar agora.'),
    }
  } finally {
    backupPending.value = false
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

          <div class="grid gap-3 py-4">
            <div class="flex min-h-[56px] items-center justify-between gap-6 max-[900px]:flex-wrap max-[900px]:gap-3.5">
              <div>
                <h2 class="text-[28px] leading-[1.1] font-normal max-[480px]:text-[25px]">{{ t('Backup dos Dados') }}</h2>
                <p class="mt-1 font-[var(--font-body)] text-[14px] leading-snug text-[var(--color-ink-muted)]">{{ t('Exportar ou Importar dados de partidas e passaporte') }}</p>
                <UiNotice v-if="backupStatus" :tone="backupStatus.tone" class="mt-2">{{ backupStatus.message }}</UiNotice>
              </div>
              <div ref="backupActionsEl" class="flex shrink-0 flex-wrap gap-2" @keydown="moveFocusByArrow($event, backupActionsEl, { orientation: 'horizontal' })">
                <GameAction variant="board" size="sm" type="button" :disabled="backupPending" :aria-busy="backupPending && !importOpen" @click="exportBackup">
                  <UIcon name="i-pixelarticons-download" class="mr-1.5 size-3.5" aria-hidden="true" />
                  {{ t(backupPending && !importOpen ? 'Exportando…' : 'Exportar') }}
                </GameAction>
                <GameAction variant="board" size="sm" type="button" :disabled="backupPending" :aria-expanded="importOpen" @click="toggleImport">
                  <UIcon name="i-pixelarticons-upload" class="mr-1.5 size-3.5" aria-hidden="true" />
                  {{ t('Importar') }}
                </GameAction>
              </div>
            </div>

            <div v-if="exportedCode" class="flex flex-wrap items-center gap-2 max-[600px]:grid">
              <label for="backup-export-code" class="sr-only">{{ t('Código de exportação') }}</label>
              <UiInput
                id="backup-export-code"
                ref="exportCodeInput"
                :model-value="exportedCode"
                size="sm"
                readonly
                class="tracking-[0.12em] tabular-nums"
                wrapper-class="min-w-[160px] flex-1 !border-[var(--color-border-subtle)]"
                @click="selectExportCode"
              />
              <GameAction variant="board-primary" size="sm" type="button" class="flex-1 sm:flex-none" @click="copyExportCode">
                <UIcon :name="copiedExportCode ? 'i-pixelarticons-check' : 'i-pixelarticons-copy'" class="mr-1.5 size-3.5" aria-hidden="true" />
                {{ t(copiedExportCode ? 'Código copiado!' : 'Copiar código') }}
              </GameAction>
            </div>

            <form v-if="importOpen" class="flex flex-wrap items-center gap-2 max-[600px]:grid" @submit.prevent="submitImport">
              <label for="backup-import-code" class="sr-only">{{ t('Código de importação') }}</label>
              <UiInput
                id="backup-import-code"
                ref="importCodeInput"
                v-model="importCode"
                variant="accent"
                size="sm"
                :maxlength="16"
                autocomplete="off"
                spellcheck="false"
                :invalid="importInvalid"
                :placeholder="t('Ex.: ABCD2345')"
                class="uppercase tracking-[0.12em] tabular-nums"
                wrapper-class="min-w-[180px] flex-1"
                @update:model-value="importInvalid = false"
                @keydown.esc.prevent.stop="closeImport"
              />
              <div class="flex flex-wrap gap-2">
                <GameAction variant="board-primary" size="sm" type="submit" class="flex-1 gap-1.5 sm:flex-none" :disabled="!importCode.trim() || backupPending" :aria-busy="backupPending">
                  {{ t(backupPending ? 'Importando…' : 'Confirmar') }}
                  <UiKbd aria-hidden="true" tone="accent">↵</UiKbd>
                </GameAction>
                <GameAction variant="dialog" size="sm" type="button" :disabled="backupPending" @click="closeImport">
                  {{ t('Cancelar') }}
                </GameAction>
              </div>
            </form>
          </div>
        </div>
        <AccessibilityTools />
      </UiPanel>
      <WorldNotice v-if="storageError" role="status">{{ t('Não foi possível salvar as preferências neste navegador.') }}</WorldNotice>
    </section>
  </WorldPage>
</template>
