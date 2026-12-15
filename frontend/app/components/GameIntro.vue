<script setup lang="ts">
const { t } = useI18n()
const { read: readName, write: writeName, maxLength } = usePlayerName()
const open = defineModel<boolean>('open', { required: true })
withDefaults(defineProps<{ cancellable?: boolean; football?: boolean; session?: boolean }>(), { cancellable: true })
const emit = defineEmits<{ start: [name: string] }>()
const name = ref('')
const starting = ref(false)
const field = ref<HTMLInputElement>()

watch(open, value => {
  if (value) {
    starting.value = false
    if (!name.value) name.value = readName()
  }
}, { immediate: true })

function focusName() {
  field.value?.focus()
  field.value?.select()
}

function begin() {
  const trimmed = name.value.trim()
  if (!trimmed || starting.value) return
  writeName(trimmed)
  starting.value = true
  open.value = false
}

function afterLeave() {
  if (starting.value) emit('start', name.value.trim())
}
</script>
<template>
  <GameDialog v-model:open="open" :dismissible="cancellable" size="sm"
    :title="t('Como você se chama?')"
    :description="t(session ? 'Este nome identifica a sua partida.' : 'Este nome aparece no ranking do dia.')"
    flow @after:enter="focusName" @after:leave="afterLeave">
    <div class="modal-navigation">
      <ModalDismiss :label="t('Voltar ao menu')" :to="cancellable ? undefined : '/'" @dismiss="cancellable && (open = false)" />
    </div>
    <form id="intro-name-form" class="dialog-scroll grid min-h-0 gap-5 overflow-auto px-9 pt-6 pb-5 max-[600px]:px-5 max-[600px]:pt-5 short-dialog:gap-3.5" @submit.prevent="begin">
      <h2 id="name-title" class="text-[clamp(34px,4.2vw,48px)] leading-[1.05] font-normal">{{ t('Entrar na partida') }}</h2>

      <div class="flex flex-wrap items-center gap-2 rounded-lg border border-[var(--color-border-subtle)] bg-[var(--color-surface-elevated)] px-3.5 py-2.5 text-[20px] leading-[1.15] text-[var(--color-accent-soft)]">
        <span>{{ t('Pista da linha') }}</span>
        <span aria-hidden="true" class="text-[var(--color-ink-subtle)]">+</span>
        <span>{{ t('Pista da coluna') }}</span>
        <span aria-hidden="true" class="text-[var(--color-ink-subtle)]">=</span>
        <span class="text-white">{{ t(football ? '1 clube único' : '1 país único') }}</span>
      </div>

      <div class="grid gap-1.5">
        <label for="player-name" class="text-[24px] text-[var(--color-accent)]">{{ t('Nome ou apelido') }}</label>
        <input
          id="player-name"
          ref="field"
          v-model="name"
          :maxlength="maxLength"
          autocomplete="nickname"
          required
          :placeholder="t('Seu nome ou apelido')"
          class="block min-h-[54px] w-full rounded-md border-2 border-[var(--color-accent)] bg-[var(--color-surface-input)] px-4 py-2 text-[28px] leading-[1.1] text-white placeholder:text-[#9599af] focus:border-[var(--color-focus)] focus:outline-none focus-visible:outline-[3px] focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)]"
        >
        <p class="font-[var(--font-body)] text-[14px] text-[var(--color-ink-subtle)]">
          {{ t(session ? 'O relógio inicia ao começar.' : 'Exibido no ranking · O relógio inicia ao começar.') }}
        </p>
      </div>
    </form>
    <div class="flex flex-wrap items-center gap-3 border-t border-[var(--color-border-subtle)] px-9 py-4 max-[600px]:px-5">
      <GameAction type="submit" form="intro-name-form" variant="dialog-primary" :disabled="!name.trim() || starting">
        {{ t('Começar partida') }}
      </GameAction>
    </div>
    <AccessibilityTools />
  </GameDialog>
</template>
