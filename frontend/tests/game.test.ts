import { describe, expect, test } from 'bun:test'
import catalog from '../app/utils/board-countries.json'
import { allCategoryHintKeys, buildShareText, categoryHintKey, computeDailyStreak, parseLocalBackup, pickNextFactId, rarestCellPick, reasoningHint, resolveChallengeDuel, serializeLocalBackup } from '../app/utils/game-rules'
import { isLocalBoardImage, optionImageCandidates, translateCategoryLabel } from '../app/utils/game-display'
import { countryAliases, countryName, normalizeCountry } from '../app/utils/countries'
import { assistants, isAssistantName } from '../app/utils/assistants'
import { locales, messages, translate } from '../app/i18n/messages'

describe('public game data', () => {
  test('catalog contains API identifiers, no local answer predicates', () => {
    expect(catalog.find(p => p.code === 'br')?.id).toBe('BRA')
    expect(new Set(catalog.map(p => p.id)).size).toBe(catalog.length)
    for (const country of catalog) {
      expect(country.id).toMatch(/^[A-Z]{3}$/)
      expect(Object.keys(country).sort()).toEqual(['capital','code','continent','flag','id','name'])
    }
  })
  test('board image resolution prefers local pixel assets and falls back to imageUrl', () => {
    expect(optionImageCandidates({ code: 'br', flag: true, imageUrl: 'https://flags.restcountries.com/v5/w160/br.png' }))
      .toEqual(['/images/board/br.png', 'https://flags.restcountries.com/v5/w160/br.png'])
    expect(optionImageCandidates({ code: 'bv', flag: false, imageUrl: 'https://flags.restcountries.com/v5/w160/bv.png' }))
      .toEqual(['https://flags.restcountries.com/v5/w160/bv.png'])
    expect(optionImageCandidates({ code: 'bv', flag: false })).toEqual([])
    expect(isLocalBoardImage('/images/board/br.png')).toBe(true)
    expect(isLocalBoardImage('https://flags.restcountries.com/v5/w160/br.png')).toBe(false)
  })
  test('hints use only the displayed row/column clues', () => {
    const rows = ['row 1','row 2','row 3'], columns = ['column 1','column 2','column 3']
    for (let cell = 0; cell < 9; cell++) {
      expect(reasoningHint(cell,0,rows,columns)[1]).toBe(rows[Math.floor(cell/3)])
      expect(reasoningHint(cell,1,rows,columns)[1]).toBe(columns[cell%3])
      expect(reasoningHint(cell,2,rows,columns)[1]).toBe('')
      expect(reasoningHint(cell,-1,rows,columns)[1]).toBe('')
    }
  })
  test('conceptual hints cover geography slugs without spoiling answers', () => {
    const slugs = [
      'africa','asia','europe','north-america','south-america','oceania',
      'english','french','spanish','arabic','portuguese','euro','us-dollar',
      'commonwealth','eu','nato','oecd','african-union','schengen','arab-league',
      'g20','opec','asean','brics','g7','caribbean','east-africa','west-africa',
      'western-asia','northern-europe','southeast-asia','southern-europe','polynesia',
      'monarchy','republic','federal-state','left-driving','right-driving',
      'landlocked','has-coast','north-hemisphere','south-hemisphere',
      'east-hemisphere','west-hemisphere','population-10m','population-under-10m',
      'area-500k','area-under-500k','borders-5-plus','borders-8-plus',
      'timezones-3-plus','timezones-5-plus','independent','non-independent',
      'un-member','not-un-member',
    ]
    for (const slug of slugs) {
      const first = categoryHintKey(slug, 0)
      const second = categoryHintKey(slug, 1)
      expect(first).toBeTruthy()
      expect(second).toBeTruthy()
      expect(first).not.toBe(second)
      for (const hint of [first!, second!]) {
        expect(hint).not.toMatch(/Kabul|Brasília|Brasil|Acertou|Tente de novo|combina com/i)
        expect(messages[hint]).toBeDefined()
      }
    }
    expect(allCategoryHintKeys().length).toBeGreaterThanOrEqual(slugs.length * 2)
    expect(categoryHintKey('defeated-flamengo-rj')).toBeNull()
  })
  test('daily streak and spoiler-free share text work reliably', () => {
    const stats = computeDailyStreak([
      { date: '2026-12-10', won: true },
      { date: '2026-12-11', won: true },
      { date: '2026-12-12', won: false },
      { date: '2026-12-14', won: true },
      { date: '2026-12-15', won: true },
    ], '2026-12-15')
    expect(stats).toEqual({ current: 2, best: 2, totalGames: 5, totalWins: 4, winRate: 80 })

    const share = buildShareText({
      title: 'GeoBingo',
      subtitle: '2026-12-15',
      cells: [true, true, false, true, true, true, true, true, true],
      timeText: '01:24',
      scoreText: '8/9',
      rarityAvg: 18,
      rarityLabel: 'Raridade média',
      url: 'https://geobingo.example',
    })
    expect(share).toContain('🟩🟩🟥')
    expect(share).toContain('8/9 · ⏱ 01:24 · ★ Raridade média: 18%')
    expect(share).not.toMatch(/Brasil|Brasília|Kabul/i)
  })
  test('fact rotation cycles without immediate repeats', () => {
    const first = pickNextFactId([10, 20, 30], [])
    expect(first).toEqual({ id: 10, nextSeen: [10] })
    const second = pickNextFactId([10, 20, 30], first!.nextSeen, first!.id)
    expect(second).toEqual({ id: 20, nextSeen: [10, 20] })
    const third = pickNextFactId([10, 20, 30], second!.nextSeen, second!.id)
    expect(third).toEqual({ id: 30, nextSeen: [10, 20, 30] })
    const wrapped = pickNextFactId([10, 20, 30], third!.nextSeen, third!.id)
    expect(wrapped).toEqual({ id: 10, nextSeen: [10] })
    expect(pickNextFactId([], [])).toBeNull()
  })
  test('1v1 challenge winner prefers higher correct count, breaking ties by fastest time', () => {
    const pending = resolveChallengeDuel([
      { id: 1, playerName: 'Lucas', isSelf: true, finished: true, correctCount: 8, durationMs: 40000 },
      { id: 2, playerName: 'Maria', isSelf: false, finished: false },
    ])
    expect(pending.state).toBe('pending')

    const byScore = resolveChallengeDuel([
      { id: 1, playerName: 'Lucas', isSelf: true, finished: true, correctCount: 8, durationMs: 90000 },
      { id: 2, playerName: 'Maria', isSelf: false, finished: true, correctCount: 7, durationMs: 30000 },
    ])
    expect(byScore.state).toBe('self-won')
    expect(byScore.winnerId).toBe(1)
    expect(byScore.reason).toBe('score')

    const byTime = resolveChallengeDuel([
      { id: 1, playerName: 'Lucas', isSelf: true, finished: true, correctCount: 8, durationMs: 55000 },
      { id: 2, playerName: 'Maria', isSelf: false, finished: true, correctCount: 8, durationMs: 42000 },
    ])
    expect(byTime.state).toBe('opponent-won')
    expect(byTime.winnerId).toBe(2)
    expect(byTime.reason).toBe('time')

    const draw = resolveChallengeDuel([
      { id: 1, playerName: 'Lucas', isSelf: true, finished: true, correctCount: 9, durationMs: 42000 },
      { id: 2, playerName: 'Maria', isSelf: false, finished: true, correctCount: 9, durationMs: 42000 },
    ])
    expect(draw.state).toBe('draw')
    expect(draw.winnerId).toBeNull()
  })
  test('rarest pick chooses lowest percentage then lowest pickCount', () => {
    expect(rarestCellPick(undefined)).toBeNull()
    expect(rarestCellPick([null, null])).toBeNull()
    expect(rarestCellPick([
      { entityId: 'BRA', pickCount: 8, totalPicks: 10, percentage: 80 },
      { entityId: 'SUR', pickCount: 2, totalPicks: 20, percentage: 10 },
      { entityId: 'GUY', pickCount: 1, totalPicks: 10, percentage: 10 },
      null,
    ])).toEqual({ entityId: 'GUY', pickCount: 1, totalPicks: 10, percentage: 10 })
  })
  test('local backup serializes and validates strictly on import', () => {
    const raw = serializeLocalBackup(
      { BRA: { firstAt: '2026-12-10', count: 3 } },
      [{ id: 'g1', date: '2026-12-10', player: 'Lucas', seconds: 42, won: true, countries: ['br', 'ar', 'uy', 'cl', 'pe', 'co', 'ec', 'bo', 'py'] }],
    )
    const parsed = parseLocalBackup(raw)
    expect(parsed).toEqual({
      passport: { BRA: { firstAt: '2026-12-10', count: 3 } },
      history: [{ id: 'g1', date: '2026-12-10', player: 'Lucas', seconds: 42, won: true, countries: ['br', 'ar', 'uy', 'cl', 'pe', 'co', 'ec', 'bo', 'py'] }],
    })
    expect(parseLocalBackup('not-json')).toBeNull()
    expect(parseLocalBackup(JSON.stringify({ version: 2 }))).toBeNull()
    expect(parseLocalBackup(JSON.stringify({ version: 1, passport: { invalid: { firstAt: '2026-12-10', count: 1 } }, history: [{ bad: true }] }))).toEqual({ passport: {}, history: [] })
  })
})
describe('languages and country identity', () => {
  test('every resource supports both translations and preserves parameters', () => {
    for (const [key, translations] of Object.entries(messages)) for (const text of translations) {
      expect(text.length).toBeGreaterThan(0)
      expect(text.match(/\{\w+\}/g)?.sort() || []).toEqual(key.match(/\{\w+\}/g)?.sort() || [])
    }
    expect(translate('en-US', '{count} de 9 respostas corretas.', { count: 7 })).toBe('7 of 9 answers correct.')
    for (const cat of ['País independente', 'Território não independente', 'Membro da ONU', 'Não é membro da ONU']) {
      expect(translate('en-US', cat)).not.toBe(cat)
      expect(translate('es-ES', cat)).not.toBe(cat)
    }
    expect(translateCategoryLabel({ slug: 'defeated-flamengo-rj', label: 'Venceu Flamengo' }, (k, v) => translate('en-US', k, v))).toBe('Defeated Flamengo')
    expect(translateCategoryLabel({ slug: 'defeated-river-plate-arg', label: 'Venceu River Plate (ARG)' }, (k, v) => translate('es-ES', k, v))).toBe('Venció a River Plate (ARG)')
  })
  test('search accepts all supported languages, aliases and accents', () => {
    const brazil = catalog.find(p => p.code === 'br')!
    expect(countryAliases(brazil).map(normalizeCountry)).toContain('brazil')
    expect(countryAliases(brazil).map(normalizeCountry)).toContain('brasil')
    const usa = catalog.find(p => p.code === 'us')!
    for (const term of ['USA', 'EUA', 'Estados Unidos', 'United States']) {
      expect(countryAliases(usa).some(value => normalizeCountry(value) === normalizeCountry(term))).toBe(true)
    }
    const nl = catalog.find(p => p.code === 'nl')!
    expect(countryAliases(nl).map(normalizeCountry)).toContain('holanda')
    const mm = catalog.find(p => p.code === 'mm')!
    expect(countryAliases(mm).map(normalizeCountry)).toContain('birmania')
    const gb = catalog.find(p => p.code === 'gb')!
    expect(countryAliases(gb).map(normalizeCountry)).toContain('inglaterra')
    for (const locale of locales) for (const country of catalog) expect(countryName(country.code, locale)).toBeTruthy()
  })
  test('assistants expose valid origin flags, translations and strict name guard', () => {
    expect(isAssistantName('Edson')).toBe(true)
    expect(isAssistantName('Guilherme')).toBe(true)
    expect(isAssistantName('toString')).toBe(false)
    expect(isAssistantName('unknown')).toBe(false)
    expect(isAssistantName(null)).toBe(false)
    for (const bird of Object.values(assistants)) {
      const origin = catalog.find(country => country.code === bird.originFlag)
      expect(origin?.flag).toBe(true)
      expect(messages[bird.species]).toBeDefined()
      expect(messages[bird.presentation]).toBeDefined()
      expect(messages[bird.description]).toBeDefined()
      expect(messages[bird.greeting]).toBeDefined()
    }
  })
})
