<script setup lang="ts">
import { isLocalBoardImage, optionImageCandidates } from '~/utils/game-display'
import type { FlagStyle } from '~/utils/game-display'
import { moveFocusByArrow } from '~/utils/keyboard'
import { buildRichShareHtml, buildShareChannels, displayShareHost, shareFilename } from '~/utils/share'
import type { ShareCardAnswer, ShareCardData, ShareChannelOption } from '~/utils/share'
import { blobToDataUrl, renderShareCardBlob } from '~/utils/share-card-canvas'

const open = defineModel<boolean>('open', { required: true })
const props = defineProps<{
  card: ShareCardData | null
}>()

const { t } = useI18n()
const { settings } = useGameSettings()
const channelsEl = ref<HTMLElement>()
const mediaActionsEl = ref<HTMLElement>()

const showAnswers = ref(false)
const usePixelatedFlags = ref(settings.value.flagStyle === 'pixelated')
const failedImages = ref<Record<string, boolean>>({})
const statusMessage = ref('')
const statusTone = ref<'muted' | 'accent' | 'success' | 'danger'>('success')
const copiedBundle = ref(false)
const copiedLink = ref(false)
const copiedImage = ref(false)
const busyAction = ref<'' | 'download' | 'copy-image' | 'copy-bundle' | 'native'>('')
const canCopyImage = ref(false)
const canNativeShare = ref(false)

let statusTimer: ReturnType<typeof setTimeout> | undefined
let copiedBundleTimer: ReturnType<typeof setTimeout> | undefined
let copiedLinkTimer: ReturnType<typeof setTimeout> | undefined
let copiedImageTimer: ReturnType<typeof setTimeout> | undefined
let cachedBlob: { key: string; blob: Blob } | null = null

const isWin = computed(() => props.card?.results.every(Boolean))
const hasAnswers = computed(() => Boolean(props.card?.answers?.some(Boolean)))
const hasFlagIdentity = computed(() => Boolean(props.card?.answers?.some(answer => Boolean(answer?.flag))))
const shareFlagStyle = computed<FlagStyle>(() => usePixelatedFlags.value ? 'pixelated' : 'real')
const toggleLabel = computed(() => props.card?.answersToggleLabel || t('Mostrar países'))

const channels = computed(() => {
  if (!props.card) return []
  return buildShareChannels({
    text: props.card.text,
    url: props.card.url,
    title: props.card.title,
    emailLabel: t('E-mail'),
  })
})

const hostLabel = computed(() => displayShareHost(props.card?.url))

const cacheKey = computed(() => {
  if (!props.card) return ''
  return JSON.stringify([
    props.card.title,
    props.card.subtitle,
    props.card.subtitleIcon,
    props.card.headline,
    props.card.results,
    props.card.playerName,
    showAnswers.value,
    shareFlagStyle.value,
    showAnswers.value ? props.card.answers?.map(a => (a ? `${a.code}:${a.name}` : '')) : null,
    props.card.timeText,
    props.card.streakCount,
    props.card.streakLabel,
    props.card.character,
    props.card.url,
  ])
})

onMounted(() => {
  canCopyImage.value = typeof ClipboardItem !== 'undefined' && typeof navigator !== 'undefined' && typeof navigator.clipboard?.write === 'function'
  canNativeShare.value = typeof navigator !== 'undefined' && typeof navigator.share === 'function'
})

watch(open, value => {
  if (value) {
    usePixelatedFlags.value = settings.value.flagStyle === 'pixelated'
  } else {
    statusMessage.value = ''
    copiedBundle.value = false
    copiedLink.value = false
    copiedImage.value = false
    busyAction.value = ''
  }
})

watch(cacheKey, () => {
  cachedBlob = null
})

watch(() => props.card?.answers, () => {
  failedImages.value = {}
  showAnswers.value = false
  usePixelatedFlags.value = settings.value.flagStyle === 'pixelated'
})

