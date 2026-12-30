<script setup lang="ts">
import { isLeagueCode, type League, type LeagueDurationKind } from '#shared/game-contract'
import { SITE_URL, buildPageJsonLd } from '#shared/seo'
import { durationLabel } from '~/utils/game-display'
import { difficultyBadgeTone, difficultyLabelKey, localTodayISO } from '~/utils/game-rules'
import { formatLocaleShortDate } from '~/utils/share'

const RECENT_KEY = 'geobingo-recent-leagues-v1'

interface RecentLeague {
  code: string
  name: string
}

const { t, locale } = useI18n()
const runtimeConfig = useRuntimeConfig()
const baseUrl = String(runtimeConfig.public?.siteUrl || SITE_URL)
usePageSeo({
  title: () => `${t('Ligas')} · GeoBingo`,
  description: () => t('Crie ligas privadas com amigos no GeoBingo, compartilhe o link e dispute o ranking durante o período escolhido.'),
  path: '/ligas',
  jsonLd: () => buildPageJsonLd({
    pageType: 'WebPage',
    path: '/ligas',
    name: `${t('Ligas')} · GeoBingo`,
    description: t('Crie ligas privadas com amigos no GeoBingo, compartilhe o link e dispute o ranking durante o período escolhido.'),
    locale: locale.value,
    breadcrumbs: [
      { name: 'GeoBingo', path: '/' },
      { name: t('Ligas'), path: '/ligas' },
    ],
    baseUrl,
  }),
})

const api = useGameApi()
const route = useRoute()
const { read: readStoredName, write: writeStoredName, maxLength: maxNameLength } = usePlayerName()
const { track } = useFunnelMetrics()

const todayISO = computed(() => localTodayISO())
const recentLeagues = ref<RecentLeague[]>([])
const activeLeague = shallowRef<League | null>(null)
const expandedMemberId = ref<number | null>(null)
const loading = ref(false)
const pending = ref(false)
const error = ref('')
const recordMessage = ref('')
const recordError = ref('')
const copiedLink = ref(false)

const leagueNameInput = ref('')
const playerNameInput = ref('')
const durationKind = ref<LeagueDurationKind>('7d')
const customStartDate = ref(localTodayISO())
const customEndDate = ref(localTodayISO())
const joinCodeInput = ref('')
const joinNameInput = ref('')
let copyTimer: ReturnType<typeof setTimeout> | undefined

const durationOptions = [
  { value: '7d' as const, label: '7 dias' },
  { value: '30d' as const, label: '30 dias' },
  { value: 'custom' as const, label: 'Personalizado' },
]

const inviteUrl = computed(() => {
  const code = activeLeague.value?.code
  if (!code) return ''
  const path = `/ligas?c=${encodeURIComponent(code)}`
  return import.meta.client ? `${window.location.origin}${path}` : path
})

const formattedPeriod = computed(() => {
  if (!activeLeague.value) return ''
  const start = formatLocaleShortDate(activeLeague.value.windowStart, locale.value)
  const end = formatLocaleShortDate(activeLeague.value.windowEnd, locale.value)
  return start === end ? start : `${start} – ${end}`
})

const leagueWindowState = computed<'upcoming' | 'active' | 'ended'>(() => {
  const league = activeLeague.value
  if (!league) return 'active'
  if (todayISO.value < league.windowStart) return 'upcoming'
  if (todayISO.value > league.windowEnd) return 'ended'
  return 'active'
})

const customDatesValid = computed(() => {
  if (durationKind.value !== 'custom') return true
  if (!customStartDate.value || !customEndDate.value) return false
  return customStartDate.value >= todayISO.value && customEndDate.value >= customStartDate.value
})

function toggleMember(id: number) {
  expandedMemberId.value = expandedMemberId.value === id ? null : id
}

function difficultyText(diff: string): string {
  const key = difficultyLabelKey(diff)
  return key ? t(key) : '—'
}

function loadRecent() {
  if (!import.meta.client) return
  try {
    const raw: unknown = JSON.parse(localStorage.getItem(RECENT_KEY) || '[]')
    if (!Array.isArray(raw)) return
    recentLeagues.value = raw.filter(
      (item): item is RecentLeague => Boolean(item) && isLeagueCode(item.code) && typeof item.name === 'string' && item.name.length <= 60,
    ).slice(0, 8)
  } catch {
    // Ignore storage errors.
  }
}

