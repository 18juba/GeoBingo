<script setup lang="ts">
import type { Cell } from '~/utils/input.ts'

useSeoMeta({ title: 'Geobingo · Cartela de hoje' })

// ---------- Dados (mock) ----------
// TODO: trocar por useFetch('/api/rodadas/hoje') quando o backend estiver pronto
const colunas = ['Possui menos de 10 milhões de habitantes', 'lalalalalal', 'lalalalalal']
const linhas = ['Localizado na Europa', 'lalalalalal', 'lalalalalallelelel']


const celulas = ref<Cell[]>([
  { country: 'Malta', state: 'correct' },
  { country: 'Islândia', state: 'correct' },
  { country: 'Rússia', state: 'wrong' },
  ...Array.from({ length: 6 }, (): Cell => ({ country: null, state: 'empty' })),
])

const paises = [
  'Alemanha', 'Argentina', 'Austrália', 'Brasil', 'Canadá', 'Chile', 'China',
  'Egito', 'Espanha', 'França', 'Grécia', 'Índia', 'Islândia', 'Itália',
  'Japão', 'Malta', 'México', 'Noruega', 'Portugal', 'Rússia', 'Suíça',
]


const selecionada = ref<number | null>(null)
const modalPaisAberto = ref(false)
const ajudaAberta = ref(false)
const busca = ref('')

// Remove acentos e maiúsculas para "india" encontrar "Índia"
const normalizar = (t: string) => t.normalize('NFD').replace(/\p{Diacritic}/gu, '').toLowerCase()

const paisesFiltrados = computed(() =>
  paises.filter(p => normalizar(p).includes(normalizar(busca.value))),
)

// ?. porque o Nuxt 4 liga o "noUncheckedIndexedAccess": array[i] pode ser undefined
const podeRemover = computed(
  () => selecionada.value !== null && celulas.value[selecionada.value]?.state === 'filled',
)
const podeEnviar = computed(() => celulas.value.some(c => c.state === 'filled'))

// ---------- Ações ----------
function clicarCelula(i: number) {
  selecionada.value = i
  if (celulas.value[i]?.state === 'empty') {
    busca.value = ''
    modalPaisAberto.value = true
  }
}

function escolherPais(pais: string) {
  if (selecionada.value === null) return
  // Substituímos o objeto inteiro: o Vue detecta a mudança e atualiza só essa célula
  celulas.value[selecionada.value] = { country: pais, state: 'filled' }
  modalPaisAberto.value = false
}

function remover() {
  if (selecionada.value === null || !podeRemover.value) return
  celulas.value[selecionada.value] = { country: null, state: 'empty' }
}

function enviar() {
  // MOCK: simula a resposta da API. Remover quando o backend estiver pronto
  celulas.value = celulas.value.map(c =>
    c.state === 'filled'
      ? { ...c, state: Math.random() > 0.5 ? 'correct' : 'wrong' }
      : c,
  )
}

// Textos longos (a dica da 1ª coluna) precisam de fonte menor que os curtos
const tamanhoDaDica = (texto: string) =>
  texto.length > 18 ? 'text-xs sm:text-sm lg:text-md' : 'text-sm sm:text-xl lg:text-md'
</script>

<template>
  <!-- isolate: cria um contexto de empilhamento próprio, assim os z-index daqui não vazam para fora -->
  <main class="relative isolate flex min-h-dvh flex-col items-center justify-center gap-8 overflow-y-auto px-4 py-16">
    <!-- Mapa antigo desfocado (camada de fundo: z-0). Exporte do Figma para public/images/ -->
    <div
      class="pointer-events-none absolute inset-0 z-0 bg-[url('/images/mapa-antigo.jpg')] bg-cover bg-center blur-sm scale-100"
      aria-hidden="true" />

    <!-- Ajuda (canto superior direito) -->
    <UButton icon="i-lucide-circle-help" color="neutral" variant="ghost" size="xl" aria-label="Como jogar"
      class="fixed right-4 top-4 z-10 text-white" @click="ajudaAberta = true" />

    <!-- Conteúdo (camada acima do fundo: relative z-10) -->
    <div class="relative z-10 flex flex-col items-center gap-8">
      <section
        class="relative grid auto-rows-(--slot) grid-cols-[repeat(4,var(--slot))] gap-2 sm:gap-3 [--slot:4.5rem] sm:[--slot:6.5rem] lg:[--slot:9rem]"
        aria-label="Cartela do dia">

        <div />

        <!-- Dicas das colunas -->
        <div
          class="col-span-3 -ml-1 -mr-4 sm:-mr-6 sm:mb-3 grid grid-cols-subgrid rounded-lg bg-geo-painel/85 backdrop-blur-sm">
          <p v-for="dica in colunas" :key="dica"
            class="flex items-center justify-center px-3 text-center font-normal text-white sm:px-3"
            :class="tamanhoDaDica(dica)">
            {{ dica }}
          </p>
        </div>

        <!-- Dicas das linhas -->
        <div
          class="row-span-3 -my-3 sm:-my-4 mr-2 sm:mr-3 grid grid-rows-subgrid rounded-lg bg-geo-painel/85 backdrop-blur-sm">
          <p v-for="dica in linhas" :key="dica"
            class="flex items-center justify-center break-all px-2 text-center font-normal text-white sm:px-3 lg:px-4"
            :class="tamanhoDaDica(dica)">
            {{ dica }}
          </p>
        </div>

        <HeptagonCell v-for="(celula, i) in celulas" :key="i" :state="celula.state" :country="celula.country"
          :selected="selecionada === i" :disabled="celula.state === 'correct'" @click="clicarCelula(i)" />
      </section>

      <!-- Ações -->
      <div class="flex w-full justify-end lg:ml-15 gap-6">
        <UButton size="xl" :disabled="!podeRemover"
          class="w-32 justify-center rounded-sm bg-geo-remover text-lg font-normal text-white shadow-md hover:bg-geo-remover/90 sm:w-44"
          @click="remover">
          Remover
        </UButton>
        <UButton size="xl" :disabled="!podeEnviar"
          class="w-32 justify-center rounded-sm bg-geo-enviar text-lg font-normal text-white shadow-md hover:bg-geo-enviar/90 sm:w-44"
          @click="enviar">
          Enviar
        </UButton>
      </div>
    </div>

    <UButton color="neutral" variant="outline" size="sm"
      class="fixed bottom-4 right-4 z-10 rounded-md text-white/80 ring-white/40">
      Reportar
    </UButton>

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
  </main>
</template>