onBeforeUnmount(() => {
  clearTimeout(statusTimer)
  clearTimeout(copiedBundleTimer)
  clearTimeout(copiedLinkTimer)
  clearTimeout(copiedImageTimer)
})

function answerImageSrc(answer: ShareCardAnswer | null | undefined): string {
  if (!answer) return ''
  return optionImageCandidates(answer, shareFlagStyle.value).find(src => !failedImages.value[src]) || ''
}

function onAnswerImageError(answer: ShareCardAnswer | null | undefined) {
  const src = answerImageSrc(answer)
  if (!src) return
  failedImages.value = {
    ...failedImages.value,
    [src]: true,
  }
}

function flashStatus(message: string, tone: 'success' | 'danger' | 'accent' = 'success', ms = 3200) {
  statusMessage.value = message
  statusTone.value = tone
  clearTimeout(statusTimer)
  statusTimer = setTimeout(() => { statusMessage.value = '' }, ms)
}

async function ensureCardBlob(): Promise<Blob | null> {
  if (!props.card) return null
  if (cachedBlob && cachedBlob.key === cacheKey.value) return cachedBlob.blob
  const blob = await renderShareCardBlob(props.card, showAnswers.value, shareFlagStyle.value)
  if (blob) cachedBlob = { key: cacheKey.value, blob }
  return blob
}

async function copyTextAndImage() {
  if (!props.card || busyAction.value) return
  busyAction.value = 'copy-bundle'
  try {
    const text = props.card.text
    let copiedWithImage = false

    if (canCopyImage.value) {
      const blob = await ensureCardBlob()
      if (blob) {
        const textBlob = new Blob([text], { type: 'text/plain' })
        const dataUrl = await blobToDataUrl(blob)
        if (dataUrl) {
          try {
            const html = buildRichShareHtml(text, dataUrl, props.card.title)
            await navigator.clipboard.write([
              new ClipboardItem({
                'image/png': blob,
                'text/html': new Blob([html], { type: 'text/html' }),
                'text/plain': textBlob,
              }),
            ])
            copiedWithImage = true
          } catch {
            // Fallback below for browsers that reject text/html alongside image/png.
          }
        }
        if (!copiedWithImage) {
          try {
            await navigator.clipboard.write([
              new ClipboardItem({
                'image/png': blob,
                'text/plain': textBlob,
              }),
            ])
            copiedWithImage = true
          } catch {
            // Fallback to plain text below.
          }
        }
      }
    }

    if (!copiedWithImage) {
      await navigator.clipboard.writeText(text)
    }

    copiedBundle.value = true
    clearTimeout(copiedBundleTimer)
    copiedBundleTimer = setTimeout(() => { copiedBundle.value = false }, 2400)
    flashStatus(t(copiedWithImage ? 'Texto e imagem copiados!' : 'Resultado copiado!'), 'success')
  } catch {
    flashStatus(t('Não foi possível copiar agora.'), 'danger')
  } finally {
    busyAction.value = ''
  }
}

async function copyLink() {
  const url = props.card?.url
  if (!url) return
  try {
    await navigator.clipboard.writeText(url)
    copiedLink.value = true
    clearTimeout(copiedLinkTimer)
    copiedLinkTimer = setTimeout(() => { copiedLink.value = false }, 2400)
    flashStatus(t('Link copiado!'), 'success')
  } catch {
    flashStatus(t('Não foi possível copiar agora.'), 'danger')
  }
}

function onChannelClick(channel: ShareChannelOption) {
  if (!channel.copiesTextFirst || !props.card) return
  // LinkedIn and Facebook ignore prefilled text query parameters; copy the message so the user can paste it right away.
  if (navigator.clipboard?.writeText) {
    void navigator.clipboard.writeText(props.card.text)
      .then(() => {
        flashStatus(t('Texto copiado! Cole na publicação.'), 'accent', 4500)
      })
      .catch(() => {})
  }
}

