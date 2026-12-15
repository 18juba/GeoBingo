<script setup lang="ts">
const { t } = useI18n()
useSeoMeta({ title: 'Geobingo' })
const introOpen = ref(false)
const creditsOpen = ref(false)
</script>

<template>
  <main
    class="relative min-h-dvh overflow-hidden bg-[radial-gradient(ellipse_at_83%_40%,rgba(35,39,73,.48)_0%,rgba(16,18,32,.12)_38%,transparent_62%),linear-gradient(112deg,#080a12_0%,#10121e_48%,#17192c_100%)]"
  >
    <h1 class="sr-only">GeoBingo</h1>
    <div
      class="flex items-center justify-between gap-[95px] w-[min(1180px,calc(100%_-_80px))] min-h-dvh mx-auto pb-[13px]
        max-[900px]:flex-col max-[900px]:justify-center max-[900px]:gap-[35px] max-[900px]:pb-[84px] max-[900px]:w-[min(620px,calc(100%_-_40px))]
        max-[480px]:w-[calc(100%_-_28px)] max-[480px]:gap-[22px]
        short-desktop:gap-[clamp(18px,4vw,64px)] short-desktop:py-5 short-desktop:pb-[66px]"
    >
      <section
        :aria-label="t('Menu principal')"
        class="flex flex-col items-start w-[470px] -translate-y-[9px]
          max-[900px]:items-center max-[900px]:w-full max-[900px]:translate-y-0"
      >
        <img
          src="/images/group-6.svg"
          alt="Geobingo"
          class="block w-[580px] max-w-full h-auto
            max-[900px]:w-[380px]
            max-[480px]:w-[min(300px,90vw)]"
        >

        <nav
          class="flex flex-col w-[410px] gap-[15px] mt-[93px]
            max-[900px]:w-[min(410px,100%)] max-[900px]:mt-[42px]
            short-desktop:mt-[clamp(22px,7svh,62px)] short-desktop:max-w-full short-desktop:gap-[clamp(8px,1.6svh,13px)]"
        >
          <MenuButton @click="introOpen = true">{{ t('Jogar') }}</MenuButton>
          <MenuButton to="/rodadas">{{ t('Pesquisar cartelas') }}</MenuButton>
          <MenuButton to="/ranking">{{ t('Ranking') }}</MenuButton>
          <MenuButton to="/configuracoes">{{ t('Configurações') }}</MenuButton>
        </nav>
      </section>

      <PixelGlobe
          :alt="t('Globo terrestre pixelado girando')"
          class="w-[440px] h-[440px] object-contain translate-x-[16px] translate-y-[3px]
            max-[900px]:w-[min(300px,65vw)] max-[900px]:h-[min(300px,65vw)] max-[900px]:translate-x-0 max-[900px]:translate-y-0
          short-desktop:aspect-square short-desktop:h-auto short-desktop:w-[min(37vw,58svh,410px)] short-desktop:[translate:none]"
         />
    </div>

    <button
      type="button"
      class="absolute right-[22px] bottom-4 w-[192px] min-h-[44px] border-0 rounded-[10px]
        text-[#b9b9c5] bg-[#232641]
        font-sans text-[17px] tracking-[3px] cursor-pointer
        hover:bg-[#2d3154]
        max-[480px]:right-[14px] max-[480px]:bottom-3 max-[480px]:w-[150px] max-[600px]:static max-[600px]:mx-4 max-[600px]:mb-2 max-[600px]:min-h-11"
      @click="creditsOpen = true"
    >
      {{ t('Créditos') }}
    </button>
    <div class="absolute bottom-3 left-4 max-w-[calc(100%-224px)] [&_.report-link]:min-h-11 [&_.report-link]:rounded-[10px] [&_.report-link]:bg-[#232641] [&_.report-link]:text-[17px] [&_.report-link]:tracking-[3px] [&_.report-link]:text-[#b9b9c5] max-[600px]:static max-[600px]:max-w-none max-[600px]:px-4 max-[600px]:pt-2 max-[600px]:pb-3"><ReportProblem /></div>
    <GameSetup v-model:open="introOpen" />
    <GameCredits v-model:open="creditsOpen" />
  </main>
</template>
