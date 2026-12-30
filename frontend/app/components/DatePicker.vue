<script setup lang="ts">
import { formatLocaleShortDate } from '~/utils/share'

const props = withDefaults(defineProps<{
  availableDates?: string[]
  dateDifficulties?: Record<string, string>
  minDate?: string
  maxDate?: string
  hideSearch?: boolean
  placeholder?: string
  ariaLabel?: string
  disabled?: boolean
  compact?: boolean
  shortcut?: string
}>(), {
  availableDates: () => [],
  dateDifficulties: () => ({}),
  minDate: '',
  maxDate: '',
  hideSearch: false,
  placeholder: '',
  ariaLabel: '',
  disabled: false,
  compact: false,
  shortcut: '',
})

const modelValue = defineModel<string>({ default: '' })
const query = defineModel<string>('query', { default: '' })
const emit = defineEmits<{ select: [date: string] }>()

const { t, locale, formatDay } = useI18n()
const open = ref(false)
const focused = ref(false)
const gridEl = ref<HTMLElement>()
const anchorEl = ref<HTMLElement>()
const inputEl = ref<HTMLInputElement>()
const triggerEl = ref<{ focus: () => void }>()
let shouldFocusGrid = false

const formattedSelected = computed(() =>
  modelValue.value ? formatLocaleShortDate(modelValue.value, locale.value) : '',
)
const inputValue = computed(() => (focused.value ? query.value : (query.value || formattedSelected.value)))

function onInput(event: Event) {
  query.value = (event.target as HTMLInputElement).value
}

function onInputFocus() {
  focused.value = true
}

function onInputBlur() {
  focused.value = false
}

defineExpose({
  focus: () => inputEl.value?.focus(),
})

function parseIso(iso: string) {
  const [y = 2026, m = 1, d = 1] = iso.split('-').map(Number)
  return { y, m: m - 1, d }
}

function toIso(y: number, m: number, d: number) {
  const date = new Date(y, m, d)
  return [
    date.getFullYear(),
    String(date.getMonth() + 1).padStart(2, '0'),
    String(date.getDate()).padStart(2, '0'),
  ].join('-')
}

function addDays(iso: string, delta: number) {
  const { y, m, d } = parseIso(iso)
  return toIso(y, m, d + delta)
}

function addMonths(y: number, m: number, d: number, delta: number) {
  const target = new Date(y, m + delta, 1)
  const maxDay = new Date(target.getFullYear(), target.getMonth() + 1, 0).getDate()
  return { y: target.getFullYear(), m: target.getMonth(), d: Math.min(d, maxDay) }
}

function monthIndex(y: number, m: number) {
  return y * 12 + m
}

const todayIso = computed(() => {
  const now = new Date()
  return toIso(now.getFullYear(), now.getMonth(), now.getDate())
})

const isRangeMode = computed(() => Boolean(props.minDate || props.maxDate))
const canOpen = computed(() => !props.disabled && (isRangeMode.value || props.availableDates.length > 0))
const sortedDates = computed(() => [...new Set(props.availableDates)].sort())
const availableSet = computed(() => new Set(sortedDates.value))
const earliestDate = computed(() => isRangeMode.value ? props.minDate : (sortedDates.value[0] || ''))
const latestDate = computed(() => isRangeMode.value ? props.maxDate : (sortedDates.value[sortedDates.value.length - 1] || ''))

function isDateSelectable(iso: string) {
  if (isRangeMode.value) {
    if (props.minDate && iso < props.minDate) return false
    if (props.maxDate && iso > props.maxDate) return false
    return true
  }
  return availableSet.value.has(iso)
}

const minMonth = computed(() => {
  if (!earliestDate.value) return null
  const { y, m } = parseIso(earliestDate.value)
  return monthIndex(y, m)
})
const maxMonth = computed(() => {
  if (!latestDate.value) return null
  const { y, m } = parseIso(latestDate.value)
  return monthIndex(y, m)
})

const viewYear = ref(new Date().getFullYear())
const viewMonth = ref(new Date().getMonth())
const focusedIso = ref(todayIso.value)

const currentMonthIndex = computed(() => monthIndex(viewYear.value, viewMonth.value))
const canPrevMonth = computed(() => minMonth.value === null || currentMonthIndex.value > minMonth.value)
const canNextMonth = computed(() => maxMonth.value === null || currentMonthIndex.value < maxMonth.value)

