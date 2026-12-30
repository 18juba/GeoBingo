import { expect, test } from 'bun:test'
import { buildBackupPayload, isBackupCode, isChallengeCode, isFunnelEvent, isGameDate, isLeagueCode, isSessionSlot, normalizeBackupPayload, normalizeLeagueName, normalizePlayerName, publicAchievements, publicBackupCreated, publicBackupRecord, publicBoard, publicChallenge, publicDailyStatus, publicFacts, publicLeague, publicResult, publicReview, sessionSlot, submissionMatrix } from '../shared/game-contract'
import { safeEntityImage } from '../server/utils/game-session'
import { isAllowedGameAPIPath, msUntilNextDay, resolveClientIP } from '../server/utils/game-api'
const category = { slug: 'europe', label: 'Europa', group_key: 'continent', rule_type: 'secret', rule_value: 'hidden', candidates: ['AAA'] }
test('board projection never exposes internal rules or solutions', () => {
  const result = publicBoard({ theme:'geography',play_date:'2000-01-01T00:00:00Z',rows:Array(3).fill(category),columns:Array(3).fill(category),connection:'secret' })
  expect(result.date).toBe('2000-01-01')
  expect(Object.keys(result).sort()).toEqual(['columns','date','rows'])
  expect(Object.keys(result.rows[0]!).sort()).toEqual(['group','label','slug'])
  expect(JSON.stringify(result)).not.toMatch(/secret|hidden|candidates|connection/)
})
test('malformed boards and invalid dates are rejected', () => {
  for (const date of ['2026-02-30','2026-13-01','today','../../health/ready','2000-01-01?url=http://elsewhere']) expect(isGameDate(date)).toBe(false)
  expect(isGameDate('2024-02-29')).toBe(true)
  expect(() => publicBoard({theme:'geography',play_date:'2000-01-01',rows:[],columns:[]})).toThrow()
})
test('submissions accept only a complete unique matrix of known ISO3 codes', () => {
  const values = ['BRA','AFG','URY','AGO','PRT','STP','ALB','DZA','AND']
  const ids = new Set(values)
  const matrix = [values.slice(0,3),values.slice(3,6),values.slice(6,9)]
  expect(submissionMatrix({matrix},ids)).toEqual(matrix)
  for (const body of [{matrix, url:'http://elsewhere'}, {matrix:[['BRA']]}, {matrix:Array(3).fill(['BRA','BRA','BRA'])}, {matrix:[['XXX',...matrix[0]!.slice(1)],...matrix.slice(1)]}]) expect(() => submissionMatrix(body,ids)).toThrow()
})
test('partial or inconsistent results cannot be rendered', () => {
  expect(() => publicResult(true,Array(9).fill(false))).toThrow()
  expect(() => publicResult(false,[true])).toThrow()
  expect(() => publicResult(false,Array(9).fill('false'))).toThrow()
  expect(publicResult(false,[false,...Array(8).fill(true)]).won).toBe(false)
})
test('player names normalize whitespace and reject control or invisible abuse', () => {
  expect(normalizePlayerName('  Lucas   Silva  ')).toBe('Lucas Silva')
  expect(normalizePlayerName('João Café')).toBe('João Café')
  for (const bad of ['', '   ', 'a'.repeat(41), 'Lucas\nAdmin', 'Lucas\u200BSilva', '\u3164', '\u2800', 'A\u0301\u0302\u0303', '\u0301']) {
    expect(normalizePlayerName(bad)).toBeNull()
  }
})
test('entity image URLs allow only local images and documented HTTPS flag CDNs', () => {
  expect(safeEntityImage('/images/clubs/palmeiras.png')).toBe('/images/clubs/palmeiras.png')
  expect(safeEntityImage('https://flags.restcountries.com/v5/w160/br.png')).toBe('https://flags.restcountries.com/v5/w160/br.png')
  expect(safeEntityImage('https://flags.restcountries.com/v5/w160/gb-eng.png')).toBe('https://flags.restcountries.com/v5/w160/gb-eng.png')
  expect(safeEntityImage('https://flags.restcountries.com/v5/w160/northern-cyprus.png')).toBe('https://flags.restcountries.com/v5/w160/northern-cyprus.png')
  expect(safeEntityImage('https://flags.restcountries.com/v5/w160/abkhazia.png')).toBe('https://flags.restcountries.com/v5/w160/abkhazia.png')
  expect(safeEntityImage('https://flagcdn.com/np.svg')).toBe('https://flagcdn.com/np.svg')
  expect(safeEntityImage('https://flagcdn.com/w160/ar.png')).toBe('https://flagcdn.com/w160/ar.png')
  for (const bad of [
    null,
    undefined,
    '',
    '/images/../secret.png',
    'http://flags.restcountries.com/v5/w160/br.png',
    'https://untrusted.invalid/fixture.png',
    'https://flags.restcountries.com.evil/v5/w160/br.png',
    'https://flags.restcountries.com/v5/w160/br.png?x=1',
    'https://flags.restcountries.com:8443/v5/w160/br.png',
    'https://user:pass@flags.restcountries.com/v5/w160/br.png',
    'https://flags.restcountries.com/v5/w160/../svg/br.svg',
    'https://flagcdn.com/bra.png',
  ]) {
    expect(safeEntityImage(bad)).toBeUndefined()
  }
})
test('facts projection strips extra fields and rejects malformed payloads', () => {
  const projected = publicFacts({
    theme: 'geography',
    locale: 'pt-BR',
    facts: {
      BRA: [{ id: 1, entity_id: 'BRA', category: 'capital', fact_text: 'Brasília é a capital.', source: 'derived', spoiler_tags: ['secret'] }],
    },
  }, 'geography', 'pt-BR')
  expect(projected.facts.BRA).toEqual([{ id: 1, entityId: 'BRA', category: 'capital', text: 'Brasília é a capital.', source: 'derived' }])
  expect(() => publicFacts({ theme: 'geography', locale: 'en-US', facts: {} }, 'geography', 'pt-BR')).toThrow()
  expect(() => publicFacts({
    theme: 'geography',
    locale: 'pt-BR',
    facts: { BRA: [{ id: 1, entity_id: 'ARG', category: 'capital', fact_text: 'Mismatch', source: 'derived' }] },
  }, 'geography', 'pt-BR')).toThrow()
})
test('challenge and review projections enforce schemas and strip private fields', () => {
  expect(isChallengeCode('ABCD2345')).toBe(true)
  expect(isChallengeCode('bad-code!')).toBe(false)
  const waitingChallenge = publicChallenge({
    code: 'ABCD2345',
    theme: 'geography',
    difficulty: 'medium',
    status: 'waiting',
    joined: true,
    participant_token: 'f'.repeat(64),
    participants: [
      { id: 1, player_name: 'Lucas', is_host: true, is_self: true, joined_at: '2026-12-15T12:00:00Z', filled_count: 4, finished: false },
    ],
    expires_at: '2026-12-22T00:00:00Z',
    snapshot: 'secret',
    board: { theme: 'geography', rows: Array(3).fill(category), columns: Array(3).fill(category) },
  }, 'geography')
  expect(waitingChallenge.code).toBe('ABCD2345')
  expect(waitingChallenge.status).toBe('waiting')
  expect(waitingChallenge.board).toBeUndefined()
  expect(waitingChallenge.participants).toHaveLength(1)
  expect(waitingChallenge.participants[0]?.filledCount).toBe(4)
  expect(JSON.stringify(waitingChallenge)).not.toMatch(/secret|snapshot|hidden|participant_token|ffffff/)

  const startedChallenge = publicChallenge({
    code: 'ABCD2345',
    theme: 'geography',
    difficulty: 'medium',
    status: 'started',
    started_at: '2026-12-15T12:01:00Z',
    joined: true,
    participants: [
      { id: 1, player_name: 'Lucas', is_host: true, is_self: true, joined_at: '2026-12-15T12:00:00Z', finished: true, won: true, correct_count: 9, duration_ms: 42000 },
      { id: 2, player_name: 'Maria', is_host: false, is_self: false, joined_at: '2026-12-15T12:00:30Z', finished: false },
    ],
    expires_at: '2026-12-22T00:00:00Z',
    board: { theme: 'geography', rows: Array(3).fill(category), columns: Array(3).fill(category) },
  })
  expect(startedChallenge.theme).toBe('geography')
  expect(startedChallenge.status).toBe('started')
  expect(startedChallenge.board?.rows).toHaveLength(3)
  expect(startedChallenge.participants[0]?.correctCount).toBe(9)

  const review = publicReview({
    theme: 'geography',
    modality: 'daily',
    examples: Array.from({ length: 9 }, () => ['BRA', 'ARG']),
    rarity: [
      { entity_id: 'BRA', pick_count: 2, total_picks: 10, percentage: 20 },
      null, null, null, null, null, null, null, null,
    ],
    better_than: 72,
  }, 'geography')
  expect(review.betterThan).toBe(72)
  expect(review.examples[0]).toEqual(['BRA', 'ARG'])
  expect(review.rarity?.[0]).toEqual({ entityId: 'BRA', pickCount: 2, totalPicks: 10, percentage: 20 })
  expect(() => publicReview({ theme: 'geography', modality: 'daily', examples: [['BRA']] }, 'geography')).toThrow()
  expect(() => publicReview({
    theme: 'geography',
    modality: 'daily',
    examples: Array.from({ length: 9 }, () => ['BRA']),
    rarity: [{ entity_id: 'BRA', pick_count: 15, total_picks: 10, percentage: 150 }, ...Array(8).fill(null)],
  }, 'geography')).toThrow()
})
test('BFF upstream path allowlist permits passport facts, review, and challenges while blocking traversal', () => {
  const token = 'a'.repeat(64)
  for (const ok of [
    '/health/live',
    '/themes/geography/entities',
    '/themes/geography/facts?locale=pt-BR&ids=ZAF',
    '/themes/geography/facts?locale=en-US&ids=BRA,ARG,ZAF',
    '/themes/geography/challenges',
    '/themes/geography/challenges/ABCD2345',
    '/themes/geography/challenges/ABCD2345/join',
    '/themes/geography/challenges/ABCD2345/start',
    '/themes/geography/challenges/ABCD2345/rematch',
    '/themes/geography/challenges/ABCD2345/progress',
    '/themes/geography/achievements',
    '/themes/geography/daily/today',
    '/themes/geography/leagues',
    '/themes/geography/daily/today/leaderboard',
    '/themes/geography/daily/2026-12-15/leaderboard',
    '/challenges/ABCD2345',
    '/challenges/ABCD2345/join',
    '/challenges/ABCD2345/start',
    '/challenges/ABCD2345/rematch',
    '/challenges/ABCD2345/progress',
    '/leagues/LEAG2345',
    '/leagues/LEAG2345/join',
    '/metrics/events',
    '/reminders',
    '/reminders/key',
    '/reminders/cancel',
    '/backups',
    '/backups/ABCD2345',
    `/sessions/${token}/review`,
    `/sessions/${token}/facts?locale=es-ES&entity_id=ZAF`,
    `/sessions/${token}/preview-facts?locale=pt-BR&entity_id=BRA`,
  ]) {
    expect(isAllowedGameAPIPath(ok)).toBe(true)
  }
  for (const bad of [
    '/themes/geography/facts?locale=fr-FR&ids=ZAF',
    '/themes/geography/facts?locale=pt-BR&ids=',
    '/themes/geography/challenges/bad-code',
    '/themes/geography/challenges/../../health/live',
    '/leagues/LEAG2345/record',
    '/reminders/other',
    '/backups/bad-code',
    '/backups/../../health/live',
    `/sessions/${token}/admin`,
  ]) {
    expect(isAllowedGameAPIPath(bad)).toBe(false)
  }
})
test('backup contract validates payloads and projects server responses strictly', () => {
  expect(isBackupCode('ABCD2345')).toBe(true)
  expect(isBackupCode('bad-code')).toBe(false)
  const game = { id: 'g1', date: '2026-12-10', player: 'Lucas', seconds: 42, won: true, countries: ['br', 'gb-eng', 'northern-cyprus', 'cl', 'pe', 'co', 'ec', 'bo', 'py'] }
  const built = buildBackupPayload(
    { bra: { firstAt: '2026-12-10T15:30:00Z', count: 3 }, invalid: { firstAt: '2026-12-10', count: 1 } },
    [game, { ...game, id: 'bad', countries: ['BR'] }],
  )
  expect(built).toEqual({ passport: { BRA: { firstAt: '2026-12-10', count: 3 } }, history: [game] })
  expect(normalizeBackupPayload(built)).toEqual(built)
  const streak = { current: 3, best: 5, last: '2026-12-10', correct: 8 }
  const withStreak = buildBackupPayload({}, [], streak)
  expect(withStreak).toEqual({ passport: {}, history: [], streak })
  expect(normalizeBackupPayload(withStreak)).toEqual(withStreak)
  expect(publicBackupRecord({ code: 'ABCD2345', ...withStreak, expires_at: '2026-12-20T00:00:00Z' }).streak).toEqual(streak)
  for (const bad of [{ ...streak, current: 6 }, { ...streak, last: '2026-02-30' }, { ...streak, correct: 10 }]) {
    expect(() => normalizeBackupPayload({ passport: {}, history: [], streak: bad })).toThrow()
  }
  expect(() => normalizeBackupPayload({ passport: { bra: { firstAt: '2026-12-10', count: 1 } }, history: [] })).toThrow()
  expect(() => normalizeBackupPayload({ passport: {}, history: [], extra: true })).toThrow()
  expect(() => normalizeBackupPayload({ passport: {}, history: [{ ...game, seconds: -1 }] })).toThrow()
  expect(publicBackupCreated({ code: 'ABCD2345', expires_at: '2026-12-20T00:00:00Z', extra: 'hidden' })).toEqual({
    code: 'ABCD2345',
    expiresAt: '2026-12-20T00:00:00Z',
  })
  expect(publicBackupRecord({ code: 'ABCD2345', ...built, expires_at: '2026-12-20T00:00:00Z', extra: 'hidden' })).toEqual({
    code: 'ABCD2345',
    ...built,
    expiresAt: '2026-12-20T00:00:00Z',
  })
  expect(() => publicBackupRecord({ code: 'bad', passport: {}, history: [], expires_at: '2026-12-20T00:00:00Z' })).toThrow()
})
test('resolveClientIP resists X-Forwarded-For spoofing and ignores proxy headers when untrusted', () => {
  expect(resolveClientIP({ forwardedFor: '198.51.100.1, 203.0.113.7' }, '172.18.0.5', false)).toBe('172.18.0.5')
  expect(resolveClientIP({ realIP: '198.51.100.42' }, '172.18.0.5', false)).toBe('172.18.0.5')
  expect(resolveClientIP({ forwardedFor: '198.51.100.1, 203.0.113.7' }, '172.18.0.5', true)).toBe('203.0.113.7')
  expect(resolveClientIP({ realIP: '198.51.100.42', forwardedFor: '203.0.113.7' }, '172.18.0.5', true)).toBe('198.51.100.42')
  expect(resolveClientIP({ realIP: 'invalid', forwardedFor: '203.0.113.7, not-an-ip' }, '172.18.0.5', true)).toBe('203.0.113.7')
})
test('daily status, rematch, achievements, leagues and funnel metrics contracts stay strict', () => {
  expect(publicDailyStatus({ theme: 'geography', play_date: '2026-12-30T00:00:00Z', difficulty: 'medium', rows: ['secret'] }, 5000, 'geography')).toEqual({
    date: '2026-12-30',
    difficulty: 'medium',
    nextInMs: 5000,
  })
  expect(publicBoard({ theme: 'geography', play_date: '2026-12-30T00:00:00Z', difficulty: 'hard', rows: Array(3).fill(category), columns: Array(3).fill(category) }).difficulty).toBe('hard')

  const rematched = publicChallenge({
    code: 'ABCD2345',
    theme: 'geography',
    difficulty: 'easy',
    status: 'started',
    rematch_code: 'REMA2345',
    joined: true,
    participants: [],
    expires_at: '2026-12-31T00:00:00Z',
  })
  expect(rematched.rematchCode).toBe('REMA2345')

  expect(publicAchievements({
    theme: 'geography',
    groups: [{ slug: 'nato', label: 'OTAN', unlocked: 3, total: 32, completed: false, members: ['USA'] }],
  }, 'geography')).toEqual({
    theme: 'geography',
    groups: [{ slug: 'nato', label: 'OTAN', unlocked: 3, total: 32, completed: false }],
  })

  expect(isLeagueCode('LEAG2345')).toBe(true)
  expect(normalizeLeagueName('  Geo   Club  ')).toBe('Geo Club')
  expect(normalizeLeagueName('A')).toBeNull()
  const league = publicLeague({
    code: 'LEAG2345',
    name: 'Geo Club',
    theme: 'geography',
    duration_kind: '7d',
    window_start: '2026-12-24',
    window_end: '2026-12-30',
    joined: true,
    member_token: 'secret-token',
    standings: [{
      id: 1,
      player_name: 'Lucas',
      is_self: true,
      points: 17,
      wins: 1,
      avg_duration_ms: 52000,
      results: [{ play_date: '2026-12-30', difficulty: 'medium', correct: 8, duration_ms: 45000 }],
    }],
    created_at: '2026-12-24T10:00:00Z',
  })
  expect(league.durationKind).toBe('7d')
  expect(league.standings[0]?.points).toBe(17)
  expect(league.standings[0]?.results).toEqual([{ playDate: '2026-12-30', difficulty: 'medium', correct: 8, durationMs: 45000 }])
  expect(JSON.stringify(league)).not.toMatch(/secret-token|member_token/)

  expect(isFunnelEvent('session_started')).toBe(true)
  expect(isFunnelEvent('pwa_installed')).toBe(true)
  expect(isFunnelEvent('reminder_enabled')).toBe(true)
  expect(isFunnelEvent('evil_event')).toBe(false)
})
test('each session belongs to one slot, so a practice never replaces the daily board', () => {
  expect(sessionSlot({ modality: 'daily', official: true })).toBe('daily')
  expect(sessionSlot({ modality: 'daily', official: false })).toBe('practice')
  expect(sessionSlot({ modality: 'practice', official: false })).toBe('practice')
  expect(sessionSlot({ modality: 'challenge', official: false })).toBe('challenge')
  expect(isSessionSlot('daily')).toBe(true)
  expect(isSessionSlot('resume')).toBe(false)
})
test('the next board countdown follows the game time zone', () => {
  const now = new Date('2026-12-31T02:59:50Z')
  expect(msUntilNextDay('America/Sao_Paulo', now)).toBe(10_000)
  expect(msUntilNextDay('UTC', now)).toBe(21 * 3_600_000 + 10_000)
})
