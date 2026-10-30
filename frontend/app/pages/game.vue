<script setup lang="ts">
import type { Cell } from '~/utils/input.ts'

useSeoMeta({ title: 'Geobingo · Cartela de hoje' })

// ---------- Dados (mock) ----------
// TODO: trocar por useFetch('/api/rodadas/hoje') quando o backend estiver pronto
const colunas = ['Possui menos de 10 milhões de habitantes', 'lalalalalal', 'lalalalalal']
const linhas = ['Localizado na Europa', 'lalalalalal', 'lalalalalallelelel']

const novaCartela = () => Array.from({ length: 9 }, (): Cell => ({ country: null, state: 'empty' }))
const celulas = ref<Cell[]>(novaCartela())

const paises = [
  'Alemanha', 'Argentina', 'Austrália', 'Brasil', 'Canadá', 'Chile', 'China',
  'Egito', 'Espanha', 'França', 'Grécia', 'Índia', 'Islândia', 'Itália',
  'Japão', 'Malta', 'México', 'Noruega', 'Portugal', 'Rússia', 'Suíça',
]

const selecionada = ref<number | null>(null)
const modalPaisAberto = ref(false)
const ajudaAberta = ref(false)
const busca = ref('')

const enviando = ref(false)
const venceu = ref(false)
const erroEnvio = ref('')
const modalVitoriaAberto = ref(false)
const modalDerrotaAberto = ref(false)

// Intervalo (s) entre o início da revelação de uma célula e a seguinte
const ATRASO_ENTRE_CELULAS = 0.2

// Tempo (ms) com a cartela toda colorida antes de o modal abrir
const PAUSA_ANTES_DO_MODAL = 800

let pendentes = 0
let ganhou = false

// Remove acentos e maiúsculas para "india" encontrar "Índia"
const normalizar = (t: string) => t.normalize('NFD').replace(/\p{Diacritic}/gu, '').toLowerCase()

const paisesFiltrados = computed(() =>
  paises.filter(p => normalizar(p).includes(normalizar(busca.value))),
)

const bloqueado = computed(() => enviando.value || venceu.value)

const podeRemover = computed(
  () => !bloqueado.value && selecionada.value !== null && celulas.value[selecionada.value]?.state === 'filled',
)
const podeEnviar = computed(() => !bloqueado.value && celulas.value.every(c => c.state === 'filled'))

// ---------- Ações ----------
function clicarCelula(i: number) {
  if (bloqueado.value) return
  selecionada.value = i
  if (celulas.value[i]?.state === 'empty') {
    busca.value = ''
    modalPaisAberto.value = true
  }
}

function escolherPais(pais: string) {
  if (selecionada.value === null) return
  celulas.value[selecionada.value] = { country: pais, state: 'filled' }
  modalPaisAberto.value = false
}

function remover() {
  if (selecionada.value === null || !podeRemover.value) return
  celulas.value[selecionada.value] = { country: null, state: 'empty' }
}

// MOCK: simula a API. Qualquer cartela sem "Rússia" ganha; com "Rússia", essa célula erra.
// TODO: trocar por
//   $fetch<{ resultados: ('correct' | 'wrong')[] }>('/api/rodadas/hoje/validar', { method: 'POST', body: { respostas } })
async function validarCartela(respostas: { posicao: number, pais: string }[]) {
  await new Promise(resolve => setTimeout(resolve, 800))
  return respostas.map(r => (r.pais === 'Rússia' ? 'wrong' : 'correct') as 'correct' | 'wrong')
}

async function enviar() {
  if (!podeEnviar.value) return

  enviando.value = true
  erroEnvio.value = ''
  selecionada.value = null

  try {
    const respostas = celulas.value.map((c, posicao) => ({ posicao, pais: c.country ?? '' }))
    const resultados = await validarCartela(respostas)

    ganhou = resultados.every(r => r === 'correct')
    pendentes = celulas.value.length
    celulas.value = celulas.value.map((c, i): Cell => ({ ...c, state: resultados[i] ?? 'wrong' }))
  }
  catch {
    enviando.value = false
    erroEnvio.value = 'Não foi possível enviar sua cartela. Tente novamente.'
  }
}

let timerModal: ReturnType<typeof setTimeout> | undefined

function aoTerminarCelula() {
  pendentes -= 1
  if (pendentes > 0) return

  timerModal = setTimeout(() => {
    enviando.value = false
    venceu.value = ganhou

    if (ganhou) modalVitoriaAberto.value = true
    else modalDerrotaAberto.value = true
  }, PAUSA_ANTES_DO_MODAL)
}

onBeforeUnmount(() => {
  clearTimeout(timerModal)
  pararParallax()
})

function recomecar() {
  celulas.value = novaCartela()
  selecionada.value = null
  modalDerrotaAberto.value = false
}

const irParaRodadas = () => navigateTo('/rodadas')
const irParaInicio = () => navigateTo('/')

// ---------- Parallax do fundo ----------
// O globo (bg-game-globe) fica parado; só a camada de estrelas
// (bg-game-stars) se move, seguindo o mouse com uma distância máxima
// (PARALLAX_MAX) pra não "viajar" demais.
const PARALLAX_MAX = 22 // px
const parallax = reactive({ x: 0, y: 0 })

