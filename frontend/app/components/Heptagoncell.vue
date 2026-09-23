<script setup lang="ts">
import type { CellState } from '~/utils/input.ts'

const props = defineProps<{
  state: CellState
  country: string | null
  selected?: boolean
}>()

const points = Array.from({ length: 7 }, (_, i) => {
  const angle = ((-90 + (i * 360) / 7) * Math.PI) / 180
  return `${(50 + 46 * Math.cos(angle)).toFixed(2)},${(52 + 46 * Math.sin(angle)).toFixed(2)}`
}).join(' ')

const borderColor = computed(() => ({
  empty: 'stroke-white',
  filled: 'stroke-white',
  correct: 'stroke-geo-certo',
  wrong: 'stroke-geo-errado',
}[props.state]))

const label = computed(() =>
  props.country ? `${props.country} (${props.state})` : 'Empty cell, click to choose a country',
)
</script>

<template>
  <button
    type="button"
    class="group relative size-full cursor-pointer text-white outline-none disabled:cursor-default"
    :aria-label="label"
    :aria-pressed="selected"
  >
    <svg
      viewBox="0 0 100 100"
      class="absolute inset-0 size-full overflow-visible drop-shadow-md"
      aria-hidden="true"
    >
      <polygon
        :points="points"
        stroke-linejoin="round"
        vector-effect="non-scaling-stroke"
        class="transition-all duration-150 group-focus-visible:[stroke-width:5px]"
        :class="[
          borderColor,
          selected ? 'fill-white/40 [stroke-width:5px]' : 'fill-white/20 [stroke-width:3px]',
          'group-hover:fill-white/30',
        ]"
      />
    </svg>

    <span class="relative flex items-center justify-center px-2 text-center text-lg font-semibold sm:text-xl">
      <template v-if="country">{{ country }}</template>
      <UIcon v-else name="i-lucide-plus" class="size-6 sm:size-9" />
    </span>
  </button>
</template>