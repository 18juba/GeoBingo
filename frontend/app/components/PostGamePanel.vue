<script setup lang="ts">
import { durationLabel } from '~/utils/game-display'
import { moveFocusByArrow } from '~/utils/keyboard'
import type { ChallengeDuelOutcome, ChallengeDuelPlayer } from '~/utils/game-rules'
import type { GameModality } from '#shared/game-contract'

type ScoreboardPlayer = ChallengeDuelPlayer & { filledCount?: number }

const props = defineProps<{
  results: boolean[] | null
  correctCount: number
  won: boolean
  modality?: GameModality
  official: boolean
  football: boolean
  rankingStatus: 'idle' | 'needs-name' | 'publishing' | 'published' | 'error'
  rankingNameRefused?: boolean
  maxNameLength: number
  canShare?: boolean
  betterThan?: number
  rarestPickLabel?: string
  currentStreak?: number
  rematchCode?: string
  rematchPending?: boolean
  nextBoardCountdown?: string
  canBeatTime?: boolean
  beatTimeCopied?: boolean
  challengeDuel: ChallengeDuelOutcome
  challengeScoreboard: ScoreboardPlayer[]
}>()

const rankingNameInput = defineModel<string>('rankingNameInput', { default: '' })

const emit = defineEmits<{
  retry: []
  rematch: []
  beatTime: []
  share: []
  publishRanking: []
  submitRankingName: []
}>()

const { t } = useI18n()
const playAgainRef = ref<{ $el?: HTMLElement } | null>(null)
const rankingNameRef = ref<{ focus: () => void }>()
const actionsEl = ref<HTMLElement>()

watch(
  () => props.rankingStatus,
  status => {
    if (status === 'needs-name') {
      void nextTick(() => rankingNameRef.value?.focus())
    }
  },
  { immediate: true },
)

function focusPrimary() {
  if (props.rankingStatus === 'needs-name') {
    rankingNameRef.value?.focus()
    return
  }
  const el = playAgainRef.value?.$el
  if (el instanceof HTMLElement) el.focus({ preventScroll: true })
}

defineExpose({ focusPrimary })
</script>

