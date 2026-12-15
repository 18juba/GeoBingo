<script setup lang="ts">
const { t } = useI18n()
useSeoMeta({ title: 'Geobingo' })
const introOpen = ref(false)
const creditsOpen = ref(false)
</script>

<template>
  <main
    class="relative flex min-h-svh flex-col overflow-hidden bg-[radial-gradient(ellipse_at_83%_40%,rgba(35,39,73,.48)_0%,rgba(16,18,32,.12)_38%,transparent_62%),linear-gradient(112deg,#080a12_0%,#10121e_48%,#17192c_100%)]"
  >
    <h1 class="sr-only">GeoBingo</h1>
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
          class="block h-auto w-full max-w-[470px]
            max-[900px]:max-w-[380px]
            max-[480px]:max-w-[min(300px,88vw)]"
        >

        <nav
          class="mt-[84px] flex w-[410px] max-w-full flex-col gap-[14px]
            max-[900px]:mt-10 max-[900px]:w-[min(410px,100%)]
            max-[480px]:mt-7 max-[480px]:gap-2.5
            short-desktop:mt-[clamp(22px,7svh,58px)] short-desktop:gap-[clamp(8px,1.6svh,13px)]"
        >
          <MenuButton play-icon @click="introOpen = true">{{ t('Jogar') }}</MenuButton>
          <MenuButton to="/rodadas">{{ t('Cartelas passadas') }}</MenuButton>
          <MenuButton to="/ranking">{{ t('Ranking de hoje') }}</MenuButton>
          <MenuButton to="/passaporte">{{ t('Passaporte') }}</MenuButton>
        </nav>

        <div class="mt-6 flex w-[410px] max-w-full items-center justify-center gap-2 max-[900px]:w-[min(410px,100%)] max-[480px]:mt-4 short-desktop:mt-4">
          <LanguageSelector subtle />
          <span aria-hidden="true" class="h-6 w-px bg-[var(--color-border-subtle)]" />
          <NuxtLink
            to="/configuracoes"
            :aria-label="t('Configurações')"
            :title="t('Configurações')"
            class="grid min-h-11 min-w-11 place-items-center rounded-md border-2 border-transparent bg-transparent text-[var(--color-ink-muted)] hover:bg-[#ffffff0e] hover:text-white focus-visible:outline-[3px] focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)] motion-safe:transition-[background-color,color] motion-safe:duration-150"
          >
            <UIcon name="i-pixelarticons-settings-cog" class="size-6" aria-hidden="true" />
          </NuxtLink>
        </div>
      </section>

      <PixelGlobe
        :alt="t('Globo terrestre pixelado girando')"
        class="h-[440px] w-[440px] translate-x-[16px] translate-y-[3px] object-contain
          max-[900px]:h-[min(280px,62vw)] max-[900px]:w-[min(280px,62vw)] max-[900px]:translate-x-0 max-[900px]:translate-y-0
          max-[480px]:h-[min(220px,54vw,28svh)] max-[480px]:w-[min(220px,54vw,28svh)]
          short-desktop:aspect-square short-desktop:h-auto short-desktop:w-[min(37vw,58svh,410px)] short-desktop:[translate:none]"
      />
    </div>

    <footer class="mx-auto flex w-full max-w-[1440px] flex-wrap items-center justify-between gap-2 px-5 pt-1 pb-[max(14px,env(safe-area-inset-bottom))] max-[480px]:px-3.5">
      <ReportProblem subtle />
      <button
        type="button"
        class="inline-flex min-h-11 cursor-pointer items-center justify-center rounded-md bg-transparent px-3 py-1.5 font-sans text-[18px] tracking-[2px] text-[var(--color-ink-subtle)] hover:bg-[#ffffff0b] hover:text-[#e6e9f2] focus-visible:outline-[3px] focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)] motion-safe:transition-[background-color,color] motion-safe:duration-150"
        @click="creditsOpen = true"
      >
        {{ t('Créditos') }}
      </button>
    </footer>
    <GameSetup v-model:open="introOpen" />
    <GameCredits v-model:open="creditsOpen" />
  </main>
</template>
