import { test } from 'node:test'
import assert from 'node:assert/strict'
import { createRequire } from 'node:module'

const require = createRequire(import.meta.url)
const base = process.env.TEST_BASE_URL || 'http://127.0.0.1:3015'
const upstream = process.env.TEST_UPSTREAM_URL || 'http://127.0.0.1:8080'
const fixture = async (path, body) => {
  const response = await fetch(upstream + '/__test/' + path, body === undefined ? undefined : { method: 'POST', body: JSON.stringify(body) })
  return response.json()
}
const post = (body, headers = {}) => ({ method: 'POST', headers: { 'content-type': 'application/json', ...headers }, body: typeof body === 'string' ? body : JSON.stringify(body) })
const sessionUrl = base + '/api/game/session'
const setCookies = response => response.headers.getSetCookie()
const cookieHeader = response => setCookies(response).map(value => value.split(';')[0]).join('; ')

test('sessions isolate credentials and project only game data; archives only load dates', async () => {
  await fixture('reset', {})
  assert.equal((await fetch(sessionUrl)).status, 404)
  assert.equal((await fetch(sessionUrl, post({ modality: 'daily', date: '2999-01-01' }))).status, 400)
  assert.equal((await fetch(sessionUrl + '?theme=invalid', post({ modality: 'daily' }))).status, 400)
  const response = await fetch(sessionUrl, post({ modality: 'daily' }, { cookie: 'browser-private=1', authorization: 'Bearer browser-private' }))
  assert.equal(response.status, 200)
  assert.equal(response.headers.get('cache-control'), 'no-store')
  const issued = setCookies(response)
  assert.deepEqual(issued.map(value => value.split('=')[0]).sort(), ['geobingo-player', 'geobingo-session-geography-daily'])
  assert.ok(issued.every(value => /HttpOnly; SameSite=Strict/.test(value)))
  const session = await response.json()
  assert.equal(session.official, true)
  assert.deepEqual(Object.keys(session.board).sort(), ['columns', 'date', 'rows'])
  assert.deepEqual(Object.keys(session.board.rows[0]).sort(), ['group', 'label', 'slug'])
  assert.doesNotMatch(JSON.stringify(session), /fixture-only|rule_type|rule_value|created_at|candidates/)
  assert.ok(issued.every(value => !value.includes(session.match)))
  const dates = await (await fetch(base + '/api/game/boards/dates')).json()
  assert.ok(dates.dates.includes('2000-01-01'))
  assert.ok(!dates.dates.includes('2999-01-01'))
  const calls = await fixture('calls')
  assert.ok(calls.every(call => !call.cookie && !call.authorization))
  assert.equal((await fetch(base + '/api/game/boards/2000-01-01')).status, 404)
  const geoEntitiesRes = await fetch(base + '/api/game/entities?theme=geography')
  assert.equal(geoEntitiesRes.status, 200)
  const geoEntitiesPayload = await geoEntitiesRes.json()
  assert.equal(geoEntitiesPayload.entities.find(entity => entity.id === 'BRA')?.imageUrl, 'https://flags.restcountries.com/v5/w160/br.png')
  const entitiesRes = await fetch(base + '/api/game/entities?theme=football_brasileirao')
  assert.equal(entitiesRes.status, 200)
  const entitiesPayload = await entitiesRes.json()
  assert.equal(entitiesPayload.entities[0].imageUrl, '/images/clubs/palmeiras.png')
  assert.doesNotMatch(JSON.stringify(entitiesPayload), /untrusted\.invalid/)
  const homeRes = await fetch(base)
  assert.equal(homeRes.headers.get('x-frame-options'), 'DENY')
  assert.equal(homeRes.headers.get('x-content-type-options'), 'nosniff')
  assert.match(homeRes.headers.get('content-security-policy') || '', /frame-ancestors 'none'/)
  assert.doesNotMatch(await homeRes.text(), /gameApiBase|reportsDirectory|DATABASE_URL|appOrigin/)
  // /game renders dynamically with query params (no prerendered hydration mismatch).
  const gameHtml = await (await fetch(base + '/game?theme=football_brasileirao&session=daily')).text()
  assert.match(gameHtml, /Brasileirão/)

  // Passport public facts endpoint proxies strictly validated curated facts.
  const passportFactsRes = await fetch(base + '/api/game/facts?theme=geography&locale=pt-BR&ids=ZAF,BRA')
  assert.equal(passportFactsRes.status, 200)
  const passportFacts = await passportFactsRes.json()
  assert.equal(passportFacts.facts.ZAF.length, 2)
  assert.equal(passportFacts.facts.BRA.length, 2)

  // Friend challenge 1v1: theme is bound to code so GET/join/start need no ?theme= param.
  const challengeCreateRes = await fetch(base + '/api/game/challenges?theme=football_brasileirao', post({ difficulty: 'any', playerName: 'Host' }))
  assert.equal(challengeCreateRes.status, 200)
  const hostChallengeCookie = challengeCreateRes.headers.get('set-cookie')?.split(';')[0]
  assert.ok(hostChallengeCookie && hostChallengeCookie.startsWith('geobingo-challenge='))
  const createdChallenge = await challengeCreateRes.json()
  assert.match(createdChallenge.code, /^[A-Z0-9]{6,16}$/)
  assert.equal(createdChallenge.theme, 'football_brasileirao')
  assert.equal(createdChallenge.status, 'waiting')
  assert.equal(createdChallenge.joined, true)
  assert.equal(createdChallenge.board, undefined)
  assert.doesNotMatch(JSON.stringify(createdChallenge), /participant_token/)
  // Cannot start room with 1 player or create challenge session before room starts.
  assert.equal((await fetch(base + `/api/game/challenges/${createdChallenge.code}/start`, { method: 'POST', headers: { cookie: hostChallengeCookie } })).status, 409)
  assert.equal((await fetch(sessionUrl + '?theme=football_brasileirao', post({ modality: 'challenge', challenge_code: createdChallenge.code }, { cookie: hostChallengeCookie }))).status, 409)
  // Second player joins room by code alone (3rd rejected for 1v1); only host can start the match.
  const guestJoinRes = await fetch(base + `/api/game/challenges/${createdChallenge.code}/join`, post({ playerName: 'Guest' }))
  assert.equal(guestJoinRes.status, 200)
  const guestChallengeCookie = guestJoinRes.headers.get('set-cookie')?.split(';')[0]
  const joinedChallenge = await guestJoinRes.json()
  assert.equal(joinedChallenge.theme, 'football_brasileirao')
  assert.equal(joinedChallenge.participants.length, 2)
  assert.equal(joinedChallenge.board, undefined)
  assert.equal((await fetch(base + `/api/game/challenges/${createdChallenge.code}/join`, post({ playerName: 'Third' }))).status, 409)
  assert.equal((await fetch(base + `/api/game/challenges/${createdChallenge.code}/start`, { method: 'POST', headers: { cookie: guestChallengeCookie } })).status, 409)
  const startRes = await fetch(base + `/api/game/challenges/${createdChallenge.code}/start`, { method: 'POST', headers: { cookie: hostChallengeCookie } })
  assert.equal(startRes.status, 200)
  const startedChallenge = await startRes.json()
  assert.equal(startedChallenge.status, 'started')
  assert.equal(startedChallenge.theme, 'football_brasileirao')
  assert.equal(startedChallenge.board.rows.length, 3)
  const challengeGetRes = await fetch(base + `/api/game/challenges/${createdChallenge.code}`, { headers: { cookie: hostChallengeCookie } })
  assert.equal(challengeGetRes.status, 200)
  const challengeSessionRes = await fetch(sessionUrl + '?theme=football_brasileirao', post({ modality: 'challenge', challenge_code: createdChallenge.code }, { cookie: hostChallengeCookie }))
  assert.equal(challengeSessionRes.status, 200)
  const challengeSession = await challengeSessionRes.json()
  assert.equal(challengeSession.modality, 'challenge')
  assert.equal(challengeSession.challengeCode, createdChallenge.code)
  const progressRes = await fetch(base + `/api/game/challenges/${createdChallenge.code}/progress`, post({ filledCount: 5 }, { cookie: hostChallengeCookie }))
  assert.equal(progressRes.status, 200)
  const afterProgress = await (await fetch(base + `/api/game/challenges/${createdChallenge.code}`, { headers: { cookie: guestChallengeCookie } })).json()
  assert.equal(afterProgress.participants.find(p => p.isHost)?.filledCount, 5)
  const pastLbRes = await fetch(base + '/api/game/leaderboard?theme=geography&date=2000-01-01')
  assert.equal(pastLbRes.status, 200)
  assert.equal((await pastLbRes.json()).date, '2000-01-01')

  // Short-lived backup export/import codes enforce origin, content type, size, and strict schema.
  const backupPayload = {
    passport: { BRA: { firstAt: '2026-12-10', count: 2 } },
    history: [{ id: 'g1', date: '2026-12-10', player: 'Host', seconds: 35, won: true, countries: ['br', 'ar', 'uy', 'cl', 'pe', 'co', 'ec', 'bo', 'py'] }],
    streak: { current: 3, best: 5, last: '2026-12-10', correct: 8 },
  }
  assert.equal((await fetch(base + '/api/game/backups', post(backupPayload, { origin: 'https://untrusted.invalid' }))).status, 403)
  assert.equal((await fetch(base + '/api/game/backups', post(backupPayload, { 'content-type': 'text/plain' }))).status, 415)
  assert.equal((await fetch(base + '/api/game/backups', post({ passport: { bra: { firstAt: '2026-12-10', count: 1 } }, history: [] }))).status, 400)
  assert.equal((await fetch(base + '/api/game/backups', post(' '.repeat(65 * 1024)))).status, 413)
  const backupCreateRes = await fetch(base + '/api/game/backups', post(backupPayload))
  assert.equal(backupCreateRes.status, 200)
  const backupCreated = await backupCreateRes.json()
  assert.match(backupCreated.code, /^[A-Z0-9]{6,16}$/)
  assert.equal(typeof backupCreated.expiresAt, 'string')
  const backupReadRes = await fetch(base + `/api/game/backups/${backupCreated.code.toLowerCase()}`)
  assert.equal(backupReadRes.status, 200)
  const backupRead = await backupReadRes.json()
  assert.equal(backupRead.code, backupCreated.code)
  assert.deepEqual(backupRead.passport, backupPayload.passport)
  assert.deepEqual(backupRead.history, backupPayload.history)
  assert.deepEqual(backupRead.streak, backupPayload.streak)
  assert.equal((await fetch(base + '/api/game/backups/bad-code!')).status, 400)
  assert.equal((await fetch(base + '/api/game/backups/ZZZZ9999')).status, 404)
})

