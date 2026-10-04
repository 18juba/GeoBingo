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

// ---------- Animação de resultado (acerto ou erro) ----------
// Quanto tempo (ms) a célula fica colorida com o ícone antes de voltar ao normal
const DURACAO_RESULTADO = 1400

// `celebrando` liga/desliga a animação.
const celebrando = ref(false)
const resultado = ref<'correct' | 'wrong'>('correct')
let timer: ReturnType<typeof setTimeout> | undefined

// Sem `immediate`: só dispara quando o estado MUDA para 'correct' ou 'wrong'.
// Assim, células que já chegam com resultado (ao carregar a página) não animam.
watch(
  () => props.state,
  (novo, antigo) => {
    if ((novo === 'correct' || novo === 'wrong') && novo !== antigo) {
      clearTimeout(timer)
      resultado.value = novo
      celebrando.value = true
      timer = setTimeout(() => (celebrando.value = false), DURACAO_RESULTADO)
    }
  },
)

// Evita que o timer rode depois que o componente já foi destruído
onBeforeUnmount(() => clearTimeout(timer))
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
          selected ? 'fill-black/60 [stroke-width:5px]' : 'fill-black/40 [stroke-width:3px]',
          'group-hover:fill-black/50',
        ]"
      />

      <!-- Camada colorida da animação: verde no acerto, vermelha no erro -->
      <polygon
        :points="points"
        stroke-linejoin="round"
        class="transition-opacity motion-reduce:transition-none"
        :class="[
          resultado === 'correct' ? 'fill-geo-certo' : 'fill-geo-errado',
          celebrando ? 'opacity-100 duration-300' : 'opacity-0 duration-500',
        ]"
      />
    </svg>

    <!-- Nome do país: some enquanto o ícone aparece e volta no final -->
    <span
      class="relative flex items-center justify-center px-2 text-center text-lg font-semibold transition-opacity duration-300 sm:text-xl"
      :class="celebrando ? 'opacity-0' : 'opacity-100'"
    >
      <template v-if="country">{{ country }}</template>
      <UIcon v-else name="i-lucide-plus" class="size-6 sm:size-9" />
    </span>

    <!-- Ícone (check ou X): entra com um "pulinho" (scale) e sai junto com a cor -->
    <span
      class="pointer-events-none absolute inset-0 flex items-center justify-center transition-all motion-reduce:transition-none"
      :class="
        celebrando
          ? 'scale-100 opacity-100 duration-300 ease-[cubic-bezier(0.34,1.56,0.64,1)]'
          : 'scale-50 opacity-0 duration-300'
      "
      aria-hidden="true"
    >
      <UIcon
        :name="resultado === 'correct' ? 'i-lucide-check' : 'i-lucide-x'"
        class="size-8 text-white sm:size-12 lg:size-16"
      />
    </span>
  </button>
</template>