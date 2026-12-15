<script setup lang="ts">
const { t } = useI18n()
const open = defineModel<boolean>('open', { required: true })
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
  <GameDialog v-model:open="open" :dismissible="cancellable"
    :title="t(step === 'rules' ? 'Como jogar' : 'Como você se chama?')"
    :description="t(step === 'rules' ? 'Combine as pistas para preencher a cartela.' : session ? 'Este nome identifica a sua partida.' : 'Este nome aparece no ranking do dia.')"
    flow @after:leave="afterLeave">
    <div class="modal-navigation"><ModalDismiss :label="t('Voltar ao menu')" :to="cancellable ? undefined : '/'" @dismiss="cancellable && (open = false)" /></div>
    <div class="intro-scroll min-h-0 overflow-auto overscroll-contain">
      <Transition name="intro-step" mode="out-in" @after-enter="focusName">
        <section v-if="step === 'rules'" key="rules" aria-labelledby="rules-title"
          class="grid gap-4 px-11 pt-8 pb-5 max-[600px]:px-[22px] max-[600px]:pt-5 short-dialog:gap-3 short-dialog:pt-5 short-dialog:pb-4 max-[440px]:short-dialog:gap-2.5">
          <h2 id="rules-title" class="text-[clamp(32px,4.1vw,57px)] leading-[1.05] font-normal short-dialog:text-[clamp(32px,6svh,48px)]">
            {{ t('Como jogar') }}
          </h2>
          <p class="text-[28px] leading-[1.2] text-[#bcbcca] max-[600px]:text-[23px] short-dialog:text-[clamp(22px,3.6svh,26px)] max-[440px]:short-dialog:text-[20px]">
            {{ t(football ? 'Escolha um clube que tenha vencido os dois adversários indicados.' : 'Escolha uma casa da cartela. Procure um país que combine com as pistas da linha e da coluna.') }}
          </p>
          <div class="grid grid-cols-2 items-center gap-4 rounded-lg bg-[#202237] px-4 py-3 leading-[1.15] max-[600px]:gap-3 max-[600px]:px-3">
            <div class="flex flex-col gap-2 text-[24px] text-[#a9dce5] max-[600px]:text-[20px]">
              <span>{{ t('Pista da linha') }}</span>
              <span>{{ t('Pista da coluna') }}</span>
            </div>
            <div class="border-l border-[#45485f] pl-4 text-white max-[600px]:pl-3">
              <strong class="text-[34px] font-normal max-[600px]:text-[26px] short-dialog:text-[clamp(24px,4.5svh,30px)] max-[440px]:short-dialog:text-[24px]">
                {{ t('Cruze as duas pistas') }}
              </strong>
            </div>
          </div>
          <div class="grid gap-2.5 text-[24px] leading-[1.2] text-[#bcbcca] max-[600px]:text-[21px] short-dialog:text-[clamp(20px,3.5svh,24px)] max-[440px]:short-dialog:text-[19px]">
            <p>{{ t(football ? 'Use cada clube uma vez. Complete as nove casas no menor tempo.' : 'Use cada país uma vez. Complete as nove casas no menor tempo. O pavão pode ajudar com dicas!') }}</p>
            <p>{{ t('As respostas só serão avaliadas após enviar a cartela. Você pode alterá-las antes do envio.') }}</p>
          </div>
        </section>
        <section v-else key="name" class="p-11 max-[600px]:px-[22px] max-[600px]:py-[26px] short-dialog:py-[clamp(16px,3.6svh,34px)] [&_:focus-visible]:outline-[3px] [&_:focus-visible]:outline-offset-[3px] [&_:focus-visible]:outline-[#a6e7f3] !pb-0" aria-labelledby="name-title">
          <h2 id="name-title" class="mb-5 short-dialog:mb-3 text-[clamp(32px,4.1vw,57px)] leading-[1.05] font-normal short-dialog:text-[clamp(32px,6svh,48px)]">{{ t('Como você se chama?') }}</h2>
          <p class="mb-5 text-[32px] leading-[1.15] text-[#bcbcca] max-[600px]:text-[25px] short-dialog:mb-4 short-dialog:text-[clamp(23px,4.2svh,30px)]">{{ t(session ? 'Este nome identifica a sua partida.' : 'Este nome aparece no ranking do dia.') }}</p>
          <form id="intro-name-form" @submit.prevent="begin">
            <label for="player-name" class="mb-2 block text-[30px] text-[#7fc2cd] max-[600px]:text-[25px] short-dialog:text-[26px]">{{ t('Nome ou apelido') }}</label>
            <input class="block min-h-[61px] w-full rounded-md border-2 border-[#7fc2cd] bg-[#202236] px-[18px] py-2 text-[39px] leading-[1.1] text-[#fafafc] placeholder:text-[30px] placeholder:text-[#9599af] max-[600px]:min-h-[54px] max-[600px]:text-[30px] short-dialog:min-h-[50px] short-dialog:text-[30px]" id="player-name" ref="field" v-model="name" maxlength="32" autocomplete="nickname" :placeholder="t('Seu nome ou apelido')" required>
            <p class="mb-7 mt-5 text-[28px] leading-[1.2] text-[#bcbcca] max-[600px]:text-[23px] short-dialog:mb-4 short-dialog:mt-3 short-dialog:text-[clamp(21px,3.7svh,26px)]">{{ t('O tempo começa ao entrar na cartela.') }}</p>
          </form>
        </section>
      </Transition>
    </div>
    <div class="flex flex-wrap items-center gap-[18px] px-11 pt-4 pb-7 max-[600px]:gap-2 max-[600px]:px-[22px] max-[600px]:pb-5 short-dialog:gap-x-3 short-dialog:gap-y-2 short-dialog:pt-3 short-dialog:pb-5">
      <GameAction v-if="step === 'rules'" type="button" variant="dialog-primary" @click="step = 'name'">{{ t('Entendi, vamos jogar') }}</GameAction>
      <GameAction v-else type="submit" form="intro-name-form" variant="dialog-primary" :disabled="!name.trim() || starting">{{ t('Começar partida') }}</GameAction>
    </div>
    <AccessibilityTools />
  </GameDialog>
</template>
