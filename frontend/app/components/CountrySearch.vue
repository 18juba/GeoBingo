<script setup lang="ts">
const { t } = useI18n()
import { normalizeCountry } from '~/utils/countries'
import type { GameOption } from '#shared/game-themes'
const props = defineProps<{ countries: GameOption[]; usedCodes: string[]; football?: boolean }>()
const title = computed(() => t(props.football ? 'Pesquisar clube' : 'Pesquisar país'))
const description = computed(() => t(props.football ? 'Escolha um clube para preencher esta casa.' : 'Escolha um país para preencher esta casa.'))
const placeholder = computed(() => t(props.football ? 'Buscar clube' : 'Buscar país'))
const open = defineModel<boolean>('open', { required: true })
const { restoreFocus } = useDialogFocus(open)
const emit = defineEmits<{ select: [code: string] }>()
const query = ref('')
const chosen = ref('')
const input = ref<HTMLInputElement>()
const list = ref<HTMLElement>()
const scrollTop = ref(0)
const rowHeight = ref(66)
const failedImages = ref<Record<string, boolean>>({})
const rawImage = (country: GameOption) =>
  country.imageUrl || (country.flag ? '/images/board/' + country.code + '.png' : '')
const imageFor = (country: GameOption) => {
  const src = rawImage(country)
  return src && !failedImages.value[src] ? src : ''
}
function markImageFailed(country: GameOption) {
  const src = rawImage(country)
  if (src) failedImages.value[src] = true
}
const indexed = computed(() => props.countries.map(country => ({ country, keys: [country.name,...country.aliases].map(normalizeCountry) })))
const used = computed(() => new Set(props.usedCodes))
const results = computed(() => {
  const key = normalizeCountry(query.value)
  return indexed.value.filter(item => item.keys.some(name => name.includes(key))).map(item => item.country)
})
const selected = computed(() => results.value.find(p => p.code === chosen.value && !used.value.has(p.code)))
const windowStart = computed(() => Math.max(0, Math.floor(scrollTop.value / rowHeight.value) - 2))
const visibleResults = computed(() => results.value.slice(windowStart.value, windowStart.value + 10))
function onScroll() {
  if (!list.value) return
  scrollTop.value = list.value.scrollTop
  const option = list.value.querySelector<HTMLElement>('.country-option')
  if (option) rowHeight.value = option.offsetHeight + 6
}
watch(query, () => {
  scrollTop.value = 0
  if (list.value) list.value.scrollTop = 0
})
watch([open, results], () => {
  if (!open.value) return
  if (!selected.value) chosen.value = results.value.find(p => !used.value.has(p.code))?.code || ''
})
watch(open, value => {
  if (value) {
    query.value = ''
    scrollTop.value = 0
    if (list.value) list.value.scrollTop = 0
    if (import.meta.client) rowHeight.value = window.innerWidth <= 600 ? 70 : 66
    chosen.value = results.value.find(p => !used.value.has(p.code))?.code || ''
  }
})
async function focusInput() { await nextTick(); input.value?.focus(); onScroll() }
async function move(direction: number) {
  const available = results.value.filter(p => !used.value.has(p.code))
  if (!available.length) return
  const index = available.findIndex(p => p.code === chosen.value)
  const nextIndex = index === -1
    ? (direction < 0 ? available.length - 1 : 0)
    : (index + direction + available.length) % available.length
  chosen.value = available[nextIndex]!.code
  const resultIndex = results.value.findIndex(p => p.code === chosen.value)
  if (list.value) {
    const top = resultIndex * rowHeight.value
    if (top < list.value.scrollTop || top + rowHeight.value > list.value.scrollTop + list.value.clientHeight) {
      list.value.scrollTop = top
      scrollTop.value = top
    }
  }
  await nextTick()
  list.value?.querySelector('[aria-selected="true"]')?.scrollIntoView({ block: 'nearest' })
}
function confirm() {
  if (!selected.value) return
  emit('select', selected.value.code)
}
</script>
<template>
  <UModal v-model:open="open" :content="{ onCloseAutoFocus: restoreFocus }" :title="title" :description="description" :close="false"
    :ui="{ content: 'country-dialog', overlay: 'country-overlay' }" @after:enter="focusInput">
    <template #content>
      <div class="modal-navigation"><ModalDismiss :label="t('Cancelar')" close @dismiss="open = false" /></div>
      <section class="country-content">
        <h2>{{ title }}</h2>
        <p class="country-description">{{ description }}</p>
        <form @submit.prevent="confirm">
          <div class="country-field">
            <UIcon name="i-lucide-search" aria-hidden="true" class="country-search-icon" />
            <input ref="input" v-model="query" :aria-label="placeholder" autocomplete="off" :placeholder="placeholder"
              role="combobox" aria-autocomplete="list" aria-controls="country-options" aria-expanded="true"
              :aria-activedescendant="visibleResults.some(p => p.code === chosen) ? 'country-option-'+chosen : undefined"
              @keydown.down.prevent="move(1)" @keydown.up.prevent="move(-1)">
          </div>
          <h3 id="country-results">{{ t('Resultados') }}</h3>
          <ul id="country-options" ref="list" class="country-results" role="listbox" aria-labelledby="country-results" @scroll.passive="onScroll">
            <li v-if="windowStart" role="presentation" :style="{ height: windowStart * rowHeight + 'px' }" />
            <li v-for="(country,index) in visibleResults" :id="'country-option-'+country.code" :key="country.code"
              :aria-setsize="results.length" :aria-posinset="windowStart + index + 1"
              role="option" :aria-selected="selected?.code === country.code" :aria-disabled="used.has(country.code)"
              class="country-option" :class="{ chosen:selected?.code === country.code, used:used.has(country.code) }"
              @mousedown.prevent @click="!used.has(country.code) && (chosen = country.code)">
              <img v-if="imageFor(country)" :src="imageFor(country)" alt="" width="45" height="30" loading="lazy" @error="markImageFailed(country)">
              <span v-else-if="!football" class="country-code">{{ country.code.toUpperCase() }}</span>
              <span class="country-name" :title="country.name">{{ country.name }}<small v-if="used.has(country.code)">{{ t('Já usado') }}</small></span>
              <span class="country-region">{{ country.continent }}</span>
            </li>
            <li v-if="results.length > windowStart + visibleResults.length" role="presentation" :style="{ height: (results.length - windowStart - visibleResults.length) * rowHeight + 'px' }" />
            <li v-if="!results.length" class="country-empty" role="presentation">{{ t(football ? 'Nenhum clube encontrado.' : 'Nenhum país encontrado.') }}</li>
          </ul>
          <div class="country-footer">
            <button type="submit" class="country-confirm" :disabled="!selected">{{ selected?t('Selecionar {country}',{country:selected.name}):t(football ? 'Selecionar clube' : 'Selecionar país') }}</button>
          </div>
        </form>
        <AccessibilityTools />
      </section>
    </template>
  </UModal>
