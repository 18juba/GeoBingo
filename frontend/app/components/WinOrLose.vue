<script setup lang="ts">
import { gsap } from 'gsap'
const { t } = useI18n()
defineProps<{
  titulo: string
  texto: string
  imagem: string
  alt: string
  primario: string
  secundario: string
  rankingTo?: string
  curiosidade?: string
}>()
const aberto = defineModel<boolean>('open', { required: true })
const emit = defineEmits<{ primario: []; secundario: [] }>()
const content = ref<HTMLElement>()
let animation: gsap.core.Tween | undefined
function animate() {
  if (!content.value || window.matchMedia('(prefers-reduced-motion: reduce)').matches) return
  animation?.kill()
  animation = gsap.fromTo(content.value.querySelectorAll('[data-result]'), { opacity: 0, y: 10, scale: 0.96 }, {
    opacity: 1, y: 0, scale: 1, duration: 0.36, stagger: 0.065, ease: 'back.out(1.3)', clearProps: 'all',
  })
}
onBeforeUnmount(() => animation?.kill())
</script>
<template>
  <GameDialog v-model:open="aberto" :title="titulo" :description="texto" :dismissible="false" flow @after:enter="animate">
    <div class="modal-navigation">
      <ModalDismiss :label="secundario" @dismiss="emit('secundario')" />
      <ModalDismiss :label="t('Revisar cartela')" close @dismiss="aberto = false" />
    </div>
    <section ref="content" class="dialog-scroll grid min-h-0 grid-cols-[minmax(0,1fr)_auto] items-center gap-6 overflow-auto px-9 py-7 max-[480px]:grid-cols-1 max-[480px]:justify-items-center max-[480px]:gap-4 max-[480px]:px-5 max-[480px]:py-6 max-[480px]:text-center">
      <div class="grid min-w-0 gap-4">
        <h2 data-result class="text-[clamp(52px,8vw,78px)] leading-[0.95] font-normal">{{ titulo }}</h2>
        <p data-result class="text-[24px] leading-[1.2] text-[#dde0ea] [overflow-wrap:anywhere] max-[480px]:text-[22px]">{{ texto }}</p>
        <p v-if="curiosidade" data-result class="rounded-lg border border-[var(--color-success-border)]/70 bg-[var(--color-success-bg)]/55 px-3.5 py-2.5 text-[18px] leading-[1.25] text-[#e8f5ec] [overflow-wrap:anywhere] max-[480px]:text-[16px]">
          <span class="mb-0.5 block font-[var(--font-body)] text-[11px] tracking-[0.06em] text-[var(--color-success-ink)] uppercase">{{ t('Você sabia?') }}</span>
          {{ curiosidade }}
        </p>
        <div data-result class="mt-2 flex flex-wrap gap-2.5 max-[480px]:justify-center">
          <GameAction variant="dialog-primary" @click="emit('primario')">{{ primario }}</GameAction>
          <GameAction v-if="rankingTo" variant="secondary" :to="rankingTo">{{ t('Ver ranking') }}</GameAction>
        </div>
      </div>
      <PixelGlobe v-if="imagem === '/images/globo.gif'" data-result class="size-[168px] shrink-0 object-contain max-[480px]:order-first max-[480px]:size-[112px]" :alt="alt" />
      <img v-else data-result class="size-[168px] shrink-0 object-contain [image-rendering:pixelated] max-[480px]:order-first max-[480px]:size-[112px]" :src="imagem" :alt="alt">
    </section>
    <AccessibilityTools />
  </GameDialog>
</template>