function saveRecent(league: League) {
  const next = [{ code: league.code, name: league.name }, ...recentLeagues.value.filter(item => item.code !== league.code)].slice(0, 8)
  recentLeagues.value = next
  if (!import.meta.client) return
  try { localStorage.setItem(RECENT_KEY, JSON.stringify(next)) } catch { /* ignore */ }
}

async function openLeague(rawCode: string, updateUrl = true) {
  const code = rawCode.trim().toUpperCase()
  if (!isLeagueCode(code)) {
    error.value = t('Código de liga inválido.')
    return
  }
  loading.value = true
  error.value = ''
  recordMessage.value = ''
  recordError.value = ''
  expandedMemberId.value = null
  try {
    const data = await api.league(code)
    activeLeague.value = data
    saveRecent(data)
    if (updateUrl && route.query.c !== code) {
      await navigateTo({ path: '/ligas', query: { c: code } }, { replace: true })
    }
  } catch (err) {
    const status = (err as { statusCode?: number }).statusCode
    error.value = status === 404
      ? t('Liga não encontrada.')
      : t('Não foi possível carregar a liga agora.')
    activeLeague.value = null
  } finally {
    loading.value = false
  }
}

async function createLeague() {
  const cleanLeagueName = leagueNameInput.value.trim()
  const cleanPlayerName = playerNameInput.value.trim()
  if (cleanLeagueName.length < 2 || !cleanPlayerName || pending.value) return
  if (!customDatesValid.value) {
    error.value = t('Datas inválidas. Escolha hoje ou uma data futura.')
    return
  }
  pending.value = true
  error.value = ''
  try {
    writeStoredName(cleanPlayerName)
    const created = await api.createLeague('geography', {
      name: cleanLeagueName,
      playerName: cleanPlayerName,
      durationKind: durationKind.value,
      ...(durationKind.value === 'custom'
        ? { startDate: customStartDate.value, endDate: customEndDate.value }
        : {}),
    })
    track('league_created', { theme: 'geography' })
    activeLeague.value = created
    expandedMemberId.value = null
    saveRecent(created)
    leagueNameInput.value = ''
    await navigateTo({ path: '/ligas', query: { c: created.code } }, { replace: true })
  } catch (err) {
    const status = (err as { statusCode?: number }).statusCode
    error.value = status === 400
      ? t('Datas inválidas. Escolha hoje ou uma data futura.')
      : t('Não foi possível criar a liga agora.')
  } finally {
    pending.value = false
  }
}

async function joinActiveLeague() {
  const code = activeLeague.value?.code
  const cleanPlayerName = (joinNameInput.value || playerNameInput.value).trim()
  if (!code || !cleanPlayerName || pending.value) return
  pending.value = true
  error.value = ''
  try {
    writeStoredName(cleanPlayerName)
    const updated = await api.joinLeague(code, cleanPlayerName)
    activeLeague.value = updated
    saveRecent(updated)
  } catch {
    error.value = t('Não foi possível entrar na liga agora.')
  } finally {
    pending.value = false
  }
}

async function syncTodayResult() {
  const code = activeLeague.value?.code
  if (!code || pending.value) return
  if (leagueWindowState.value !== 'active') {
    recordError.value = t('Só é possível registrar vitórias durante o período ativo da liga.')
    return
  }
  pending.value = true
  recordMessage.value = ''
  recordError.value = ''
  try {
    const updated = await api.recordLeagueResult(code, activeLeague.value?.theme || 'geography')
    activeLeague.value = updated
    recordMessage.value = t('Resultado diário sincronizado na liga!')
  } catch (err) {
    const status = (err as { statusCode?: number }).statusCode
    recordError.value = status === 409
      ? t('Conclua e vença uma cartela diária dentro do período da liga para registrar.')
      : t('Não foi possível registrar o resultado agora.')
  } finally {
    pending.value = false
  }
}

const maxEndDateForStart = computed(() => {
  const base = customStartDate.value || todayISO.value
  const [y = 2026, m = 1, d = 1] = base.split('-').map(Number)
  const max = new Date(y, m - 1, d + 364)
  return [
    max.getFullYear(),
    String(max.getMonth() + 1).padStart(2, '0'),
    String(max.getDate()).padStart(2, '0'),
  ].join('-')
})

