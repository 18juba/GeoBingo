<script setup lang="ts">
useSeoMeta({ title: 'Geobingo' })

// Fonte pixelada usada em todo o GeoBingo. Já está importada globalmente
// no main.css (@import url(...) + --font-sans), então aqui só precisamos
// garantir que ela carregue cedo (preconnect ajuda a performance, mas
// como o @import já faz o fetch, isso é opcional — pode remover se quiser
// simplificar e deixar só o main.css cuidando da fonte).
</script>

<template>
  <main class="home-shell">
    <div class="home-content">
      <section class="home-menu" aria-label="Menu principal">
        <img src="/images/group-6.svg" alt="Geobingo" class="brand-logo">

        <nav class="menu-actions">
          <NuxtLink to="/game" class="menu-button menu-button-primary">
            <span>Jogar</span>
            <span class="play-icon" aria-hidden="true" />
          </NuxtLink>
          <NuxtLink to="/rodadas" class="menu-button">Pesquisar cartelas</NuxtLink>
          <NuxtLink to="/ranking" class="menu-button">Ranking</NuxtLink>
        </nav>
      </section>

      <img src="/images/globo.gif" alt="Globo terrestre pixelado girando" class="home-globe">
    </div>

    <button type="button" class="credits-button">Créditos</button>
  </main>
</template>