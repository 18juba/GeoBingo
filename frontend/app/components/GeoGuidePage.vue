<script setup lang="ts">
import boardCountries from '~/utils/board-countries.json'
import passportDetailsData from '~/utils/passport-details.json'
import { countryAliases, countryName, normalizeCountry, wikipediaUrl } from '~/utils/countries'
import { isLocalBoardImage, optionImageCandidates } from '~/utils/game-display'
import { shouldIgnoreGlobalKey } from '~/utils/keyboard'
import { translate } from '~/i18n/messages'
import {
  GUIDE_CONTENT,
  SITE_URL,
  buildGuideJsonLd,
  guideAlternateLinks,
  type SeoLocale,
} from '#shared/seo'

const props = defineProps<{
  pageLocale: SeoLocale
}>()

const { settings } = useGameSettings()
const api = useGameApi()
const config = useRuntimeConfig()
const baseUrl = String(config.public?.siteUrl || SITE_URL)

const content = computed(() => GUIDE_CONTENT[props.pageLocale])
const tr = (key: string) => translate(props.pageLocale, key)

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

type CatalogCountry = { id: string; code: string; name: string; flag: boolean; capital: string; continent: string }
type PassportCountryDetails = { wiki?: string }
const catalog = boardCountries as CatalogCountry[]
const passportDetails = passportDetailsData as Record<string, PassportCountryDetails>

const query = ref('')
const entityImageUrls = shallowRef<Record<string, string>>({})
const failedImages = ref<Record<string, boolean>>({})
const searchInputRef = ref<{ focus: () => void }>()
let entitiesRequest: AbortController | undefined

const localizedCountries = computed(() =>
  catalog
    .map(country => {
      const displayName = countryName(country.code, props.pageLocale, country.name)
      return {
        ...country,
        displayName,
        searchKeys: countryAliases(country).map(normalizeCountry),
        wiki: wikipediaUrl(displayName, props.pageLocale, passportDetails[country.id]?.wiki),
      }
    })
    .filter(country => Boolean(country.wiki))
    .sort((a, b) => a.displayName.localeCompare(b.displayName, props.pageLocale)),
)

const filteredCountries = computed(() => {
  const term = normalizeCountry(query.value)
  if (!term) return localizedCountries.value
  return localizedCountries.value.filter(item => item.searchKeys.some(key => key.includes(term)))
})

const imageFor = (country: { id: string; code: string; flag: boolean }) =>
  optionImageCandidates(
    { ...country, imageUrl: entityImageUrls.value[country.id] },
    settings.value.flagStyle,
  ).find(src => !failedImages.value[src]) || ''

function markImageFailed(country: { id: string; code: string; flag: boolean }) {
  const src = imageFor(country)
  if (src) failedImages.value[src] = true
}

function onSearchKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape' && query.value) {
    event.preventDefault()
    event.stopPropagation()
    query.value = ''
  }
}

function onPageKeydown(event: KeyboardEvent) {
  if (shouldIgnoreGlobalKey(event) || event.key !== '/') return
  event.preventDefault()
  searchInputRef.value?.focus()
}

async function loadEntityImages() {
  entitiesRequest?.abort()
  const controller = new AbortController()
  entitiesRequest = controller
  try {
    const res = await api.entities('geography', controller.signal)
    if (controller.signal.aborted) return
    const urls: Record<string, string> = {}
    for (const entity of res.entities) {
      if (entity.imageUrl) urls[entity.id] = entity.imageUrl
    }
    entityImageUrls.value = urls
  } catch {
    // Non-blocking: falls back to local pixelated flags if unavailable.
  }
}

onMounted(() => {
  window.addEventListener('keydown', onPageKeydown)
  void loadEntityImages()
})

onBeforeUnmount(() => {
  window.removeEventListener('keydown', onPageKeydown)
  entitiesRequest?.abort()
})
</script>

<template>
  <WorldPage>
    <div class="mx-auto w-full max-w-[1240px]">
      <WorldBackLink chevron :label="content.backToMenu" @click="applyLocale" />

      <header class="mb-6">
        <h1 class="text-[clamp(40px,5.6vw,62px)] leading-[1.05] font-normal">{{ tr('Como jogar') }}</h1>
      </header>

      <UiPanel as="section" variant="default" padding="none" class="overflow-hidden">
        <HowToPlayGrid :page-locale="pageLocale" show-action @play="applyLocale" />
      </UiPanel>

      <section aria-labelledby="guide-countries-heading" class="mt-10 grid gap-4">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <h2 id="guide-countries-heading" class="flex items-center gap-2 text-[clamp(28px,3.6vw,38px)] leading-none font-normal text-[var(--color-accent)]">
            <UIcon name="i-pixelarticons-flag" class="size-6 shrink-0" aria-hidden="true" />
            <span>{{ tr('Países') }}</span>
          </h2>
          <span class="text-[20px] leading-none text-[var(--color-ink-muted)] tabular-nums">{{ filteredCountries.length }}/{{ localizedCountries.length }}</span>
        </div>

        <UiInput
          ref="searchInputRef"
          v-model="query"
          type="search"
          variant="search"
          size="sm"
          leading-icon="i-pixelarticons-search"
          :aria-label="tr('Buscar país')"
          :placeholder="tr('Buscar país')"
          clearable
          :clear-label="tr('Limpar busca')"
          wrapper-class="w-full"
          @keydown="onSearchKeydown"
        >
          <template #trailing>
            <UiKbd v-if="!query" aria-hidden="true">/</UiKbd>
          </template>
        </UiInput>

        <ul
          v-if="filteredCountries.length"
          class="grid grid-cols-4 gap-x-4 max-[1024px]:grid-cols-3 max-[720px]:grid-cols-2 max-[480px]:grid-cols-1"
        >
          <li
            v-for="country in filteredCountries"
            :key="country.id"
            class="border-b border-[var(--color-border-subtle)]/70"
          >
            <a
              :href="country.wiki"
              target="_blank"
              rel="noopener noreferrer"
              :aria-label="`${country.displayName} · ${tr('Ver na Wikipédia')}`"
              class="group flex min-h-12 items-center gap-2.5 rounded-md px-2 py-2 text-[20px] leading-[1.15] text-[var(--color-ink-soft)] no-underline hover:bg-[var(--color-overlay-hover)] hover:text-white focus-visible:outline-[3px] focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)] motion-safe:transition-colors motion-safe:duration-150"
            >
              <img
                v-if="imageFor(country)"
                :src="imageFor(country)"
                alt=""
                width="30"
                height="20"
                loading="lazy"
                class="h-5 w-[30px] shrink-0 object-contain"
                :class="isLocalBoardImage(imageFor(country)) && '[image-rendering:pixelated]'"
                @error="markImageFailed(country)"
              >
              <span class="min-w-0 flex-1 truncate">{{ country.displayName }}</span>
              <UIcon
                name="i-pixelarticons-external-link"
                class="size-4 shrink-0 text-[var(--color-ink-subtle)] opacity-60 group-hover:text-[var(--color-accent)] group-hover:opacity-100"
                aria-hidden="true"
              />
            </a>
          </li>
        </ul>
        <WorldNotice v-else role="status">{{ tr('Nenhum país encontrado.') }}</WorldNotice>
      </section>
    </div>
  </WorldPage>
</template>
