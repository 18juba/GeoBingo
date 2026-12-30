<script setup lang="ts">
const open = defineModel<boolean>('open', { required: true })
const { t } = useI18n()

const groups = computed(() => [
  {
    title: t('Na cartela'),
    items: [
      { keys: t('Setas / 1–9'), desc: t('Navegar entre as casas') },
      { keys: t('Enter / A–Z'), desc: t('Abrir busca de país') },
      { keys: 'N / Shift+N', desc: t('Próxima ou anterior casa vazia') },
      { keys: 'Delete', desc: t('Limpar casa selecionada') },
      { keys: 'H', desc: t('Pedir dica') },
      { keys: 'F', desc: t('Outra curiosidade') },
      { keys: 'Ctrl+Enter', desc: t('Enviar cartela') },
    ],
  },
  {
    title: t('Geral'),
    items: [
      { keys: '1–4', desc: t('Atalhos rápidos no menu principal') },
      { keys: t('Setas / Enter'), desc: t('Navegar e confirmar opções') },
      { keys: '/', desc: t('Focar busca') },
      { keys: '← → / [ ]', desc: t('Data anterior ou próxima no ranking') },
      { keys: 'Ctrl+Enter', desc: t('Enviar relato') },
      { keys: 'Esc', desc: t('Voltar ou fechar diálogo') },
      { keys: '?', desc: t('Abrir atalhos') },
    ],
  },
])
</script>

<template>
  <GameDialog
    v-model:open="open"
    size="lg"
    :title="t('Atalhos de teclado')"
    :description="t('Use o teclado para navegar e jogar mais rápido.')"
    flow
  >
    <section class="dialog-scroll grid min-h-0 gap-4 overflow-auto px-7 pt-5 pb-6 max-[480px]:px-4">
      <h2 class="text-[clamp(28px,3.6vw,38px)] leading-none font-normal">{{ t('Atalhos de teclado') }}</h2>
      <div class="grid grid-cols-2 gap-x-8 gap-y-5 max-[600px]:grid-cols-1">
        <div v-for="group in groups" :key="group.title" class="grid content-start gap-1.5">
          <h3 class="text-[20px] leading-none font-normal text-[var(--color-accent)]">{{ group.title }}</h3>
          <dl class="divide-y divide-[var(--color-border-subtle)]/70">
            <div
              v-for="item in group.items"
              :key="item.keys"
              class="flex items-center justify-between gap-3 py-2 first:pt-1.5 last:pb-0"
            >
              <dt class="text-[17px] leading-[1.15] text-[var(--color-ink-soft)]">{{ item.desc }}</dt>
              <dd class="shrink-0">
                <UiKbd size="xs" tone="accent" always-visible>{{ item.keys }}</UiKbd>
              </dd>
            </div>
          </dl>
        </div>
      </div>
    </section>
  </GameDialog>
</template>
