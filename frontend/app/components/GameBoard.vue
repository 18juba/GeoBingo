<script setup lang="ts">
import type { GameOption } from '#shared/game-themes'

export type BoardAnswer = GameOption & { id: string }

const props = defineProps<{
  rows: string[]
  columns: string[]
  rowKeys: string[]
  columnKeys: string[]
  cells: (BoardAnswer | null)[]
  current: number
  results: boolean[] | null
  phase: 'play' | 'reveal' | 'win' | 'loss'
  submitting: boolean
  lockedMatrix?: string[][]
  chooseAnswer: string
  answerName: (answer: BoardAnswer) => string
}>()

const emit = defineEmits<{
  select: [index: number]
  move: [index: number]
}>()

const { t } = useI18n()
const grid = ref<HTMLElement>()
const failedImages = ref<Record<string, boolean>>({})
const rawImage = (answer: BoardAnswer | null) =>
  answer ? (answer.imageUrl || (answer.flag ? '/images/board/' + answer.code + '.png' : '')) : ''
const imageFor = (answer: BoardAnswer | null) => {
  const src = rawImage(answer)
  return src && !failedImages.value[src] ? src : ''
}
function markImageFailed(answer: BoardAnswer | null) {
  const src = rawImage(answer)
  if (src) failedImages.value[src] = true
}

function focusCell(index: number) {
  const buttons = grid.value?.querySelectorAll<HTMLButtonElement>('button.cell')
  const target = buttons?.[index]
  if (target && !target.disabled) target.focus({ preventScroll: true })
}

defineExpose({ grid, focusCell })

function onCellKeydown(event: KeyboardEvent, index: number) {
  if (props.phase !== 'play' || props.submitting) return
  const row = Math.floor(index / 3)
  const col = index % 3
  let next = index
  switch (event.key) {
    case 'ArrowRight': next = row * 3 + Math.min(2, col + 1); break
    case 'ArrowLeft': next = row * 3 + Math.max(0, col - 1); break
    case 'ArrowDown': next = Math.min(2, row + 1) * 3 + col; break
    case 'ArrowUp': next = Math.max(0, row - 1) * 3 + col; break
    default: return
  }
  event.preventDefault()
  if (next !== index) {
    emit('move', next)
    focusCell(next)
  }
}

function cellDisabled(row: number, col: number) {
  return props.phase === 'reveal'
    || props.submitting
    || (props.phase === 'play' && Boolean(props.lockedMatrix?.[row]?.[col]))
}

function cellAriaLabel(row: number, col: number, answer: BoardAnswer | null) {
  const index = row * 3 + col
  return [
    props.rows[row],
    props.columns[col],
    answer ? props.answerName(answer) : t(props.chooseAnswer),
    props.results ? t(props.results[index] ? 'Correto' : 'Incorreto') : '',
  ].filter(Boolean).join('. ')
}
</script>

<template>
  <div ref="grid" class="board group grid grid-cols-[minmax(0,.85fr)_repeat(3,minmax(0,1fr))] items-stretch gap-[clamp(5px,.7vw,11px)] max-[480px]:gap-[5px]" :class="{ readonly: phase !== 'play' }">
    <div />
    <strong class="flex min-w-0 items-center justify-center p-[.28em] text-center text-[.94em] leading-[1.2] font-normal text-[#82c6d2] [overflow-wrap:anywhere] max-[480px]:text-[clamp(12px,3.6vw,16px)] max-[480px]:[overflow-wrap:normal] max-[480px]:hyphens-auto" v-for="(column, ci) in columns" :key="columnKeys[ci] || ci">{{ column }}</strong>
    <template v-for="(row, l) in rows" :key="rowKeys[l] || l">
      <strong class="flex min-w-0 items-center justify-center p-[.28em] text-center text-[.94em] leading-[1.2] font-normal text-[#82c6d2] [overflow-wrap:anywhere] max-[480px]:text-[clamp(12px,3.6vw,16px)] max-[480px]:[overflow-wrap:normal] max-[480px]:hyphens-auto">{{ row }}</strong>
      <button
        v-for="(answer, k) in cells.slice(l * 3, l * 3 + 3)"
        :key="k"
        type="button"
        class="cell flex min-w-0 min-h-[clamp(66px,6.5vw,94px)] flex-col items-center justify-center gap-1 rounded-md border p-[.28em] text-center text-[clamp(14px,1.6vw,24px)] leading-[1.2] [overflow-wrap:anywhere] cursor-pointer enabled:hover:brightness-120 focus-visible:outline-[3px] focus-visible:outline-offset-2 focus-visible:outline-[#a6e7f3] group-[.readonly]:cursor-default group-[.readonly]:hover:filter-none motion-safe:transition-[transform,background-color] motion-safe:duration-[160ms] motion-safe:enabled:active:scale-[.97] motion-safe:group-[.readonly]:active:scale-100 max-[480px]:min-h-20 max-[480px]:text-[clamp(13px,3.8vw,18px)] short-game:min-h-[clamp(52px,10svh,82px)]"
        :class="[
          current === l * 3 + k && 'active outline-2 -outline-offset-2 outline-[#87d1df] focus-visible:outline-[3px] focus-visible:outline-offset-2 focus-visible:outline-[#a6e7f3]',
          results?.[l * 3 + k] === true ? 'correct border-[#a0cb87] bg-[#29443d] [&_small]:text-[#c5f1b4]'
            : results?.[l * 3 + k] === false ? 'wrong border-[#f29999] bg-[#512832] [&_small]:text-[#ffc7c7]'
              : current === l * 3 + k ? 'border-[#4a4c65] bg-[#293448]' : 'border-[#4a4c65] bg-[#26273b]',
        ]"
        :disabled="cellDisabled(l, k)"
        :tabindex="phase === 'play' ? (current === l * 3 + k ? 0 : -1) : undefined"
        :aria-disabled="phase !== 'play' ? 'true' : undefined"
        :aria-pressed="current === l * 3 + k"
        :aria-label="cellAriaLabel(l, k, answer)"
        @click="emit('select', l * 3 + k)"
        @focus="phase === 'play' && emit('move', l * 3 + k)"
        @keydown="onCellKeydown($event, l * 3 + k)"
      >
        <img v-if="imageFor(answer)" :src="imageFor(answer)" alt="" width="36" height="24" class="h-6 w-9 object-contain" @error="markImageFailed(answer)">
        {{ answer ? answerName(answer) : '+' }}
        <small v-if="results" class="text-[.7em]">{{ results[l * 3 + k] ? '✓ ' + t('Correto') : '✕ ' + t('Incorreto') }}</small>
      </button>
    </template>
  </div>
</template>
