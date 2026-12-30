<script setup lang="ts">
import { normalizeCountry } from '~/utils/countries'
import { isLocalBoardImage, optionImageCandidates } from '~/utils/game-display'
import type { GameOption } from '#shared/game-themes'

const { t } = useI18n()
const { settings } = useGameSettings()
const props = defineProps<{
  countries: GameOption[]
  usedCodes: string[]
  football?: boolean
  rowClue?: string
  columnClue?: string
  hasCurrentAnswer?: boolean
  initialQuery?: string
  onCloseFocus?: (event: Event) => void
}>()
const open = defineModel<boolean>('open', { required: true })
const emit = defineEmits<{ select: [code: string]; clear: [] }>()

const title = computed(() => t(props.football ? 'Pesquisar clube' : 'Pesquisar país'))
const description = computed(() => t(props.football ? 'Escolha um clube para preencher esta casa.' : 'Escolha um país para preencher esta casa.'))
const placeholder = computed(() => t(props.football ? 'Buscar clube' : 'Buscar país'))

const query = ref('')
const chosen = ref('')
const input = ref<{ el?: HTMLInputElement; focus: () => void }>()
const list = ref<HTMLElement>()
const scrollTop = ref(0)
const rowHeight = ref(50)
const failedImages = ref<Record<string, boolean>>({})

const imageFor = (country: GameOption) =>
  optionImageCandidates(country, settings.value.flagStyle).find(src => !failedImages.value[src]) || ''
function markImageFailed(country: GameOption) {
  const src = imageFor(country)
  if (src) failedImages.value[src] = true
}

const indexed = computed(() => props.countries.map(country => ({
  country,
  nameKey: normalizeCountry(country.name),
  keys: [country.name, ...country.aliases].map(normalizeCountry),
})))
const used = computed(() => new Set(props.usedCodes))
const results = computed(() => {
  const key = normalizeCountry(query.value)
  if (!key) return props.countries
  const matched = indexed.value.filter(item => item.keys.some(name => name.includes(key)))
  const rank = (item: typeof matched[number]) => {
    if (item.nameKey === key) return 0
    if (item.nameKey.startsWith(key)) return 1
    if (item.nameKey.includes(key)) return 2
    if (item.keys.some(name => name === key)) return 3
    if (item.keys.some(name => name.startsWith(key))) return 4
    return 5
  }
  return matched
    .sort((a, b) => rank(a) - rank(b))
    .map(item => item.country)
})
const availableResults = computed(() => results.value.filter(p => !used.value.has(p.code)))
const selected = computed(() => results.value.find(p => p.code === chosen.value && !used.value.has(p.code)))
const windowStart = computed(() => Math.max(0, Math.floor(scrollTop.value / rowHeight.value) - 2))
const visibleResults = computed(() => results.value.slice(windowStart.value, windowStart.value + 14))
const resultCountLabel = computed(() => {
  if (!results.value.length) return t(props.football ? 'Nenhum clube encontrado.' : 'Nenhum país encontrado.')
  return t(results.value.length === 1 ? '{count} resultado' : '{count} resultados', { count: results.value.length })
})

function highlightFirstAvailable() {
  chosen.value = availableResults.value[0]?.code ?? ''
}

function onScroll() {
  if (!list.value) return
  scrollTop.value = list.value.scrollTop
  const option = list.value.querySelector<HTMLElement>('.country-option')
  if (option) rowHeight.value = option.offsetHeight + 4
}

watch(query, () => {
  scrollTop.value = 0
  if (list.value) list.value.scrollTop = 0
  highlightFirstAvailable()
})

watch([open, results], () => {
  if (!open.value) return
  if (chosen.value && !selected.value) highlightFirstAvailable()
})

watch(open, value => {
  if (value) {
    query.value = props.initialQuery || ''
    scrollTop.value = 0
    if (list.value) list.value.scrollTop = 0
    rowHeight.value = 50
    highlightFirstAvailable()
  }
})

async function focusInput() {
  await nextTick()
  input.value?.focus()
  if (props.initialQuery && input.value?.el) {
    const end = input.value.el.value.length
    input.value.el.setSelectionRange(end, end)
  }
  onScroll()
}

function clearQuery() {
  query.value = ''
  input.value?.focus()
}

