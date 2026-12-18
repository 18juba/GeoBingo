<script setup lang="ts">
const { t } = useI18n()
const { read: readName, write: writeName, maxLength } = usePlayerName()
const open = defineModel<boolean>('open', { required: true })
const props = withDefaults(defineProps<{ cancellable?: boolean; football?: boolean; session?: boolean }>(), { cancellable: true })
const emit = defineEmits<{ start: [name: string] }>()
const name = ref('')
const starting = ref(false)
const field = ref<{ focus: () => void; select: () => void }>()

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

function handleEscape(event: KeyboardEvent) {
  if (props.cancellable || starting.value) return
  event.preventDefault()
  void navigateTo('/')
}
</script>
<template>
  <GameDialog v-model:open="open" :dismissible="cancellable" :on-escape="handleEscape" size="sm"
    :title="t('Como você se chama?')"
    :description="t(session ? 'Este nome identifica a sua partida.' : 'Este nome aparece no ranking do dia.')"
    flow @after:enter="focusName" @after:leave="afterLeave">
    <div class="modal-navigation">
      <ModalDismiss :label="t('Voltar ao menu')" :to="cancellable ? undefined : '/'" @dismiss="cancellable && (open = false)" />
    </div>
    <form id="intro-name-form" class="dialog-scroll grid min-h-0 gap-5 overflow-auto px-9 pt-6 pb-6 max-[600px]:px-5 max-[600px]:pt-5 max-[600px]:pb-5 short-dialog:gap-3.5" @submit.prevent="begin">
      <div class="flex flex-wrap items-center gap-2 rounded-lg border border-[var(--color-border-subtle)] bg-[var(--color-surface-elevated)] px-3.5 py-2.5 text-[20px] leading-[1.15] text-[var(--color-accent-soft)]">
        <span>{{ t('Pista da linha') }}</span>
        <span aria-hidden="true" class="text-[var(--color-ink-subtle)]">+</span>
        <span>{{ t('Pista da coluna') }}</span>
        <span aria-hidden="true" class="text-[var(--color-ink-subtle)]">=</span>
        <span class="text-white">{{ t(football ? '1 clube único' : '1 país único') }}</span>
      </div>

      <div class="grid gap-1.5">
        <label for="player-name" class="text-[24px] text-[var(--color-accent)]">{{ t('Nome ou apelido') }}</label>
        <UiInput
          id="player-name"
          ref="field"
          v-model="name"
          variant="accent"
          size="lg"
          :maxlength="maxLength"
          autocomplete="nickname"
          required
          :placeholder="t('Seu nome ou apelido')"
        />
      </div>
    </form>
    <div class="flex flex-wrap items-center gap-3 border-t border-[var(--color-border-subtle)] px-9 py-4 max-[600px]:px-5">
      <GameAction type="submit" form="intro-name-form" variant="dialog-primary" class="gap-2" :disabled="!name.trim() || starting">
        {{ t('Começar partida') }}
        <UiKbd aria-hidden="true" tone="accent">↵</UiKbd>
      </GameAction>
    </div>
    <AccessibilityTools />
  </GameDialog>
</template>
