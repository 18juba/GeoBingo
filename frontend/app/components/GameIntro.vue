<script setup lang="ts">
const { t } = useI18n()
const open = defineModel<boolean>('open', { required: true })
const { restoreFocus } = useDialogFocus(open)
withDefaults(defineProps<{ cancellable?: boolean; football?: boolean; session?: boolean }>(), { cancellable: true })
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
    :description="t(step === 'rules' ? 'Combine as pistas para preencher a cartela.' : session ? 'Este nome identifica a sua partida.' : 'Este nome aparece no ranking do dia.')"
    :ui="{ content: 'intro-shell intro-flow', overlay: 'intro-overlay' }" @after:leave="afterLeave">
    <template #content>
      <div class="modal-navigation"><ModalDismiss :label="t('Voltar ao menu')" :to="cancellable ? undefined : '/'" @dismiss="cancellable && (open = false)" /></div>
      <div class="intro-scroll">
        <Transition name="intro-step" mode="out-in" @after-enter="focusName">
          <section v-if="step === 'rules'" key="rules" class="intro-content" aria-labelledby="rules-title">
            <h2 id="rules-title">{{ t('Como jogar') }}</h2>
            <p class="intro-description">{{ t(football ? 'Escolha um clube que tenha vencido os dois adversários indicados.' : 'Escolha uma casa da cartela. Procure um país que combine com as pistas da linha e da coluna.') }}</p>
            <div class="intro-example"><div><span>{{ t('Pista da linha') }}</span><span>{{ t('Pista da coluna') }}</span></div><div><strong>{{ t('Cruze as duas pistas') }}</strong></div></div>
            <p class="intro-note">{{ t(football ? 'Use cada clube uma vez. Complete as nove casas no menor tempo.' : 'Use cada país uma vez. Complete as nove casas no menor tempo. O pavão pode ajudar com dicas!') }}</p>
            <p class="intro-note">{{ t('As respostas só serão avaliadas após enviar a cartela. Você pode alterá-las antes do envio.') }}</p>
          </section>
          <section v-else key="name" class="intro-content" aria-labelledby="name-title">
            <h2 id="name-title">{{ t('Como você se chama?') }}</h2>
            <p class="intro-description">{{ t(session ? 'Este nome identifica a sua partida.' : 'Este nome aparece no ranking do dia.') }}</p>
            <form id="intro-name-form" @submit.prevent="begin">
              <label for="player-name">{{ t('Nome ou apelido') }}</label>
              <input id="player-name" ref="field" v-model="name" maxlength="32" autocomplete="nickname" :placeholder="t('Seu nome ou apelido')" required>
              <p class="intro-note">{{ t('O tempo começa ao entrar na cartela.') }}</p>
            </form>
          </section>
        </Transition>
      </div>
      <div class="intro-actions intro-footer">
        <button v-if="step === 'rules'" type="button" class="intro-primary" @click="step = 'name'">{{ t('Entendi, vamos jogar') }}</button>
        <button v-else type="submit" form="intro-name-form" class="intro-primary" :disabled="!name.trim() || starting">{{ t('Começar partida') }}</button>
      </div>
      <AccessibilityTools />
    </template>
  </UModal>
</template>