async function copyInvite() {
  if (!inviteUrl.value || !activeLeague.value || !import.meta.client) return
  const message = t('Entre na minha liga "{name}" no GeoBingo! #{code}', {
    name: activeLeague.value.name,
    code: activeLeague.value.code,
  })
  try {
    await navigator.clipboard.writeText(`${message}\n${inviteUrl.value}`)
    copiedLink.value = true
    clearTimeout(copyTimer)
    copyTimer = setTimeout(() => { copiedLink.value = false }, 2400)
  } catch {
    if (navigator.share) {
      void navigator.share({ text: message, url: inviteUrl.value }).catch(() => {})
    }
  }
}

function closeLeague() {
  activeLeague.value = null
  expandedMemberId.value = null
  error.value = ''
  recordMessage.value = ''
  recordError.value = ''
  void navigateTo('/ligas', { replace: true })
}

watch(customStartDate, start => {
  if (start && customEndDate.value < start) {
    customEndDate.value = start
  }
})

onMounted(() => {
  loadRecent()
  const savedName = readStoredName()
  playerNameInput.value = savedName
  joinNameInput.value = savedName
  const codeFromQuery = typeof route.query.c === 'string' ? route.query.c.trim().toUpperCase() : ''
  if (codeFromQuery) {
    joinCodeInput.value = codeFromQuery
    void openLeague(codeFromQuery, false)
  }
})

onBeforeUnmount(() => {
  clearTimeout(copyTimer)
})
</script>

