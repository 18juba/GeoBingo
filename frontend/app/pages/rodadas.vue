<script setup lang="ts">
import { themeLabels, visibleGameThemes } from '#shared/game-themes'
import type { GameTheme } from '#shared/game-themes'
import { normalizeCountry } from '~/utils/countries'

const { t, formatDay } = useI18n()
useSeoMeta({ title: () => 'GeoBingo · ' + t('Cartelas anteriores') })
const api = useGameApi()
const theme = ref<GameTheme>('geography')
const query = ref('')
const dates = ref<string[]>([])
const selectedDate = ref('')
const loading = ref(true)
const error = ref(false)
let request: AbortController | undefined
const boards = computed(() => dates.value.filter(date =>
  normalizeCountry([date, formatDay(date), t(themeLabels[theme.value])].join(' ')).includes(normalizeCountry(query.value.trim()))))
const visibleDate = computed(() => boards.value.includes(selectedDate.value) ? selectedDate.value : boards.value[0])
async function loadDates() {
  request?.abort()
  const controller = new AbortController()
  request = controller
  loading.value = true
  error.value = false
  dates.value = []
  selectedDate.value = ''
  try {
    const result = await api.dates(theme.value, controller.signal)
    if (!controller.signal.aborted) dates.value = result.dates
  } catch { if (!controller.signal.aborted) error.value = true }
  finally { if (!controller.signal.aborted) loading.value = false }
}
watch(theme, loadDates)
onMounted(loadDates)
onBeforeUnmount(() => request?.abort())
</script>

<template>
  <WorldPage>
    <WorldBackLink chevron />
    <WorldSplit>
      <template #menu>
        <h1 class="mb-5 text-[60px] leading-[1.05] max-[900px]:text-[48px] max-[480px]:text-[42px] short-desktop:mb-3 short-desktop:text-[clamp(40px,8svh,58px)]">{{ t('Pesquisar cartelas') }}</h1>
        <ThemeButtons v-model="theme" />
        <label class="mt-[34px] flex items-center gap-4 rounded-[7px] bg-[#212337] px-[18px] py-3 text-[#7fc2cd] short-desktop:mt-4"><UIcon name="i-lucide-search" aria-hidden="true"/><input v-model="query" class="min-w-0 w-full bg-transparent text-[29px] [line-height:normal] text-white placeholder:text-[#bcbcca]" :placeholder="t(visibleGameThemes.length > 1 ? 'Tema ou data' : 'Data')" :aria-label="t('Pesquisar cartelas')"></label>
        <WorldNotice v-if="loading" role="status">{{ t('Carregando cartelas…') }}</WorldNotice>
        <div v-else-if="error"><WorldNotice role="alert">{{ t('Não foi possível carregar as datas. Tente novamente.') }}</WorldNotice><GameAction variant="secondary" type="button" @click="loadDates">{{ t('Tentar novamente') }}</GameAction></div>
        <ul v-else class="archive-list mt-6 max-h-[260px] overflow-auto short-desktop:mt-2.5 short-desktop:max-h-[clamp(115px,29svh,232px)]">
          <li v-for="date in boards" :key="date"><button type="button" class="flex min-h-[60px] w-full cursor-pointer items-center gap-4 rounded-md px-4 py-2 text-left aria-pressed:bg-[linear-gradient(90deg,#10111d,#24253b)] short-desktop:min-h-12" :aria-pressed="visibleDate===date" @click="selectedDate = date"><span class="max-w-[130px] text-[22px] text-[#7fc2cd]">{{ formatDay(date) }}</span><strong class="text-[30px] font-normal">{{ t(themeLabels[theme]) }}</strong><span aria-hidden="true" class="ml-auto">{{ visibleDate===date?'▸':'' }}</span></button></li>
        </ul>
        <WorldNotice v-if="!loading && !error && !boards.length" role="status">{{ t('Nenhuma cartela encontrada.') }}</WorldNotice>
        <WorldNotice>{{ t('Cartelas disponíveis no servidor') }}</WorldNotice>
      </template>
      <section class="archive-card min-w-0 rounded-[2px] border-[3px] border-[#494c64] bg-[linear-gradient(115deg,#23253d,#191a2c)] pt-7 px-[34px] pb-6 shadow-[8px_9px_0_#080911] max-[900px]:p-6 max-[480px]:px-3 max-[480px]:py-[18px]"
        :aria-label="visibleDate ? t('Cartela selecionada') : undefined"
        :class="!visibleDate && 'flex min-h-[420px] flex-col items-center justify-center gap-5 text-center text-[#bcbcca] short-desktop:min-h-[clamp(220px,48svh,380px)]'">
        <template v-if="visibleDate">
          <header class="relative mb-[26px] pr-[85px]"><p class="text-[22px] tracking-[1px] text-[#7fc2cd] max-[480px]:text-[18px]">{{ t('Cartela') }} · {{ formatDay(visibleDate, true) }}</p><h2 class="text-[54px] leading-[1.1] max-[480px]:text-[40px]">{{ t(themeLabels[theme]) }}</h2><PixelGlobe alt="" width="100" height="100" class="absolute right-0 top-0 size-[82px] max-[480px]:size-16" /></header>
          <GameAction variant="secondary" class="mt-5" :to="{path:'/game',query:{date:visibleDate,theme,session:'new'}}">{{ t('Jogar esta cartela') }}</GameAction>
        </template>
        <template v-else>
          <PixelGlobe alt="" width="140" height="140" />
          <p>{{ t(loading ? 'Carregando cartelas…' : 'Escolha uma cartela para jogar.') }}</p>
        </template>
      </section>
    </WorldSplit>
  </WorldPage>
</template>