const monthLabel = computed(() => {
  const raw = new Intl.DateTimeFormat(locale.value, { month: 'long', year: 'numeric' }).format(new Date(viewYear.value, viewMonth.value, 1))
  return raw.charAt(0).toUpperCase() + raw.slice(1)
})

const weekStart = computed(() => locale.value === 'es-ES' ? 1 : 0)
const weekdays = computed(() => {
  const fmt = new Intl.DateTimeFormat(locale.value, { weekday: 'short' })
  return Array.from({ length: 7 }, (_, i) => {
    const dayOffset = (weekStart.value + i) % 7
    // 2023-01-01 is Sunday.
    return fmt.format(new Date(2023, 0, 1 + dayOffset)).replace(/\.$/, '').slice(0, 3)
  })
})

interface CalendarCell {
  iso: string
  day: number
  available: boolean
  difficulty?: string
  isToday: boolean
  isSelected: boolean
}

function difficultyDotClass(difficulty?: string) {
  if (difficulty === 'easy') return 'bg-[var(--color-success-ink)]'
  if (difficulty === 'medium') return 'bg-[var(--color-warning-ink)]'
  if (difficulty === 'hard') return 'bg-[var(--color-danger-ink)]'
  return 'bg-[var(--color-accent)]'
}

const weeks = computed<(CalendarCell | null)[][]>(() => {
  const totalDays = new Date(viewYear.value, viewMonth.value + 1, 0).getDate()
  const firstDay = new Date(viewYear.value, viewMonth.value, 1).getDay()
  const leading = (firstDay - weekStart.value + 7) % 7
  const cells: (CalendarCell | null)[] = Array.from({ length: leading }, () => null)

  for (let day = 1; day <= totalDays; day++) {
    const iso = toIso(viewYear.value, viewMonth.value, day)
    cells.push({
      iso,
      day,
      available: isDateSelectable(iso),
      difficulty: props.dateDifficulties[iso],
      isToday: iso === todayIso.value,
      isSelected: iso === modelValue.value,
    })
  }
  while (cells.length % 7 !== 0) cells.push(null)

  const rows: (CalendarCell | null)[][] = []
  for (let i = 0; i < cells.length; i += 7) rows.push(cells.slice(i, i + 7))
  return rows
})

function syncViewTo(iso: string) {
  const { y, m } = parseIso(iso)
  viewYear.value = y
  viewMonth.value = m
  focusedIso.value = iso
}

function clampViewMonth(y: number, m: number) {
  const idx = monthIndex(y, m)
  if (minMonth.value !== null && idx < minMonth.value) return parseIso(earliestDate.value)
  if (maxMonth.value !== null && idx > maxMonth.value) return parseIso(latestDate.value)
  return { y, m, d: 1 }
}

function focusActiveDay() {
  void nextTick(() => {
    const btn = gridEl.value?.querySelector<HTMLButtonElement>(`button[data-date="${focusedIso.value}"]`)
      ?? gridEl.value?.querySelector<HTMLButtonElement>('button[tabindex="0"]')
      ?? gridEl.value?.querySelector<HTMLButtonElement>('button[data-date]')
    btn?.focus({ preventScroll: true })
  })
}

watch(open, isOpen => {
  if (!isOpen) return
  const initial = (modelValue.value && isDateSelectable(modelValue.value))
    ? modelValue.value
    : (isRangeMode.value ? (props.minDate || todayIso.value) : (latestDate.value || todayIso.value))
  syncViewTo(initial)
  if (shouldFocusGrid) {
    setTimeout(focusActiveDay, 0)
  }
})

function openFromInput() {
  if (!canOpen.value) return
  inputEl.value?.focus()
  if (!open.value) {
    shouldFocusGrid = false
    open.value = true
  }
}

function toggleFromButton() {
  if (!canOpen.value) return
  shouldFocusGrid = true
  open.value = !open.value
}

function onInputKeydown(event: KeyboardEvent) {
  if (event.key === 'ArrowDown' && canOpen.value) {
    event.preventDefault()
    shouldFocusGrid = true
    if (!open.value) open.value = true
    else focusActiveDay()
  } else if (event.key === 'Escape') {
    if (open.value) {
      event.preventDefault()
      event.stopPropagation()
      open.value = false
    } else if (query.value) {
      event.preventDefault()
      event.stopPropagation()
      query.value = ''
    }
  }
}

