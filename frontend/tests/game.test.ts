import { describe, expect, test } from 'bun:test'
import catalog from '../app/utils/board-countries.json'
import { activeDailyStreak, allCategoryCriteriaKeys, allCategoryHintKeys, buildShareText, categoryCriteriaKey, categoryHintKey, computePassportProgress, difficultyBadgeTone, difficultyLabelKey, formatCountdown, mergeDailyStreak, pickNextFactId, rarestCellPick, reasoningHint, recordDailyStreak, resolveChallengeDuel } from '../app/utils/game-rules'
import { buildRichShareHtml, buildShareChannels, displayShareHost, formatLocaleShortDate, shareFilename } from '../app/utils/share'
import { isLocalBoardImage, optionImageCandidates, translateCategoryLabel } from '../app/utils/game-display'
import { countryAliases, countryName, normalizeCountry, wikipediaUrl } from '../app/utils/countries'
import { assistants, isAssistantName } from '../app/utils/assistants'
import { locales, messages, translate } from '../app/i18n/messages'

describe('public game data', () => {
  test('catalog contains API identifiers, no local answer predicates', () => {
    expect(catalog.length).toBe(258)
    expect(catalog.find(p => p.code === 'br')?.id).toBe('BRA')
    expect(catalog.find(p => p.code === 'gb-eng')?.id).toBe('ENG')
    expect(catalog.find(p => p.code === 'gb-sct')?.id).toBe('SCO')
    expect(catalog.find(p => p.code === 'gb-wls')?.id).toBe('WAL')
    expect(catalog.find(p => p.code === 'gb-nir')?.id).toBe('NIR')
    expect(catalog.find(p => p.code === 'abkhazia')?.id).toBe('XAB')
    expect(catalog.find(p => p.code === 'northern-cyprus')?.id).toBe('XNC')
    expect(catalog.find(p => p.code === 'somaliland')?.id).toBe('XSL')
    expect(catalog.find(p => p.code === 'south-ossetia')?.id).toBe('XSO')
    expect(new Set(catalog.map(p => p.id)).size).toBe(catalog.length)
    for (const country of catalog) {
      expect(country.id).toMatch(/^[A-Z]{3}$/)
      expect(Object.keys(country).sort()).toEqual(['capital','code','continent','flag','id','name'])
    }
  })
  test('board image resolution defaults to real flags and supports pixelated mode with fallbacks', () => {
    expect(optionImageCandidates({ code: 'br', flag: true, imageUrl: 'https://flags.restcountries.com/v5/w160/br.png' }))
      .toEqual(['https://flags.restcountries.com/v5/w160/br.png', '/images/board/br.png'])
    expect(optionImageCandidates({ code: 'br', flag: true, imageUrl: 'https://flags.restcountries.com/v5/w160/br.png' }, 'pixelated'))
      .toEqual(['/images/board/br.png', 'https://flags.restcountries.com/v5/w160/br.png'])
    expect(optionImageCandidates({ code: 'br', flag: true }))
      .toEqual(['/images/board/br.png'])
    expect(optionImageCandidates({ code: 'bv', flag: false, imageUrl: 'https://flags.restcountries.com/v5/w160/bv.png' }))
      .toEqual(['https://flags.restcountries.com/v5/w160/bv.png'])
    expect(optionImageCandidates({ code: 'bv', flag: false, imageUrl: 'https://flags.restcountries.com/v5/w160/bv.png' }, 'pixelated'))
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
      'un-member','not-un-member','flag-star','flag-cross','flag-green','flag-animal',
      'neighbor-brazil','neighbor-china','neighbor-france','neighbor-germany','neighbor-russia','no-land-border',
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
    // A loss keeps the streak, a missed day restarts it and older or repeated days change nothing.
    let streak = recordDailyStreak(null, '2026-12-10', 9)
    streak = recordDailyStreak(streak, '2026-12-11', 7)
    streak = recordDailyStreak(streak, '2026-12-12', 9)
    expect(streak).toEqual({ current: 3, best: 3, last: '2026-12-12', correct: 9 })
    expect(recordDailyStreak(streak, '2026-12-12', 2)).toBe(streak)
    expect(recordDailyStreak(streak, '2026-12-01', 9)).toBe(streak)
    expect(activeDailyStreak(streak, '2026-12-13')).toBe(3)
    expect(activeDailyStreak(streak, '2026-12-14')).toBe(0)
    streak = recordDailyStreak(streak, '2026-12-14', 8)
    expect(streak).toEqual({ current: 1, best: 3, last: '2026-12-14', correct: 8 })
    expect(mergeDailyStreak(streak, { current: 5, best: 6, last: '2026-12-13', correct: 9 })).toEqual({ ...streak, best: 6 })
    expect(mergeDailyStreak(null, streak)).toBe(streak)

    const lost = buildShareText({
      title: 'GeoBingo',
      subtitle: '15/12/2026',
      timeText: '02:34',
      scoreText: '8/9',
      cells: [true, true, false, true, true, true, true, true, true],
      url: 'https://geobingo.example',
    })
    expect(lost).toBe('GeoBingo · 15/12/2026\n8/9 · 02:34\n🟩🟩🟥\n🟩🟩🟩\n🟩🟩🟩\n\nhttps://geobingo.example')

    const won = buildShareText({
      title: 'GeoBingo',
      subtitle: '15/12/2026',
      timeText: '01:24',
      scoreText: '9/9',
      cells: Array(9).fill(true),
      rarityAvg: 18,
      rarityLabel: 'Raridade média',
      streakText: '3 dias seguidos',
      url: 'https://geobingo.example',
    })
    expect(won).toContain('9/9 · 01:24 · 3 dias seguidos · Raridade média: 18%')
    expect(won).not.toContain('🟥')
  })
  test('social share channels build valid spoiler-free links and filenames', () => {
    const url = 'https://geobingo.example/game?d=ABCD1234'
    const text = buildShareText({
      title: 'GeoBingo',
      subtitle: 'Desafio #ABCD1234',
      timeText: '01:12',
      scoreText: '9/9',
      cells: Array(9).fill(true),
      url,
    })
    const channels = buildShareChannels({ text, url, title: 'GeoBingo', emailLabel: 'E-mail' })
    expect(channels.map(c => c.id)).toEqual(['whatsapp', 'linkedin', 'facebook', 'x', 'telegram', 'bluesky', 'email'])

    const whatsapp = channels.find(c => c.id === 'whatsapp')!
    expect(whatsapp.href).toStartWith('https://api.whatsapp.com/send?text=')
    expect(decodeURIComponent(whatsapp.href.split('text=')[1]!)).toBe(text)

    const linkedin = channels.find(c => c.id === 'linkedin')!
    expect(linkedin.href).toBe(`https://www.linkedin.com/sharing/share-offsite/?url=${encodeURIComponent(url)}`)
    expect(linkedin.copiesTextFirst).toBe(true)

    const facebook = channels.find(c => c.id === 'facebook')!
    expect(facebook.href).toBe(`https://www.facebook.com/sharer/sharer.php?u=${encodeURIComponent(url)}`)
    expect(facebook.copiesTextFirst).toBe(true)

    const x = channels.find(c => c.id === 'x')!
    const xUrl = new URL(x.href)
    expect(xUrl.searchParams.get('url')).toBe(url)
    expect(xUrl.searchParams.get('text')).not.toContain(url)

    const telegram = channels.find(c => c.id === 'telegram')!
    const tgUrl = new URL(telegram.href)
    expect(tgUrl.searchParams.get('url')).toBe(url)
    expect(tgUrl.searchParams.get('text')).not.toContain(url)

    const bluesky = channels.find(c => c.id === 'bluesky')!
    expect(new URL(bluesky.href).searchParams.get('text')).toBe(text)

    const email = channels.find(c => c.id === 'email')!
    expect(email.href).toStartWith('mailto:?subject=GeoBingo&body=')
    expect(email.isEmail).toBe(true)

    const noUrlChannels = buildShareChannels({ text: 'GeoBingo 9/9', title: 'GeoBingo', emailLabel: 'Email' })
    expect(noUrlChannels.map(c => c.id)).toEqual(['whatsapp', 'x', 'telegram', 'bluesky', 'email'])

    expect(displayShareHost('https://geobingo.example/')).toBe('geobingo.example')
    expect(displayShareHost(url)).toBe('geobingo.example')
    expect(shareFilename('GeoBingo · Brasileirão', 'Desafio #AB12')).toBe('geobingo-brasileirao-desafio-ab12.png')
    expect(shareFilename('GeoBingo', '2026-12-23')).toBe('geobingo-2026-12-23.png')
    expect(formatLocaleShortDate('2026-12-23', 'pt-BR')).toBe('23/12/2026')
    expect(formatLocaleShortDate('2026-12-23', 'en-US')).toBe('12/23/2026')
    expect(formatLocaleShortDate('2026-12-23', 'es-ES')).toBe('23/12/2026')
    expect(formatLocaleShortDate('Treino', 'pt-BR')).toBe('Treino')

    const html = buildRichShareHtml('Venci & jogue!\n<script>\n\nhttps://geobingo.example', 'data:image/png;base64,AAA=', 'GeoBingo "Card"')
    expect(html).toContain('<p>Venci &amp; jogue!</p>')
    expect(html).toContain('<p>&lt;script&gt;</p>')
    expect(html).toContain('<a href="https://geobingo.example">https://geobingo.example</a>')
    expect(html).toContain('<img src="data:image/png;base64,AAA=" alt="GeoBingo &quot;Card&quot;" width="600" height="315" />')
    expect(html).not.toContain('<script>')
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
  test('passport progress picks closest unfinished continent and criteria stay translated', () => {
    const sampleCatalog = [
      { id: 'BRA', continent: 'América do Sul' },
      { id: 'ARG', continent: 'América do Sul' },
      { id: 'FRA', continent: 'Europa' },
      { id: 'DEU', continent: 'Europa' },
      { id: 'ESP', continent: 'Europa' },
      { id: 'ATA', continent: 'Antártida' },
    ]
    const progress = computePassportProgress(sampleCatalog, new Set(['ATA', 'BRA']))
    expect(progress.totalUnlocked).toBe(2)
    expect(progress.continents.find(c => c.continent === 'Antártida')?.completed).toBe(true)
    expect(progress.suggestedGoal).toEqual({ continent: 'América do Sul', remaining: 1, unlocked: 1, total: 2 })

    const criteriaKeys = allCategoryCriteriaKeys()
    expect(criteriaKeys.length).toBeGreaterThanOrEqual(10)
    for (const key of criteriaKeys) {
      expect(messages[key]).toBeDefined()
    }
    expect(categoryCriteriaKey('north-hemisphere')).toBeTruthy()
    expect(categoryCriteriaKey('un-member')).toBeTruthy()
    expect(categoryCriteriaKey('brazil')).toBeNull()

    expect(difficultyBadgeTone('easy')).toBe('success')
    expect(difficultyBadgeTone('medium')).toBe('warning')
    expect(difficultyBadgeTone('hard')).toBe('danger')
    expect(difficultyLabelKey('easy')).toBe('Fácil')
    expect(difficultyLabelKey('medium')).toBe('Média')
    expect(difficultyLabelKey('hard')).toBe('Difícil')
    expect(difficultyLabelKey('any')).toBeNull()

    expect(formatCountdown(3_661_000)).toBe('01:01:01')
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
    const wales = catalog.find(p => p.code === 'gb-wls')!
    expect(countryName(wales.code, 'pt-BR')).toBe('País de Gales')
    expect(countryName(wales.code, 'en-US')).toBe('Wales')
    expect(countryName(wales.code, 'es-ES')).toBe('Gales')
    expect(countryAliases(wales).map(normalizeCountry)).toContain('cymru')
    const abkhazia = catalog.find(p => p.code === 'abkhazia')!
    expect(countryName(abkhazia.code, 'pt-BR')).toBe('Abecásia')
    expect(countryName(abkhazia.code, 'en-US')).toBe('Abkhazia')
    expect(countryName(abkhazia.code, 'es-ES')).toBe('Abjasia')
    for (const locale of locales) for (const country of catalog) expect(countryName(country.code, locale)).toBeTruthy()
    expect(wikipediaUrl('Brasil', 'pt-BR', 'https://en.wikipedia.org/wiki/Brazil')).toBe('https://pt.wikipedia.org/wiki/Special:Search?search=Brasil')
    expect(wikipediaUrl('Brasil', 'es-ES', 'https://en.wikipedia.org/wiki/Brazil')).toBe('https://es.wikipedia.org/wiki/Special:Search?search=Brasil')
    expect(wikipediaUrl('Brazil', 'en-US', 'https://en.wikipedia.org/wiki/Brazil')).toBe('https://en.wikipedia.org/wiki/Brazil')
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
