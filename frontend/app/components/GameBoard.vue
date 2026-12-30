<script setup lang="ts">
import { isLocalBoardImage, optionImageCandidates } from '~/utils/game-display'
import type { CellRarity } from '#shared/game-contract'
import type { GameOption } from '#shared/game-themes'

export type BoardAnswer = GameOption & { id: string }

const props = defineProps<{
  rows: string[]
  columns: string[]
  rowKeys: string[]
  columnKeys: string[]
  cells: (BoardAnswer | null)[]
  current: number
  results: (boolean | null)[] | null
  rarity?: (CellRarity | null)[] | null
  phase: 'play' | 'reveal' | 'win' | 'loss'
  submitting: boolean
  lockedMatrix?: string[][]
  reviewable?: boolean
  chooseAnswer: string
  answerName: (answer: BoardAnswer) => string
}>()

const emit = defineEmits<{
  select: [index: number]
  move: [index: number]
  clear: [index: number]
  typeSearch: [index: number, char: string]
}>()

const { t } = useI18n()
const { settings } = useGameSettings()
const grid = ref<HTMLElement>()
const failedImages = ref<Record<string, boolean>>({})

const activeRow = computed(() => Math.floor(props.current / 3))
const activeCol = computed(() => props.current % 3)

const imageFor = (answer: BoardAnswer | null) =>
  answer ? (optionImageCandidates(answer, settings.value.flagStyle).find(src => !failedImages.value[src]) || '') : ''
function markImageFailed(answer: BoardAnswer | null) {
  const src = imageFor(answer)
  if (src) failedImages.value[src] = true
}

function focusCell(index: number) {
  const buttons = grid.value?.querySelectorAll<HTMLButtonElement>('button.cell')
  const target = buttons?.[index]
  if (target && !target.disabled) target.focus({ preventScroll: true })
}

defineExpose({ grid, focusCell })

function cellLocked(row: number, col: number) {
  return Boolean(props.lockedMatrix?.[row]?.[col])
}

function cellDisabled(row: number, col: number) {
  if (props.submitting || props.phase === 'reveal') return true
  if (props.phase !== 'play') return !props.reviewable
  return cellLocked(row, col) && !props.reviewable
}

function onCellKeydown(event: KeyboardEvent, index: number) {
  if (props.submitting || props.phase === 'reveal') return
  if (props.phase !== 'play' && !props.reviewable) return
  const row = Math.floor(index / 3)
  const col = index % 3

  if (props.phase === 'play' && (event.key === 'Delete' || event.key === 'Backspace') && props.cells[index] && !cellLocked(row, col)) {
    event.preventDefault()
    emit('clear', index)
    return
  }

  if (
    props.phase === 'play'
    && !cellLocked(row, col)
    && !event.ctrlKey && !event.metaKey && !event.altKey
    && event.key.length === 1 && /^\p{L}$/u.test(event.key)
  ) {
    const lower = event.key.toLowerCase()
    if (lower !== 'h' && lower !== 'n' && lower !== 'f') {
      event.preventDefault()
      emit('typeSearch', index, event.key)
      return
    }
  }

  let next = index
  if (event.key >= '1' && event.key <= '9') {
    next = Number(event.key) - 1
  } else {
    switch (event.key) {
      case 'ArrowRight': next = row * 3 + Math.min(2, col + 1); break
      case 'ArrowLeft': next = row * 3 + Math.max(0, col - 1); break
      case 'ArrowDown': next = Math.min(2, row + 1) * 3 + col; break
      case 'ArrowUp': next = Math.max(0, row - 1) * 3 + col; break
      case 'Home': next = 0; break
      case 'End': next = 8; break
      default: return
    }
  }
  event.preventDefault()
  if (next !== index) {
    emit('move', next)
    focusCell(next)
  }
}

function cellAriaLabel(row: number, col: number, answer: BoardAnswer | null) {
  const index = row * 3 + col
  const cellResult = props.results?.[index]
  const reviewHint = props.reviewable && (props.phase !== 'play' || cellLocked(row, col))
    ? (cellResult === true ? t('Ver curiosidade') : cellResult === false ? t('Ver motivo') : '')
    : ''
  return [
    props.rows[row],
    props.columns[col],
    answer ? props.answerName(answer) : t(props.chooseAnswer),
    cellResult === true ? t('Correto') : cellResult === false ? t('Incorreto') : '',
    reviewHint,
  ].filter(Boolean).join('. ')
}
</script>

