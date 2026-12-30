import type { GameDifficulty, GameTheme } from './game-themes'
import { isGameDifficulty, isGameTheme } from './game-themes'

export type GameModality = 'daily' | 'practice' | 'challenge'
export type ChallengeStatus = 'waiting' | 'started'
export interface BoardCategory { slug: string; label: string; group: string }
export interface GameBoard { date: string; difficulty?: GameDifficulty; rows: BoardCategory[]; columns: BoardCategory[] }
export interface DailyBoardStatus { date: string; difficulty?: GameDifficulty; nextInMs: number }
export interface GameResult { won: boolean; cells: boolean[] }
export interface GameSession { match: string; board: GameBoard; modality: GameModality; official: boolean; challengeCode?: string; matrix: string[][]; attempts: number; durationMs: number; won: boolean; finished: boolean; cellResults?: boolean[] }
// One unfinished match of each kind can wait at the same time. Only the official
// attempt uses the daily slot: archived boards and replays count as practice.
export const SESSION_SLOTS = ['daily', 'practice', 'challenge'] as const
export type SessionSlot = typeof SESSION_SLOTS[number]
export const isSessionSlot = (value: unknown): value is SessionSlot => typeof value === 'string' && (SESSION_SLOTS as readonly string[]).includes(value)
export const sessionSlot = (session: Pick<GameSession, 'modality' | 'official'>): SessionSlot =>
  session.modality === 'challenge' ? 'challenge' : session.official ? 'daily' : 'practice'
export interface ChallengeParticipant { id: number; playerName: string; isHost: boolean; isSelf: boolean; joinedAt: string; filledCount?: number; finished: boolean; won?: boolean; correctCount?: number; durationMs?: number }
export interface ChallengeBoard { code: string; theme: GameTheme; difficulty: GameDifficulty; status: ChallengeStatus; startedAt?: string; rematchCode?: string; board?: GameBoard; participants: ChallengeParticipant[]; joined: boolean; expiresAt: string }
export interface GroupAchievement { slug: string; label: string; unlocked: number; total: number; completed: boolean }
export interface AchievementsResponse { theme: GameTheme; groups: GroupAchievement[] }
export type LeagueDurationKind = '7d' | '30d' | 'custom'
export const isLeagueDurationKind = (value: unknown): value is LeagueDurationKind =>
  value === '7d' || value === '30d' || value === 'custom'
