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
    <div class="px-[clamp(18px,5vw,40px)] pt-5 pb-[clamp(20px,5vh,34px)] [@media(max-height:600px)]:pb-4">
      <h2 class="text-[clamp(36px,5.5vw,48px)] leading-[1.05] font-normal">{{ t('Créditos') }}</h2>
      <section class="mt-5 [@media(max-height:600px)]:mt-3" aria-labelledby="credits-programming">
        <h3 class="text-[24px] leading-[1.2] font-normal text-[var(--color-accent)]" id="credits-programming">{{ t('Equipe do GeoBingo') }}</h3>
        <ul class="mt-2.5 grid gap-2">
          <li class="flex flex-wrap items-center justify-between gap-x-4 gap-y-1.5 rounded-lg border border-[var(--color-border-subtle)] bg-[var(--color-surface-card)] px-4 py-2.5" v-for="person in programmers" :key="person.name">
            <div class="min-w-0 flex-[1_1_220px]">
              <strong class="text-[25px] font-normal [overflow-wrap:anywhere]">{{ person.name }}</strong>
              <p class="font-[var(--font-body)] text-[14px] leading-[1.4] text-[var(--color-ink-muted)]">{{ t(person.responsibilities) }}</p>
            </div>
            <a class="inline-flex min-h-11 items-center text-[20px] text-[var(--color-accent-soft)] underline underline-offset-[3px] focus-visible:rounded-[2px] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)]" :href="person.portfolio" target="_blank" rel="noopener noreferrer"
              :aria-label="t('Portfólio de {name}', { name: person.name })">{{ t('Portfólio') }}</a>
          </li>
        </ul>
      </section>
      <section class="mt-5 [@media(max-height:600px)]:mt-3" aria-labelledby="credits-assets">
        <h3 class="text-[24px] leading-[1.2] font-normal text-[var(--color-accent)]" id="credits-assets">{{ t('Recursos visuais') }}</h3>
        <ul class="mt-2.5 grid gap-2">
          <li class="flex flex-wrap items-center justify-between gap-x-4 gap-y-1.5 rounded-lg border border-[var(--color-border-subtle)] bg-[var(--color-surface-card)] px-4 py-2.5">
            <div>
              <strong class="text-[25px] font-normal [overflow-wrap:anywhere]">Pixel Planet Generator</strong>
              <p class="font-[var(--font-body)] text-[14px] leading-[1.4] text-[var(--color-ink-muted)]">Deep-Fold · itch.io</p>
            </div>
            <a class="inline-flex min-h-11 items-center text-[20px] text-[var(--color-accent-soft)] underline underline-offset-[3px] focus-visible:rounded-[2px] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)]" href="https://deep-fold.itch.io/pixel-planet-generator" target="_blank" rel="noopener noreferrer"
              :aria-label="t('Ver Pixel Planet Generator no itch.io')">{{ t('Ver no itch.io') }}</a>
          </li>
        </ul>
      </section>
    </div>
    <AccessibilityTools />
  </GameDialog>
</template>