function aoMoverMouse(evento: MouseEvent) {
  const nx = (evento.clientX / window.innerWidth) * 2 - 1 // -1..1
  const ny = (evento.clientY / window.innerHeight) * 2 - 1
  parallax.x = -nx * PARALLAX_MAX
  parallax.y = -ny * PARALLAX_MAX
}

function pararParallax() {
  window.removeEventListener('mousemove', aoMoverMouse)
}

onMounted(() => window.addEventListener('mousemove', aoMoverMouse))
</script>

<template>
  <main class="game-shell">
    <!-- Fundo: estrelas (se move com o mouse) + globo (fixo, por cima) -->
    <div class="game-bg" aria-hidden="true">
      <div class="game-bg-stars" :style="{ transform: `translate3d(${parallax.x}px, ${parallax.y}px, 0)` }" />
      <div class="game-bg-globe" />
    </div>

    <!-- Voltar (canto superior esquerdo) -->
    <UButton icon="i-lucide-undo-2" color="neutral" variant="solid" size="xl" aria-label="Voltar ao início"
      class="game-back-button" @click="irParaInicio" />

    <!-- Painel central com a cartela -->
    <section class="game-panel" aria-label="Cartela do dia">
      <div class="game-board">
        <div class="game-board-corner" />

        <!-- Dicas das colunas -->
        <p v-for="dica in colunas" :key="dica" class="game-hint-cell game-hint-cell--col">
          {{ dica }}
        </p>

        <template v-for="(linha, l) in 3" :key="l">
          <!-- Dica da linha -->
          <p class="game-hint-cell game-hint-cell--row">
            {{ linhas[l] }}
          </p>

          <BingoCell v-for="c in 3" :key="c" :state="celulas[l * 3 + (c - 1)].state"
            :country="celulas[l * 3 + (c - 1)].country" :selected="selecionada === l * 3 + (c - 1)"
            :atraso="(l * 3 + (c - 1)) * ATRASO_ENTRE_CELULAS" :disabled="bloqueado"
            @click="clicarCelula(l * 3 + (c - 1))" @terminou="aoTerminarCelula" />
        </template>
      </div>

      <p v-if="erroEnvio" class="game-error" role="alert">{{ erroEnvio }}</p>

      <!-- Ações -->
      <div class="game-actions">
        <UButton size="xl" :disabled="!podeRemover" class="game-action-button game-action-button--remover"
          @click="remover">
          Remover
        </UButton>
        <UButton size="xl" :disabled="!podeEnviar" :loading="enviando"
          class="game-action-button game-action-button--enviar" @click="enviar">
          Enviar
        </UButton>
      </div>
    </section>

    <!-- Ajuda + Reportar (canto inferior direito) -->
    <div class="game-footer-actions">
      <button type="button" class="game-report-button" @click="() => {}">
        Reportar
      </button>
      <UButton icon="i-lucide-circle-help" color="neutral" variant="solid" size="xl" aria-label="Como jogar"
        class="game-help-button" @click="ajudaAberta = true" />
    </div>

    <UModal v-model:open="modalPaisAberto" title="Escolha um país" description="Digite para filtrar a lista.">
      <template #body>
        <UInput v-model="busca" icon="i-lucide-search" placeholder="Buscar país" autofocus class="w-full" />
        <ul class="mt-4 grid max-h-64 grid-cols-2 gap-2 overflow-y-auto">
          <li v-for="pais in paisesFiltrados" :key="pais">
            <UButton color="neutral" variant="soft" block class="justify-start" @click="escolherPais(pais)">
              {{ pais }}
            </UButton>
          </li>
          <li v-if="!paisesFiltrados.length" class="col-span-2 text-sm text-muted">
            Nenhum país encontrado.
          </li>
        </ul>
      </template>
    </UModal>

    <UModal v-model:open="ajudaAberta" title="Como jogar">
      <template #body>
        <!-- TODO: escrever as regras reais -->
        <p class="text-sm text-muted">
          Preencha cada célula com um país que atenda às duas dicas: a da linha e a da coluna.
        </p>
      </template>
    </UModal>

    <WinOrLose v-model:open="modalDerrotaAberto" variante="derrota"
      titulo="Ah, poxa… não foi dessa vez"
      texto="O importante é continuar aprendendo coisas novas. Que tal tentar de novo?"
      imagem="/images/derrota.svg" alt="Ilustração de uma pessoa descansando entre livros"
      primario="Bora de novo!" secundario="Explorar outros geobingos"
      @primario="recomecar" @secundario="irParaRodadas" />

    <WinOrLose v-model:open="modalVitoriaAberto" variante="vitoria"
      titulo="Você completou a cartela!"
      texto="Cada país que você descobriu hoje é uma nova história sobre o mundo. Volte amanhã para outra descoberta."
      imagem="/images/vitoria.svg" alt="Ilustração de comemoração"
      primario="Jogar outro geobingo" secundario="Voltar ao início"
      @primario="irParaRodadas" @secundario="irParaInicio" />
  </main>
</template>
