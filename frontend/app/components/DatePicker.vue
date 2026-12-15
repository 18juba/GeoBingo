<script setup lang="ts">
const props = withDefaults(defineProps<{
  availableDates: string[]
  placeholder?: string
  ariaLabel?: string
  disabled?: boolean
}>(), {
  placeholder: '',
  ariaLabel: '',
  disabled: false,
})

const modelValue = defineModel<string>({ default: '' })
const query = defineModel<string>('query', { default: '' })
const emit = defineEmits<{ select: [date: string] }>()

const { t, locale, formatDay } = useI18n()
const open = ref(false)
const gridEl = ref<HTMLElement>()
const anchorEl = ref<HTMLElement>()
const inputEl = ref<HTMLInputElement>()
const triggerEl = ref<HTMLButtonElement>()
let shouldFocusGrid = false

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

const sortedDates = computed(() => [...new Set(props.availableDates)].sort())
const availableSet = computed(() => new Set(sortedDates.value))
const earliestDate = computed(() => sortedDates.value[0] || '')
const latestDate = computed(() => sortedDates.value[sortedDates.value.length - 1] || '')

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
  isToday: boolean
  isSelected: boolean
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
      available: availableSet.value.has(iso),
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
  const initial = (modelValue.value && availableSet.value.has(modelValue.value))
    ? modelValue.value
    : latestDate.value || todayIso.value
  syncViewTo(initial)
  if (shouldFocusGrid) {
    setTimeout(focusActiveDay, 0)
  }
})

function openFromInput() {
  if (props.disabled || !props.availableDates.length) return
  inputEl.value?.focus()
  if (!open.value) {
    shouldFocusGrid = false
    open.value = true
  }
}

function toggleFromButton() {
  if (props.disabled || !props.availableDates.length) return
  shouldFocusGrid = true
  open.value = !open.value
}