async function scrollToCode(code: string) {
  const resultIndex = results.value.findIndex(p => p.code === code)
  if (resultIndex === -1) return
  if (list.value) {
    const maxScroll = Math.max(0, results.value.length * rowHeight.value - list.value.clientHeight)
    const desiredTop = resultIndex * rowHeight.value
    const viewTop = list.value.scrollTop
    const viewBottom = viewTop + list.value.clientHeight
    if (desiredTop < viewTop || desiredTop + rowHeight.value > viewBottom) {
      const clamped = Math.max(0, Math.min(maxScroll, desiredTop))
      list.value.scrollTop = clamped
      scrollTop.value = list.value.scrollTop
    }
  }
  await nextTick()
  list.value?.querySelector('[aria-selected="true"]')?.scrollIntoView({ block: 'nearest' })
}

async function jumpToIndex(targetIndex: number) {
  const available = availableResults.value
  if (!available.length) return
  const bounded = Math.max(0, Math.min(available.length - 1, targetIndex))
  chosen.value = available[bounded]!.code
  await scrollToCode(chosen.value)
}

async function move(direction: number) {
  const available = availableResults.value
  if (!available.length) return
  const index = available.findIndex(p => p.code === chosen.value)
  const nextIndex = index === -1
    ? (direction < 0 ? available.length - 1 : 0)
    : (index + direction + available.length) % available.length
  chosen.value = available[nextIndex]!.code
  await scrollToCode(chosen.value)
}

function onInputKeydown(event: KeyboardEvent) {
  if (event.key === 'ArrowDown') { event.preventDefault(); void move(1) }
  else if (event.key === 'ArrowUp') { event.preventDefault(); void move(-1) }
  else if (event.key === 'Home') { event.preventDefault(); void jumpToIndex(0) }
  else if (event.key === 'End') { event.preventDefault(); void jumpToIndex(availableResults.value.length - 1) }
  else if (event.key === 'PageDown') {
    event.preventDefault()
    const index = Math.max(0, availableResults.value.findIndex(p => p.code === chosen.value))
    void jumpToIndex(index + 5)
  } else if (event.key === 'PageUp') {
    event.preventDefault()
    const index = Math.max(0, availableResults.value.findIndex(p => p.code === chosen.value))
    void jumpToIndex(index - 5)
  }
}

function selectOption(country: GameOption) {
  if (used.value.has(country.code)) return
  emit('select', country.code)
}

function confirm() {
  if (selected.value) {
    emit('select', selected.value.code)
    return
  }
  const first = availableResults.value[0]
  if (first) emit('select', first.code)
}
</script>