test('only full submissions bound to the current session return verdicts', async () => {
  await fixture('reset', {})
  const response = await fetch(sessionUrl, post({ modality: 'daily' }))
  const cookie = cookieHeader(response)
  const { match } = await response.json()
  const url = sessionUrl + '/submit?match=' + match
  const matrix = [['BRA', 'AFG', 'URY'], ['AGO', 'PRT', 'STP'], ['ALB', 'DZA', 'AND']]
  const submit = (body, headers = {}) => fetch(url, post(body, { cookie, ...headers }))
  assert.equal((await fetch(url, post({ matrix }))).status, 404)
  assert.equal((await submit({ matrix }, { origin: 'https://untrusted.invalid' })).status, 403)
  assert.equal((await submit({ matrix }, { 'sec-fetch-site': 'same-site' })).status, 403)
  assert.equal((await submit({ matrix: [['BRA']] })).status, 400)
  assert.equal((await submit({ matrix, url: 'http://untrusted.invalid' })).status, 400)
  assert.equal((await submit({ matrix: Array(3).fill(['BRA', 'BRA', 'BRA']) })).status, 400)
  assert.equal((await submit(' '.repeat(4097))).status, 413)
  assert.equal((await submit('{')).status, 400)
  assert.equal((await submit({ matrix }, { 'content-type': 'text/plain' })).status, 415)
  assert.equal((await fetch(sessionUrl + '/submit?match=other', post({ matrix }, { cookie }))).status, 409)
  assert.equal((await fetch(sessionUrl + '/guesses', post({ matrix }, { cookie }))).status, 404)
  const previewFactsRes = await fetch(sessionUrl + `/preview-facts?match=${match}&locale=pt-BR&entity_id=BRA`, { headers: { cookie } })
  assert.equal(previewFactsRes.status, 200)
  assert.equal((await previewFactsRes.json()).facts.BRA[0].source, 'curated')
  assert.ok((await fixture('calls')).every(call => !call.path.endsWith('/guesses') && !call.path.endsWith('/submit')))
  const result = await submit({ matrix })
  assert.equal(result.status, 200)
  const payload = await result.json()
  assert.equal(payload.won, false)
  assert.deepEqual(payload.cells, [true, false, true, true, true, true, true, true, true])
  assert.equal(payload.durationMs, 2500)
  assert.equal(payload.session.finished, true)
  const calls = (await fixture('calls')).filter(call => call.path.endsWith('/submit'))
  assert.equal(calls.length, 1)
  assert.deepEqual(calls[0].body, { matrix })
  // Second submission on the closed session returns 409 Conflict.
  assert.equal((await submit({ matrix })).status, 409)
  // Post-game review returns valid examples and daily cell rarity.
  const reviewRes = await fetch(sessionUrl + '/review?match=' + match, { headers: { cookie } })
  assert.equal(reviewRes.status, 200)
  const reviewPayload = await reviewRes.json()
  assert.equal(reviewPayload.examples.length, 9)
  assert.equal(reviewPayload.rarity.length, 9)
  assert.equal(reviewPayload.rarity[0].percentage, 25)
  assert.equal(reviewPayload.rarity[1], null)
  assert.equal(reviewPayload.betterThan, 72)
  // Publishing a lost session returns 409 Conflict.
  assert.equal((await fetch(sessionUrl + '/result?match=' + match, post({ playerName: 'QA' }, { cookie }))).status, 409)

  // Start a new session, win atomically, and publish to leaderboard.
  const winResponse = await fetch(sessionUrl, post({ modality: 'daily' }))
  const winCookie = cookieHeader(winResponse)
  const { match: winMatch } = await winResponse.json()
  const winMatrix = [['BRA', 'ARG', 'URY'], ['AGO', 'PRT', 'STP'], ['ALB', 'DZA', 'AND']]
  const winSubmit = await fetch(sessionUrl + '/submit?match=' + winMatch, post({ matrix: winMatrix }, { cookie: winCookie }))
  assert.equal(winSubmit.status, 200)
  assert.equal((await winSubmit.json()).won, true)
  await fixture('config', { refusedName: 'Nome Proibido' })
  assert.equal((await fetch(sessionUrl + '/result?match=' + winMatch, post({ playerName: 'Nome Proibido' }, { cookie: winCookie }))).status, 422)
  const published = await fetch(sessionUrl + '/result?match=' + winMatch, post({ playerName: '  QA   Winner  ' }, { cookie: winCookie }))
  assert.equal(published.status, 200)
  assert.deepEqual(await published.json(), { published: true, playerName: 'QA Winner', durationMs: 2500 })
  const lbResponse = await fetch(base + '/api/game/leaderboard?theme=geography', { headers: { 'X-Request-ID': 'e2e-trace-001' } })
  assert.equal(lbResponse.status, 200)
  assert.equal(lbResponse.headers.get('x-request-id'), 'e2e-trace-001')
  const lb = await lbResponse.json()
  assert.ok(lb.entries.some(entry => entry.player === 'QA Winner'))

  // Practice mode session with explicit difficulty omits daily date and succeeds.
  const practiceRes = await fetch(sessionUrl + '?theme=football_conmebol', post({ modality: 'practice', difficulty: 'medium' }))
  assert.equal(practiceRes.status, 200)
  const practice = await practiceRes.json()
  assert.equal(practice.modality, 'practice')
  assert.equal(practice.board.date, '')
  assert.equal(practice.board.rows[0].label, 'Venceu Flamengo')

  // Upstream failure returns sanitized 503 without leaking secrets.
  const failResponse = await fetch(sessionUrl, post({ modality: 'daily' }))
  const failCookie = cookieHeader(failResponse)
  const { match: failMatch } = await failResponse.json()
  await fixture('config', { failGuess: true })
  const failed = await fetch(sessionUrl + '/submit?match=' + failMatch, post({ matrix }, { cookie: failCookie }))
  assert.equal(failed.status, 503)
  assert.doesNotMatch(await failed.text(), /fixture-only|postgres|127\.0\.0\.1|8080|stack|statusMessage/)
})

