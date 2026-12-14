<script setup lang="ts">
import { gsap } from 'gsap'
const { t } = useI18n()
defineProps<{
  variante: 'vitoria' | 'derrota'
  titulo: string
  texto: string
  imagem: string
  alt: string
  primario: string
  secundario: string
}>()
const aberto = defineModel<boolean>('open', { required: true })
const { restoreFocus } = useDialogFocus(aberto)
const emit = defineEmits<{ primario: []; secundario: [] }>()
const content = ref<HTMLElement>()
let animation: gsap.core.Tween | undefined
function animate() {
  if (!content.value || window.matchMedia('(prefers-reduced-motion: reduce)').matches) return
  animation?.kill()
  animation = gsap.fromTo(content.value.querySelectorAll('[data-result]'), { opacity: 0, y: 12, scale: .96 }, {
    opacity: 1, y: 0, scale: 1, duration: .4, stagger: .075, ease: 'back.out(1.3)', clearProps: 'all',
  })
}
onBeforeUnmount(() => animation?.kill())
</script>
<template>
  <UModal v-model:open="aberto" :content="{ onCloseAutoFocus: restoreFocus }" :title="titulo" :description="texto" :dismissible="false" :close="false"
    :ui="{ content: 'result-shell', overlay: 'result-overlay' }" @after:enter="animate">
    <template #content>
      <div class="modal-navigation">
        <ModalDismiss :label="secundario" @dismiss="emit('secundario')" />
        <ModalDismiss :label="t('Revisar cartela')" close @dismiss="aberto=false" />
      </div>
      <section ref="content" class="result-content" :class="variante">
        <picture v-if="imagem === '/images/globo.gif'">
          <source srcset="/images/report-globe.webp" media="(prefers-reduced-motion: reduce)">
          <img data-result class="result-globe" :src="imagem" :alt="alt">
        </picture>
        <img v-else data-result class="result-globe" :src="imagem" :alt="alt">
        <h2 data-result>{{ titulo }}</h2>
        <p data-result class="result-message">{{ texto }}</p>
        <div data-result class="result-actions"><button type="button" class="result-primary" @click="emit('primario')">{{ primario }}</button></div>
        <AccessibilityTools />
      </section>
    </template>
  </UModal>
</template>
<style>
.result-shell {width:calc(100vw - 32px);max-width:560px;max-height:calc(100dvh - 32px);overflow:auto;background:#16172a;border:2px solid #505674;border-radius:12px;color:#fff}
.result-overlay {background:rgb(7 8 19 / .77)}
.result-content {position:relative;isolation:isolate;overflow:hidden;min-height:284px;padding:28px 36px 36px;font-family:'Jersey 15',sans-serif}
.result-content h2 {position:relative;font-size:84px;line-height:1;font-weight:400;margin-bottom:16px;max-width:330px}
.result-globe {position:absolute;z-index:-1;right:-24px;top:0;width:238px;height:238px;object-fit:contain;image-rendering:pixelated}
.result-message {position:relative;font-size:24px;line-height:1.2;margin:0 0 34px;color:#dde0ea;overflow-wrap:anywhere;max-width:290px}
.result-actions {display:flex;flex-wrap:wrap;gap:12px}
.result-actions button {font:26px/1.1 'Jersey 15',sans-serif;min-height:46px;padding:10px 24px;border-radius:6px;cursor:pointer}
.result-primary {background:#59953b;color:#090f0b}
.result-secondary {background:#282a43;color:#fff}
.result-actions button:focus-visible {outline:3px solid #a6e7f3;outline-offset:3px}
.result-actions button:hover {filter:brightness(1.12)}
.derrota h2 {font-size:52px}
@media(max-width:480px) {.result-content {padding:24px;min-height:284px}.result-content h2 {font-size:64px;max-width:200px}.derrota h2 {font-size:36px;max-width:190px}.result-globe {width:100px;height:100px;right:-6px;top:14px}.result-message {max-width:none;font-size:23px}.result-actions {position:relative;gap:10px}.result-actions button {font-size:24px;padding:10px 16px}}

.result-shell:has(.derrota) {max-width:584px;border-color:#636c95}
.derrota {padding:clamp(20px,3vw,34px);min-height:0}
.derrota h2 {font-size:clamp(42px,5vw,64px);margin-bottom:20px}
.derrota .result-globe {width:37%;height:auto;right:-2%;top:0}
.derrota .result-message {max-width:62%;margin-bottom:32px}
.derrota .result-actions {display:grid;grid-template-columns:1fr}
.derrota .result-actions button {padding:12px 8px}
@media(max-width:480px){.derrota .result-actions button,.derrota .result-message {font-size:21px}}
</style>
