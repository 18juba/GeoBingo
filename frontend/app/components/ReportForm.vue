<script setup lang="ts">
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
  <form class="report-form" novalidate :aria-busy="sending" @submit.prevent="send">
    <p>{{ t('Conte brevemente o que aconteceu.') }}</p>
    <label>{{ t('Título do problema') }}<input v-model="title" required maxlength="100" :readonly="sending" :placeholder="t('Título do problema')"></label>
    <label>{{ t('Descreva o problema') }}<textarea v-model="details" required maxlength="1500" :readonly="sending" rows="3" :placeholder="t('Descreva o problema…')" /></label>
    <button type="submit" :disabled="sending">{{ t(sending ? 'Enviando…' : 'Enviar') }}</button>
    <p v-if="message" role="status">{{ t(message) }}</p>
  </form>
</template>
<style>
.report-form {display:grid;gap:12px;font:24px/1.2 'Jersey 15',sans-serif}
.report-form label {display:grid;gap:6px;color:#c8e7ed}
.report-form input,.report-form textarea {min-width:0;width:100%;border:2px solid #939ec9;border-radius:6px;background:#202138;color:white;padding:8px 13px;font:22px/1.25 'Jersey 15',sans-serif}
.report-form textarea {resize:vertical}
.report-form input::placeholder,.report-form textarea::placeholder {color:#bfc3da}
.report-form button {justify-self:center;border-radius:6px;background:#66a537;color:#090f0b;font:30px/1.1 'Jersey 15',sans-serif;padding:5px 40px;min-height:46px;cursor:pointer}
.report-form button:disabled {opacity:.5;cursor:default}
.report-form :focus-visible {outline:3px solid #a8dfea;outline-offset:2px}
</style>
