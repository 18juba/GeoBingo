<script setup lang="ts">
useSeoMeta({ title: 'Geobingo · Uma cartela nova de países todo dia' })

// TODO: trocar por dados da API (useFetch) quando o backend estiver pronto
const rodada = {
  numero: 214,
  terminaEm: new Date(Date.now() + (9 * 60 + 12) * 60_000),
}

const { restante } = useContagem(rodada.terminaEm)

</script>

<template>
  <main
    class="relative flex min-h-dvh flex-col items-center justify-center gap-10 overflow-hidden bg-geo-noite px-4 py-10"
  >
    
    <div
      class="pointer-events-none absolute inset-0 bg-[url('/images/mapa-mundi-escuro.png')] bg-cover bg-center opacity-30"
      aria-hidden="true"
    />


    <section class="relative flex w-full max-w-md flex-col items-center gap-3 text-center">
      <p class="text-xl font-light tracking-wide text-white/50">
        Uma cartela nova de países todo dia.
      </p>

      
      <UButton
        to="/jogo"
        block
        size="xl"
        class="rounded-sm bg-geo-azul py-3 text-2xl font-semibold text-white hover:bg-geo-azul/90"
      >
        Jogar Geobingo de hoje
      </UButton>

      <p class="min-h-6 text-base font-light text-white/40">
        <template v-if="restante">
          Rodada #{{ rodada.numero }} · termina em {{ restante }}
        </template>
      </p>

      <UButton
        to="/rodadas"
        block
        size="xl"
        class="mt-2 w-5/6 rounded-sm bg-geo-azul-escuro text-xl font-light text-white/50 hover:bg-geo-azul-escuro/80"
      >
        Pesquisar rodadas
      </UButton>
    </section>

    <img
      src="/images/geobingo-ilustracao.svg"
      alt="Geobingo: mulher sentada equilibrando um globo na ponta do dedo"
      class="relative w-64 sm:w-80 lg:w-96"
    />
  </main>
</template>