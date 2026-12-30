<script setup lang="ts">
import { GUIDE_PATHS, SITE_URL, buildHomeJsonLd } from '#shared/seo'
import { difficultyLabelKey } from '~/utils/game-rules'
import { focusableItems, moveFocusByArrow, shouldIgnoreGlobalKey } from '~/utils/keyboard'

const { t, locale } = useI18n()
const runtimeConfig = useRuntimeConfig()
const baseUrl = String(runtimeConfig.public?.siteUrl || SITE_URL)
const guidePath = computed(() => GUIDE_PATHS[locale.value])
usePageSeo({
  title: () => `GeoBingo · ${t('Jogo Diário de Geografia e Países 3×3')}`,
  description: () => t('Jogue GeoBingo grátis no navegador: complete a grade 3×3 cruzando pistas de 258 países, bandeiras em pixel art, treino, duelo 1v1, passaporte e ranking diário.'),
  path: '/',
  ogImageAlt: () => t('GeoBingo — Jogo diário de geografia em grade 3×3 com bandeiras em pixel art'),
  jsonLd: () => buildHomeJsonLd(locale.value, baseUrl),
})
const { dailyDifficulty, countdown, currentStreak, todayScore } = useDailyBoardStatus()
const introOpen = ref(false)
const creditsOpen = ref(false)
const shortcutsOpen = useState('shortcuts-open', () => false)
const navEl = ref<HTMLElement>()
const utilityEl = ref<HTMLElement>()
const footerEl = ref<HTMLElement>()
const playStatus = computed(() => {
  if (todayScore.value !== null) {
    return countdown.value ? `${todayScore.value}/9 · ${t('Próxima em {time}', { time: countdown.value })}` : `${todayScore.value}/9`
  }
  const difficulty = difficultyLabelKey(dailyDifficulty.value)
  return difficulty ? `${t('Cartela do dia')} · ${t(difficulty)}` : ''
})

const rowItemSelector = 'button:not(:disabled):not([tabindex="-1"]), a[href]'

function focusFirstIn(container: HTMLElement | undefined) {
  focusableItems(container, rowItemSelector)[0]?.focus()
}

function focusLastIn(container: HTMLElement | undefined) {
  const items = focusableItems(container, rowItemSelector)
  items[items.length - 1]?.focus()
}

function onNavKeydown(event: KeyboardEvent) {
  const items = focusableItems(navEl.value, 'button, a')
  if (!items.length) return
  const index = items.indexOf(document.activeElement as HTMLElement)
  if (index === -1) return
  if (event.key === 'ArrowDown') {
    event.preventDefault()
    if (index === items.length - 1) focusFirstIn(utilityEl.value)
    else items[index + 1]?.focus()
  } else if (event.key === 'ArrowUp') {
    event.preventDefault()
    if (index === 0) focusLastIn(footerEl.value)
    else items[index - 1]?.focus()
  } else if (event.key === 'Home') {
    event.preventDefault()
    items[0]?.focus()
  } else if (event.key === 'End') {
    event.preventDefault()
    items[items.length - 1]?.focus()
  }
}

function onUtilityKeydown(event: KeyboardEvent) {
  if (event.key === 'ArrowUp') {
    event.preventDefault()
    focusLastIn(navEl.value)
    return
  }
  if (event.key === 'ArrowDown') {
    event.preventDefault()
    focusFirstIn(footerEl.value)
    return
  }
  if (event.target instanceof Element && event.target.closest('[role="group"]')) return
  moveFocusByArrow(event, utilityEl.value, { selector: rowItemSelector, orientation: 'horizontal' })
}

function onFooterKeydown(event: KeyboardEvent) {
  if (event.key === 'ArrowUp') {
    event.preventDefault()
    focusFirstIn(utilityEl.value)
    return
  }
  if (event.key === 'ArrowDown') {
    event.preventDefault()
    focusFirstIn(navEl.value)
    return
  }
  moveFocusByArrow(event, footerEl.value, { selector: rowItemSelector, orientation: 'horizontal' })
}

function onMenuShortcut(event: KeyboardEvent) {
  if (introOpen.value || creditsOpen.value || shortcutsOpen.value) return
  if (shouldIgnoreGlobalKey(event)) return
  if (event.key === '1') {
    event.preventDefault()
    introOpen.value = true
  } else if (event.key === '2') {
    event.preventDefault()
    void navigateTo('/rodadas')
  } else if (event.key === '3') {
    event.preventDefault()
    void navigateTo('/ranking')
  } else if (event.key === '4') {
    event.preventDefault()
    void navigateTo('/passaporte')
  } else if (event.key === '5') {
    event.preventDefault()
    void navigateTo('/ligas')
  }
}

onMounted(() => window.addEventListener('keydown', onMenuShortcut))
onBeforeUnmount(() => window.removeEventListener('keydown', onMenuShortcut))
</script>