export interface LeagueMemberResult { playDate: string; difficulty: GameDifficulty; correct: number; durationMs: number }
export interface LeagueStanding { id: number; playerName: string; isSelf: boolean; points: number; wins: number; avgDurationMs?: number; results: LeagueMemberResult[] }
export interface League { code: string; name: string; theme: GameTheme; durationKind: LeagueDurationKind; windowStart: string; windowEnd: string; joined: boolean; standings: LeagueStanding[]; createdAt: string }
export const FUNNEL_EVENTS = ['session_started', 'session_submitted', 'session_won', 'session_lost', 'share_clicked', 'challenge_created', 'league_created', 'pwa_installed', 'reminder_enabled'] as const
export type FunnelEvent = typeof FUNNEL_EVENTS[number]
export const isFunnelEvent = (value: unknown): value is FunnelEvent => typeof value === 'string' && (FUNNEL_EVENTS as readonly string[]).includes(value)
export const isLeagueCode = (value: unknown): value is string => typeof value === 'string' && /^[A-Z0-9]{6,16}$/.test(value)
export interface CellRarity { entityId: string; pickCount: number; totalPicks: number; percentage: number }
export interface SessionReview { theme: GameTheme; modality: GameModality; examples: string[][]; betterThan?: number; rarity?: (CellRarity | null)[] }
export interface BackupPassportEntry { firstAt: string; count: number }
export interface BackupGame { id: string; date: string; player: string; seconds: number; won: boolean; countries: string[] }
export interface DailyStreak { current: number; best: number; last: string; correct: number }
export interface BackupPayload { passport: Record<string, BackupPassportEntry>; history: BackupGame[]; streak?: DailyStreak }
export interface BackupCreated { code: string; expiresAt: string }
export interface BackupRecord extends BackupPayload { code: string; expiresAt: string }
export const MAX_BACKUP_BYTES = 64 * 1024
export const MAX_BACKUP_PASSPORT_ENTRIES = 400
export const MAX_BACKUP_HISTORY_ENTRIES = 100
export interface PublishedResult { published: true; playerName: string; durationMs: number }
export interface Leaderboard { date: string; entries: { position: number; player: string; seconds: number }[] }
export interface EntityFact { id: number; entityId: string; category: string; text: string; source: 'derived' | 'curated' }
export interface SessionFacts { theme: GameTheme; locale: 'pt-BR' | 'en-US' | 'es-ES'; facts: Record<string, EntityFact[]> }
export interface GuessResponse { correct: boolean; reason?: 'incorrect' | 'repeated' | 'occupied' | 'finished'; session: GameSession }
export const SUPPORTED_FACT_LOCALES = ['pt-BR', 'en-US', 'es-ES'] as const
export type FactLocale = typeof SUPPORTED_FACT_LOCALES[number]
export const isChallengeCode = (value: unknown): value is string => typeof value === 'string' && /^[A-Z0-9]{6,16}$/.test(value)
export const isBackupCode = isChallengeCode
export const record = (v: unknown): v is Record<string, unknown> => !!v && typeof v === 'object' && !Array.isArray(v)
const DISALLOWED_NAME_CHARS = /[\p{Cc}\p{Cf}\p{Zl}\p{Zp}\u2800\u3164\uFFA0\u115F\u1160\u180E]/u
const EXCESSIVE_COMBINING = /[\p{Mn}\p{Me}]{3,}/u
export function normalizePlayerName(value: unknown): string | null {
  if (typeof value !== 'string') return null
  if (DISALLOWED_NAME_CHARS.test(value) || EXCESSIVE_COMBINING.test(value)) return null
  const normalized = value.trim().replace(/\s+/g, ' ')
  const runes = Array.from(normalized)
  if (runes.length < 1 || runes.length > 40) return null
  if (!runes.some(ch => !/\s/u.test(ch) && !/[\p{Mn}\p{Me}]/u.test(ch))) return null
  return normalized
}
export function isGameDate(value: unknown): value is string {
  return typeof value === 'string' && /^\d{4}-\d{2}-\d{2}$/.test(value)
    && !Number.isNaN(Date.parse(value + 'T00:00:00Z')) && new Date(value + 'T00:00:00Z').toISOString().slice(0, 10) === value
}
export function publicBoard(value: unknown, theme: GameTheme = 'geography', practice = false): GameBoard {
  if (!record(value) || value.theme !== theme) throw new Error('Invalid board')
  const date = typeof value.play_date === 'string' ? value.play_date.slice(0, 10) : ''
  if (!practice && !isGameDate(date)) throw new Error('Invalid board date')
  const categories = (items: unknown): BoardCategory[] => {
    if (!Array.isArray(items) || items.length !== 3) throw new Error('Invalid categories')
    return items.map(item => {
      if (!record(item) || typeof item.slug !== 'string' || !/^[a-z0-9-]{1,80}$/.test(item.slug)
        || typeof item.label !== 'string' || !item.label.trim() || item.label.length > 120
        || typeof item.group_key !== 'string' || !/^[a-z0-9_:-]{1,100}$/.test(item.group_key)) throw new Error('Invalid category')
      return { slug: item.slug, label: item.label, group: item.group_key }
    })
  }
  const difficulty = isGameDifficulty(value.difficulty) ? value.difficulty : undefined
  return { date, ...(difficulty ? { difficulty } : {}), rows: categories(value.rows), columns: categories(value.columns) }
}
export function publicDailyStatus(value: unknown, nextInMs: number, theme: GameTheme = 'geography'): DailyBoardStatus {
  if (!record(value) || value.theme !== theme) throw new Error('Invalid daily status')
  const date = typeof value.play_date === 'string' ? value.play_date.slice(0, 10) : ''
  if (!isGameDate(date)) throw new Error('Invalid daily status date')
  const difficulty = isGameDifficulty(value.difficulty) ? value.difficulty : undefined
  return { date, ...(difficulty ? { difficulty } : {}), nextInMs }
}
export function submissionMatrix(body: unknown, ids: ReadonlySet<string>): string[][] {
  if (!record(body) || Object.keys(body).length !== 1 || !Array.isArray(body.matrix) || body.matrix.length !== 3) throw new Error('Invalid matrix')
  const matrix = body.matrix.map(row => {
    if (!Array.isArray(row) || row.length !== 3 || row.some(id => typeof id !== 'string' || !ids.has(id))) throw new Error('Invalid country')
    return row as string[]
  })
  if (new Set(matrix.flat()).size !== 9) throw new Error('Duplicate countries')
  return matrix
}
export function publicResult(won: unknown, cells: unknown): GameResult {
  if (typeof won !== 'boolean' || !Array.isArray(cells) || cells.length !== 9 || cells.some(v => typeof v !== 'boolean') || won !== cells.every(Boolean)) throw new Error('Inconsistent validation')
  return { won, cells }
}
export function publicFacts(value: unknown, theme: GameTheme, locale: FactLocale): SessionFacts {
  if (!record(value) || value.theme !== theme || value.locale !== locale || !record(value.facts)) {
    throw new Error('Invalid facts payload')
  }
  const facts: Record<string, EntityFact[]> = {}
  for (const [entityId, rawList] of Object.entries(value.facts)) {
    if (!Array.isArray(rawList)) throw new Error('Invalid facts list')
    const safeList: EntityFact[] = []
    for (const item of rawList) {
      if (!record(item)
        || typeof item.id !== 'number' || !Number.isSafeInteger(item.id) || item.id <= 0
        || typeof item.entity_id !== 'string' || item.entity_id !== entityId
        || typeof item.category !== 'string' || !item.category.trim() || item.category.length > 40
        || typeof item.fact_text !== 'string' || !item.fact_text.trim() || item.fact_text.length > 600
        || (item.source !== 'derived' && item.source !== 'curated')) {
        throw new Error('Invalid fact entry')
      }
      safeList.push({
        id: item.id,
        entityId: item.entity_id,
        category: item.category,
        text: item.fact_text.trim(),
        source: item.source,
      })
    }
    if (safeList.length > 0) facts[entityId] = safeList
  }
  return { theme, locale, facts }
}

