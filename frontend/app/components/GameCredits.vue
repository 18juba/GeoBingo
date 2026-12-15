<script setup lang="ts">
const open = defineModel<boolean>('open', { required: true })
const { t } = useI18n()

const programmers = [
  { name: 'Stephany Oliveira', responsibilities: 'Desenvolvimento do frontend, design de UI/UX e seleção sonora.', portfolio: 'https://www.stephanyportfolio.work/' },
  { name: 'Jorge Lucas', responsibilities: 'Desenvolvimento do backend, monitoramento e tratamento de dados.', portfolio: 'https://jorge-lucas.vercel.app/' },
]
</script>

<template>
  <GameDialog v-model:open="open" :title="t('Créditos')"
    :description="t('Equipe do GeoBingo e recursos usados no jogo.')">
    <div class="modal-navigation">
      <ModalDismiss :label="t('Fechar créditos')" close @dismiss="open = false" />
    </div>
    <div class="px-[clamp(18px,5vw,42px)] pb-[clamp(20px,5vh,36px)] [@media(max-height:600px)]:pb-4">
      <h2 class="text-[clamp(38px,6vw,56px)] leading-[1.05]">{{ t('Créditos') }}</h2>
      <section class="mt-5 [@media(max-height:600px)]:mt-3" aria-labelledby="credits-programming">
        <h3 class="text-[29px] leading-[1.2] text-[#7fc2cd]" id="credits-programming">{{ t('Equipe do GeoBingo') }}</h3>
        <ul class="mt-2.5 grid gap-2">
          <li class="flex flex-wrap items-center justify-between gap-x-4 gap-y-1.5 rounded-md border border-[#444862] bg-[#242639] px-3.5 py-2" v-for="person in programmers" :key="person.name">
            <div class="min-w-0 flex-[1_1_220px]">
              <strong class="text-[26px] font-normal [overflow-wrap:anywhere]">{{ person.name }}</strong>
              <p class="text-[22px] leading-[1.25] text-[#bcbcca]">{{ t(person.responsibilities) }}</p>
            </div>
            <a class="inline-flex min-h-11 items-center text-[22px] text-[#a6e7f3] underline underline-offset-[3px] focus-visible:rounded-[2px] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[#a6e7f3]" :href="person.portfolio" target="_blank" rel="noopener noreferrer"
              :aria-label="t('Portfólio de {name}', { name: person.name })">{{ t('Portfólio') }}</a>
          </li>
        </ul>
      </section>
      <section class="mt-5 [@media(max-height:600px)]:mt-3" aria-labelledby="credits-assets">
        <h3 class="text-[29px] leading-[1.2] text-[#7fc2cd]" id="credits-assets">{{ t('Recursos visuais') }}</h3>
        <ul class="mt-2.5 grid gap-2">
          <li class="flex flex-wrap items-center justify-between gap-x-4 gap-y-1.5 rounded-md border border-[#444862] bg-[#242639] px-3.5 py-2">
            <div><strong class="text-[26px] font-normal [overflow-wrap:anywhere]">Pixel Planet Generator</strong><p class="text-[22px] leading-[1.25] text-[#bcbcca]">Deep-Fold · itch.io</p></div>
            <a class="inline-flex min-h-11 items-center text-[22px] text-[#a6e7f3] underline underline-offset-[3px] focus-visible:rounded-[2px] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[#a6e7f3]" href="https://deep-fold.itch.io/pixel-planet-generator" target="_blank" rel="noopener noreferrer"
              :aria-label="t('Ver Pixel Planet Generator no itch.io')">{{ t('Ver no itch.io') }}</a>
          </li>
        </ul>
      </section>
    </div>
    <AccessibilityTools />
  </GameDialog>
</template>
