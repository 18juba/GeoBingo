<script setup lang="ts">
const { t } = useI18n()
useSeoMeta({ title: () => 'GeoBingo · ' + t('Reportar problema') })
</script>
<template>
  <main class="relative isolate grid min-h-svh content-center bg-[#090b18] bg-[url(/images/game-starfield.webp)] bg-cover bg-center px-5 pt-[110px] pb-12 text-white before:absolute before:inset-0 before:-z-10 before:[background:url(/images/globo-tile.webp)_-12vw_bottom/30vw_auto_no-repeat] before:opacity-60 before:content-[''] max-[600px]:px-4 max-[600px]:pt-[94px] max-[600px]:pb-8 [&_:focus-visible]:outline-[3px] [&_:focus-visible]:outline-offset-2 [&_:focus-visible]:outline-[#a8dfea]">
    <NuxtLink class="absolute left-[5%] top-[6%] w-[clamp(160px,18vw,270px)] max-[600px]:top-[22px]" to="/" :aria-label="'GeoBingo · ' + t('Voltar ao menu')"><img src="/images/group-6.svg" alt="GeoBingo"></NuxtLink>
    <section class="mx-auto grid w-[min(960px,100%)] grid-cols-[25%_minmax(0,1fr)] items-center gap-[5%] rounded-xl border-2 border-[#626b96] bg-[#16172a] p-[clamp(20px,3vw,44px)] max-[600px]:relative max-[600px]:block" aria-labelledby="report-heading">
      <img class="h-auto w-full [image-rendering:pixelated] max-[600px]:absolute max-[600px]:right-[15px] max-[600px]:top-[15px] max-[600px]:w-[52px]" src="/images/report-globe.webp" width="140" height="142" alt="">
      <div><h1 id="report-heading" class="text-[clamp(38px,4.5vw,62px)] leading-none max-[600px]:pr-12 max-[600px]:text-[37px]">{{ t('Reportar problema') }}</h1><ReportForm class="max-[600px]:gap-2.5" /></div>
    </section>
  </main>
</template>