const validEntityID = (value: unknown, theme: GameTheme): value is string =>
  typeof value === 'string' && (theme === 'geography' ? /^[A-Z]{3}$/ : /^(?=.{1,60}$)[a-z0-9]+(?:-[a-z0-9]+)*$/).test(value)

export function publicChallenge(value: unknown, expectedTheme?: GameTheme): ChallengeBoard {
  if (!record(value) || !isChallengeCode(value.code) || !isGameTheme(value.theme)
    || (expectedTheme !== undefined && value.theme !== expectedTheme)
    || !isGameDifficulty(value.difficulty)
    || (value.status !== 'waiting' && value.status !== 'started')
    || typeof value.joined !== 'boolean'
    || !Array.isArray(value.participants) || value.participants.length > 16
    || typeof value.expires_at !== 'string' || !value.expires_at.trim()) {
    throw new Error('Invalid challenge payload')
  }
  const theme = value.theme
  const participants: ChallengeParticipant[] = value.participants.map(entry => {
    if (!record(entry)
      || typeof entry.id !== 'number' || !Number.isSafeInteger(entry.id) || entry.id <= 0
      || typeof entry.player_name !== 'string' || !normalizePlayerName(entry.player_name)
      || typeof entry.is_host !== 'boolean'
      || typeof entry.is_self !== 'boolean'
      || typeof entry.joined_at !== 'string' || !entry.joined_at.trim()
      || typeof entry.finished !== 'boolean') {
      throw new Error('Invalid challenge participant')
    }
    const won = entry.won === undefined ? undefined : entry.won
    if (won !== undefined && typeof won !== 'boolean') throw new Error('Invalid challenge participant')
    const correctCount = entry.correct_count === undefined ? undefined : entry.correct_count
    if (correctCount !== undefined && (typeof correctCount !== 'number' || !Number.isSafeInteger(correctCount) || correctCount < 0 || correctCount > 9)) {
      throw new Error('Invalid challenge participant')
    }
    const durationMs = entry.duration_ms === undefined ? undefined : entry.duration_ms
    if (durationMs !== undefined && (typeof durationMs !== 'number' || !Number.isSafeInteger(durationMs) || durationMs < 0)) {
      throw new Error('Invalid challenge participant')
    }
    const filledCount = entry.filled_count === undefined ? undefined : entry.filled_count
    if (filledCount !== undefined && (typeof filledCount !== 'number' || !Number.isSafeInteger(filledCount) || filledCount < 0 || filledCount > 9)) {
      throw new Error('Invalid challenge participant')
    }
    return {
      id: entry.id,
      playerName: entry.player_name.trim(),
      isHost: entry.is_host,
      isSelf: entry.is_self,
      joinedAt: entry.joined_at,
      ...(filledCount !== undefined ? { filledCount } : {}),
      finished: entry.finished,
      ...(won !== undefined ? { won } : {}),
      ...(correctCount !== undefined ? { correctCount } : {}),
      ...(durationMs !== undefined ? { durationMs } : {}),
    }
  })
  const startedAt = typeof value.started_at === 'string' && value.started_at.trim() ? value.started_at : undefined
  const rematchCode = isChallengeCode(value.rematch_code) ? value.rematch_code : undefined
  const board = value.status === 'started' && value.board !== undefined && value.board !== null
    ? publicBoard(value.board, theme, true)
    : undefined
  return {
    code: value.code,
    theme,
    difficulty: value.difficulty,
    status: value.status,
    ...(startedAt ? { startedAt } : {}),
    ...(rematchCode ? { rematchCode } : {}),
    ...(board ? { board } : {}),
    participants,
    joined: value.joined,
    expiresAt: value.expires_at,
  }
}