function channelAriaLabel(channel: ShareChannelOption): string {
  return t(channel.isEmail ? 'Compartilhar por {network}' : 'Compartilhar no {network}', { network: channel.label })
}

async function downloadImage() {
  if (!props.card || busyAction.value) return
  busyAction.value = 'download'
  try {
    const blob = await ensureCardBlob()
    if (!blob) {
      flashStatus(t('Não foi possível gerar a imagem.'), 'danger')
      return
    }
    const objectUrl = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = objectUrl
    link.download = shareFilename(props.card.title, props.card.subtitle)
    document.body.appendChild(link)
    link.click()
    link.remove()
    setTimeout(() => URL.revokeObjectURL(objectUrl), 1000)
    flashStatus(t('Imagem salva!'), 'success')
  } catch {
    flashStatus(t('Não foi possível gerar a imagem.'), 'danger')
  } finally {
    busyAction.value = ''
  }
}

async function copyImage() {
  if (!props.card || busyAction.value || !canCopyImage.value) return
  busyAction.value = 'copy-image'
  try {
    const blob = await ensureCardBlob()
    if (!blob) {
      flashStatus(t('Não foi possível gerar a imagem.'), 'danger')
      return
    }
    await navigator.clipboard.write([new ClipboardItem({ 'image/png': blob })])
    copiedImage.value = true
    clearTimeout(copiedImageTimer)
    copiedImageTimer = setTimeout(() => { copiedImage.value = false }, 2400)
    flashStatus(t('Imagem copiada!'), 'success')
  } catch {
    flashStatus(t('Não foi possível copiar agora.'), 'danger')
  } finally {
    busyAction.value = ''
  }
}

async function nativeShare() {
  if (!props.card || busyAction.value || !navigator.share) return
  busyAction.value = 'native'
  try {
    const blob = await ensureCardBlob()
    const filename = shareFilename(props.card.title, props.card.subtitle)
    if (blob && typeof File !== 'undefined') {
      const file = new File([blob], filename, { type: 'image/png' })
      if (typeof navigator.canShare === 'function' && navigator.canShare({ files: [file] })) {
        await navigator.share({
          title: props.card.title,
          text: props.card.text,
          files: [file],
        })
        return
      }
    }
    await navigator.share({
      title: props.card.title,
      text: props.card.text,
      url: props.card.url || undefined,
    })
  } catch (error) {
    if ((error as { name?: string })?.name !== 'AbortError') {
      await copyTextAndImage()
    }
  } finally {
    busyAction.value = ''
  }
}
</script>

