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
    size="sm"
    :title="t('Atalhos de teclado')"
    :description="t('Use o teclado para navegar e jogar mais rápido.')"
    flow
  >
    <div class="modal-navigation">
      <ModalDismiss :label="t('Fechar')" close @dismiss="open = false" />
    </div>
    <section class="dialog-scroll grid min-h-0 gap-5 overflow-auto px-7 pt-5 pb-6 max-[480px]:px-4">
      <h2 class="text-[clamp(30px,4vw,42px)] leading-[1.05] font-normal">{{ t('Atalhos de teclado') }}</h2>
      <div v-for="group in groups" :key="group.title" class="grid gap-2">
        <h3 class="text-[20px] leading-none font-normal text-[var(--color-accent)]">{{ group.title }}</h3>
        <dl class="grid gap-1.5">
          <div
            v-for="item in group.items"
            :key="item.keys"
            class="flex items-center justify-between gap-4 rounded-md border border-[var(--color-border-subtle)] bg-[var(--color-surface-elevated)] px-3 py-2"
          >
            <dt class="font-[var(--font-body)] text-[14px] text-[var(--color-ink-soft)]">{{ item.desc }}</dt>
            <dd class="shrink-0">
              <UiKbd size="sm" tone="accent" always-visible>{{ item.keys }}</UiKbd>
            </dd>
          </div>
        </dl>
      </div>
    </section>
  </GameDialog>
</template>