export function publicAchievements(value: unknown, theme: GameTheme): AchievementsResponse {
  if (!record(value) || value.theme !== theme || !Array.isArray(value.groups) || value.groups.length > 50) {
    throw new Error('Invalid achievements payload')
  }
  const groups: GroupAchievement[] = value.groups.map(item => {
    if (!record(item)
      || typeof item.slug !== 'string' || !/^[a-z0-9-]{1,80}$/.test(item.slug)
      || typeof item.label !== 'string' || !item.label.trim() || item.label.length > 120
      || typeof item.unlocked !== 'number' || !Number.isSafeInteger(item.unlocked) || item.unlocked < 0
      || typeof item.total !== 'number' || !Number.isSafeInteger(item.total) || item.total < 0
      || typeof item.completed !== 'boolean') {
      throw new Error('Invalid achievement entry')
    }
    return {
      slug: item.slug,
      label: item.label.trim(),
      unlocked: Math.min(item.unlocked, item.total),
      total: item.total,
      completed: item.completed,
    }
  })
  return { theme, groups }
}

export function normalizeLeagueName(value: unknown): string | null {
  if (typeof value !== 'string') return null
  if (DISALLOWED_NAME_CHARS.test(value) || EXCESSIVE_COMBINING.test(value)) return null
  const normalized = value.trim().replace(/\s+/g, ' ')
  const runes = Array.from(normalized)
  if (runes.length < 2 || runes.length > 60) return null
  if (!runes.some(ch => !/\s/u.test(ch) && !/[\p{Mn}\p{Me}]/u.test(ch))) return null
  return normalized
}

const isCorrectCount = (value: unknown): value is number =>
  typeof value === 'number' && Number.isSafeInteger(value) && value >= 0 && value <= 9

export function publicLeague(value: unknown): League {
  if (!record(value)
    || !isLeagueCode(value.code)
    || typeof value.name !== 'string' || !normalizeLeagueName(value.name)
    || !isGameTheme(value.theme)
    || !isLeagueDurationKind(value.duration_kind)
    || !isGameDate(value.window_start)
    || !isGameDate(value.window_end)
    || typeof value.joined !== 'boolean'
    || !Array.isArray(value.standings) || value.standings.length > 200
    || typeof value.created_at !== 'string' || !value.created_at.trim()) {
    throw new Error('Invalid league payload')
  }
  const standings: LeagueStanding[] = value.standings.map(entry => {
    if (!record(entry)
      || typeof entry.id !== 'number' || !Number.isSafeInteger(entry.id) || entry.id <= 0
      || typeof entry.player_name !== 'string' || !normalizePlayerName(entry.player_name)
      || typeof entry.is_self !== 'boolean'
      || typeof entry.points !== 'number' || !Number.isSafeInteger(entry.points) || entry.points < 0
      || typeof entry.wins !== 'number' || !Number.isSafeInteger(entry.wins) || entry.wins < 0) {
      throw new Error('Invalid league standing')
    }
    const avgDurationMs = entry.avg_duration_ms === undefined ? undefined : entry.avg_duration_ms
    if (avgDurationMs !== undefined && (typeof avgDurationMs !== 'number' || !Number.isSafeInteger(avgDurationMs) || avgDurationMs < 0)) {
      throw new Error('Invalid league standing')
    }
    const rawResults = entry.results === undefined ? [] : entry.results
    if (!Array.isArray(rawResults) || rawResults.length > 400) {
      throw new Error('Invalid league standing results')
    }
    const results: LeagueMemberResult[] = rawResults.map(item => {
      if (!record(item)
        || !isGameDate(item.play_date)
        || !isGameDifficulty(item.difficulty)
        || !isCorrectCount(item.correct)
        || typeof item.duration_ms !== 'number' || !Number.isSafeInteger(item.duration_ms) || item.duration_ms < 0) {
        throw new Error('Invalid league member result')
      }
      return { playDate: item.play_date, difficulty: item.difficulty, correct: item.correct, durationMs: item.duration_ms }
    })
    return {
      id: entry.id,
      playerName: entry.player_name.trim(),
      isSelf: entry.is_self,
      points: entry.points,
      wins: entry.wins,
      ...(avgDurationMs !== undefined ? { avgDurationMs } : {}),
      results,
    }
  })
  return {
    code: value.code,
    name: value.name.trim(),
    theme: value.theme,
    durationKind: value.duration_kind,
    windowStart: value.window_start,
    windowEnd: value.window_end,
    joined: value.joined,
    standings,
    createdAt: value.created_at,
  }
}

