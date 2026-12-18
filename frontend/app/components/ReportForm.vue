<script setup lang="ts">
const { t } = useI18n()
const id = useId()
const title = ref('')
const details = ref('')
const message = ref('')
const statusKind = ref<'idle' | 'error' | 'success'>('idle')
const titleError = ref(false)
const detailsError = ref(false)
const sending = ref(false)
const titleInput = ref<{ focus: () => void }>()
const detailsInput = ref<{ focus: () => void }>()

async function send() {
  if (sending.value) return
  titleError.value = !title.value.trim()
  detailsError.value = !details.value.trim()
  if (titleError.value || detailsError.value) {
    statusKind.value = 'error'
    message.value = 'Preencha o título e a descrição.'
    if (titleError.value) titleInput.value?.focus()
    else detailsInput.value?.focus()
    return
  }
  sending.value = true
  statusKind.value = 'idle'
  message.value = ''
  try {
    await $fetch('/api/reports', {
      method: 'POST',
      body: { title: title.value.trim(), description: details.value.trim() },
      retry: 0,
      timeout: 10000,
      redirect: 'error',
      onResponse({ response }) { if (response.status !== 201) throw new Error('Unconfirmed report') },
    })
    title.value = ''
    details.value = ''
    statusKind.value = 'success'
    message.value = 'Relato enviado.'
  } catch {
    statusKind.value = 'error'
    message.value = 'Não foi possível enviar. Tente novamente.'
  } finally {
    sending.value = false
  }
}
function onTextareaKeydown(event: KeyboardEvent) {
  if ((event.ctrlKey || event.metaKey) && event.key === 'Enter') {
    event.preventDefault()
    void send()
  }
}
</script>
<template>
  <form class="report-form grid gap-4 text-[22px] leading-[1.2]" novalidate :aria-busy="sending" @submit.prevent="send">
    <div class="grid gap-1.5">
      <div class="flex items-baseline justify-between gap-2">
        <label :for="id + '-title'" class="text-[var(--color-accent-soft)]">{{ t('Título do problema') }}</label>
        <span class="font-[var(--font-body)] text-[12px] text-[var(--color-ink-subtle)] tabular-nums">{{ title.length }}/100</span>
      </div>
      <UiInput
        :id="id + '-title'"
        ref="titleInput"
        v-model="title"
        font="body"
        required
        maxlength="100"
        :readonly="sending"
        :invalid="titleError"
        :aria-describedby="titleError ? id + '-status' : undefined"
        @input="titleError = false"
      />
    </div>

    <div class="grid gap-1.5">
      <div class="flex items-baseline justify-between gap-2">
        <label :for="id + '-details'" class="text-[var(--color-accent-soft)]">{{ t('Descreva o problema') }}</label>
        <span class="font-[var(--font-body)] text-[12px] text-[var(--color-ink-subtle)] tabular-nums">{{ details.length }}/1500</span>
      </div>
      <UiTextarea
        :id="id + '-details'"
        ref="detailsInput"
        v-model="details"
        required
        maxlength="1500"
        :rows="4"
        :readonly="sending"
        :invalid="detailsError"
        :aria-describedby="detailsError ? id + '-status' : undefined"
        @input="detailsError = false"
        @keydown="onTextareaKeydown"
      />
    </div>

    <div class="flex flex-wrap items-center gap-3 pt-1">
      <GameAction variant="dialog-primary" type="submit" class="gap-2" :aria-keyshortcuts="'Control+Enter Meta+Enter'" :disabled="sending">
        {{ t(sending ? 'Enviando…' : 'Enviar') }}
        <UiKbd aria-hidden="true" tone="accent">Ctrl+↵</UiKbd>
      </GameAction>
      <UiNotice
        v-if="message"
        :id="id + '-status'"
        :tone="statusKind === 'error' ? 'danger' : 'success'"
      >
        {{ t(message) }}
      </UiNotice>
    </div>
  </form>
</template>