<template>
  <GameDialog
    v-model:open="open"
    size="md"
    :title="t('Compartilhar resultado')"
    :description="t('Escolha onde compartilhar sua partida.')"
    flow
  >
    <section
      v-if="card"
      class="dialog-scroll grid min-h-0 gap-3.5 overflow-auto px-6 pt-4 pb-5 max-[480px]:gap-3 max-[480px]:px-4"
    >
      <h2 class="text-[clamp(28px,4vw,38px)] leading-none font-normal">{{ t('Compartilhar resultado') }}</h2>

      <!-- Live visual preview matching the exported 1200x630 PNG card -->
      <div
        class="share-preview relative isolate overflow-hidden rounded-xl border-2 border-[var(--color-border-strong)] bg-[#03040a] shadow-[0_14px_36px_#0006] min-[481px]:aspect-[1200/630]"
        role="img"
        :aria-label="`${t('Prévia do resultado')}: ${card.headline} · ${card.scoreText} · ${card.timeText}`"
      >
        <div
          class="pointer-events-none absolute inset-0 -z-20 bg-[url(/images/game-starfield.webp)] bg-cover bg-center opacity-75"
          aria-hidden="true"
        />
        <div
          class="pointer-events-none absolute bottom-[-8%] left-[-6%] -z-10 aspect-[752/444] w-[58%] bg-[url(/images/globo-tile.webp)] bg-contain bg-left-bottom bg-no-repeat [image-rendering:pixelated]"
          aria-hidden="true"
        />
        <div
          class="pointer-events-none absolute inset-0 -z-10 bg-[linear-gradient(125deg,rgb(8_9_18/0.72)_0%,rgb(22_23_42/0.56)_55%,rgb(8_9_18/0.76)_100%)]"
          aria-hidden="true"
        />
        <div class="h-1 w-full bg-[linear-gradient(90deg,var(--color-accent)_0%,var(--color-primary)_100%)]" aria-hidden="true" />
        <div
          class="grid h-[calc(100%-4px)] items-center gap-3.5 px-5 py-4 max-[480px]:gap-2 max-[480px]:px-3.5 max-[480px]:py-3"
          :class="showAnswers ? 'grid-cols-[minmax(0,1.06fr)_minmax(0,.94fr)]' : 'grid-cols-[minmax(0,1.16fr)_minmax(0,.84fr)]'"
        >
          <div class="flex h-full min-w-0 flex-col justify-between gap-2">
            <div class="grid gap-1.5">
              <div class="flex flex-wrap items-center gap-1.5">
                <img src="/images/group-6.svg" alt="" class="h-6 w-auto max-[480px]:h-4">
              </div>
              <p v-if="card.title !== 'GeoBingo'" class="truncate text-[14px] leading-none text-[var(--color-accent-soft)] max-[480px]:text-[12px]">
                {{ card.title }}
              </p>
              <p class="truncate text-[clamp(28px,6vw,44px)] leading-[0.95] font-normal" :class="isWin ? 'text-[var(--color-success-ink)]' : 'text-white'">
                {{ card.headline }}
              </p>
              <p v-if="card.playerName" class="truncate text-[17px] leading-none text-[var(--color-ink-soft)] max-[480px]:text-[14px]">
                {{ card.playerName }}
              </p>
              <div class="mt-0.5 flex flex-wrap gap-1.5">
                <UiBadge tone="neutral" size="sm" class="font-normal !font-display !text-[17px] max-[480px]:!text-[14px]">
                  <UIcon name="i-pixelarticons-clock" class="size-3.5 shrink-0" aria-hidden="true" />
                  <span>{{ card.timeText }}</span>
                </UiBadge>
                <UiBadge v-if="card.subtitle" tone="accent" size="sm" class="max-w-full font-normal !font-display !text-[17px] max-[480px]:!text-[14px]">
                  <UIcon v-if="card.subtitleIcon === 'calendar'" name="i-pixelarticons-calendar" class="size-3.5 shrink-0" aria-hidden="true" />
                  <span class="truncate">{{ card.subtitle }}</span>
                </UiBadge>
                <UiBadge v-if="card.streakCount && card.streakCount > 0 && card.streakLabel" tone="warning" size="sm" class="font-normal !font-display !text-[17px] max-[480px]:!text-[14px]">
                  <UIcon name="i-pixelarticons-zap" class="size-3.5 shrink-0" aria-hidden="true" />
                  <span>{{ card.streakLabel }}</span>
                </UiBadge>
              </div>
            </div>
            <div class="flex items-end justify-between gap-2">
              <span v-if="hostLabel" class="truncate text-[13px] leading-none text-[var(--color-ink-muted)] max-[480px]:text-[11px]">
                {{ hostLabel }}
              </span>
              <span v-else />
              <AssistantSprite
                v-if="card.character"
                :character="card.character"
                :pose="isWin ? 'celebrate' : 'encourage'"
                class="size-11 max-[480px]:size-8"
              />
            </div>
          </div>

          <div
            class="grid aspect-square w-full grid-cols-3 gap-1.5 justify-self-end rounded-lg border-2 border-[var(--color-border-panel)] bg-[rgb(22_23_42/0.9)] p-1.5 max-[480px]:gap-1 max-[480px]:p-1"
            :class="showAnswers ? 'max-w-[206px]' : 'max-w-[192px]'"
          >
            <div
              v-for="idx in 9"
              :key="idx"
              class="grid aspect-square min-w-0 place-items-center overflow-hidden rounded border-2 px-0.5"
              :class="card.results[idx - 1]
                ? 'border-[var(--color-success-border)] bg-[var(--color-success-bg)] text-[var(--color-success-ink)]'
                : 'border-[var(--color-danger-border)] bg-[var(--color-danger-bg)] text-[var(--color-danger-ink)]'"
            >
              <div
                v-if="showAnswers && card.answers?.[idx - 1]"
                class="flex size-full min-w-0 flex-col items-center justify-center gap-0.5 px-0.5 py-0.5 text-center"
              >
                <img
                  v-if="answerImageSrc(card.answers[idx - 1])"
                  :src="answerImageSrc(card.answers[idx - 1])"
                  alt=""
                  class="h-5 w-auto max-w-[82%] object-contain max-[480px]:h-3.5"
                  :class="isLocalBoardImage(answerImageSrc(card.answers[idx - 1])) && '[image-rendering:pixelated]'"
                  @error="onAnswerImageError(card.answers[idx - 1])"
                >
                <span class="line-clamp-2 w-full text-[10px] leading-[0.95] text-[var(--color-ink)] [overflow-wrap:anywhere] max-[480px]:text-[8px]">
                  {{ card.answers[idx - 1]?.name }}
                </span>
              </div>
              <UIcon
                v-else
                :name="card.results[idx - 1] ? 'i-pixelarticons-check' : 'i-pixelarticons-close'"
                class="size-5 max-[480px]:size-3.5"
                aria-hidden="true"
              />
            </div>
          </div>
        </div>
      </div>

      <!-- Optional toggle to reveal answers on the card + media actions -->
      <div class="flex flex-wrap items-center justify-between gap-2.5">
        <div v-if="hasAnswers" class="flex flex-wrap items-center gap-x-4 gap-y-2">
          <UiSwitch
            id="share-show-answers"
            v-model="showAnswers"
            size="sm"
            :label-on="toggleLabel"
            :label-off="toggleLabel"
          />
          <UiSwitch
            v-if="showAnswers && hasFlagIdentity"
            id="share-pixelated-flags"
            v-model="usePixelatedFlags"
            size="sm"
            :label-on="t('Bandeiras pixelizadas')"
            :label-off="t('Bandeiras pixelizadas')"
          />
        </div>
        <div
          ref="mediaActionsEl"
          class="flex flex-wrap gap-2"
          @keydown="moveFocusByArrow($event, mediaActionsEl, { orientation: 'horizontal' })"
        >
          <GameAction
            variant="board-primary"
            size="sm"
            class="gap-1.5 !text-[17px]"
            :disabled="Boolean(busyAction)"
            :aria-busy="busyAction === 'download'"
            @click="downloadImage"
          >
            <UIcon name="i-pixelarticons-download" class="size-4 shrink-0" aria-hidden="true" />
            {{ t(busyAction === 'download' ? 'Gerando…' : 'Baixar imagem') }}
          </GameAction>
          <GameAction
            v-if="canCopyImage"
            variant="board"
            size="sm"
            class="gap-1.5 !text-[17px]"
            :disabled="Boolean(busyAction)"
            :aria-busy="busyAction === 'copy-image'"
            @click="copyImage"
          >
            <UIcon :name="copiedImage ? 'i-pixelarticons-check' : 'i-pixelarticons-image'" class="size-4 shrink-0" aria-hidden="true" />
            {{ t(copiedImage ? 'Imagem copiada!' : 'Copiar imagem') }}
          </GameAction>
          <GameAction
            v-if="card.url"
            variant="board"
            size="sm"
            class="gap-1.5 !text-[17px]"
            @click="copyLink"
          >
            <UIcon :name="copiedLink ? 'i-pixelarticons-check' : 'i-pixelarticons-link'" class="size-4 shrink-0" aria-hidden="true" />
            {{ t(copiedLink ? 'Link copiado!' : 'Copiar link') }}
          </GameAction>
          <GameAction
            v-if="canNativeShare"
            variant="board"
            size="sm"
            class="gap-1.5 !text-[17px]"
            :disabled="Boolean(busyAction)"
            :aria-busy="busyAction === 'native'"
            @click="nativeShare"
          >
            <UIcon name="i-pixelarticons-share" class="size-4 shrink-0" aria-hidden="true" />
            {{ t('Mais opções') }}
          </GameAction>
        </div>
      </div>

      <!-- 4x2 social network share grid -->
      <div class="grid gap-2">
        <h3 class="text-[20px] leading-none font-normal text-[var(--color-accent)]">{{ t('Redes sociais') }}</h3>
        <div
          ref="channelsEl"
          class="grid grid-cols-4 gap-2 max-[480px]:grid-cols-2"
          @keydown="moveFocusByArrow($event, channelsEl, { orientation: 'both' })"
        >
          <a
            v-for="channel in channels"
            :key="channel.id"
            :href="channel.href"
            :target="channel.isEmail ? undefined : '_blank'"
            :rel="channel.isEmail ? undefined : 'noopener noreferrer'"
            :aria-label="channelAriaLabel(channel)"
            class="group flex min-h-[68px] flex-col items-center justify-center gap-1.5 rounded-lg border-2 border-[var(--color-border-panel)] bg-[var(--color-surface-elevated)] px-2 py-2.5 text-center text-[17px] leading-none text-[var(--color-ink)] no-underline motion-safe:transition-[background-color,border-color,color,transform] motion-safe:duration-150 hover:border-[var(--color-accent)] hover:bg-[var(--color-surface-hover)] hover:text-white focus-visible:outline-[3px] focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)] motion-safe:active:scale-[.97]"
            @click="onChannelClick(channel)"
          >
            <UIcon :name="channel.icon" class="size-5 shrink-0 text-[var(--color-accent-soft)] motion-safe:transition-colors group-hover:text-white" aria-hidden="true" />
            <span>{{ channel.label }}</span>
          </a>
          <button
            type="button"
            :aria-label="t(canCopyImage ? 'Copiar texto e imagem' : 'Copiar texto')"
            :disabled="Boolean(busyAction)"
            :aria-busy="busyAction === 'copy-bundle'"
            class="group flex min-h-[68px] cursor-pointer flex-col items-center justify-center gap-1.5 rounded-lg border-2 px-2 py-2.5 text-center text-[17px] leading-none motion-safe:transition-[background-color,border-color,color,transform] motion-safe:duration-150 focus-visible:outline-[3px] focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)] disabled:opacity-60 motion-safe:active:scale-[.97]"
            :class="copiedBundle
              ? 'border-[var(--color-success-border)] bg-[var(--color-success-bg)] text-[var(--color-success-ink)]'
              : 'border-[var(--color-border-panel)] bg-[var(--color-surface-elevated)] text-[var(--color-ink)] hover:border-[var(--color-accent)] hover:bg-[var(--color-surface-hover)] hover:text-white'"
            @click="copyTextAndImage"
          >
            <UIcon
              :name="copiedBundle ? 'i-pixelarticons-check' : 'i-pixelarticons-copy'"
              class="size-5 shrink-0"
              :class="copiedBundle ? 'text-[var(--color-success-ink)]' : 'text-[var(--color-accent-soft)] group-hover:text-white'"
              aria-hidden="true"
            />
            <span>{{ t(copiedBundle ? 'Copiado!' : canCopyImage ? 'Copiar tudo' : 'Copiar texto') }}</span>
          </button>
        </div>
      </div>

      <UiNotice v-if="statusMessage" :tone="statusTone" role="status">{{ statusMessage }}</UiNotice>
    </section>
  </GameDialog>
</template>
