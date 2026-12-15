<script setup lang="ts">
import type { ChallengeBoard } from '#shared/game-contract'
import type { GameDifficulty } from '#shared/game-themes'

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

const difficultyLabels: Record<GameDifficulty, string> = {
  any: 'Qualquer',
  easy: 'Fácil',
  medium: 'Média',
  hard: 'Difícil',
}

const difficultyColors: Record<GameDifficulty, string> = {
  any: 'border-[#42465e] bg-[#242639] text-[var(--color-accent-soft)]',
  easy: 'border-[#476640] bg-[#223828] text-[#c5f1b4]',
  medium: 'border-[#786534] bg-[#3a311c] text-[#f6de8a]',
  hard: 'border-[#75434c] bg-[#512832] text-[#ffc7c7]',
}

const hasEnoughPlayers = computed(() => props.challenge.participants.length >= 2)
const isStarted = computed(() => props.challenge.status === 'started')
const canStart = computed(() => props.challenge.joined && hasEnoughPlayers.value && !props.pending)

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
  if (!props.challenge.joined && !playerName.value) {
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
  <div class="mt-6 grid gap-5 max-[600px]:mt-4 max-[600px]:gap-4">
    <section
      class="grid gap-3 rounded-lg border-2 border-[var(--color-border-panel)] bg-[var(--color-surface-elevated)] p-5 max-[600px]:p-3.5"
      :aria-label="t('Link da sala')"
    >
      <div class="flex flex-wrap items-center justify-between gap-2">
        <div class="flex flex-wrap items-center gap-2">
          <UIcon name="i-pixelarticons-link" class="size-5 text-[var(--color-accent)]" aria-hidden="true" />
          <h2 class="text-[clamp(22px,2vw,28px)] leading-none font-normal text-white">{{ t('Link da sala') }}</h2>
        </div>
        <div class="flex flex-wrap items-center gap-2 text-[17px]">
          <span class="rounded border px-2 py-0.5 leading-none" :class="difficultyColors[challenge.difficulty]">
            {{ t(difficultyLabels[challenge.difficulty]) }}
          </span>
          <span class="inline-flex items-center gap-1 rounded border border-[var(--color-border-subtle)] bg-[var(--color-surface)] px-2 py-0.5 leading-none text-[var(--color-accent-soft)] tabular-nums">
            <UIcon name="i-pixelarticons-users" class="size-4" aria-hidden="true" />
            {{ challenge.participants.length }}
          </span>
        </div>
      </div>

      <div class="flex flex-wrap items-stretch gap-2 max-[600px]:grid">
        <label for="challenge-share-link" class="sr-only">{{ t('Link da sala') }}</label>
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
    </section>

    <section
      class="grid gap-3 rounded-lg border-2 border-[var(--color-border-subtle)] bg-[var(--color-surface-elevated)] p-5 max-[600px]:p-3.5"
      aria-live="polite"
    >
      <div class="flex flex-wrap items-center justify-between gap-2">
        <h2 class="text-[clamp(22px,2vw,28px)] leading-none font-normal text-white">
          {{ t('Jogadores na sala') }}
        </h2>
        <span class="font-[var(--font-body)] text-[14px] text-[var(--color-ink-muted)]">
          {{ t(isStarted ? 'Partida em andamento' : hasEnoughPlayers ? 'Pronto para iniciar' : 'Aguardando jogadores') }}
        </span>
      </div>

      <ul class="grid gap-2 sm:grid-cols-2">
        <li
          v-for="participant in challenge.participants"
          :key="participant.id"
          class="flex items-center justify-between gap-2 rounded-md border px-3.5 py-2.5"
          :class="participant.isSelf
            ? 'border-[var(--color-accent)] bg-[#273344]'
            : 'border-[var(--color-border-subtle)] bg-[var(--color-surface)]'"
        >
          <span class="flex min-w-0 items-center gap-2 text-[22px] leading-tight text-white">
            <UIcon name="i-pixelarticons-user" class="size-4 shrink-0 text-[var(--color-accent)]" aria-hidden="true" />
            <span class="truncate">{{ participant.playerName }}</span>
          </span>
          <span class="flex shrink-0 items-center gap-1.5 font-[var(--font-body)] text-[12px]">
            <span v-if="participant.isHost" class="rounded border border-[var(--color-border-panel)] bg-[var(--color-surface-elevated)] px-1.5 py-0.5 text-[var(--color-accent-soft)]">
              {{ t('Anfitrião') }}
            </span>
            <span v-if="participant.isSelf" class="rounded border border-[var(--color-accent)] bg-[var(--color-surface)] px-1.5 py-0.5 text-[var(--color-accent)]">
              {{ t('Você') }}
            </span>
          </span>
        </li>

        <li
          v-if="!isStarted && challenge.participants.length < 2"
          class="flex items-center gap-2 rounded-md border-2 border-dashed border-[var(--color-border-subtle)] bg-[var(--color-surface)]/50 px-3.5 py-2.5 font-[var(--font-body)] text-[14px] text-[var(--color-ink-muted)]"
        >
          <UIcon name="i-pixelarticons-clock" class="size-4 shrink-0 text-[var(--color-ink-subtle)] motion-safe:animate-pulse" aria-hidden="true" />
          <span>{{ t('Aguardando outro jogador entrar…') }}</span>
        </li>
      </ul>

      <form v-if="!challenge.joined" class="mt-1 grid gap-3 border-t border-[var(--color-border-subtle)] pt-4" @submit.prevent="submitJoin">
        <label for="challenge-player-name" class="text-[21px] leading-none text-[var(--color-accent)]">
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
            <UIcon v-if="isStarted" name="i-pixelarticons-play" class="mr-1.5 size-4" aria-hidden="true" />
            {{ t(isStarted ? 'Entrar e jogar' : 'Entrar na sala') }}
          </GameAction>
        </div>
      </form>

      <div v-else-if="!isStarted" class="mt-1 flex flex-wrap items-center justify-between gap-3 border-t border-[var(--color-border-subtle)] pt-4">
        <p class="font-[var(--font-body)] text-[15px]" :class="hasEnoughPlayers ? 'text-[var(--color-success-ink)]' : 'text-[var(--color-ink-muted)]'">
          {{ t(hasEnoughPlayers ? 'Sala pronta! Clique em Jogar para iniciar a partida.' : 'Envie o link acima e aguarde alguém entrar para jogar.') }}
        </p>
        <GameAction
          variant="board-primary"
          type="button"
          :disabled="!canStart"
          :aria-busy="pending"
          @click="emit('start')"
        >
          <UIcon name="i-pixelarticons-play" class="mr-1.5 size-4" aria-hidden="true" />
          {{ t(pending ? 'Iniciando…' : 'Jogar') }}
        </GameAction>
      </div>

      <p v-if="error" role="alert" class="font-[var(--font-body)] text-[15px] text-[var(--color-danger-ink)]">
        {{ t(error) }}
      </p>
    </section>
  </div>
</template>
