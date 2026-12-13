<script setup lang="ts">
const { t } = useI18n()
/**
 * Célula retangular da cartela (substitui o antigo HeptagonCell — o design
 * atual usa cards com cantos arredondados, não heptágonos).
 *
 * Mantém exatamente o mesmo contrato de props/eventos do componente antigo,
 * então o game.vue não precisa mudar a lógica, só a tag usada no template.
 */

const props = defineProps<{
  state: 'empty' | 'filled' | 'correct' | 'wrong'
  country: string | null
  selected: boolean
  atraso: number // segundos de espera antes de começar a revelar esta célula
  disabled: boolean
}>()

const emit = defineEmits<{
  click: []
  terminou: []
}>()

// Só anima quando a célula passa de "filled" pra "correct"/"wrong" — ou
// seja, no momento da validação (enviar()). Escolher um país (empty ->
// filled) não deve disparar a animação de revelação.
let revelando = false

watch(
  () => props.state,
  (novo, anterior) => {
    if (anterior === 'filled' && (novo === 'correct' || novo === 'wrong')) {
      revelando = true
    }
  },
)

function aoFimDaAnimacao(evento: AnimationEvent) {
  // o elemento tem mais de uma animação (reveal + pulse do selected);
  // só emite "terminou" quando é a animação de revelação mesmo.
  if (evento.animationName !== 'bingo-cell-reveal' || !revelando) return
  revelando = false
  emit('terminou')
}
</script>

<template>
  <button
    type="button"
    class="bingo-cell"
    :class="[
      `bingo-cell--${state}`,
      { 'bingo-cell--selected': selected, 'bingo-cell--revelando': revelando },
    ]"
    :style="{ '--atraso': `${atraso}s` }"
    :disabled="disabled"
    :aria-pressed="selected"
    :aria-label="country ?? t('Escolher país')"
    @click="emit('click')"
    @animationend="aoFimDaAnimacao"
  >
    <span v-if="country" class="bingo-cell-country">{{ country }}</span>
  </button>
</template>

<style scoped>
.bingo-cell {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 100%;
  height: 100%;
  padding: 0.4rem;
  border-radius: 4px;
  border: 1px solid rgba(233, 233, 233, 0.42);
  cursor: pointer;
  font-family: inherit;
  font-size: 0.95rem;
  text-align: center;
  color: #f1f0f3;
  transition: background-color 0.18s ease, border-color 0.18s ease, transform 0.12s ease;
}

.bingo-cell:disabled {
  cursor: default;
}

.bingo-cell:not(:disabled):hover {
  transform: translateY(-1px);
}

/* Vazia: gradiente sutil igual ao mockup (Desktop - 2.svg, paint0..8). */
.bingo-cell--empty {
  background: linear-gradient(135deg, rgba(114, 110, 148, 0.3), rgba(28, 28, 32, 0.3));
}

/* Preenchida (país escolhido, aguardando envio): usa o painel do tema. */
.bingo-cell--filled {
  background: var(--color-geo-painel);
  border-color: rgba(233, 233, 233, 0.6);
}

.bingo-cell--correct {
  background: var(--color-geo-certo);
  border-color: transparent;
}

.bingo-cell--wrong {
  background: var(--color-geo-errado);
  border-color: transparent;
}

.bingo-cell--selected {
  outline: 2px solid #ffffff;
  outline-offset: 2px;
}

.bingo-cell-country {
  overflow-wrap: anywhere;
  line-height: 1.1;
}

/* Revelação: dispara só quando o estado muda pra correct/wrong, com um
   atraso escalonado por célula (--atraso), dando aquele efeito de "onda"
   preenchendo a cartela em sequência. */
.bingo-cell--revelando {
  animation: bingo-cell-reveal 0.45s ease-out;
  animation-delay: var(--atraso, 0s);
  /* enquanto espera a vez dela, fica com a cara de "filled" */
  animation-fill-mode: backwards;
}

@keyframes bingo-cell-reveal {
  0% {
    transform: scale(1) rotateY(0deg);
  }
  45% {
    transform: scale(1.08) rotateY(90deg);
  }
  100% {
    transform: scale(1) rotateY(0deg);
  }
}

@media (prefers-reduced-motion: reduce) {
  .bingo-cell--revelando {
    animation-duration: 0.01ms;
  }
}
</style>