export function publicReview(value: unknown, theme: GameTheme): SessionReview {
  if (!record(value) || value.theme !== theme
    || (value.modality !== 'daily' && value.modality !== 'practice' && value.modality !== 'challenge')
    || !Array.isArray(value.examples) || value.examples.length !== 9) {
    throw new Error('Invalid review payload')
  }
  const examples = value.examples.map(list => {
    if (!Array.isArray(list) || list.length > 5 || !list.every(id => validEntityID(id, theme))) {
      throw new Error('Invalid review examples')
    }
    return list as string[]
  })
  let rarity: (CellRarity | null)[] | undefined
  if (value.rarity !== undefined) {
    if (!Array.isArray(value.rarity) || value.rarity.length !== 9) {
      throw new Error('Invalid review rarity')
    }
    rarity = value.rarity.map(entry => {
      if (entry === null) return null
      if (!record(entry)
        || !validEntityID(entry.entity_id, theme)
        || typeof entry.pick_count !== 'number' || !Number.isSafeInteger(entry.pick_count) || entry.pick_count <= 0
        || typeof entry.total_picks !== 'number' || !Number.isSafeInteger(entry.total_picks) || entry.total_picks < entry.pick_count
        || typeof entry.percentage !== 'number' || !Number.isSafeInteger(entry.percentage) || entry.percentage < 1 || entry.percentage > 100) {
        throw new Error('Invalid cell rarity')
      }
      return {
        entityId: entry.entity_id,
        pickCount: entry.pick_count,
        totalPicks: entry.total_picks,
        percentage: entry.percentage,
      }
    })
  }
  const betterThan = value.better_than
  if (betterThan !== undefined && (typeof betterThan !== 'number' || !Number.isSafeInteger(betterThan) || betterThan < 0 || betterThan > 100)) {
    throw new Error('Invalid review comparison')
  }
  return {
    theme,
    modality: value.modality,
    examples,
    ...(betterThan !== undefined ? { betterThan } : {}),
    ...(rarity ? { rarity } : {}),
  }
}

const BACKUP_ISO3_RE = /^[A-Z]{3}$/
const BACKUP_COUNTRY_CODE_RE = /^(?:[a-z]{2}(?:-[a-z]{3})?|[a-z]{4,24}(?:-[a-z]{2,24})*)$/
const isValidBackupCountryCode = (code: unknown): code is string =>
  typeof code === 'string' && code.length <= 32 && BACKUP_COUNTRY_CODE_RE.test(code)

function isSafeBackupText(value: string): boolean {
  return !DISALLOWED_NAME_CHARS.test(value)
}

export function isDailyStreak(value: unknown): value is DailyStreak {
  return record(value)
    && typeof value.current === 'number' && Number.isSafeInteger(value.current) && value.current >= 1
    && typeof value.best === 'number' && Number.isSafeInteger(value.best) && value.best >= value.current && value.best <= 99_999
    && isGameDate(value.last) && isCorrectCount(value.correct)
}