<template>
  <GameDialog v-model:open="open" :title="title" :description="description" :show-close="false" size="md" flow mobile-top :on-close-focus="onCloseFocus" @after:enter="focusInput">
    <section class="dialog-scroll flex min-h-0 flex-col gap-3 px-5 pt-4 pb-4 max-[600px]:px-4 max-[600px]:py-3.5 short-dialog:py-3">
      <div v-if="rowClue || columnClue" class="flex flex-wrap items-center gap-x-2 gap-y-1 rounded-md border border-[var(--color-border-subtle)] bg-[var(--color-surface-elevated)] px-3 py-1.5 text-[18px] leading-[1.2] text-[var(--color-accent-soft)] max-[480px]:text-[16px]">
        <span v-if="rowClue">{{ rowClue }}</span>
        <span v-if="rowClue && columnClue" aria-hidden="true" class="text-[var(--color-ink-subtle)]">×</span>
        <span v-if="columnClue">{{ columnClue }}</span>
      </div>

      <form class="flex min-h-0 flex-col gap-2.5" @submit.prevent="confirm">
        <div class="flex items-center gap-2.5">
          <UiInput
            ref="input"
            v-model="query"
            variant="search"
            size="md"
            leading-icon="i-pixelarticons-search"
            clearable
            :clear-label="t('Limpar busca')"
            :aria-label="placeholder"
            autocomplete="off"
            autocapitalize="none"
            autocorrect="off"
            spellcheck="false"
            enterkeyhint="done"
            :placeholder="placeholder"
            role="combobox"
            aria-autocomplete="list"
            aria-controls="country-options"
            :aria-expanded="results.length > 0"
            :aria-activedescendant="visibleResults.some(p => p.code === chosen) ? 'country-option-' + chosen : undefined"
            wrapper-class="flex-1 !border-[#4fa4b8] focus-within:!border-[var(--color-focus)] !h-12 short-dialog:!h-11"
            @keydown="onInputKeydown"
            @clear="clearQuery"
          />
          <ModalDismiss :label="t('Cancelar')" close class="!h-12 !w-12 short-dialog:!h-11 short-dialog:!w-11" @dismiss="open = false" />
        </div>

        <p class="sr-only" aria-live="polite">{{ resultCountLabel }}</p>

        <ul
          id="country-options"
          ref="list"
          class="country-results h-[min(300px,calc(100dvh-230px))] min-h-[132px] overflow-y-auto overscroll-contain [scrollbar-color:#505674_transparent] [scrollbar-width:thin] max-[600px]:h-[min(360px,calc(100dvh-185px))]"
          role="listbox"
          :aria-label="t('Resultados')"
          @scroll.passive="onScroll"
        >
          <li v-if="windowStart" role="presentation" :style="{ height: windowStart * rowHeight + 'px' }" />
          <li
            v-for="(country, index) in visibleResults"
            :id="'country-option-' + country.code"
            :key="country.code"
            :aria-setsize="results.length"
            :aria-posinset="windowStart + index + 1"
            role="option"
            :aria-selected="selected?.code === country.code"
            :aria-disabled="used.has(country.code)"
            class="country-option mb-1 flex h-[46px] cursor-pointer items-center gap-3 rounded-md border-l-4 px-3 py-1.5 max-[600px]:gap-2.5 max-[600px]:px-2.5"
            :class="[
              selected?.code === country.code
                ? 'chosen border-l-[#4fa4b8] bg-[#23414c]'
                : 'border-l-transparent bg-[#262a40] hover:bg-[#2a3d4c]',
              used.has(country.code) && 'used !cursor-default opacity-60 hover:bg-[#262a40]',
            ]"
            @mousedown.prevent
            @click="selectOption(country)"
          >
            <img
              v-if="imageFor(country)"
              :src="imageFor(country)"
              alt=""
              width="36"
              height="24"
              loading="lazy"
              class="h-6 w-9 shrink-0 object-contain max-[600px]:h-[21px] max-[600px]:w-8"
              :class="isLocalBoardImage(imageFor(country)) && '[image-rendering:pixelated]'"
              @error="markImageFailed(country)"
            >
            <UiBadge v-else-if="!football" tone="neutral" size="sm" class="w-9 shrink-0 justify-center !bg-[#343a53] !font-sans !text-[17px] !text-[#bbdce3] max-[600px]:w-8 max-[600px]:!text-[15px]">
              {{ (country.code.length <= 3 ? country.code : (country.id || country.code.slice(0, 3))).toUpperCase() }}
            </UiBadge>
            <span class="min-w-0 truncate text-[23px] leading-[1.1] max-[600px]:text-[21px]" :title="country.name">
              {{ country.name }}
              <UiBadge v-if="used.has(country.code)" tone="neutral" size="xs" class="ml-2 !bg-[#383c57] !text-[#d5d8e6]">{{ t('Já usado') }}</UiBadge>
            </span>
          </li>
          <li v-if="results.length > windowStart + visibleResults.length" role="presentation" :style="{ height: (results.length - windowStart - visibleResults.length) * rowHeight + 'px' }" />
          <li v-if="!results.length" class="px-1 py-3 font-body text-[15px] text-[var(--color-ink-muted)]" role="presentation">
            {{ t(football ? 'Nenhum clube encontrado.' : 'Nenhum país encontrado.') }}
          </li>
        </ul>
      </form>

      <div v-if="hasCurrentAnswer" class="flex items-center justify-end border-t border-[var(--color-border-subtle)] pt-2">
        <GameAction variant="subtle" type="button" class="text-[19px] text-[var(--color-danger-ink)] hover:bg-[#51283266]" @click="emit('clear')">
          <UIcon name="i-pixelarticons-trash" class="mr-1.5 size-4" aria-hidden="true" />
          {{ t('Limpar casa') }}
        </GameAction>
      </div>
      <p aria-hidden="true" class="flex items-center justify-end gap-2 border-t border-[var(--color-border-subtle)] pt-2 font-body text-[12px] text-[var(--color-ink-subtle)] max-[600px]:hidden">
        <span class="inline-flex items-center gap-1"><UiKbd>↑↓</UiKbd> {{ t('navegar') }}</span>
        <span>·</span>
        <span class="inline-flex items-center gap-1"><UiKbd>↵</UiKbd> {{ t('escolher') }}</span>
        <span>·</span>
        <span class="inline-flex items-center gap-1"><UiKbd>Esc</UiKbd> {{ t('fechar') }}</span>
      </p>
    </section>
  </GameDialog>
</template>
