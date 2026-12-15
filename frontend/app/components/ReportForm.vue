<script setup lang="ts">
const fieldStyle = 'min-w-0 w-full rounded-md border-2 border-[#939ec9] bg-[#202138] px-[13px] py-2 text-[22px] leading-[1.25] text-white placeholder:text-[#bfc3da]'

const { t } = useI18n()
const title = ref('')
const details = ref('')
const message = ref('')
const sending = ref(false)
async function send() {
  if (sending.value) return
  if (!title.value.trim() || !details.value.trim()) { message.value = 'Preencha o título e a descrição.'; return }
  sending.value = true
  message.value = ''
  try {
    await $fetch('/api/reports', { method: 'POST', body: { title: title.value.trim(), description: details.value.trim() }, retry: 0, timeout: 10000, redirect: 'error',
      onResponse({ response }) { if (response.status !== 201) throw new Error('Unconfirmed report') },
    })
    title.value = details.value = ''
    message.value = 'Relato enviado.'
  } catch { message.value = 'Não foi possível enviar. Tente novamente.' }
  finally { sending.value = false }
}
</script>
<template>
  <form class="report-form grid gap-3 text-[24px] leading-[1.2] [&_:focus-visible]:outline-[3px] [&_:focus-visible]:outline-offset-2 [&_:focus-visible]:outline-[#a8dfea]" novalidate :aria-busy="sending" @submit.prevent="send">
    <p>{{ t('Conte brevemente o que aconteceu.') }}</p>
    <label class="grid gap-1.5 text-[#c8e7ed]">{{ t('Título do problema') }}<input :class="fieldStyle" v-model="title" required maxlength="100" :readonly="sending" :placeholder="t('Título do problema')"></label>
    <label class="grid gap-1.5 text-[#c8e7ed]">{{ t('Descreva o problema') }}<textarea :class="fieldStyle" class="resize-y" v-model="details" required maxlength="1500" :readonly="sending" rows="3" :placeholder="t('Descreva o problema…')" /></label>
    <button class="min-h-[46px] cursor-pointer justify-self-center rounded-md bg-[#66a537] px-10 py-[5px] text-[30px] leading-[1.1] text-[#090f0b] disabled:cursor-default disabled:opacity-50" type="submit" :disabled="sending">{{ t(sending ? 'Enviando…' : 'Enviar') }}</button>
    <p v-if="message" role="status">{{ t(message) }}</p>
  </form>
</template>
