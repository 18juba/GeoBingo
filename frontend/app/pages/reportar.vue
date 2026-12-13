<script setup lang="ts">
const { t } = useI18n()
useSeoMeta({ title: () => 'GeoBingo · ' + t('Reportar problema') })
</script>
<template>
  <main class="report-page">
    <NuxtLink class="report-logo" to="/" :aria-label="'GeoBingo · ' + t('Voltar ao menu')"><img src="/images/group-6.svg" alt="GeoBingo"></NuxtLink>
    <section class="report-card" aria-labelledby="report-heading">
      <img class="report-art" src="/images/report-globe.webp" width="140" height="142" alt="">
      <div><h1 id="report-heading">{{ t('Reportar problema') }}</h1><ReportForm /></div>
    </section>
  </main>
</template>
<style scoped>
.report-page {position:relative;min-height:100svh;display:grid;align-content:center;padding:110px 20px 48px;color:white;background:#090b18 url('/images/game-starfield.webp') center/cover;font-family:'Jersey 15',sans-serif;isolation:isolate}
.report-page::before {content:'';position:absolute;inset:0;z-index:-1;background:url('/images/globo-tile.webp') -12vw bottom/30vw auto no-repeat;opacity:.6}
.report-logo {position:absolute;left:5%;top:6%;width:clamp(160px,18vw,270px)}
.report-card {width:min(960px,100%);margin:auto;display:grid;grid-template-columns:25% minmax(0,1fr);align-items:center;gap:5%;padding:clamp(20px,3vw,44px);border:2px solid #626b96;border-radius:12px;background:#16172a}
.report-art {width:100%;height:auto;image-rendering:pixelated}
h1 {font-size:clamp(38px,4.5vw,62px);line-height:1}
p {font-size:clamp(21px,2.3vw,27px);line-height:1.2;margin-bottom:8px}
:focus-visible {outline:3px solid #a8dfea;outline-offset:2px}
@media(max-width:600px){.report-page{padding:94px 16px 32px}.report-logo{top:22px}.report-card{display:block;position:relative}.report-art{width:52px;position:absolute;right:15px;top:15px}h1{padding-right:48px;font-size:37px}form{gap:10px}}
</style>