</template>
<style>
.country-dialog {width:calc(100vw - 32px);max-width:600px;max-height:calc(100dvh - 32px);overflow:auto;background:#16172a;color:#fff;border:2px solid #505674;border-radius:12px}
.country-overlay {background:rgb(6 7 18 / .79)}
.country-content {padding:20px 36px 16px;font-family:'Jersey 15',sans-serif}
.country-content h2 {font-size:54px;line-height:1;font-weight:400;margin:0}
.country-description {font:17px/24px Arial,sans-serif;color:#c8cad8;margin:0 0 12px}
.country-field {display:flex;align-items:center;gap:18px;padding:0 18px;height:54px;border:2px solid #4fa4b8;border-radius:7px;background:#20263b}
.country-search-icon {flex-shrink:0;color:#60697f;width:20px;height:20px}
.country-field input {width:100%;min-width:0;outline:none;color:#fff;font:32px/1.1 'Jersey 15',sans-serif;background:transparent}
.country-field:focus-within {border-color:#8ed9e4}
.country-content h3 {font-size:24px;line-height:1;font-weight:400;color:#c3e6eb;margin:13px 0 10px}
.country-results {height:126px;overflow-y:auto;overscroll-behavior:contain;scrollbar-width:thin;scrollbar-color:#505674 transparent}
.country-option {display:flex;align-items:center;gap:20px;height:60px;margin-bottom:6px;padding:10px 16px;border-left:4px solid transparent;border-radius:6px;background:#262a40;cursor:pointer}
.country-option.chosen {border-left-color:#4fa4b8;background:#23414c}
.country-option.used {opacity:.5;cursor:default}
.country-option img {object-fit:contain;flex-shrink:0}
.country-code {width:45px;flex-shrink:0;background:#343a53;color:#bbdce3;text-align:center;padding:6px;border-radius:5px;font-size:22px}
.country-name {font-size:32px;line-height:1.1;min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.country-name small {display:block;font-size:19px;color:#c8cad8}
.country-region {margin-left:auto;font:15px/1.2 Arial,sans-serif;text-align:right;color:#c8cad8}
.country-footer {display:flex;align-items:center;justify-content:flex-end;gap:12px;border-top:1px solid #373b53;margin-top:21px;padding-top:21px}
.country-footer button {min-height:46px;padding:10px 24px;border-radius:6px;font:26px/1.1 'Jersey 15',sans-serif;cursor:pointer}
.country-confirm {background:#59953b;color:#090f0b;overflow-wrap:anywhere}
.country-confirm:disabled {opacity:.45;cursor:default}
.country-footer button:focus-visible {outline:3px solid #a6e7f3;outline-offset:3px}
@media(hover:hover) {.country-footer button:not(:disabled):hover {filter:brightness(1.15)}.country-option:not(.used):hover {background:#2a3d4c}}
@media(max-width:600px) {.country-content {padding:20px}.country-content h2 {font-size:40px}.country-description {font-size:15px}.country-option {gap:10px;padding:10px;height:64px}.country-name {font-size:26px}.country-region {font-size:12px;max-width:74px}.country-option img {width:36px;height:24px}.country-code {width:36px}.country-footer button {font-size:23px;padding:10px 14px}.country-results {height:134px}}
@media(max-height:680px) {
  .country-content {padding-block:12px}
  .country-content h2 {font-size:clamp(34px,7svh,48px)}
  .country-field {height:46px}
  .country-footer {margin-top:12px;padding-top:12px}
}
</style>
