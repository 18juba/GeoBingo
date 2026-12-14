<script setup lang="ts">
const open = defineModel<boolean>('open', { required: true })
const { t } = useI18n()
const { restoreFocus } = useDialogFocus(open)

const programmers = [
  { name: 'Stephany Oliveira', responsibilities: 'Desenvolvimento do frontend, design de UI/UX e seleção sonora.', portfolio: 'https://www.stephanyportfolio.work/' },
  { name: 'Jorge Lucas', responsibilities: 'Desenvolvimento do backend, monitoramento e tratamento de dados.', portfolio: 'https://jorge-lucas.vercel.app/' },
]
</script>

<template>
  <UModal v-model:open="open" :content="{ onCloseAutoFocus: restoreFocus }" :title="t('Créditos')"
    :description="t('Equipe do GeoBingo e recursos usados no jogo.')"
    :close="false" :ui="{ content: 'intro-shell', overlay: 'intro-overlay' }">
    <template #content>
      <div class="modal-navigation">
        <ModalDismiss :label="t('Fechar créditos')" close @dismiss="open = false" />
      </div>
      <div class="credits-content">
        <h2>{{ t('Créditos') }}</h2>
        <section aria-labelledby="credits-programming">
          <h3 id="credits-programming">{{ t('Equipe do GeoBingo') }}</h3>
          <ul>
            <li v-for="person in programmers" :key="person.name">
              <div class="credit-person">
                <strong>{{ person.name }}</strong>
                <p>{{ t(person.responsibilities) }}</p>
              </div>
              <a :href="person.portfolio" target="_blank" rel="noopener noreferrer"
                :aria-label="t('Portfólio de {name}', { name: person.name })">{{ t('Portfólio') }}</a>
            </li>
          </ul>
        </section>
        <section aria-labelledby="credits-assets">
          <h3 id="credits-assets">{{ t('Recursos visuais') }}</h3>
          <ul>
            <li>
              <div><strong>Pixel Planet Generator</strong><p>Deep-Fold · itch.io</p></div>
              <a href="https://deep-fold.itch.io/pixel-planet-generator" target="_blank" rel="noopener noreferrer"
                :aria-label="t('Ver Pixel Planet Generator no itch.io')">{{ t('Ver no itch.io') }}</a>
            </li>
          </ul>
        </section>
      </div>
      <AccessibilityTools />
    </template>
  </UModal>
</template>

<style scoped>
.credits-content {padding:0 clamp(18px,5vw,42px) clamp(20px,5vh,36px);font-family:'Jersey 15',sans-serif}
h2 {font-size:clamp(38px,6vw,56px);line-height:1.05}
section {margin-top:20px}
h3 {color:#7fc2cd;font-size:29px;line-height:1.2}
p {color:#bcbcca;font-size:22px;line-height:1.25}
ul {display:grid;gap:8px;margin-top:10px}
li {display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:6px 16px;padding:8px 14px;border:1px solid #444862;border-radius:6px;background:#242639}
strong {font-size:26px;font-weight:400;overflow-wrap:anywhere}
.credit-person {flex:1 1 220px;min-width:0}
a {display:inline-flex;align-items:center;min-height:44px;color:#a6e7f3;font-size:22px;text-decoration:underline;text-underline-offset:3px}
a:focus-visible {outline:2px solid #a6e7f3;outline-offset:3px;border-radius:2px}
@media (max-height:600px) {section {margin-top:12px} .credits-content {padding-bottom:16px}}
</style>
