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
const titleInput = ref<HTMLInputElement>()
const detailsInput = ref<HTMLTextAreaElement>()

const fieldClass = (invalid: boolean) => [
  'min-w-0 w-full rounded-md border-2 bg-[var(--color-surface-input)] px-3.5 py-2 font-[var(--font-body)] text-[16px] leading-[1.4] text-white placeholder:text-[#8f96ad] focus:outline-none focus-visible:outline-[3px] focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)]',
  invalid ? 'border-[var(--color-danger-border)]' : 'border-[#6f799e] focus:border-[var(--color-accent)]',
]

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
</script>
<template>
  <form class="report-form grid gap-4 text-[22px] leading-[1.2]" novalidate :aria-busy="sending" @submit.prevent="send">
    <div class="grid gap-1.5">
      <div class="flex items-baseline justify-between gap-2">
        <label :for="id + '-title'" class="text-[var(--color-accent-soft)]">{{ t('Título do problema') }}</label>
        <span class="font-[var(--font-body)] text-[12px] text-[var(--color-ink-subtle)] tabular-nums">{{ title.length }}/100</span>
      </div>
      <input
        :id="id + '-title'"
        ref="titleInput"
        v-model="title"
        required
        maxlength="100"
        :readonly="sending"
        :aria-invalid="titleError || undefined"
        :aria-describedby="titleError ? id + '-status' : undefined"
        :class="fieldClass(titleError)"
        @input="titleError = false"
      >
    </div>

    <div class="grid gap-1.5">
      <div class="flex items-baseline justify-between gap-2">
        <label :for="id + '-details'" class="text-[var(--color-accent-soft)]">{{ t('Descreva o problema') }}</label>
        <span class="font-[var(--font-body)] text-[12px] text-[var(--color-ink-subtle)] tabular-nums">{{ details.length }}/1500</span>
      </div>
      <textarea
        :id="id + '-details'"
        ref="detailsInput"
        v-model="details"
        required
        maxlength="1500"
        rows="4"
        :readonly="sending"
        :aria-invalid="detailsError || undefined"
        :aria-describedby="detailsError ? id + '-status' : undefined"
        :class="[fieldClass(detailsError), 'resize-y']"
        @input="detailsError = false"
      />
    </div>

    <div class="flex flex-wrap items-center gap-3 pt-1">
      <GameAction variant="dialog-primary" type="submit" :disabled="sending">{{ t(sending ? 'Enviando…' : 'Enviar') }}</GameAction>
      <p
        v-if="message"
        :id="id + '-status'"
        :role="statusKind === 'error' ? 'alert' : 'status'"
        class="font-[var(--font-body)] text-[15px]"
        :class="statusKind === 'error' ? 'text-[var(--color-danger-ink)]' : 'text-[var(--color-success-ink)]'"
      >
        {{ t(message) }}
      </p>
    </div>
  </form>
</template>
