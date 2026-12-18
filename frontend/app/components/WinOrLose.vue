<script setup lang="ts">
import { gsap } from 'gsap'
import { moveFocusByArrow } from '~/utils/keyboard'
const { t } = useI18n()
const props = defineProps<{
  titulo: string
  texto: string
  imagem: string
  alt: string
  primario: string
  secundario: string
  rankingTo?: string
  curiosidade?: string
  shareText?: string
  passportNote?: string
}>()
const aberto = defineModel<boolean>('open', { required: true })
const emit = defineEmits<{ primario: []; secundario: [] }>()
const content = ref<HTMLElement>()
const actionsEl = ref<HTMLElement>()
const primaryBtn = ref<{ focus: () => void }>()
const copied = ref(false)
let copyTimer: ReturnType<typeof setTimeout> | undefined
let animation: gsap.core.Tween | undefined
function animate() {
  primaryBtn.value?.focus()
  if (!content.value || window.matchMedia('(prefers-reduced-motion: reduce)').matches) return
  animation?.kill()
  animation = gsap.fromTo(content.value.querySelectorAll('[data-result]'), { opacity: 0, y: 10, scale: 0.96 }, {
    opacity: 1, y: 0, scale: 1, duration: 0.36, stagger: 0.065, ease: 'back.out(1.3)', clearProps: 'all',
  })
}
async function share() {
  if (!props.shareText) return
  try {
    await navigator.clipboard.writeText(props.shareText)
    copied.value = true
    clearTimeout(copyTimer)
    copyTimer = setTimeout(() => { copied.value = false }, 2400)
  } catch {
    if (navigator.share) {
      void navigator.share({ text: props.shareText }).catch(() => {})
    }
  }
}
watch(aberto, open => {
  if (!open) copied.value = false
})
onBeforeUnmount(() => {
  animation?.kill()
  clearTimeout(copyTimer)
})
</script>
<template>
  <GameDialog v-model:open="aberto" :title="titulo" :description="texto" :dismiss-on-outside="false" flow @after:enter="animate">
    <div class="modal-navigation">
      <ModalDismiss :label="secundario" @dismiss="emit('secundario')" />
      <ModalDismiss :label="t('Revisar cartela')" close @dismiss="aberto = false" />
    </div>
    <section ref="content" class="dialog-scroll grid min-h-0 grid-cols-[minmax(0,1fr)_auto] items-center gap-6 overflow-auto px-9 py-7 max-[480px]:grid-cols-1 max-[480px]:justify-items-center max-[480px]:gap-4 max-[480px]:px-5 max-[480px]:py-6 max-[480px]:text-center">
      <div class="grid min-w-0 gap-4">
        <h2 data-result class="text-[clamp(52px,8vw,78px)] leading-[0.95] font-normal">{{ titulo }}</h2>
        <p data-result class="text-[24px] leading-[1.2] text-[var(--color-ink-soft)] [overflow-wrap:anywhere] max-[480px]:text-[22px]">{{ texto }}</p>
        <p v-if="passportNote" data-result class="font-[var(--font-body)] text-[14px] text-[var(--color-accent-soft)]">
          {{ passportNote }}
        </p>
        <UiCallout v-if="curiosidade" data-result tone="success" :label="t('Você sabia?')">
          {{ curiosidade }}
        </UiCallout>
        <div ref="actionsEl" data-result class="mt-2 flex flex-wrap gap-2.5 max-[480px]:justify-center" @keydown="moveFocusByArrow($event, actionsEl, { orientation: 'horizontal' })">
          <GameAction ref="primaryBtn" variant="dialog-primary" class="gap-2" @click="emit('primario')">
            {{ primario }}
            <UiKbd aria-hidden="true" tone="accent">↵</UiKbd>
          </GameAction>
          <GameAction v-if="shareText" variant="secondary" type="button" @click="share">
            <UIcon :name="copied ? 'i-pixelarticons-check' : 'i-pixelarticons-share'" class="mr-1.5 size-4" aria-hidden="true" />
            {{ t(copied ? 'Resultado copiado!' : 'Compartilhar') }}
          </GameAction>
          <GameAction v-if="rankingTo" variant="secondary" :to="rankingTo">{{ t('Ver ranking') }}</GameAction>
        </div>
        <p aria-hidden="true" class="flex items-center gap-2 font-[var(--font-body)] text-[12px] text-[var(--color-ink-subtle)] max-[600px]:hidden max-[480px]:justify-center">
          <span class="inline-flex items-center gap-1"><UiKbd>← →</UiKbd> {{ t('alternar') }}</span>
          <span>·</span>
          <span class="inline-flex items-center gap-1"><UiKbd>Esc</UiKbd> {{ t('fechar') }}</span>
        </p>
      </div>
      <PixelGlobe v-if="imagem === '/images/globo.gif'" data-result class="size-[168px] shrink-0 object-contain max-[480px]:order-first max-[480px]:size-[112px]" :alt="alt" />
      <img v-else data-result class="size-[168px] shrink-0 object-contain [image-rendering:pixelated] max-[480px]:order-first max-[480px]:size-[112px]" :src="imagem" :alt="alt">
    </section>
    <AccessibilityTools />
  </GameDialog>
</template>
