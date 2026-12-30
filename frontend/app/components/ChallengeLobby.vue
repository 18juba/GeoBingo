<script setup lang="ts">
import type { ChallengeBoard } from '#shared/game-contract'
import { moveFocusByArrow } from '~/utils/keyboard'

const props = defineProps<{
  challenge: ChallengeBoard
  shareUrl: string
  initialName?: string
  pending?: boolean
  error?: string
}>()

const emit = defineEmits<{
  join: [playerName: string]
  start: []
}>()

const { t } = useI18n()
const { read: readStoredName, maxLength } = usePlayerName()

const playerName = ref('')
const copiedCode = ref(false)
const copiedLink = ref(false)
const canShare = ref(false)
const codeInput = ref<{ select: () => void }>()
const nameInput = ref<{ focus: () => void }>()
const startBtn = ref<{ focus: () => void }>()
const inviteActionsEl = ref<HTMLElement>()
let copyCodeTimer: ReturnType<typeof setTimeout> | undefined
let copyLinkTimer: ReturnType<typeof setTimeout> | undefined

const selfParticipant = computed(() => props.challenge.participants.find(p => p.isSelf) ?? null)
const hostParticipant = computed(() => props.challenge.participants.find(p => p.isHost) ?? props.challenge.participants[0] ?? null)
const opponentParticipant = computed(() => props.challenge.participants.find(p => !p.isSelf) ?? null)
const isHost = computed(() => Boolean(selfParticipant.value?.isHost))
const isStarted = computed(() => props.challenge.status === 'started')
const isFull = computed(() => !props.challenge.joined && props.challenge.participants.length >= 2)
const showLinkBar = computed(() =>
  (isHost.value && !opponentParticipant.value)
  || (!props.challenge.joined && props.challenge.participants.length === 0),
)

watch(
  () => props.initialName,
  value => {
    if (!playerName.value) {
      playerName.value = (value || readStoredName()).trim()
    }
  },
  { immediate: true },
)

watch(
  () => isHost.value && Boolean(opponentParticipant.value) && !isStarted.value,
  ready => {
    if (ready) void nextTick(() => startBtn.value?.focus())
  },
  { immediate: true },
)

onMounted(() => {
  canShare.value = typeof navigator !== 'undefined' && typeof navigator.share === 'function'
  if (!props.challenge.joined && !isFull.value && !playerName.value) {
    void nextTick(() => nameInput.value?.focus())
  }
})

onBeforeUnmount(() => {
  clearTimeout(copyCodeTimer)
  clearTimeout(copyLinkTimer)
})

function selectCode() {
  codeInput.value?.select()
}

async function copyCode() {
  if (!props.challenge.code || !import.meta.client) return
  try {
    await navigator.clipboard.writeText(props.challenge.code)
    copiedCode.value = true
    copiedLink.value = false
    clearTimeout(copyCodeTimer)
    clearTimeout(copyLinkTimer)
    copyCodeTimer = setTimeout(() => { copiedCode.value = false }, 2400)
  } catch {
    selectCode()
  }
}

function challengeInviteMessage() {
  const host = hostParticipant.value?.playerName?.trim()
  return host
    ? t('{name} te desafiou no GeoBingo! Aceita a mesma cartela 3×3? #{code}', { name: host, code: props.challenge.code })
    : t('Te desafio no GeoBingo! Aceita a mesma cartela 3×3? #{code}', { code: props.challenge.code })
}

async function copyLink() {
  if (!props.shareUrl || !import.meta.client) return
  try {
    await navigator.clipboard.writeText(`${challengeInviteMessage()}\n${props.shareUrl}`)
    copiedLink.value = true
    copiedCode.value = false
    clearTimeout(copyLinkTimer)
    clearTimeout(copyCodeTimer)
    copyLinkTimer = setTimeout(() => { copiedLink.value = false }, 2400)
  } catch {
    // Clipboard unavailable; user can copy the room code instead.
  }
}

async function shareLink() {
  if (!props.shareUrl || !import.meta.client || !navigator.share) return
  try {
    await navigator.share({
      title: `GeoBingo · #${props.challenge.code}`,
      text: challengeInviteMessage(),
      url: props.shareUrl,
    })
  } catch {
    // User cancelled native share sheet.
  }
}

function submitJoin() {
  const trimmed = playerName.value.trim()
  if (!trimmed || props.pending) return
  emit('join', trimmed)
}
</script>