export function normalizeBackupPayload(value: unknown): BackupPayload {
  if (!record(value) || Object.keys(value).some(key => key !== 'passport' && key !== 'history' && key !== 'streak')) {
    throw new Error('Invalid backup payload')
  }
  if (!record(value.passport) || !Array.isArray(value.history)) {
    throw new Error('Invalid backup payload')
  }
  if (value.streak !== undefined && !isDailyStreak(value.streak)) {
    throw new Error('Invalid backup streak')
  }
  const passportEntries = Object.entries(value.passport)
  if (passportEntries.length > MAX_BACKUP_PASSPORT_ENTRIES || value.history.length > MAX_BACKUP_HISTORY_ENTRIES) {
    throw new Error('Invalid backup payload')
  }
  const passport: Record<string, BackupPassportEntry> = {}
  for (const [key, item] of passportEntries) {
    const id = key.trim().toUpperCase()
    if (!BACKUP_ISO3_RE.test(id) || id !== key || !record(item)) {
      throw new Error('Invalid backup passport entry')
    }
    if (typeof item.firstAt !== 'string' || !isGameDate(item.firstAt)) {
      throw new Error('Invalid backup passport entry')
    }
    if (typeof item.count !== 'number' || !Number.isSafeInteger(item.count) || item.count < 1 || item.count > 9999) {
      throw new Error('Invalid backup passport entry')
    }
    passport[id] = { firstAt: item.firstAt, count: item.count }
  }
  const history: BackupGame[] = value.history.map(item => {
    if (!record(item)
      || typeof item.id !== 'string' || item.id.length === 0 || item.id.length > 80 || !isSafeBackupText(item.id)
      || typeof item.date !== 'string' || !isGameDate(item.date)
      || typeof item.player !== 'string' || Array.from(item.player).length > 40 || !isSafeBackupText(item.player)
      || typeof item.seconds !== 'number' || !Number.isSafeInteger(item.seconds) || item.seconds < 0 || item.seconds > 1_000_000_000
      || typeof item.won !== 'boolean'
      || !Array.isArray(item.countries) || item.countries.length !== 9
      || !item.countries.every(isValidBackupCountryCode)) {
      throw new Error('Invalid backup game entry')
    }
    return {
      id: item.id,
      date: item.date,
      player: item.player,
      seconds: item.seconds,
      won: item.won,
      countries: [...item.countries],
    }
  })
  return { passport, history, ...(value.streak ? { streak: cleanStreak(value.streak) } : {}) }
}

const cleanStreak = ({ current, best, last, correct }: DailyStreak): DailyStreak => ({ current, best, last, correct })

export function buildBackupPayload(
  passport: Readonly<Record<string, BackupPassportEntry>>,
  history: readonly BackupGame[],
  streak?: DailyStreak | null,
): BackupPayload {
  const cleanPassport: Record<string, BackupPassportEntry> = {}
  for (const [rawKey, entry] of Object.entries(passport)) {
    const id = rawKey.trim().toUpperCase()
    const firstAt = entry.firstAt.slice(0, 10)
    if (!BACKUP_ISO3_RE.test(id) || !isGameDate(firstAt)) continue
    const count = Number.isSafeInteger(entry.count) && entry.count > 0 ? Math.min(entry.count, 9999) : 1
    cleanPassport[id] = { firstAt, count }
    if (Object.keys(cleanPassport).length >= MAX_BACKUP_PASSPORT_ENTRIES) break
  }
  const cleanHistory: BackupGame[] = []
  for (const item of history.slice(-MAX_BACKUP_HISTORY_ENTRIES)) {
    if (
      item.id.length === 0 || item.id.length > 80 || !isSafeBackupText(item.id)
      || !isGameDate(item.date)
      || Array.from(item.player).length > 40 || !isSafeBackupText(item.player)
      || !Number.isSafeInteger(item.seconds) || item.seconds < 0 || item.seconds > 1_000_000_000
      || item.countries.length !== 9
      || !item.countries.every(isValidBackupCountryCode)
    ) {
      continue
    }
    cleanHistory.push({
      id: item.id,
      date: item.date,
      player: item.player,
      seconds: item.seconds,
      won: item.won,
      countries: [...item.countries],
    })
  }
  return { passport: cleanPassport, history: cleanHistory, ...(isDailyStreak(streak) ? { streak: cleanStreak(streak) } : {}) }
}

export function publicBackupCreated(value: unknown): BackupCreated {
  if (!record(value) || !isBackupCode(value.code) || typeof value.expires_at !== 'string' || !value.expires_at.trim()) {
    throw new Error('Invalid backup response')
  }
  return {
    code: value.code,
    expiresAt: value.expires_at,
  }
}

export function publicBackupRecord(value: unknown): BackupRecord {
  if (!record(value) || !isBackupCode(value.code) || typeof value.expires_at !== 'string' || !value.expires_at.trim()) {
    throw new Error('Invalid backup response')
  }
  const payload = normalizeBackupPayload({ passport: value.passport, history: value.history, ...(value.streak ? { streak: value.streak } : {}) })
  return {
    code: value.code,
    ...payload,
    expiresAt: value.expires_at,
  }
}
