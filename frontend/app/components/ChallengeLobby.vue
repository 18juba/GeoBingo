<script setup lang="ts">
import type { ChallengeBoard } from '#shared/game-contract'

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
const copied = ref(false)
const canShare = ref(false)
const linkInput = ref<HTMLInputElement>()
const nameInput = ref<HTMLInputElement>()
let copyTimer: ReturnType<typeof setTimeout> | undefined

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

onMounted(() => {
  canShare.value = typeof navigator !== 'undefined' && typeof navigator.share === 'function'
  if (!props.challenge.joined && !isFull.value && !playerName.value) {
    void nextTick(() => nameInput.value?.focus())
  }
})

onBeforeUnmount(() => clearTimeout(copyTimer))

function selectLink() {
  linkInput.value?.select()
}

async function copyLink() {
  if (!props.shareUrl || !import.meta.client) return
  try {
    await navigator.clipboard.writeText(props.shareUrl)
    copied.value = true
    clearTimeout(copyTimer)
    copyTimer = setTimeout(() => { copied.value = false }, 2400)
  } catch {
    selectLink()
  }
}

async function shareLink() {
  if (!props.shareUrl || !import.meta.client || !navigator.share) return
  try {
    await navigator.share({
      title: `GeoBingo · #${props.challenge.code}`,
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
  <section
    class="mx-auto mt-6 grid w-full max-w-[640px] gap-4 rounded-lg border-2 border-[var(--color-border-subtle)] bg-[var(--color-surface-elevated)] p-6 max-[600px]:mt-4 max-[600px]:p-4"
    aria-live="polite"
  >
    <template v-if="isFull">
      <p class="font-[var(--font-body)] text-[16px] text-[var(--color-ink-muted)]">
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
          variant="board-primary"
          type="button"
          :disabled="pending"
          :aria-busy="pending"
          @click="emit('start')"
        >
          <UIcon name="i-pixelarticons-play" class="mr-1.5 size-4" aria-hidden="true" />
          {{ t(pending ? 'Iniciando…' : 'Iniciar jogo') }}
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
        <label for="challenge-share-link" class="sr-only">{{ t('Link do desafio') }}</label>
        <input
          id="challenge-share-link"
          ref="linkInput"
          :value="shareUrl"
          readonly
          class="min-h-11 min-w-0 flex-1 rounded-md border-2 border-[var(--color-border-subtle)] bg-[var(--color-surface-input)] px-3 py-2 font-[var(--font-body)] text-[14px] text-[var(--color-ink)] selection:bg-[var(--color-primary)] selection:text-white focus:border-[var(--color-accent)] focus:outline-none focus-visible:outline-[3px] focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)]"
          @click="selectLink"
        >
        <div class="flex flex-wrap gap-2">
          <GameAction variant="board-primary" type="button" class="flex-1 sm:flex-none" @click="copyLink">
            <UIcon :name="copied ? 'i-pixelarticons-check' : 'i-pixelarticons-copy'" class="mr-1.5 size-4" aria-hidden="true" />
            {{ t(copied ? 'Link copiado!' : 'Copiar link') }}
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
          <input
            id="challenge-player-name"
            ref="nameInput"
            v-model="playerName"
            :maxlength="maxLength"
            autocomplete="nickname"
            required
            :placeholder="t('Seu nome ou apelido')"
            class="min-h-11 min-w-[200px] flex-1 rounded-md border-2 border-[var(--color-accent)] bg-[var(--color-surface-input)] px-3.5 py-1.5 text-[24px] leading-[1.1] text-white placeholder:text-[#9599af] focus:border-[var(--color-focus)] focus:outline-none focus-visible:outline-[3px] focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)]"
          >
          <GameAction variant="board-primary" type="submit" :disabled="!playerName.trim() || pending">
            {{ t(isStarted ? 'Entrar e jogar' : 'Entrar no desafio') }}
          </GameAction>
        </div>
      </form>
    </template>

    <p v-if="error" role="alert" class="font-[var(--font-body)] text-[15px] text-[var(--color-danger-ink)]">
      {{ t(error) }}
    </p>
  </section>
</template>