test('only the first daily attempt counts and each kind of match keeps its own session', async () => {
  await fixture('reset', {})
  const matrix = [['BRA', 'AFG', 'URY'], ['AGO', 'PRT', 'STP'], ['ALB', 'DZA', 'AND']]
  const jar = new Map()
  const call = async (url, options = {}) => {
    const cookie = [...jar].map(([name, value]) => `${name}=${value}`).join('; ')
    const response = await fetch(url, { ...options, headers: { ...options.headers, cookie } })
    for (const [pair] of setCookies(response).map(value => value.split(';'))) jar.set(pair.slice(0, pair.indexOf('=')), pair.slice(pair.indexOf('=') + 1))
    return response
  }
  const start = async body => (await call(sessionUrl, post(body))).json()
  const first = await start({ modality: 'daily' })
  assert.equal(first.official, true)

  // Starting again resumes the same unfinished board, and a practice does not replace it.
  assert.equal((await start({ modality: 'daily' })).match, first.match)
  const practice = await start({ modality: 'practice', difficulty: 'easy' })
  assert.equal(practice.official, false)
  assert.equal((await (await call(sessionUrl + '?slot=daily')).json()).match, first.match)
  assert.equal((await (await call(sessionUrl + '?slot=practice')).json()).match, practice.match)
  assert.equal((await call(sessionUrl + '?slot=challenge')).status, 404)
  assert.equal((await call(sessionUrl + '?slot=other')).status, 400)

  // The league gets the result of the first attempt without any request from the browser.
  const league = await (await call(base + '/api/game/leagues?theme=geography', post({ name: 'QA League', playerName: 'QA', durationKind: '7d' }))).json()
  assert.equal(league.standings[0].points, 0)
  assert.equal((await call(sessionUrl + '/submit?match=' + first.match, post({ matrix }))).status, 200)
  const replay = await start({ modality: 'daily' })
  assert.equal(replay.official, false)
  assert.notEqual(replay.match, first.match)
  const winMatrix = [['BRA', 'ARG', 'URY'], ['AGO', 'PRT', 'STP'], ['ALB', 'DZA', 'AND']]
  assert.equal((await (await call(sessionUrl + '/submit?match=' + replay.match, post({ matrix: winMatrix }))).json()).won, true)
  assert.equal((await call(sessionUrl + '/result?match=' + replay.match, post({ playerName: 'QA' }))).status, 409)
  const standings = (await (await call(base + '/api/game/leagues/' + league.code)).json()).standings
  assert.equal(standings[0].points, 8)
  assert.equal(standings[0].wins, 0)
  assert.deepEqual(standings[0].results.map(result => result.correct), [8])
  assert.doesNotMatch(JSON.stringify(standings), new RegExp(jar.get('geobingo-player')))
})

