<script setup lang="ts">
const { t } = useI18n()
usePageSeo({
  title: () => `${t('Reportar problema')} — GeoBingo`,
  description: () => t('Envie um relato de erro ou sugestão para a equipe do GeoBingo.'),
  path: '/reportar',
  noindex: true,
})
</script>
<template>
  <WorldPage settings>
    <section class="mx-auto max-w-[900px]">
      <WorldBackLink chevron />
      <UiPanel as="section" variant="strong" padding="none" class="grid grid-cols-[minmax(0,22%)_minmax(0,1fr)] items-center gap-[5%] p-[clamp(20px,3vw,40px)] max-[600px]:relative max-[600px]:block" aria-labelledby="report-heading">
        <img class="h-auto w-full [image-rendering:pixelated] max-[600px]:absolute max-[600px]:top-4 max-[600px]:right-4 max-[600px]:w-[52px]" src="/images/report-globe.webp" width="140" height="142" alt="">
        <div>
          <h1 id="report-heading" class="mb-4 text-[clamp(38px,4.5vw,56px)] leading-none font-normal max-[600px]:pr-14 max-[600px]:text-[36px]">{{ t('Reportar problema') }}</h1>
          <ReportForm />
        </div>
      </UiPanel>
    </section>
  </WorldPage>
</template>
