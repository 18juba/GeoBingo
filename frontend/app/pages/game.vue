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
  <main class="relative min-h-dvh overflow-x-hidden overflow-y-auto flex items-center justify-center bg-[#020204] py-20 max-[900px]:py-24">
    <!-- Fundo: estrelas (se move com o mouse) + globo (fixo, por cima).
         position fixed (não absolute) pra ficar grudado na janela mesmo
         se a página rolar — igual a .game-back-button/.game-footer-actions. -->
    <div class="fixed inset-0 z-0 overflow-hidden" aria-hidden="true">
      <div
        class="absolute -inset-[6%] w-[112%] h-[112%] bg-[url('/images/game-starfield.png')] bg-cover bg-center will-change-transform transition-transform duration-200 ease-out"
        :style="{ transform: `translate3d(${parallax.x}px, ${parallax.y}px, 0)` }"
      />
      <div
        class="absolute -left-[10%] -bottom-[14%] w-[46%] aspect-square bg-[url('/images/globo-tile.png')] bg-contain bg-no-repeat [image-rendering:pixelated] blur-[1px] brightness-[.92]"
      />
    </div>

    <!-- Voltar (canto superior esquerdo) -->
    <UButton icon="i-lucide-undo-2" color="neutral" variant="solid" size="xl" aria-label="Voltar ao início"
      class="fixed top-6 left-6 z-20 w-14 h-14 rounded-full bg-[#d9d9d9] text-[#16172a] hover:bg-[#c7c7c7]
        max-[900px]:w-12 max-[900px]:h-12 max-[900px]:top-4 max-[900px]:left-4"
      @click="irParaInicio" />

    <!-- Painel central com a cartela -->
    <section
      aria-label="Cartela do dia"
      class="relative z-10 flex flex-col items-center w-fit max-w-[calc(100%_-_32px)] mb-16
        pt-[87px] pb-[76px] px-[249px] bg-[rgba(22,23,42,.98)] border-2 border-[#383b5d] rounded-[9px]
        max-[900px]:px-6 max-[900px]:py-14 max-[900px]:mb-20"
    >
      <div
        class="grid grid-cols-[repeat(4,142px)] [grid-template-rows:71px_repeat(3,83px)] gap-x-5 gap-y-4
          max-[900px]:grid-cols-[repeat(4,minmax(64px,1fr))] max-[900px]:[grid-template-rows:56px_repeat(3,64px)]
          max-[900px]:gap-x-[10px] max-[900px]:gap-y-[10px] max-[900px]:w-[min(520px,100%)]
          max-[480px]:grid-cols-4 max-[480px]:[grid-template-rows:44px_repeat(3,52px)]
          max-[480px]:gap-x-[6px] max-[480px]:gap-y-[6px]"
      >
        <div />

        <!-- Dicas das colunas -->
        <p
          v-for="dica in colunas" :key="dica"
          class="flex items-center justify-center text-center px-3 py-2 rounded
            bg-[rgba(238,238,238,.9)] border border-[rgba(233,233,233,.42)] text-[#1c1d2b] text-[0.85rem] leading-[1.15]
            max-[900px]:text-[0.7rem] max-[900px]:p-[0.3rem] max-[480px]:text-[0.6rem]"
        >
          {{ dica }}
        </p>

        <template v-for="(linha, l) in 3" :key="l">
          <!-- Dica da linha -->
          <p
            class="flex items-center justify-center text-center px-3 py-2 rounded
              bg-[rgba(238,238,238,.9)] border border-[rgba(233,233,233,.42)] text-[#1c1d2b] text-[0.85rem] leading-[1.15]
              max-[900px]:text-[0.7rem] max-[900px]:p-[0.3rem] max-[480px]:text-[0.6rem]"
          >
            {{ linhas[l] }}
          </p>

          <BingoCell v-for="c in 3" :key="c" :state="celulas[l * 3 + (c - 1)].state"
            :country="celulas[l * 3 + (c - 1)].country" :selected="selecionada === l * 3 + (c - 1)"
            :atraso="(l * 3 + (c - 1)) * ATRASO_ENTRE_CELULAS" :disabled="bloqueado"
            @click="clicarCelula(l * 3 + (c - 1))" @terminou="aoTerminarCelula" />
        </template>
      </div>

      <p v-if="erroEnvio" class="mt-4 text-geo-errado text-[0.9rem]" role="alert">{{ erroEnvio }}</p>

      <!-- Ações -->
      <div class="flex justify-end gap-3 w-[628px] max-w-full mt-[21px] max-[900px]:w-full">
        <UButton size="xl" :disabled="!podeRemover"
          class="min-h-7 px-[18px] py-1 rounded-md text-[0.95rem] text-white bg-geo-remover disabled:opacity-[.45]"
          @click="remover">
          Remover
        </UButton>
        <UButton size="xl" :disabled="!podeEnviar" :loading="enviando"
          class="min-h-7 px-[18px] py-1 rounded-md text-[0.95rem] text-white bg-geo-enviar disabled:opacity-[.45]"
          @click="enviar">
          Enviar
        </UButton>
      </div>
    </section>

    <!-- Ajuda + Reportar (canto inferior direito) -->
    <div
      class="fixed right-[22px] bottom-[22px] z-20 flex items-center gap-3
        max-[900px]:right-[14px] max-[900px]:bottom-[14px]"
    >
      <button
        type="button"
        class="h-[34px] px-5 rounded-[10px] bg-[rgba(217,217,217,.52)] text-[#1c1c20] font-sans text-base
          tracking-[2px] cursor-pointer hover:bg-[rgba(217,217,217,.68)]
          max-[480px]:px-3 max-[480px]:text-[13px]"
        @click="() => {}"
      >
        Reportar
      </button>
      <UButton icon="i-lucide-circle-help" color="neutral" variant="solid" size="xl" aria-label="Como jogar"
        class="w-11 h-11 rounded-full bg-[#d9d9d9] text-[#16172a] hover:bg-[#c7c7c7] max-[900px]:w-10 max-[900px]:h-10"
        @click="ajudaAberta = true" />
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