<template>
  <div
    ref="grid"
    role="grid"
    :aria-label="t('Cartela do GeoBingo')"
    :aria-readonly="phase !== 'play' ? 'true' : undefined"
    class="board group grid grid-cols-[minmax(0,.88fr)_repeat(3,minmax(0,1fr))] items-stretch gap-[clamp(8px,1vw,14px)] max-[480px]:grid-cols-[minmax(0,.82fr)_repeat(3,minmax(0,1fr))] max-[480px]:gap-1"
    :class="{ readonly: phase !== 'play' && !reviewable }"
  >
    <div role="row" class="contents">
      <div aria-hidden="true" />
      <strong
        v-for="(column, ci) in columns"
        :key="columnKeys[ci] || ci"
        role="columnheader"
        class="flex min-h-[44px] min-w-0 items-center justify-center rounded-md p-[.32em] text-center text-[.95em] leading-[1.18] font-normal break-words motion-safe:transition-[background-color,color] motion-safe:duration-150 max-[480px]:min-h-[44px] max-[480px]:p-1 max-[480px]:text-[clamp(11px,3vw,13px)] max-[480px]:leading-[1.12] short-game:min-h-[34px]"
        :class="phase === 'play' && activeCol === ci ? 'bg-[#202d3e] text-[#c8f0f7]' : 'text-[var(--color-accent)]'"
      >
        {{ column }}
      </strong>
    </div>

    <div v-for="(row, l) in rows" :key="rowKeys[l] || l" role="row" class="contents">
      <strong
        role="rowheader"
        class="flex min-w-0 items-center justify-center rounded-md p-[.32em] text-center text-[.95em] leading-[1.18] font-normal break-words motion-safe:transition-[background-color,color] motion-safe:duration-150 max-[480px]:p-1 max-[480px]:text-[clamp(11px,3vw,13px)] max-[480px]:leading-[1.12]"
        :class="phase === 'play' && activeRow === l ? 'bg-[#202d3e] text-[#c8f0f7]' : 'text-[var(--color-accent)]'"
      >
        {{ row }}
      </strong>

      <div v-for="(answer, k) in cells.slice(l * 3, l * 3 + 3)" :key="k" role="gridcell" class="contents">
        <button
          type="button"
          class="cell flex h-[116px] min-w-0 cursor-pointer flex-col items-center justify-center gap-1 overflow-hidden rounded-lg border px-2 py-1.5 text-center text-[clamp(15px,1.45vw,21px)] leading-[1.05] break-words enabled:hover:brightness-120 focus-visible:outline-[3px] focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)] disabled:cursor-default group-[.readonly]:opacity-100 motion-safe:transition-[transform,background-color,border-color] motion-safe:duration-150 motion-safe:enabled:active:scale-[.97] max-[480px]:h-[86px] max-[480px]:gap-0.5 max-[480px]:px-1 max-[480px]:py-1 max-[480px]:text-[clamp(11px,3.1vw,14px)] max-[480px]:leading-[1.05] short-game:h-[clamp(72px,11.5svh,98px)] short-game:gap-0.5 short-game:py-1 short-game:text-[clamp(13px,1.35vw,18px)] short-game:leading-[1.04]"
          :class="[
            (phase === 'play' || reviewable) && current === l * 3 + k && 'active ring-2 ring-inset ring-[#87d1df]',
            results?.[l * 3 + k] === true
              ? 'correct border-[var(--color-success-border)] bg-[var(--color-success-bg)] [&_small]:text-[var(--color-success-ink)]'
              : results?.[l * 3 + k] === false
                ? 'wrong border-[var(--color-danger-border)] bg-[var(--color-danger-bg)] [&_small]:text-[var(--color-danger-ink)]'
                : phase === 'play' && current === l * 3 + k
                  ? 'border-[#5c7894] bg-[var(--color-surface-tile-active)]'
                  : 'border-[#4a4c65] bg-[var(--color-surface-tile)]',
          ]"
          :disabled="cellDisabled(l, k)"
          :tabindex="(phase === 'play' || reviewable) ? (current === l * 3 + k ? 0 : -1) : undefined"
          :aria-label="cellAriaLabel(l, k, answer)"
          @click="(phase === 'play' || reviewable) && emit('select', l * 3 + k)"
          @focus="(phase === 'play' || reviewable) && emit('move', l * 3 + k)"
          @keydown="onCellKeydown($event, l * 3 + k)"
        >
          <img v-if="imageFor(answer)" :src="imageFor(answer)" alt="" width="72" height="48" class="h-[clamp(34px,3vw,44px)] w-[clamp(52px,4.5vw,66px)] shrink-0 object-contain max-[480px]:h-6 max-[480px]:w-9 short-game:h-[clamp(22px,3.6svh,34px)] short-game:w-[clamp(34px,5.4svh,52px)]" :class="isLocalBoardImage(imageFor(answer)) && '[image-rendering:pixelated]'" @error="markImageFailed(answer)">
          <span v-if="answer" class="line-clamp-2 max-w-full [overflow-wrap:anywhere]">{{ answerName(answer) }}</span>
          <span v-else aria-hidden="true" class="text-[1.25em] text-[var(--color-ink-subtle)]">+</span>
          <small v-if="results?.[l * 3 + k] === true || results?.[l * 3 + k] === false" class="flex shrink-0 flex-wrap items-center justify-center gap-1 text-[max(11px,0.62em)] leading-none max-[480px]:text-[10px]">
            <span>{{ results[l * 3 + k] ? '✓ ' + t('Correto') : '✕ ' + t('Incorreto') }}</span>
            <UiBadge
              v-if="results[l * 3 + k] === true && rarity?.[l * 3 + k]"
              :tone="rarity[l * 3 + k]!.percentage <= 15 ? 'warning' : 'success'"
              size="xs"
              class="!border-transparent !px-1 !text-[10px]"
              :class="rarity[l * 3 + k]!.percentage > 15 && '!bg-[#00000044] !text-[#d3e8da]'"
              :title="t('Escolhido por {pct}% dos jogadores hoje', { pct: rarity[l * 3 + k]!.percentage })"
            >
              {{ rarity[l * 3 + k]!.percentage <= 15 ? '★ ' : '' }}{{ rarity[l * 3 + k]!.percentage }}%
            </UiBadge>
          </small>
        </button>
      </div>
    </div>
  </div>
</template>
