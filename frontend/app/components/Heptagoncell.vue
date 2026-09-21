<script setup lang="ts">
import type { EstadoCelula } from '~/utils/input.ts'

// defineProps = as "props" do React. Vale a tipagem do TypeScript.
const props = defineProps<{
  estado: EstadoCelula
  pais: string | null
  selecionada?: boolean
}>()

// CSS não permite borda em clip-path, então desenhamos o heptágono em SVG.
// Calculamos 7 vértices igualmente espaçados num círculo (raio 46, centro 50,52),
// começando no topo (-90°) para a ponta ficar para cima como no design.
const pontos = Array.from({ length: 7 }, (_, i) => {
  const angulo = ((-90 + (i * 360) / 7) * Math.PI) / 180
  return `${(50 + 46 * Math.cos(angulo)).toFixed(2)},${(52 + 46 * Math.sin(angulo)).toFixed(2)}`
}).join(' ')

// computed = valor derivado que se recalcula sozinho quando "props.estado" muda
// (parecido com useMemo, mas sem lista de dependências: o Vue descobre sozinho).
// As classes precisam aparecer por extenso para o Tailwind encontrá-las.
const corDaBorda = computed(() => ({
  vazio: 'stroke-white',
  preenchido: 'stroke-white',
  certo: 'stroke-geo-certo',
  errado: 'stroke-geo-errado',
}[props.estado]))

const rotulo = computed(() =>
  props.pais ? `${props.pais} (${props.estado})` : 'Célula vazia, clique para escolher um país',
)
</script>

<template>
  <!--
    Não declaramos @click aqui. Como o componente tem um único elemento raiz,
    o Vue repassa automaticamente listeners e atributos (@click, disabled...)
    para o <button>. No React seria preciso receber onClick via props.
  -->
  <button
    type="button"
    class="group relative size-full cursor-pointer text-white outline-none disabled:cursor-default"
    :aria-label="rotulo"
    :aria-pressed="selecionada"
  >
    <svg
      viewBox="0 0 100 100"
      class="absolute inset-0 size-full overflow-visible drop-shadow-md"
      aria-hidden="true"
    >
      <polygon
        :points="pontos"
        stroke-linejoin="round"
        vector-effect="non-scaling-stroke"
        class="transition-all duration-150 group-focus-visible:[stroke-width:5px]"
        :class="[
          corDaBorda,
          selecionada ? 'fill-white/40 [stroke-width:5px]' : 'fill-white/20 [stroke-width:3px]',
          'group-hover:fill-white/30',
        ]"
      />
    </svg>

    <span class="relative flex items-center justify-center px-2 text-center text-lg font-semibold sm:text-xl">
      <template v-if="pais">{{ pais }}</template>
      <UIcon v-else name="i-lucide-plus" class="size-6 sm:size-9" />
    </span>
  </button>
</template>