<template>
  <UiPanel variant="elevated" padding="sm" class="post-game mt-4 grid gap-3 !p-4">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <p v-if="results" role="status" class="text-[clamp(20px,1.8vw,25px)]">{{ t('{count} de 9 respostas corretas.', { count: correctCount }) }}</p>
      <div class="flex flex-wrap items-center gap-2">
        <UiBadge v-if="betterThan" tone="success" size="sm" class="!font-body !text-[13px] tabular-nums">
          {{ t('Melhor que {pct}% hoje', { pct: betterThan }) }}
        </UiBadge>
        <UiBadge
          v-if="rarestPickLabel"
          tone="accent"
          size="sm"
          class="gap-1 !font-body !text-[13px]"
        >
          <UIcon name="i-pixelarticons-sparkle" class="size-3.5 shrink-0" aria-hidden="true" />
          {{ rarestPickLabel }}
        </UiBadge>
        <UiBadge
          v-if="currentStreak && official"
          tone="warning"
          size="sm"
          class="gap-1 tabular-nums"
        >
          <UIcon name="i-pixelarticons-zap" class="size-3.5 shrink-0" aria-hidden="true" />
          {{ t(currentStreak === 1 ? '1 dia seguido' : '{count} dias seguidos', { count: currentStreak }) }}
        </UiBadge>
      </div>
    </div>

    <form v-if="rankingStatus === 'needs-name'" class="flex flex-wrap items-center gap-2" @submit.prevent="emit('submitRankingName')">
      <UiNotice v-if="rankingNameRefused" tone="danger" class="basis-full">{{ t('Escolha outro nome.') }}</UiNotice>
      <label for="ranking-player-name" class="sr-only">{{ t('Nome ou apelido') }}</label>
      <UiInput
        id="ranking-player-name"
        ref="rankingNameRef"
        v-model="rankingNameInput"
        variant="accent"
        size="sm"
        :maxlength="maxNameLength"
        :invalid="rankingNameRefused"
        required
        :placeholder="t('Seu nome ou apelido')"
        wrapper-class="min-w-[180px] flex-1"
      />
      <GameAction variant="board-primary" type="submit" class="gap-2" :disabled="!rankingNameInput.trim()">
        {{ t('Publicar no ranking') }}
        <UiKbd aria-hidden="true" tone="accent">↵</UiKbd>
      </GameAction>
    </form>
    <UiNotice v-else-if="rankingStatus === 'publishing'">{{ t('Publicando resultado no ranking…') }}</UiNotice>
    <UiNotice v-else-if="rankingStatus === 'published'" tone="success">{{ t('Resultado publicado no ranking.') }}</UiNotice>
    <UiNotice v-else-if="rankingStatus === 'error'" tone="danger">{{ t('Não foi possível publicar o resultado no ranking.') }}</UiNotice>

    <UiPanel v-if="modality === 'challenge' && challengeScoreboard.length > 0" variant="default" padding="sm" class="grid gap-2.5 !rounded-md !border !border-[var(--color-border-subtle)] !p-3.5" aria-live="polite">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <p
          v-if="challengeDuel.state === 'self-won'"
          class="flex items-center gap-1.5 text-[22px] leading-none text-[var(--color-success-ink)]"
        >
          <UIcon name="i-pixelarticons-trophy" class="size-4 shrink-0" aria-hidden="true" />
          <span>{{ t('Você venceu o desafio!') }}</span>
        </p>
        <p
          v-else-if="challengeDuel.state === 'opponent-won' && challengeDuel.opponent"
          class="flex items-center gap-1.5 text-[22px] leading-none text-white"
        >
          <UIcon name="i-pixelarticons-trophy" class="size-4 shrink-0 text-[var(--color-accent)]" aria-hidden="true" />
          <span>{{ t('{name} venceu o desafio.', { name: challengeDuel.opponent.playerName }) }}</span>
        </p>
        <p
          v-else-if="challengeDuel.state === 'draw'"
          class="text-[22px] leading-none text-[var(--color-accent-soft)]"
        >
          {{ t('Empate!') }}
        </p>
        <p
          v-else
          class="flex items-center gap-1.5 font-body text-[14px] text-[var(--color-ink-muted)]"
        >
          <UIcon name="i-pixelarticons-clock" class="size-4 shrink-0 text-[var(--color-accent)] motion-safe:animate-pulse" aria-hidden="true" />
          <span>
            {{ challengeDuel.opponent
              ? t('Aguardando {name} terminar…', { name: challengeDuel.opponent.playerName })
              : t('Aguardando o outro jogador terminar…') }}
          </span>
        </p>
        <UiBadge v-if="challengeDuel.reason" tone="neutral" size="sm">
          {{ t(challengeDuel.reason === 'score' ? 'Mais acertos' : 'Desempate por tempo') }}
        </UiBadge>
      </div>
      <ol class="grid gap-1.5">
        <li
          v-for="participant in challengeScoreboard"
          :key="participant.id"
          class="flex flex-wrap items-center justify-between gap-2 rounded border px-3 py-1.5 text-[18px]"
          :class="participant.id === challengeDuel.winnerId
            ? 'border-[var(--color-success-border)] bg-[var(--color-success-bg)]'
            : participant.isSelf
              ? 'border-[var(--color-accent)] bg-[var(--color-accent-bg)]'
              : 'border-[var(--color-border-subtle)] bg-[var(--color-surface-elevated)]'"
        >
          <span class="flex min-w-0 items-center gap-1.5 text-white">
            <UIcon
              v-if="participant.id === challengeDuel.winnerId"
              name="i-pixelarticons-trophy"
              class="size-4 shrink-0 text-[var(--color-success-ink)]"
              aria-hidden="true"
            />
            <span class="truncate">{{ participant.playerName }}</span>
            <span v-if="participant.isSelf" class="font-body text-[12px] text-[var(--color-accent)]">({{ t('Você') }})</span>
          </span>
          <span
            v-if="participant.finished"
            class="tabular-nums"
            :class="participant.id === challengeDuel.winnerId ? 'text-[var(--color-success-ink)]' : 'text-[var(--color-ink-muted)]'"
          >
            {{ participant.correctCount ?? 0 }}/9 · {{ durationLabel(Math.floor((participant.durationMs ?? 0) / 1000)) }}
          </span>
          <span v-else class="font-body text-[13px] text-[var(--color-ink-muted)] tabular-nums">
            {{ typeof participant.filledCount === 'number'
              ? `${participant.filledCount}/9 · ${t('Jogando…')}`
              : t('Jogando…') }}
          </span>
        </li>
      </ol>
    </UiPanel>

    <div ref="actionsEl" class="post-game-actions flex flex-wrap gap-2" @keydown="moveFocusByArrow($event, actionsEl, { orientation: 'horizontal' })">
      <GameAction
        v-if="modality === 'challenge'"
        ref="playAgainRef"
        variant="board-primary"
        class="action play-again gap-1.5"
        :disabled="rematchPending"
        @click="emit('rematch')"
      >
        <UIcon name="i-pixelarticons-refresh" class="size-4 shrink-0" aria-hidden="true" />
        {{ t(rematchCode ? 'Aceitar revanche' : 'Revanche') }}
      </GameAction>
      <GameAction v-else ref="playAgainRef" variant="board-primary" class="action play-again" @click="emit('retry')">{{ t('Jogar novamente') }}</GameAction>
      <GameAction v-if="modality === 'challenge'" class="action" type="button" @click="emit('retry')">{{ t('Novo desafio') }}</GameAction>
      <GameAction v-if="canShare" class="action" type="button" @click="emit('share')">
        <UIcon name="i-pixelarticons-share" class="mr-1.5 size-4" aria-hidden="true" />
        {{ t('Compartilhar') }}
      </GameAction>
      <GameAction v-if="rankingStatus === 'error'" class="action" @click="emit('publishRanking')">{{ t('Publicar no ranking') }}</GameAction>
      <GameAction v-if="official" class="action" to="/ranking">{{ t('Ver ranking') }}</GameAction>
      <GameAction class="action" to="/">{{ t('Voltar ao menu') }}</GameAction>
    </div>
    <div
      v-if="(won && canBeatTime) || !football || (modality === 'daily' && nextBoardCountdown)"
      class="flex flex-wrap items-center gap-x-3 gap-y-1 border-t border-[var(--color-border-subtle)]/60 pt-2.5 font-body text-[13px] text-[var(--color-ink-muted)]"
    >
      <button
        v-if="won && canBeatTime"
        type="button"
        class="inline-flex cursor-pointer items-center gap-1 text-[var(--color-accent-soft)] hover:text-white focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)]"
        @click="emit('beatTime')"
      >
        <UIcon :name="beatTimeCopied ? 'i-pixelarticons-check' : 'i-pixelarticons-link'" class="size-3.5 shrink-0" aria-hidden="true" />
        <span>{{ t(beatTimeCopied ? 'Link copiado!' : 'Desafiar neste tempo') }}</span>
      </button>
      <NuxtLink
        v-if="!football"
        to="/passaporte"
        class="inline-flex items-center gap-1 hover:text-white focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)]"
      >
        <UIcon name="i-pixelarticons-flag" class="size-3.5 shrink-0" aria-hidden="true" />
        <span>{{ t('Passaporte') }}</span>
      </NuxtLink>
      <span
        v-if="modality === 'daily' && nextBoardCountdown"
        class="ml-auto inline-flex items-center gap-1 tabular-nums max-[480px]:ml-0"
        :title="t('Próxima cartela em {time}', { time: nextBoardCountdown })"
      >
        <UIcon name="i-pixelarticons-clock" class="size-3.5 shrink-0 text-[var(--color-accent)]" aria-hidden="true" />
        <span>{{ nextBoardCountdown }}</span>
      </span>
    </div>
    <PwaInstallPrompt />
  </UiPanel>
</template>