test('reminders exist only with a server key and never expose the player', async () => {
  await fixture('reset', {})
  const reminders = base + '/api/game/reminders'
  assert.equal((await fetch(reminders + '/key')).status, 404)
  await fixture('config', { reminderKey: 'B'.repeat(87) })
  assert.deepEqual(await (await fetch(reminders + '/key')).json(), { publicKey: 'B'.repeat(87) })
  const subscription = { endpoint: 'https://fcm.googleapis.com/fcm/send/fixture', hourUtc: 22 }
  assert.equal((await fetch(reminders, post(subscription, { origin: 'https://untrusted.invalid' }))).status, 403)
  assert.equal((await fetch(reminders, post({ ...subscription, hourUtc: 24 }))).status, 400)
  const saved = await fetch(reminders, post(subscription))
  assert.equal(saved.status, 200)
  assert.deepEqual(await saved.json(), { ok: true })
  assert.match(cookieHeader(saved), /^geobingo-player=[a-f0-9]{64}$/)
  assert.equal((await fetch(reminders + '/cancel', { method: 'POST', headers: { cookie: cookieHeader(saved) } })).status, 200)
})

test('archive opens a past board without revealing clues before starting a game', async () => {
  const { chromium } = require(process.env.PLAYWRIGHT_MODULE || 'playwright')
  await fixture('reset', {})
  const browser = await chromium.launch({ channel: process.env.TEST_BROWSER_CHANNEL, headless: true })
  try {
    const page = await browser.newPage({ viewport: { width: 360, height: 900 }, reducedMotion: 'reduce' })
    await page.goto(base + '/rodadas')
    await page.locator('.archive-list button').last().click()
    const play = page.getByRole('link', { name: 'Jogar cartela 01/01/2000' })
    assert.match(await play.getAttribute('href'), /date=2000-01-01/)
    assert.match(await play.getAttribute('href'), /theme=geography/)
    assert.equal(await page.locator('.archive-board').count(), 0)
    assert.ok((await fixture('calls')).every(call => !call.path.includes('/sessions')))
    await play.click()
    await page.getByRole('button', { name: 'Jogar com Guilherme' }).click()
    await page.locator('.board strong').filter({ hasText: 'Europa' }).waitFor()
    await page.locator('.board .cell').first().click()
    await page.getByRole('combobox', { name: 'Buscar país' }).waitFor()
  } finally { await browser.close() }
})