<template>
  <WorldPage>
    <div class="mx-auto w-full max-w-[1240px]">
      <WorldBackLink chevron />

      <header class="mb-6 flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 class="text-[clamp(40px,5.6vw,62px)] leading-[1.05] font-normal">{{ t('Ligas') }}</h1>
          <p class="mt-1 font-body text-[15px] text-[var(--color-ink-muted)]">
            {{ t('Dispute com amigos nas cartelas diárias durante o período da liga.') }}
          </p>
        </div>
        <GameAction v-if="activeLeague" variant="secondary" size="sm" @click="closeLeague">
          {{ t('Trocar liga') }}
        </GameAction>
      </header>

      <WorldNotice v-if="loading" role="status">{{ t('Carregando liga…') }}</WorldNotice>
      <UiNotice v-if="error" tone="danger" class="mb-4">{{ error }}</UiNotice>

      <template v-if="activeLeague && !loading">
        <UiPanel variant="showcase" padding="lg" class="grid gap-5">
          <div class="flex flex-wrap items-start justify-between gap-4 border-b border-[var(--color-border-subtle)] pb-4">
            <div class="flex flex-wrap items-center gap-x-4 gap-y-1.5">
              <h2 class="text-[clamp(32px,4.2vw,46px)] leading-[1.06] font-normal text-white">
                {{ activeLeague.name }}
              </h2>
              <p class="flex flex-wrap items-center gap-2 text-[24px] leading-none text-[var(--color-accent-soft)] tabular-nums">
                <UIcon name="i-pixelarticons-calendar" class="size-6 shrink-0 text-[var(--color-accent)]" aria-hidden="true" />
                <span>{{ formattedPeriod }}</span>
                <span v-if="leagueWindowState === 'upcoming'" class="font-body text-[13px] text-[var(--color-accent-soft)]">· {{ t('Aguardando início') }}</span>
                <span v-else-if="leagueWindowState === 'ended'" class="font-body text-[13px] text-[var(--color-ink-subtle)]">· {{ t('Encerrada') }}</span>
              </p>
            </div>
            <div class="flex flex-wrap items-center gap-2">
              <GameAction variant="board" size="sm" class="gap-1.5" @click="copyInvite">
                <UIcon :name="copiedLink ? 'i-pixelarticons-check' : 'i-pixelarticons-link'" class="size-4 shrink-0" aria-hidden="true" />
                {{ t(copiedLink ? 'Link copiado!' : 'Copiar convite') }}
              </GameAction>
              <GameAction
                v-if="activeLeague.joined"
                variant="board-primary"
                size="sm"
                class="gap-1.5"
                :disabled="pending || leagueWindowState !== 'active'"
                @click="syncTodayResult"
              >
                <UIcon name="i-pixelarticons-check" class="size-4 shrink-0" aria-hidden="true" />
                {{ t('Registrar vitória diária') }}
              </GameAction>
            </div>
          </div>

          <UiNotice v-if="recordMessage" tone="success">{{ recordMessage }}</UiNotice>
          <UiNotice v-else-if="recordError" tone="danger">{{ recordError }}</UiNotice>

          <form v-if="!activeLeague.joined" class="flex flex-wrap items-end gap-2.5 border-b border-[var(--color-border-subtle)] pb-4" @submit.prevent="joinActiveLeague">
            <label class="grid min-w-[200px] flex-1 gap-1">
              <span class="font-body text-[13px] text-[var(--color-ink-muted)]">{{ t('Seu nome ou apelido') }}</span>
              <UiInput v-model="joinNameInput" variant="accent" size="sm" :maxlength="maxNameLength" required :placeholder="t('Seu nome ou apelido')" />
            </label>
            <GameAction variant="board-primary" type="submit" :disabled="pending || !joinNameInput.trim()">
              {{ t('Entrar na liga') }}
            </GameAction>
          </form>

          <section :aria-label="t('Classificação')">
            <h3 class="mb-2 text-[22px] font-normal text-[var(--color-accent)]">{{ t('Classificação') }}</h3>
            <p v-if="!activeLeague.standings.length" class="font-body text-[14px] text-[var(--color-ink-muted)]">
              {{ t('Nenhum participante ainda.') }}
            </p>
            <ol v-else class="divide-y divide-[var(--color-border-subtle)]/75">
              <li v-for="(member, idx) in activeLeague.standings" :key="member.id">
                <button
                  type="button"
                  class="flex w-full cursor-pointer flex-wrap items-center gap-3 py-3 text-left text-[21px] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)]"
                  :class="member.isSelf ? 'text-[var(--color-accent-soft)]' : 'text-white'"
                  :aria-expanded="expandedMemberId === member.id"
                  @click="toggleMember(member.id)"
                >
                  <span class="w-7 text-[var(--color-ink-subtle)] tabular-nums">{{ idx + 1 }}</span>
                  <span class="min-w-0 flex-1 truncate">
                    {{ member.playerName }}
                    <span v-if="member.isSelf" class="ml-1 font-body text-[12px] text-[var(--color-accent)]">({{ t('Você') }})</span>
                  </span>
                  <span class="font-body text-[14px] text-[var(--color-ink-soft)] tabular-nums">
                    {{ t(member.wins === 1 ? '1 vitória' : '{count} vitórias', { count: member.wins }) }}
                  </span>
                  <span v-if="typeof member.bestDurationMs === 'number'" class="font-body text-[13px] text-[var(--color-ink-muted)] tabular-nums">
                    {{ t('Melhor: {time}', { time: durationLabel(Math.floor(member.bestDurationMs / 1000)) }) }}
                  </span>
                  <span v-if="typeof member.avgDurationMs === 'number'" class="font-body text-[13px] text-[var(--color-ink-subtle)] tabular-nums max-[600px]:hidden">
                    {{ t('Média: {time}', { time: durationLabel(Math.floor(member.avgDurationMs / 1000)) }) }}
                  </span>
                  <UIcon
                    :name="expandedMemberId === member.id ? 'i-pixelarticons-chevron-up' : 'i-pixelarticons-chevron-down'"
                    class="size-4 shrink-0 text-[var(--color-ink-subtle)]"
                    aria-hidden="true"
                  />
                </button>

                <div v-if="expandedMemberId === member.id" class="border-t border-[var(--color-border-subtle)]/40 pb-3 pl-10 pt-2">
                  <p v-if="!member.results.length" class="font-body text-[13px] text-[var(--color-ink-subtle)]">
                    {{ t('Nenhuma vitória registrada ainda.') }}
                  </p>
                  <ul v-else class="grid gap-1.5 font-body text-[14px]">
                    <li
                      v-for="entry in member.results"
                      :key="entry.playDate"
                      class="flex flex-wrap items-center gap-x-3 gap-y-1 text-[var(--color-ink-soft)] tabular-nums"
                    >
                      <span class="inline-flex items-center gap-1.5">
                        <UIcon name="i-pixelarticons-calendar" class="size-3.5 shrink-0 text-[var(--color-accent)]" aria-hidden="true" />
                        <span>{{ formatLocaleShortDate(entry.playDate, locale) }}</span>
                      </span>
                      <UiBadge :tone="difficultyBadgeTone(entry.difficulty)" size="xs" class="!font-body">
                        {{ difficultyText(entry.difficulty) }}
                      </UiBadge>
                      <span class="inline-flex items-center gap-1 text-[var(--color-ink-muted)]">
                        <UIcon name="i-pixelarticons-clock" class="size-3.5 shrink-0" aria-hidden="true" />
                        <span>{{ durationLabel(Math.floor(entry.durationMs / 1000)) }}</span>
                      </span>
                    </li>
                  </ul>
                </div>
              </li>
            </ol>
          </section>
        </UiPanel>
      </template>

      <div v-else-if="!loading" class="grid gap-5 md:grid-cols-2">
        <UiPanel variant="elevated" padding="lg" class="grid gap-4">
          <h2 class="text-[30px] leading-none font-normal text-white">{{ t('Criar liga') }}</h2>
          <form class="grid gap-3" @submit.prevent="createLeague">
            <label class="grid gap-1">
              <span class="font-body text-[13px] text-[var(--color-ink-muted)]">{{ t('Nome da liga') }}</span>
              <UiInput v-model="leagueNameInput" variant="accent" size="sm" :maxlength="60" required :placeholder="t('Ex.: Amigos do Mapa')" />
            </label>
            <label class="grid gap-1">
              <span class="font-body text-[13px] text-[var(--color-ink-muted)]">{{ t('Seu nome ou apelido') }}</span>
              <UiInput v-model="playerNameInput" variant="accent" size="sm" :maxlength="maxNameLength" required :placeholder="t('Seu nome ou apelido')" />
            </label>
            <fieldset class="grid gap-1.5">
              <legend class="font-body text-[13px] text-[var(--color-ink-muted)]">{{ t('Duração') }}</legend>
              <div class="flex flex-wrap gap-2" role="radiogroup" :aria-label="t('Duração')">
                <UiChip
                  v-for="opt in durationOptions"
                  :key="opt.value"
                  size="sm"
                  role="radio"
                  :active="durationKind === opt.value"
                  :aria-checked="durationKind === opt.value"
                  @click="durationKind = opt.value"
                >
                  {{ t(opt.label) }}
                </UiChip>
              </div>
            </fieldset>
            <div v-if="durationKind === 'custom'" class="grid grid-cols-2 gap-2.5 max-[480px]:grid-cols-1">
              <div class="grid gap-1">
                <span class="font-body text-[13px] text-[var(--color-ink-muted)]">{{ t('Data de início') }}</span>
                <DatePicker
                  v-model="customStartDate"
                  :min-date="todayISO"
                  hide-search
                  :placeholder="t('Data de início')"
                  :aria-label="t('Data de início')"
                />
              </div>
              <div class="grid gap-1">
                <span class="font-body text-[13px] text-[var(--color-ink-muted)]">{{ t('Data de fim') }}</span>
                <DatePicker
                  v-model="customEndDate"
                  :min-date="customStartDate || todayISO"
                  :max-date="maxEndDateForStart"
                  hide-search
                  :placeholder="t('Data de fim')"
                  :aria-label="t('Data de fim')"
                />
              </div>
            </div>
            <GameAction variant="board-primary" type="submit" :disabled="pending || leagueNameInput.trim().length < 2 || !playerNameInput.trim() || !customDatesValid">
              {{ t('Criar liga') }}
            </GameAction>
          </form>
        </UiPanel>

        <UiPanel variant="default" padding="lg" class="grid content-start gap-4 !border">
          <h2 class="text-[30px] leading-none font-normal text-white">{{ t('Entrar com código') }}</h2>
          <form class="flex flex-wrap gap-2" @submit.prevent="openLeague(joinCodeInput)">
            <UiInput v-model="joinCodeInput" variant="accent" size="sm" :maxlength="16" :placeholder="t('Ex.: ABCD2345')" wrapper-class="min-w-[160px] flex-1" />
            <GameAction variant="board" type="submit" :disabled="pending || !joinCodeInput.trim()">
              {{ t('Abrir liga') }}
            </GameAction>
          </form>

          <section v-if="recentLeagues.length" class="border-t border-[var(--color-border-subtle)] pt-3">
            <h3 class="mb-2 font-body text-[13px] text-[var(--color-ink-muted)]">{{ t('Suas ligas recentes') }}</h3>
            <ul class="divide-y divide-[var(--color-border-subtle)]/70">
              <li v-for="item in recentLeagues" :key="item.code">
                <button
                  type="button"
                  class="flex w-full cursor-pointer items-center justify-between gap-2 py-2 text-left text-[20px] text-white hover:text-[var(--color-accent)]"
                  @click="openLeague(item.code)"
                >
                  <span class="truncate">{{ item.name }}</span>
                  <span class="font-body text-[12px] text-[var(--color-ink-subtle)]">#{{ item.code }}</span>
                </button>
              </li>
            </ul>
          </section>
        </UiPanel>
      </div>
    </div>
  </WorldPage>
</template>