<template>
  <main
    id="main-content"
    tabindex="-1"
    class="relative flex min-h-svh flex-col overflow-hidden bg-[radial-gradient(ellipse_at_83%_40%,rgba(35,39,73,.48)_0%,rgba(16,18,32,.12)_38%,transparent_62%),linear-gradient(112deg,#080a12_0%,#10121e_48%,#17192c_100%)] focus:outline-none"
  >
    <h1 class="sr-only">GeoBingo — {{ t('Jogo diário de geografia em grade 3×3') }}</h1>
    <div
      class="mx-auto flex w-[min(1180px,calc(100%_-_80px))] flex-1 items-center justify-between gap-[95px] py-6
        max-[900px]:w-[min(620px,calc(100%_-_40px))] max-[900px]:flex-col max-[900px]:justify-center max-[900px]:gap-7
        max-[480px]:w-[calc(100%_-_28px)] max-[480px]:gap-5 max-[480px]:py-4
        short-desktop:gap-[clamp(18px,4vw,64px)] short-desktop:py-4"
    >
      <section
        :aria-label="t('Menu principal')"
        class="flex w-[470px] -translate-y-[9px] flex-col items-start
          max-[900px]:w-full max-[900px]:translate-y-0 max-[900px]:items-center"
      >
        <img
          src="/images/group-6.svg"
          alt=""
          width="563"
          height="124"
          class="block h-auto w-full max-w-[470px]
            max-[900px]:max-w-[380px]
            max-[480px]:max-w-[min(300px,88vw)]"
        >

        <nav
          ref="navEl"
          class="mt-[56px] flex w-[410px] max-w-full flex-col gap-[10px]
            max-[900px]:mt-8 max-[900px]:w-[min(410px,100%)]
            max-[480px]:mt-6 max-[480px]:gap-2
            short-desktop:mt-[clamp(18px,5svh,42px)] short-desktop:gap-[clamp(6px,1.2svh,10px)]"
          @keydown="onNavKeydown"
        >
          <MenuButton primary play-icon shortcut="1" :status="playStatus" @click="introOpen = true">{{ t('Jogar') }}</MenuButton>
          <MenuButton to="/rodadas" shortcut="2">{{ t('Cartelas') }}</MenuButton>
          <MenuButton to="/ranking" shortcut="3">{{ t('Ranking') }}</MenuButton>
          <MenuButton to="/passaporte" shortcut="4">{{ t('Passaporte') }}</MenuButton>
          <MenuButton to="/ligas" shortcut="5">{{ t('Ligas') }}</MenuButton>
        </nav>

        <div ref="utilityEl" class="mt-5 flex w-[410px] max-w-full items-center justify-center gap-2 max-[900px]:w-[min(410px,100%)] max-[480px]:mt-4 short-desktop:mt-3" @keydown="onUtilityKeydown">
          <LanguageSelector subtle />
          <span aria-hidden="true" class="h-6 w-px bg-[var(--color-border-subtle)]" />
          <UiIconButton
            to="/configuracoes"
            icon="i-pixelarticons-settings-cog"
            :label="t('Configurações')"
            variant="ghost"
            size="md"
          />
          <UiIconButton
            :to="guidePath"
            icon="i-pixelarticons-circle-question"
            :label="t('Como jogar')"
            variant="ghost"
            size="md"
          />
          <template v-if="currentStreak > 0">
            <span aria-hidden="true" class="h-6 w-px bg-[var(--color-border-subtle)]" />
            <UiBadge
              tone="warning"
              size="sm"
              class="gap-1 !border-transparent !bg-transparent !px-1.5 tabular-nums"
              :title="t(currentStreak === 1 ? '1 dia seguido' : '{count} dias seguidos', { count: currentStreak })"
              :aria-label="t(currentStreak === 1 ? '1 dia seguido' : '{count} dias seguidos', { count: currentStreak })"
            >
              <UIcon name="i-pixelarticons-zap" class="size-4 shrink-0" aria-hidden="true" />
              {{ currentStreak }}
            </UiBadge>
          </template>
        </div>
      </section>

      <PixelGlobe
        :alt="t('Globo terrestre pixelado girando')"
        width="440"
        height="440"
        class="h-[440px] w-[440px] translate-x-[16px] translate-y-[3px] object-contain
          max-[900px]:h-[min(280px,62vw)] max-[900px]:w-[min(280px,62vw)] max-[900px]:translate-x-0 max-[900px]:translate-y-0
          max-[480px]:h-[min(220px,54vw,28svh)] max-[480px]:w-[min(220px,54vw,28svh)]
          short-desktop:aspect-square short-desktop:h-auto short-desktop:w-[min(37vw,58svh,410px)] short-desktop:[translate:none]"
      />
    </div>

    <footer ref="footerEl" class="mx-auto flex w-full max-w-[1440px] flex-wrap items-center justify-between gap-2 px-5 pt-1 pb-[max(14px,env(safe-area-inset-bottom))] max-[480px]:px-3.5" @keydown="onFooterKeydown">
      <ReportProblem subtle />
      <div class="flex items-center gap-1">
        <GameAction
          variant="subtle"
          size="sm"
          class="gap-1.5 max-[600px]:hidden"
          :aria-label="t('Atalhos de teclado')"
          :title="t('Atalhos de teclado')"
          @click="shortcutsOpen = true"
        >
          <UIcon name="i-pixelarticons-keyboard" class="size-4 shrink-0" aria-hidden="true" />
          <UiKbd aria-hidden="true">?</UiKbd>
        </GameAction>
        <GameAction variant="subtle" size="sm" @click="creditsOpen = true">
          {{ t('Créditos') }}
        </GameAction>
      </div>
    </footer>
    <GameSetup v-model:open="introOpen" />
    <GameCredits v-model:open="creditsOpen" />
  </main>
</template>
