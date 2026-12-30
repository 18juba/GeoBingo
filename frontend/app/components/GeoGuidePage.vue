<script setup lang="ts">
import {
  GUIDE_CONTENT,
  GUIDE_PATHS,
  SITE_URL,
  buildGuideJsonLd,
  guideAlternateLinks,
  type SeoLocale,
} from '#shared/seo'

const props = defineProps<{
  pageLocale: SeoLocale
}>()

const { settings } = useGameSettings()
const config = useRuntimeConfig()
const baseUrl = String(config.public?.siteUrl || SITE_URL)

const content = computed(() => GUIDE_CONTENT[props.pageLocale])

const languageLinks: ReadonlyArray<{ locale: SeoLocale; short: string; label: string; to: string }> = [
  { locale: 'pt-BR', short: 'PT', label: 'Português (Brasil)', to: GUIDE_PATHS['pt-BR'] },
  { locale: 'en-US', short: 'EN', label: 'English (US)', to: GUIDE_PATHS['en-US'] },
  { locale: 'es-ES', short: 'ES', label: 'Español (España)', to: GUIDE_PATHS['es-ES'] },
]

function applyLocale() {
  settings.value.interfaceLanguage = props.pageLocale
}

usePageSeo({
  title: () => content.value.metaTitle,
  description: () => content.value.metaDescription,
  path: () => content.value.path,
  locale: () => content.value.locale,
  ogImageAlt: () => content.value.ogImageAlt,
  alternates: () => guideAlternateLinks(baseUrl),
  jsonLd: () => buildGuideJsonLd(content.value, baseUrl),
})
</script>

