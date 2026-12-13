<script setup lang="ts">
const { t } = useI18n()
const open = defineModel<boolean>('open', { required: true })
const { restoreFocus } = useDialogFocus(open)
withDefaults(defineProps<{ cancellable?: boolean }>(), { cancellable: true })
const emit = defineEmits<{ start: [name: string] }>()
const step = ref<'rules' | 'name'>('rules')
const name = ref('')
const starting = ref(false)
const field = ref<HTMLInputElement>()
watch(open, value => {
  if (value) { step.value = 'rules'; starting.value = false }
})
function focusName() { if (step.value === 'name') field.value?.focus() }
function begin() {
  if (!name.value.trim() || starting.value) return
  starting.value = true
  open.value = false
}
function afterLeave() { if (starting.value) emit('start', name.value.trim()) }
</script>
<template>
  <UModal v-model:open="open" :content="{ onCloseAutoFocus: restoreFocus }" :dismissible="cancellable" :close="false"
    :title="t(step === 'rules' ? 'Como jogar' : 'Como você se chama?')"
    :description="t(step === 'rules' ? 'Combine as pistas para preencher a cartela.' : 'Este nome aparece no ranking do dia.')"
    :ui="{ content: 'intro-shell', overlay: 'intro-overlay' }" @after:leave="afterLeave">
    <template #content>
      <div class="modal-navigation"><ModalDismiss :label="t('Voltar ao menu')" :to="cancellable ? undefined : '/'" @dismiss="cancellable && (open = false)" /></div>
      <Transition name="intro-step" mode="out-in" @after-enter="focusName">
        <section v-if="step === 'rules'" key="rules" class="intro-content" aria-labelledby="rules-title">
          <h2 id="rules-title">{{ t('Como jogar') }}</h2>
          <p class="intro-description">{{ t('Escolha uma casa da cartela. Procure um país que combine com as pistas da linha e da coluna.') }}</p>
          <div class="intro-example"><div><span>{{ t('Pista da linha') }}</span><span>{{ t('Pista da coluna') }}</span></div><div><strong>{{ t('Cruze as duas pistas') }}</strong></div></div>
          <p class="intro-note">{{ t('Use cada país uma vez. Complete as nove casas no menor tempo. O pavão pode ajudar com dicas!') }}</p>
          <p class="intro-note">{{ t('As respostas só serão avaliadas após enviar a cartela. Você pode alterá-las antes do envio.') }}</p>
          <div class="intro-actions"><button type="button" class="intro-primary" @click="step = 'name'">{{ t('Entendi, vamos jogar') }}</button></div>
        </section>
        <section v-else key="name" class="intro-content" aria-labelledby="name-title">
          <h2 id="name-title">{{ t('Como você se chama?') }}</h2>
          <p class="intro-description">{{ t('Este nome aparece no ranking do dia.') }}</p>
          <form @submit.prevent="begin">
            <label for="player-name">{{ t('Nome ou apelido') }}</label>
            <input id="player-name" ref="field" v-model="name" maxlength="32" autocomplete="nickname" :placeholder="t('Seu nome ou apelido')" required>
            <p class="intro-note">{{ t('O tempo começa ao entrar na cartela.') }}</p>
            <div class="intro-actions"><button type="submit" class="intro-primary" :disabled="!name.trim() || starting">{{ t('Começar partida') }}</button></div>
          </form>
        </section>
      </Transition>
      <AccessibilityTools />
    </template>
  </UModal>
</template>
<style>
.intro-shell {width:calc(100vw - 32px);max-width:624px;max-height:calc(100dvh - 32px);overflow:auto;background:linear-gradient(115deg,#202236,#16172a);border:2px solid #575b78;border-radius:11px;color:#f7f7fb;box-shadow:0 24px 90px #0006}
.intro-overlay {background:rgb(7 8 19 / .77);backdrop-filter:none}
.intro-content {padding:44px;font-family:'Jersey 15',sans-serif}
.intro-content h2 {font-size:clamp(32px,4.1vw,57px);line-height:1.05;font-weight:400;margin:0 0 20px}
.intro-description {font-size:32px;color:#bcbcca;line-height:1.15;margin-bottom:56px}
.intro-content label {display:block;color:#7fc2cd;font-size:30px;margin-bottom:12px}
.intro-content input {display:block;box-sizing:border-box;width:100%;min-height:61px;background:#202236;border:2px solid #7fc2cd;border-radius:6px;padding:8px 18px;font:39px/1.1 'Jersey 15',sans-serif;color:#fafafc}
.intro-content input::placeholder {font-size:30px;color:#9599af}
.intro-note {font-size:28px;color:#bcbcca;line-height:1.2;margin:20px 0 28px}
.intro-actions {display:flex;align-items:center;gap:18px;flex-wrap:wrap}
.intro-primary,.intro-secondary {min-height:52px;display:inline-flex;align-items:center;justify-content:center;padding:8px 18px;border-radius:6px;cursor:pointer;font:30px/1.1 'Jersey 15',sans-serif;text-decoration:none}
.intro-primary {background:#78ab59;color:#10190f}
.intro-secondary {color:#bcbcca;background:transparent}
.intro-primary:disabled {opacity:.45;cursor:default}
.intro-content :focus-visible {outline:3px solid #a6e7f3;outline-offset:3px}
.intro-primary:not(:disabled):hover {background:#91bf72}
.intro-secondary:hover {background:#ffffff0b;color:#fff}
.intro-example {display:grid;grid-template-columns:1fr 1fr;gap:22px;padding:22px;background:#202237;border-radius:8px;font-size:28px}
.intro-example div {display:flex;flex-direction:column;gap:10px;color:#a9dce5}
.intro-example div+div {border-left:1px solid #45485f;padding-left:22px;color:#fff}
.intro-example small {font-size:22px;color:#bcbcca}
.intro-example strong {font-size:42px;font-weight:400}
@media(prefers-reduced-motion:no-preference) {.intro-step-enter-active,.intro-step-leave-active {transition:opacity .16s ease,transform .16s ease}.intro-step-enter-from {opacity:0;transform:translateY(8px)}.intro-step-leave-to {opacity:0;transform:translateY(-8px)}.intro-primary,.intro-secondary {transition:background .15s,transform .15s}.intro-primary:not(:disabled):active {transform:scale(.97)}}
@media(max-width:600px) {.intro-content {padding:26px 22px}.intro-description {font-size:25px;margin-bottom:30px}.intro-note {font-size:23px}.intro-content label {font-size:25px}.intro-content input {font-size:30px;min-height:54px}.intro-primary,.intro-secondary {font-size:25px}.intro-actions {gap:8px}.intro-example {font-size:24px;gap:12px;padding:16px}}
</style>