function onInputKeydown(event: KeyboardEvent) {
  if (event.key === 'ArrowDown' && props.availableDates.length) {
    event.preventDefault()
    shouldFocusGrid = true
    if (!open.value) open.value = true
    else focusActiveDay()
  } else if (event.key === 'Escape' && open.value) {
    event.preventDefault()
    open.value = false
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
  if (!availableSet.value.has(iso)) return
  modelValue.value = iso
  emit('select', iso)
  open.value = false
  void nextTick(() => triggerEl.value?.focus())
}

function selectLatest() {
  if (!latestDate.value) return
  const clamped = clampViewMonth(parseIso(latestDate.value).y, parseIso(latestDate.value).m)
  viewYear.value = clamped.y
  viewMonth.value = clamped.m
  selectDate(latestDate.value)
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
        ref="anchorEl"
        class="mt-6 flex items-center gap-2 rounded-lg border-2 bg-[var(--color-surface-input)] py-1.5 pr-1.5 pl-4 text-[var(--color-accent)] motion-safe:transition-colors motion-safe:duration-150 focus-within:border-[var(--color-focus)] short-desktop:mt-4"
        :class="[
          open ? 'border-[var(--color-focus)]' : 'border-[var(--color-border-subtle)]',
          !disabled && availableDates.length && 'cursor-pointer',
        ]"
        @click="openFromInput"
      >
        <UIcon name="i-pixelarticons-search" class="size-5 shrink-0 text-[#93a0be]" aria-hidden="true" />
        <input
          ref="inputEl"
          v-model="query"
          type="search"
          autocapitalize="none"
          autocorrect="off"
          spellcheck="false"
          enterkeyhint="search"
          class="w-full min-w-0 cursor-pointer bg-transparent py-1 text-[25px] leading-[1.1] text-white placeholder:text-[#9599af] focus:cursor-text focus:outline-none"
          :placeholder="placeholder"
          :aria-label="ariaLabel"
          :disabled="disabled"
          @keydown="onInputKeydown"
        >
        <button
          v-if="query"
          type="button"
          :aria-label="t('Limpar busca')"
          class="grid size-9 shrink-0 cursor-pointer place-items-center rounded-md text-[var(--color-ink-muted)] hover:bg-[#ffffff14] hover:text-white focus-visible:outline-[3px] focus-visible:outline-offset-1 focus-visible:outline-[var(--color-focus)]"
          @click.stop="clearQuery"
        >
          <UIcon name="i-pixelarticons-close" class="size-4" aria-hidden="true" />
        </button>
        <button
          ref="triggerEl"
          type="button"
          :disabled="disabled || !availableDates.length"
          :aria-label="t('Abrir calendário')"
          :aria-expanded="open"
          aria-haspopup="dialog"
          class="grid size-10 shrink-0 cursor-pointer place-items-center rounded-md border border-transparent text-[var(--color-accent)] hover:bg-[#ffffff12] hover:text-[var(--color-accent-soft)] focus-visible:outline-[3px] focus-visible:outline-offset-1 focus-visible:outline-[var(--color-focus)] disabled:cursor-default disabled:opacity-40 motion-safe:transition-[background-color,border-color,color] motion-safe:duration-150"
          :class="open && 'border-[var(--color-accent)] bg-[#273344] text-[var(--color-accent-soft)]'"
          @click.stop="toggleFromButton"
        >
          <UIcon name="i-pixelarticons-calendar" class="size-5" aria-hidden="true" />
        </button>
      </div>
    </template>

    <template #content>
      <div class="grid gap-2.5 font-sans" role="dialog" :aria-label="t('Calendário')" @keydown.esc.stop.prevent="onDialogEscape">
        <div class="flex items-center justify-between gap-2 border-b border-[var(--color-border-subtle)] pb-2">
          <button
            type="button"
            :disabled="!canPrevMonth"
            :aria-label="t('Mês anterior')"
            class="grid size-9 shrink-0 cursor-pointer place-items-center rounded-md bg-[var(--color-surface-hover)] text-[var(--color-ink)] hover:bg-[#343750] focus-visible:outline-[3px] focus-visible:outline-offset-1 focus-visible:outline-[var(--color-focus)] disabled:cursor-default disabled:opacity-35 max-[480px]:size-10"
            @click="stepMonth(-1)"
          >
            <UIcon name="i-pixelarticons-chevron-left" class="size-5" aria-hidden="true" />
          </button>

          <strong class="min-w-0 truncate text-center text-[22px] leading-none font-normal text-[var(--color-accent-soft)]" aria-live="polite">
            {{ monthLabel }}
          </strong>

          <button
            type="button"
            :disabled="!canNextMonth"
            :aria-label="t('Próximo mês')"
            class="grid size-9 shrink-0 cursor-pointer place-items-center rounded-md bg-[var(--color-surface-hover)] text-[var(--color-ink)] hover:bg-[#343750] focus-visible:outline-[3px] focus-visible:outline-offset-1 focus-visible:outline-[var(--color-focus)] disabled:cursor-default disabled:opacity-35 max-[480px]:size-10"
            @click="stepMonth(1)"
          >
            <UIcon name="i-pixelarticons-chevron-right" class="size-5" aria-hidden="true" />
          </button>
        </div>

        <div v-if="!availableDates.length" class="py-6 text-center font-[var(--font-body)] text-[14px] text-[var(--color-ink-muted)]">
          {{ t('Nenhuma data disponível') }}
        </div>

        <div v-else ref="gridEl" role="grid" :aria-label="monthLabel" class="grid gap-1">
          <div role="row" class="grid grid-cols-7 gap-1 pb-0.5">
            <span
              v-for="dayName in weekdays"
              :key="dayName"
              role="columnheader"
              class="text-center font-[var(--font-body)] text-[11px] font-medium uppercase tracking-wide text-[var(--color-ink-subtle)]"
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
                  v-if="cell.available && !cell.isSelected"
                  aria-hidden="true"
                  class="absolute bottom-1 left-1/2 size-1 -translate-x-1/2 rounded-full bg-[var(--color-accent)]"
                />
              </button>
            </div>
          </div>
        </div>

        <div v-if="latestDate" class="flex items-center justify-between gap-2 border-t border-[var(--color-border-subtle)] pt-2">
          <span class="inline-flex items-center gap-1.5 font-[var(--font-body)] text-[12px] text-[var(--color-ink-subtle)]">
            <span class="size-2 rounded-full bg-[var(--color-accent)]" aria-hidden="true" />
            {{ t('Disponível') }}
          </span>
          <button
            type="button"
            class="cursor-pointer rounded px-2 py-1 text-[18px] leading-none text-[var(--color-accent-soft)] hover:bg-[#ffffff12] focus-visible:outline-[3px] focus-visible:outline-offset-1 focus-visible:outline-[var(--color-focus)] disabled:cursor-default disabled:opacity-40"
            :disabled="modelValue === latestDate"
            @click="selectLatest"
          >
            {{ t('Mais recente') }}
          </button>
        </div>
      </div>
    </template>
  </UPopover>
</template>