<template>
  <WorldPage settings>
    <article class="mx-auto grid max-w-[1040px] gap-8 pb-8 max-[600px]:gap-6">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <WorldBackLink chevron :label="content.backToMenu" @click="applyLocale" />
        <nav aria-label="Language" class="flex items-center gap-1.5">
          <GameAction
            v-for="item in languageLinks"
            :key="item.locale"
            :to="item.to"
            :variant="item.locale === pageLocale ? 'board' : 'subtle'"
            size="sm"
            :aria-current="item.locale === pageLocale ? 'page' : undefined"
            :aria-label="item.label"
            class="!tracking-normal"
          >
            {{ item.short }}
          </GameAction>
        </nav>
      </div>

      <UiPanel as="section" variant="showcase" padding="lg" aria-labelledby="guide-title">
        <div class="grid items-center gap-6 min-[820px]:grid-cols-[minmax(0,1fr)_160px]">
          <div class="grid gap-4">
            <div class="flex flex-wrap items-center gap-3">
              <img
                src="/images/group-6.svg"
                alt=""
                width="563"
                height="124"
                class="h-auto w-[190px] max-[480px]:w-[160px]"
              >
              <UiBadge tone="accent" size="sm">{{ content.eyebrow }}</UiBadge>
            </div>
            <h1 id="guide-title" class="text-[clamp(38px,5.2vw,58px)] leading-[1.04] font-normal text-white">
              {{ content.h1 }}
            </h1>
            <p class="max-w-[68ch] text-[22px] leading-[1.35] text-[var(--color-ink-soft)] max-[480px]:text-[20px]">
              {{ content.lead }}
            </p>
            <div class="flex flex-wrap gap-2">
              <UiBadge v-for="stat in content.stats" :key="stat" tone="neutral" size="sm" class="!text-[14px]">
                {{ stat }}
              </UiBadge>
            </div>
            <div class="mt-1 flex flex-wrap items-center gap-2.5">
              <GameAction variant="dialog-primary" to="/game" @click="applyLocale">
                {{ content.ctaPlay }}
              </GameAction>
              <GameAction variant="secondary" :to="{ path: '/game', query: { modality: 'practice' } }" @click="applyLocale">
                {{ content.ctaPractice }}
              </GameAction>
              <GameAction variant="board" size="sm" to="/rodadas" @click="applyLocale">
                {{ content.ctaArchive }}
              </GameAction>
              <GameAction variant="board" size="sm" to="/ranking" @click="applyLocale">
                {{ content.ctaRanking }}
              </GameAction>
              <GameAction variant="board" size="sm" to="/passaporte" @click="applyLocale">
                {{ content.ctaPassport }}
              </GameAction>
            </div>
          </div>

          <div class="hidden justify-center min-[820px]:flex">
            <PixelGlobe alt="" width="150" height="150" class="size-[150px] object-contain" />
          </div>
        </div>
      </UiPanel>

      <section aria-labelledby="guide-howto" class="grid gap-4">
        <div class="grid gap-1">
          <h2 id="guide-howto" class="text-[clamp(30px,3.6vw,40px)] leading-[1.08] font-normal text-[var(--color-accent)]">
            {{ content.howToTitle }}
          </h2>
          <p class="text-[20px] leading-[1.3] text-[var(--color-ink-muted)]">{{ content.howToDescription }}</p>
        </div>
        <ol class="grid gap-3.5 min-[760px]:grid-cols-3">
          <li v-for="(step, idx) in content.steps" :key="step.title" class="min-w-0">
            <UiPanel as="div" variant="elevated" padding="md" class="grid h-full content-start gap-2">
              <UiBadge tone="accent" size="sm" class="w-fit">{{ idx + 1 }}/3</UiBadge>
              <h3 class="text-[24px] leading-[1.12] font-normal text-white">{{ step.title }}</h3>
              <p class="text-[19px] leading-[1.35] text-[var(--color-ink-muted)]">{{ step.text }}</p>
            </UiPanel>
          </li>
        </ol>
      </section>

      <section aria-labelledby="guide-modes" class="grid gap-4">
        <h2 id="guide-modes" class="text-[clamp(30px,3.6vw,40px)] leading-[1.08] font-normal text-[var(--color-accent)]">
          {{ content.modesTitle }}
        </h2>
        <div class="grid gap-3.5 min-[760px]:grid-cols-2">
          <UiPanel v-for="mode in content.modes" :key="mode.title" as="section" variant="subtle" padding="md" class="grid content-start gap-2">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <h3 class="text-[26px] leading-[1.1] font-normal text-white">{{ mode.title }}</h3>
              <UiBadge tone="success" size="sm">{{ mode.badge }}</UiBadge>
            </div>
            <p class="text-[19px] leading-[1.35] text-[var(--color-ink-muted)]">{{ mode.text }}</p>
          </UiPanel>
        </div>
      </section>

      <section aria-labelledby="guide-categories" class="grid gap-4">
        <div class="grid gap-1">
          <h2 id="guide-categories" class="text-[clamp(30px,3.6vw,40px)] leading-[1.08] font-normal text-[var(--color-accent)]">
            {{ content.categoriesTitle }}
          </h2>
          <p class="text-[20px] leading-[1.3] text-[var(--color-ink-muted)]">{{ content.categoriesLead }}</p>
        </div>
        <div class="grid gap-3.5 min-[760px]:grid-cols-2">
          <UiPanel v-for="group in content.categoryGroups" :key="group.title" as="section" variant="elevated" padding="md" class="grid content-start gap-3">
            <h3 class="text-[24px] leading-[1.1] font-normal text-white">{{ group.title }}</h3>
            <div class="flex flex-wrap gap-1.5">
              <UiBadge v-for="item in group.items" :key="item" tone="neutral" size="sm" class="!text-[14px]">
                {{ item }}
              </UiBadge>
            </div>
          </UiPanel>
        </div>
      </section>

      <section aria-labelledby="guide-assistants" class="grid gap-4">
        <div class="grid gap-1">
          <h2 id="guide-assistants" class="text-[clamp(30px,3.6vw,40px)] leading-[1.08] font-normal text-[var(--color-accent)]">
            {{ content.assistantsTitle }}
          </h2>
          <p class="text-[20px] leading-[1.3] text-[var(--color-ink-muted)]">{{ content.assistantsLead }}</p>
        </div>
        <div class="grid gap-3.5 min-[760px]:grid-cols-2">
          <UiPanel variant="subtle" padding="md" class="flex items-start gap-4">
            <span class="grid size-16 shrink-0 place-items-end justify-center overflow-hidden rounded-lg border border-[var(--color-border-subtle)] bg-[var(--color-surface-elevated)]" aria-hidden="true">
              <AssistantSprite character="Edson" class="size-14" />
            </span>
            <div class="grid gap-1">
              <h3 class="text-[26px] leading-none font-normal text-white">{{ content.assistantEdson.name }}</h3>
              <p class="text-[16px] text-[var(--color-accent)]">{{ content.assistantEdson.species }}</p>
              <p class="text-[19px] leading-[1.3] text-[var(--color-ink-muted)]">{{ content.assistantEdson.text }}</p>
            </div>
          </UiPanel>
          <UiPanel variant="subtle" padding="md" class="flex items-start gap-4">
            <span class="grid size-16 shrink-0 place-items-end justify-center overflow-hidden rounded-lg border border-[var(--color-border-subtle)] bg-[var(--color-surface-elevated)]" aria-hidden="true">
              <AssistantSprite character="Guilherme" class="size-16" />
            </span>
            <div class="grid gap-1">
              <h3 class="text-[26px] leading-none font-normal text-white">{{ content.assistantGuilherme.name }}</h3>
              <p class="text-[16px] text-[var(--color-accent)]">{{ content.assistantGuilherme.species }}</p>
              <p class="text-[19px] leading-[1.3] text-[var(--color-ink-muted)]">{{ content.assistantGuilherme.text }}</p>
            </div>
          </UiPanel>
        </div>
        <ul class="grid gap-2">
          <UiCallout v-for="note in content.accessibilityNotes" :key="note" as="li" tone="default" class="text-[19px]">
            {{ note }}
          </UiCallout>
        </ul>
      </section>

      <section aria-labelledby="guide-faq" class="grid gap-4">
        <h2 id="guide-faq" class="text-[clamp(30px,3.6vw,40px)] leading-[1.08] font-normal text-[var(--color-accent)]">
          {{ content.faqTitle }}
        </h2>
        <dl class="grid gap-3">
          <UiPanel v-for="faq in content.faqs" :key="faq.question" as="div" variant="elevated" padding="md" class="grid gap-1.5">
            <dt class="text-[24px] leading-[1.15] font-normal text-white">{{ faq.question }}</dt>
            <dd class="m-0 text-[19px] leading-[1.38] text-[var(--color-ink-muted)]">{{ faq.answer }}</dd>
          </UiPanel>
        </dl>
      </section>
    </article>
  </WorldPage>
</template>