function onOpenAutoFocus(event: Event) {
  if (!shouldFocusGrid) event.preventDefault()
}

function onPointerDownOutside(event: Event) {
  const target = event.target
  if (target instanceof Node && anchorEl.value?.contains(target)) {
    event.preventDefault()
  }
}

function stepMonth(delta: number) {
  if ((delta < 0 && !canPrevMonth.value) || (delta > 0 && !canNextMonth.value)) return
  const { d } = parseIso(focusedIso.value)
  const next = addMonths(viewYear.value, viewMonth.value, d, delta)
  viewYear.value = next.y
  viewMonth.value = next.m
  focusedIso.value = toIso(next.y, next.m, next.d)
}

function moveFocusTo(targetIso: string) {
  const { y, m, d } = parseIso(targetIso)
  const idx = monthIndex(y, m)
  if (minMonth.value !== null && idx < minMonth.value) return
  if (maxMonth.value !== null && idx > maxMonth.value) return
  viewYear.value = y
  viewMonth.value = m
  focusedIso.value = toIso(y, m, d)
  focusActiveDay()
}

function onGridKeydown(event: KeyboardEvent, iso: string) {
  switch (event.key) {
    case 'ArrowLeft':
      event.preventDefault()
      moveFocusTo(addDays(iso, -1))
      return
    case 'ArrowRight':
      event.preventDefault()
      moveFocusTo(addDays(iso, 1))
      return
    case 'ArrowUp':
      event.preventDefault()
      moveFocusTo(addDays(iso, -7))
      return
    case 'ArrowDown':
      event.preventDefault()
      moveFocusTo(addDays(iso, 7))
      return
    case 'Home': {
      event.preventDefault()
      const { y, m, d } = parseIso(iso)
      const dayOfWeek = (new Date(y, m, d).getDay() - weekStart.value + 7) % 7
      moveFocusTo(addDays(iso, -dayOfWeek))
      return
    }
    case 'End': {
      event.preventDefault()
      const { y, m, d } = parseIso(iso)
      const dayOfWeek = (new Date(y, m, d).getDay() - weekStart.value + 7) % 7
      moveFocusTo(addDays(iso, 6 - dayOfWeek))
      return
    }
    case 'PageUp': {
      event.preventDefault()
      const { y, m, d } = parseIso(iso)
      const next = addMonths(y, m, d, -1)
      if (minMonth.value !== null && monthIndex(next.y, next.m) < minMonth.value) return
      moveFocusTo(toIso(next.y, next.m, next.d))
      return
    }
    case 'PageDown': {
      event.preventDefault()
      const { y, m, d } = parseIso(iso)
      const next = addMonths(y, m, d, 1)
      if (maxMonth.value !== null && monthIndex(next.y, next.m) > maxMonth.value) return
      moveFocusTo(toIso(next.y, next.m, next.d))
      return
    }
    case 'Enter':
    case ' ':
      event.preventDefault()
      selectDate(iso)
      return
  }
}

function clearQuery() {
  query.value = ''
  inputEl.value?.focus()
}

function onDialogEscape() {
  open.value = false
  void nextTick(() => triggerEl.value?.focus())
}

function selectDate(iso: string) {
  if (!isDateSelectable(iso)) return
  modelValue.value = iso
  emit('select', iso)
  open.value = false
  void nextTick(() => triggerEl.value?.focus())
}

function cellTabindex(iso: string) {
  if (focusedIso.value === iso) return 0
  const { y, m } = parseIso(focusedIso.value)
  if (y !== viewYear.value || m !== viewMonth.value) {
    return iso === toIso(viewYear.value, viewMonth.value, 1) ? 0 : -1
  }
  return -1
}

function cellAriaLabel(cell: CalendarCell) {
  const parts = [formatDay(cell.iso, true)]
  if (cell.isSelected) parts.push(t('selecionado'))
  else if (cell.available) parts.push(t('Disponível'))
  else parts.push(t('indisponível'))
  return parts.join('. ')
}
</script>

