<script setup lang="ts">
const { t } = useI18n()
useSeoMeta({ title: 'Geobingo' })
const introOpen = ref(false)
const nextPlayer = useState<string | null>('next-player', () => null)

async function startGame(name: string) {
  nextPlayer.value = name
  await navigateTo('/game')
}
</script>

<template>
  <main
    class="relative min-h-dvh overflow-hidden bg-[radial-gradient(ellipse_at_83%_40%,rgba(35,39,73,.48)_0%,rgba(16,18,32,.12)_38%,transparent_62%),linear-gradient(112deg,#080a12_0%,#10121e_48%,#17192c_100%)]"
  >
    <h1 class="sr-only">GeoBingo</h1>
    <div
      class="flex items-center justify-between gap-[95px] w-[min(1180px,calc(100%_-_80px))] min-h-dvh mx-auto pb-[13px]
        max-[900px]:flex-col max-[900px]:justify-center max-[900px]:gap-[35px] max-[900px]:pb-[44px] max-[900px]:w-[min(620px,calc(100%_-_40px))]
        max-[480px]:w-[calc(100%_-_28px)] max-[480px]:gap-[22px]"
    >
      <section
<<<<<<< HEAD
        :aria-label="t('Menu principal')"
        class="flex flex-col items-start w-[470px] -translate-y-[9px]
=======
        aria-label="Menu principal"
        class="flex flex-col items-center justify-center w-[470px] -translate-y-[9px]
>>>>>>> 8fc581c4ee68cdc4f75de0de370b5c5520226504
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
            max-[900px]:w-[min(410px,100%)] max-[900px]:mt-[42px]"
        >
          <MenuButton @click="introOpen = true">{{ t('Jogar') }}</MenuButton>
          <MenuButton to="/rodadas">{{ t('Pesquisar cartelas') }}</MenuButton>
          <MenuButton to="/ranking">{{ t('Ranking') }}</MenuButton>
          <MenuButton to="/configuracoes">{{ t('Configurações') }}</MenuButton>
        </nav>
      </section>

      <img
        src="/images/globo.gif"
        :alt="t('Globo terrestre pixelado girando')"
        class="w-[440px] h-[440px] object-contain [image-rendering:pixelated] translate-x-[16px] translate-y-[3px]
          max-[900px]:w-[min(300px,65vw)] max-[900px]:h-[min(300px,65vw)] max-[900px]:translate-x-0 max-[900px]:translate-y-0"
      >
    </div>

    <button
      type="button"
      class="home-credits absolute right-[22px] bottom-4 w-[192px] h-[37px] border-0 rounded-[10px]
        text-[#b9b9c5] bg-[#232641]
        font-sans text-[17px] tracking-[3px] cursor-pointer
        hover:bg-[#2d3154]
        max-[480px]:right-[14px] max-[480px]:bottom-3 max-[480px]:w-[150px]"
    >
      {{ t('Créditos') }}
    </button>
    <div class="home-report"><ReportProblem /></div>
    <OfflineNotice />
    <GameIntro v-model:open="introOpen" @start="startGame" />
  </main>
</template>

<style scoped>
.home-report {position:absolute;left:16px;bottom:12px;max-width:calc(100% - 224px)}
.home-report :deep(.report-link) {min-height:44px;background:#232641;color:#b9b9c5;border-radius:10px;font-size:17px;letter-spacing:3px}
@media(max-width:600px) {.home-report {position:static;max-width:none;padding:8px 16px 12px}.home-credits {position:static;margin:0 16px 8px;min-height:44px}}
@media(max-width:900px),(max-height:660px){main>div:first-of-type{padding-bottom:84px}}
</style>
