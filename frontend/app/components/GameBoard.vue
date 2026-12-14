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
  <div ref="grid" class="board" :class="{ readonly: phase !== 'play' }">
    <div />
    <strong v-for="(column, ci) in columns" :key="columnKeys[ci] || ci">{{ column }}</strong>
    <template v-for="(row, l) in rows" :key="rowKeys[l] || l">
      <strong>{{ row }}</strong>
      <button
        v-for="(answer, k) in cells.slice(l * 3, l * 3 + 3)"
        :key="k"
        type="button"
        class="cell"
        :class="{
          active: current === l * 3 + k,
          correct: results?.[l * 3 + k] === true,
          wrong: results?.[l * 3 + k] === false,
        }"
        :disabled="cellDisabled(l, k)"
        :tabindex="phase === 'play' ? (current === l * 3 + k ? 0 : -1) : undefined"
        :aria-disabled="phase !== 'play' ? 'true' : undefined"
        :aria-pressed="current === l * 3 + k"
        :aria-label="cellAriaLabel(l, k, answer)"
        @click="emit('select', l * 3 + k)"
        @focus="phase === 'play' && emit('move', l * 3 + k)"
        @keydown="onCellKeydown($event, l * 3 + k)"
      >
        <img v-if="imageFor(answer)" :src="imageFor(answer)" alt="" width="36" height="24" @error="markImageFailed(answer)">
        {{ answer ? answerName(answer) : '+' }}
        <small v-if="results">{{ results[l * 3 + k] ? '✓ ' + t('Correto') : '✕ ' + t('Incorreto') }}</small>
      </button>
    </template>
  </div>
</template>

<style scoped>
.board {display:grid;grid-template-columns:minmax(0,.85fr) repeat(3,minmax(0,1fr));gap:clamp(5px,.7vw,11px);align-items:stretch}
.board strong,.cell {display:flex;align-items:center;justify-content:center;text-align:center;overflow-wrap:anywhere;padding:.28em;line-height:1.03}
.board strong {color:#82c6d2;font-size:.94em;font-weight:400;min-width:0;line-height:1.2}
.cell {flex-direction:column;gap:4px;min-width:0;min-height:clamp(66px,6.5vw,94px);font-size:clamp(14px,1.6vw,24px);line-height:1.2;border-radius:6px;border:1px solid #4a4c65;background:#26273b;cursor:pointer}
.cell.active {outline:2px solid #87d1df;outline-offset:-2px;background:#293448}
.cell.correct {background:#29443d;border-color:#a0cb87}
.cell.wrong {background:#512832;border-color:#f29999}
.cell small {font-size:.7em;color:inherit}
.cell.correct small {color:#c5f1b4}
.cell.wrong small {color:#ffc7c7}
.cell img {width:36px;height:24px;object-fit:contain}
button:focus-visible {outline:3px solid #a6e7f3;outline-offset:2px}
.board.readonly .cell {cursor:default}
@media(hover:hover) {
  button:not(:disabled):hover {filter:brightness(1.2)}
  .board.readonly .cell:hover {filter:none}
}
@media(prefers-reduced-motion:no-preference) {
  .cell {transition:transform .16s ease,background-color .16s ease}
  .cell:not(:disabled):active {transform:scale(.97)}
  .board.readonly .cell:active {transform:none}
}
@media(max-width:480px) {
  .board {grid-template-columns:minmax(0,.85fr) repeat(3,minmax(0,1fr));gap:5px}
  .board strong {font-size:clamp(12px,3.6vw,16px);overflow-wrap:normal;hyphens:auto}
  .cell {min-height:80px;font-size:clamp(13px,3.8vw,18px)}
}
@media (min-width: 801px) and (max-height: 800px) {
  .cell {min-height:clamp(52px,10svh,82px)}
}
</style>