<template>
  <UiPanel
    as="section"
    variant="elevated"
    padding="md"
    class="mx-auto my-auto grid w-full max-w-[640px] gap-4 !border-2"
    aria-live="polite"
  >
    <template v-if="isFull">
      <p class="font-body text-[16px] text-[var(--color-ink-muted)]">
        {{ t('Este desafio já tem dois jogadores.') }}
      </p>
      <div class="flex flex-wrap gap-2.5">
        <GameAction variant="board" to="/">{{ t('Voltar ao menu') }}</GameAction>
      </div>
    </template>

    <template v-else-if="isHost && opponentParticipant && !isStarted">
      <p class="flex items-center gap-2 text-[clamp(22px,2vw,28px)] leading-tight text-white">
        <UIcon name="i-pixelarticons-check" class="size-5 shrink-0 text-[var(--color-success-ink)]" aria-hidden="true" />
        <span>{{ t('{name} entrou no desafio.', { name: opponentParticipant.playerName }) }}</span>
      </p>
      <div class="flex flex-wrap items-center gap-3 pt-1">
        <GameAction
          ref="startBtn"
          variant="board-primary"
          type="button"
          class="gap-2"
          :disabled="pending"
          :aria-busy="pending"
          @click="emit('start')"
        >
          <UIcon name="i-pixelarticons-play" class="size-4" aria-hidden="true" />
          {{ t(pending ? 'Iniciando…' : 'Iniciar jogo') }}
          <UiKbd aria-hidden="true" tone="accent">↵</UiKbd>
        </GameAction>
      </div>
    </template>

    <template v-else-if="challenge.joined && !isHost && !isStarted">
      <p class="flex items-center gap-2.5 text-[clamp(21px,1.9vw,26px)] leading-tight text-[var(--color-ink)]">
        <UIcon name="i-pixelarticons-clock" class="size-5 shrink-0 text-[var(--color-accent)] motion-safe:animate-pulse" aria-hidden="true" />
        <span>
          {{ hostParticipant
            ? t('Aguardando {name} iniciar o jogo…', { name: hostParticipant.playerName })
            : t('Aguardando o anfitrião iniciar o jogo…') }}
        </span>
      </p>
    </template>

    <template v-else>
      <p
        v-if="isHost"
        class="flex items-center gap-2.5 text-[clamp(21px,1.9vw,26px)] leading-tight text-[var(--color-ink)]"
      >
        <UIcon name="i-pixelarticons-clock" class="size-5 shrink-0 text-[var(--color-accent)] motion-safe:animate-pulse" aria-hidden="true" />
        <span>{{ t('Aguardando o outro jogador entrar…') }}</span>
      </p>
      <p
        v-else-if="hostParticipant"
        class="text-[clamp(21px,1.9vw,26px)] leading-tight text-white"
      >
        {{ t('Desafio com {name}', { name: hostParticipant.playerName }) }}
      </p>

      <div v-if="showLinkBar" class="flex flex-wrap items-stretch gap-2 max-[600px]:grid">
        <label for="challenge-room-code" class="sr-only">{{ t('Código da sala') }}</label>
        <UiInput
          id="challenge-room-code"
          ref="codeInput"
          :model-value="challenge.code"
          size="sm"
          readonly
          class="tracking-[0.12em] tabular-nums"
          wrapper-class="min-w-[140px] flex-1 !border-[var(--color-border-subtle)]"
          @click="selectCode"
        />
        <div ref="inviteActionsEl" class="flex flex-wrap gap-2" @keydown="moveFocusByArrow($event, inviteActionsEl, { orientation: 'horizontal' })">
          <GameAction variant="board-primary" type="button" class="flex-1 sm:flex-none" @click="copyLink">
            <UIcon :name="copiedLink ? 'i-pixelarticons-check' : 'i-pixelarticons-link'" class="mr-1.5 size-4" aria-hidden="true" />
            {{ t(copiedLink ? 'Link copiado!' : 'Copiar link') }}
          </GameAction>
          <GameAction variant="board" type="button" class="flex-1 sm:flex-none" @click="copyCode">
            <UIcon :name="copiedCode ? 'i-pixelarticons-check' : 'i-pixelarticons-copy'" class="mr-1.5 size-4" aria-hidden="true" />
            {{ t(copiedCode ? 'Código copiado!' : 'Copiar código') }}
          </GameAction>
          <GameAction v-if="canShare" variant="board" type="button" @click="shareLink">
            <UIcon name="i-pixelarticons-share" class="mr-1.5 size-4" aria-hidden="true" />
            {{ t('Compartilhar') }}
          </GameAction>
        </div>
      </div>

      <form v-if="!challenge.joined" class="grid gap-2.5" @submit.prevent="submitJoin">
        <label for="challenge-player-name" class="text-[20px] leading-none text-[var(--color-accent)]">
          {{ t('Nome ou apelido') }}
        </label>
        <div class="flex flex-wrap items-center gap-2.5">
          <UiInput
            id="challenge-player-name"
            ref="nameInput"
            v-model="playerName"
            variant="accent"
            size="sm"
            :maxlength="maxLength"
            autocomplete="nickname"
            required
            :placeholder="t('Seu nome ou apelido')"
            wrapper-class="min-w-[200px] flex-1"
          />
          <GameAction variant="board-primary" type="submit" class="gap-2" :disabled="!playerName.trim() || pending">
            {{ t(isStarted ? 'Entrar e jogar' : 'Entrar no desafio') }}
            <UiKbd aria-hidden="true" tone="accent">↵</UiKbd>
          </GameAction>
        </div>
      </form>
    </template>

    <UiNotice v-if="error" tone="danger">{{ t(error) }}</UiNotice>
  </UiPanel>
</template>
