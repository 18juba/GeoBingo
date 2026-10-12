<script setup lang="ts">
import gsap from 'gsap'
import type { CellState } from '~/utils/input.ts'

const props = defineProps<{
  state: CellState
  country: string | null
  selected?: boolean
  atraso?: number
}>()

const emit = defineEmits<{ terminou: [] }>()

const points = Array.from({ length: 7 }, (_, i) => {
  const angle = ((-90 + (i * 360) / 7) * Math.PI) / 180
  return `${(50 + 46 * Math.cos(angle)).toFixed(2)},${(52 + 46 * Math.sin(angle)).toFixed(2)}`
}).join(' ')

const label = computed(() =>
  props.country ? `${props.country} (${props.state})` : 'Empty cell, click to choose a country',
)

const contorno = ref<SVGPolygonElement | null>(null)
const preenchimento = ref<SVGPolygonElement | null>(null)
const nome = ref<HTMLElement | null>(null)
const icone = ref<HTMLElement | null>(null)

const resultado = ref<'correct' | 'wrong'>('correct')
let tl: gsap.core.Timeline | undefined

watch(
  () => props.state,
  (novo, antigo) => {
    if ((novo === 'correct' || novo === 'wrong') && novo !== antigo) {
      animarResultado(novo)
    }
    else if (novo === 'empty' || novo === 'filled') {
      limparResultado()
    }
  },
)

function limparResultado() {
  tl?.kill()
  gsap.set([preenchimento.value, contorno.value, icone.value], { opacity: 0 })
  gsap.set(nome.value, { opacity: 1 })
}

async function animarResultado(tipo: 'correct' | 'wrong') {
  resultado.value = tipo
  // Espera o Vue aplicar a cor (verde/vermelho) nas camadas antes de animar
  await nextTick()

  tl?.kill()
  const reduzir = window.matchMedia('(prefers-reduced-motion: reduce)').matches

  tl = gsap.timeline({ delay: props.atraso ?? 0, onComplete: () => emit('terminou') })
  tl.set(contorno.value, { opacity: 1, strokeDashoffset: 1 })
    .to(contorno.value, {
      strokeDashoffset: 0,
      duration: reduzir ? 0 : 0.6,
      ease: 'power2.inOut',
    })
    
    .to(preenchimento.value, { opacity: 1, duration: 0.2 })
    .to(nome.value, { opacity: 0, duration: 0.15 }, '<')
    .fromTo(
      icone.value,
      { scale: 0.4, opacity: 0 },
      { scale: 1, opacity: 1, duration: 0.35, ease: 'back.out(2.5)' },
      '<',
    )
    .to(icone.value, { opacity: 0, duration: 0.25 }, '+=0.4')
    .to(nome.value, { opacity: 1, duration: 0.25 }, '<')
}

onBeforeUnmount(() => tl?.kill())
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
        class="stroke-white transition-all duration-150 group-focus-visible:[stroke-width:5px]"
        :class="[
          selected ? 'fill-black/60 [stroke-width:5px]' : 'fill-black/40 [stroke-width:3px]',
          'group-hover:fill-black/50',
        ]"
      />

      <polygon
        ref="preenchimento"
        :points="points"
        stroke="none"
        class="opacity-0"
        :class="resultado === 'correct' ? 'fill-geo-certo' : 'fill-geo-errado'"
      />

      <polygon
        ref="contorno"
        :points="points"
        pathLength="1"
        stroke-dasharray="1"
        stroke-dashoffset="1"
        stroke-width="3.5"
        stroke-linejoin="round"
        stroke-linecap="round"
        fill="none"
        class="opacity-0"
        :class="resultado === 'correct' ? 'stroke-geo-certo' : 'stroke-geo-errado'"
      />
    </svg>

    <span
      ref="nome"
      class="relative flex items-center justify-center px-2 text-center text-lg font-semibold sm:text-xl"
    >
      <template v-if="country">{{ country }}</template>
      <UIcon v-else name="i-lucide-plus" class="size-6 sm:size-9" />
    </span>

    <span
      ref="icone"
      class="pointer-events-none absolute inset-0 flex items-center justify-center opacity-0"
      aria-hidden="true"
    >
      <UIcon
        :name="resultado === 'correct' ? 'i-lucide-check' : 'i-lucide-x'"
        class="size-8 text-white sm:size-12 lg:size-16"
      />
    </span>
  </button>
</template>