<template>
  <UPopover
    v-model:open="open"
    :content="{
      align: 'start',
      side: 'bottom',
      sideOffset: 8,
      collisionPadding: 12,
      onOpenAutoFocus,
      onPointerDownOutside,
    }"
    :ui="{
      content: 'z-50 w-[min(336px,calc(100vw-24px))] rounded-xl border-2 border-[var(--color-border-strong)] bg-[linear-gradient(135deg,#1d1f33,#16172a)] p-3 text-[var(--color-ink)] shadow-[0_20px_60px_#0009] ring-0 focus:outline-none',
    }"
  >
    <template #anchor>
      <div
        v-if="hideSearch"
        ref="anchorEl"
        class="flex items-center justify-between gap-2 rounded-lg border-2 bg-[var(--color-surface-input)] py-1 pr-1 pl-3 text-[var(--color-accent)] motion-safe:transition-colors motion-safe:duration-150 focus-within:border-[var(--color-focus)]"
        :class="[
          open ? 'border-[var(--color-focus)]' : 'border-[var(--color-border-subtle)]',
          canOpen && 'cursor-pointer',
        ]"
        @click="toggleFromButton"
      >
        <span class="min-w-0 truncate text-[21px] leading-none tabular-nums" :class="formattedSelected ? 'text-white' : 'text-[var(--color-placeholder)]'">
          {{ formattedSelected || placeholder }}
        </span>
        <UiIconButton
          ref="triggerEl"
          icon="i-pixelarticons-calendar"
          :label="ariaLabel || t('Abrir calendário')"
          variant="accent"
          size="sm"
          class="!size-9 shrink-0"
          :active="open"
          :disabled="!canOpen"
          :aria-expanded="open"
          aria-haspopup="dialog"
          @click.stop="toggleFromButton"
        />
      </div>
      <div
        v-else
        ref="anchorEl"
        class="flex items-center gap-2 rounded-lg border-2 bg-[var(--color-surface-input)] py-1.5 pr-1.5 pl-4 text-[var(--color-accent)] motion-safe:transition-colors motion-safe:duration-150 focus-within:border-[var(--color-focus)]"
        :class="[
          compact ? 'min-w-0 flex-1' : 'mt-6 short-desktop:mt-4',
          open ? 'border-[var(--color-focus)]' : 'border-[var(--color-border-subtle)]',
          canOpen && 'cursor-pointer',
        ]"
        @click="openFromInput"
      >
        <UIcon name="i-pixelarticons-search" class="size-5 shrink-0 text-[#93a0be]" aria-hidden="true" />
        <input
          ref="inputEl"
          :value="inputValue"
          type="search"
          autocapitalize="none"
          autocorrect="off"
          spellcheck="false"
          enterkeyhint="search"
          class="w-full min-w-0 cursor-pointer bg-transparent py-1 text-[25px] leading-[1.1] text-white placeholder:text-[var(--color-placeholder)] focus:cursor-text focus:outline-none max-[480px]:text-[21px]"
          :placeholder="formattedSelected || placeholder"
          :aria-label="ariaLabel"
          :disabled="disabled"
          @input="onInput"
          @focus="onInputFocus"
          @blur="onInputBlur"
          @keydown="onInputKeydown"
        >
        <UiKbd v-if="shortcut && !query" aria-hidden="true">{{ shortcut }}</UiKbd>
        <UiIconButton
          v-if="query"
          icon="i-pixelarticons-close"
          :label="t('Limpar busca')"
          size="sm"
          variant="ghost"
          @click.stop="clearQuery"
        />
        <UiIconButton
          ref="triggerEl"
          icon="i-pixelarticons-calendar"
          :label="t('Abrir calendário')"
          variant="accent"
          size="sm"
          class="!size-10"
          :active="open"
          :disabled="disabled || !availableDates.length"
          :aria-expanded="open"
          aria-haspopup="dialog"
          @click.stop="toggleFromButton"
        />
      </div>
    </template>

    <template #content>
      <div class="grid gap-2.5 font-sans" role="dialog" :aria-label="t('Calendário')" @keydown.esc.stop.prevent="onDialogEscape">
        <div class="flex items-center justify-between gap-2 border-b border-[var(--color-border-subtle)] pb-2">
          <UiIconButton
            icon="i-pixelarticons-chevron-left"
            :label="t('Mês anterior')"
            variant="surface"
            size="sm"
            class="max-[480px]:!size-10"
            :disabled="!canPrevMonth"
            @click="stepMonth(-1)"
          />

          <strong class="min-w-0 truncate text-center text-[22px] leading-none font-normal text-[var(--color-accent-soft)]" aria-live="polite">
            {{ monthLabel }}
          </strong>

          <UiIconButton
            icon="i-pixelarticons-chevron-right"
            :label="t('Próximo mês')"
            variant="surface"
            size="sm"
            class="max-[480px]:!size-10"
            :disabled="!canNextMonth"
            @click="stepMonth(1)"
          />
        </div>

        <div v-if="!isRangeMode && !availableDates.length" class="py-6 text-center font-body text-[14px] text-[var(--color-ink-muted)]">
          {{ t('Nenhuma data disponível') }}
        </div>

        <div v-else ref="gridEl" role="grid" :aria-label="monthLabel" class="grid gap-1">
          <div role="row" class="grid grid-cols-7 gap-1 pb-0.5">
            <span
              v-for="dayName in weekdays"
              :key="dayName"
              role="columnheader"
              class="text-center font-body text-[11px] font-normal uppercase tracking-wide text-[var(--color-ink-subtle)]"
            >
              {{ dayName }}
            </span>
          </div>

          <div v-for="(week, wi) in weeks" :key="wi" role="row" class="grid grid-cols-7 gap-1">
            <div v-for="(cell, di) in week" :key="di" role="gridcell" :aria-selected="cell?.isSelected || undefined" class="grid">
              <span v-if="!cell" class="h-9 max-[480px]:h-10" aria-hidden="true" />
              <button
                v-else
                type="button"
                :data-date="cell.iso"
                :tabindex="cellTabindex(cell.iso)"
                :aria-label="cellAriaLabel(cell)"
                :aria-current="cell.isToday ? 'date' : undefined"
                :aria-disabled="!cell.available || undefined"
                class="relative grid h-9 w-full place-items-center rounded-md border text-[20px] leading-none tabular-nums focus-visible:outline-[3px] focus-visible:outline-offset-1 focus-visible:outline-[var(--color-focus)] motion-safe:transition-[background-color,border-color,color] motion-safe:duration-100 max-[480px]:h-10"
                :class="[
                  cell.isSelected
                    ? 'cursor-pointer border-[var(--color-primary)] bg-[var(--color-primary)] text-[var(--color-ink-primary)] hover:bg-[var(--color-primary-hover)]'
                    : cell.available
                      ? 'cursor-pointer border-[#3f5368] bg-[#223042] text-white hover:border-[var(--color-accent)] hover:bg-[#2a3f54]'
                      : 'cursor-default border-transparent bg-transparent text-[#6f748d] opacity-45',
                  cell.isToday && !cell.isSelected && 'ring-1 ring-[var(--color-accent)] ring-inset',
                ]"
                @click="selectDate(cell.iso)"
                @keydown="onGridKeydown($event, cell.iso)"
              >
                <span>{{ cell.day }}</span>
                <span
                  v-if="cell.available && !cell.isSelected && !isRangeMode"
                  aria-hidden="true"
                  class="absolute bottom-1 left-1/2 size-1.5 -translate-x-1/2 rounded-full"
                  :class="difficultyDotClass(cell.difficulty)"
                />
              </button>
            </div>
          </div>
        </div>

        <div v-if="!isRangeMode" class="flex items-center justify-center gap-4 border-t border-[var(--color-border-subtle)] pt-2 font-body text-[12px] text-[var(--color-ink-muted)]">
          <span class="inline-flex items-center gap-1.5 whitespace-nowrap">
            <span class="size-2 rounded-full bg-[var(--color-success-ink)]" aria-hidden="true" />
            {{ t('Fácil') }}
          </span>
          <span class="inline-flex items-center gap-1.5 whitespace-nowrap">
            <span class="size-2 rounded-full bg-[var(--color-warning-ink)]" aria-hidden="true" />
            {{ t('Média') }}
          </span>
          <span class="inline-flex items-center gap-1.5 whitespace-nowrap">
            <span class="size-2 rounded-full bg-[var(--color-danger-ink)]" aria-hidden="true" />
            {{ t('Difícil') }}
          </span>
        </div>
      </div>
    </template>
  </UPopover>
</template>
