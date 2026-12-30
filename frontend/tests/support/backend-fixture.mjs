// Test-only fixture for the Go HTTP contract. Never imported by the application.
import { createServer } from 'node:http'
import { randomBytes } from 'node:crypto'
import { readFileSync } from 'node:fs'

const countries = JSON.parse(readFileSync(new URL('../../app/utils/board-countries.json', import.meta.url)))
const parts = new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Sao_Paulo', year: 'numeric', month: '2-digit', day: '2-digit' }).formatToParts(new Date())
const part = name => parts.find(p => p.type === name).value
export const today = `${part('year')}-${part('month')}-${part('day')}`
const category = (slug, label, group_key) => ({ id: 1, slug, label, group_key, rule_type: 'fixture-only-private', rule_value: 'fixture-only-answer' })
const rows = [category('south-america', 'América do Sul', 'continent'), category('portuguese', 'Português é idioma oficial', 'language'), category('north-hemisphere', 'Hemisfério Norte', 'latitude')]
const columns = [category('has-coast', 'Possui litoral', 'coast'), category('right-driving', 'Dirige pela direita', 'driving-side'), category('population-under-10m', 'Menos de 10 milhões de habitantes', 'population')]
const themes = ['geography', 'football_brasileirao', 'football_conmebol']
const clubs = ['palmeiras-sp', 'santos-sp', 'sao-paulo-sp', 'flamengo-rj', 'cruzeiro-mg', 'gremio-rs', 'vasco-rj', 'corinthians-sp', 'fluminense-rj']
const footballRows = [category('defeated-flamengo-rj', 'Venceu Flamengo', 'opponent:flamengo-rj'), category('defeated-palmeiras-sp', 'Venceu Palmeiras', 'opponent:palmeiras-sp'), category('defeated-santos-sp', 'Venceu Santos', 'opponent:santos-sp')]
const footballColumns = [category('defeated-gremio-rs', 'Venceu Grêmio', 'opponent:gremio-rs'), category('defeated-cruzeiro-mg', 'Venceu Cruzeiro', 'opponent:cruzeiro-mg'), category('defeated-vasco-rj', 'Venceu Vasco', 'opponent:vasco-rj')]
const sessionState = new Map()
const officialState = new Map()
const reminderState = new Map()
const challengeState = new Map()
const leagueState = new Map()
const backupState = new Map()
const leaderboardState = new Map()
let calls = [], config = {}

const server = createServer(async (req, res) => {
  let raw = ''
  for await (const chunk of req) raw += chunk
  const parsedUrl = new URL(req.url, 'http://localhost')
  const path = parsedUrl.pathname
  const reply = (status, body) => { res.writeHead(status, { 'content-type': 'application/json', 'set-cookie': 'fixture-upstream-only=1' }); res.end(JSON.stringify(body)) }
  if (path === '/__test/reset') { calls = []; config = {}; sessionState.clear(); officialState.clear(); reminderState.clear(); challengeState.clear(); leagueState.clear(); backupState.clear(); leaderboardState.clear(); return reply(200, {}) }
  if (path === '/__test/calls') return reply(200, calls)
  if (path === '/__test/config') { config = JSON.parse(raw || '{}'); return reply(200, {}) }
  const body = raw ? JSON.parse(raw) : null
  calls.push({ path, method: req.method, body, cookie: req.headers.cookie, authorization: req.headers.authorization })
  const player = /^[a-f0-9]{64}$/.test(String(req.headers['x-player'] || '')) ? String(req.headers['x-player']) : ''
  const nameRefused = value => Boolean(config.refusedName) && value === config.refusedName
  if (path === '/health/live') return reply(200, { status: 'alive', private: 'fixture-only-internal' })
  const formatChallenge = (room, token, includeToken = false) => ({
    code: room.code,
    theme: room.theme,
    difficulty: room.difficulty,
    status: room.status,
    ...(room.started_at ? { started_at: room.started_at } : {}),
    ...(room.rematch_code ? { rematch_code: room.rematch_code } : {}),
    ...(room.status === 'started' ? { board: room.board } : {}),
    participants: room.participants.map(p => ({
      id: p.id,
      player_name: p.player_name,
      is_host: p.is_host,
      is_self: Boolean(token && p.token === token),
      joined_at: p.joined_at,
      filled_count: p.filled_count ?? 0,
      finished: p.finished,
      ...(p.won !== undefined ? { won: p.won } : {}),
      ...(p.correct_count !== undefined ? { correct_count: p.correct_count } : {}),
      ...(p.duration_ms !== undefined ? { duration_ms: p.duration_ms } : {}),
    })),
    joined: Boolean(token && room.participants.some(p => p.token === token)),
    ...(includeToken && token ? { participant_token: token } : {}),
    expires_at: room.expires_at,
  })
  const handleChallengeAction = (expectedTheme, chalCode, action) => {
    const room = challengeState.get(chalCode)
    const token = String(req.headers['x-challenge-participant'] || '')
    if (!room || (expectedTheme && room.theme !== expectedTheme)) return reply(404, { error: 'challenge not found' })
    if (!action && req.method === 'GET') {
      return reply(200, formatChallenge(room, token, false))
    }
    if (action === 'join' && req.method === 'POST') {
      const playerName = typeof body?.player_name === 'string' ? body.player_name.trim() : ''
      if (!playerName) return reply(400, { error: 'invalid name' })
      if (nameRefused(playerName)) return reply(422, { error: 'name refused' })
      const existing = room.participants.find(p => p.token === token)
      if (existing) {
        existing.player_name = playerName
        return reply(200, formatChallenge(room, token, true))
      }
      if (room.participants.length >= 2) return reply(409, { error: 'room full' })
      const newToken = randomBytes(32).toString('hex')
      room.participants.push({
        id: room.participants.length + 1,
        token: newToken,
        player_name: playerName,
        is_host: room.participants.length === 0,
        joined_at: new Date().toISOString(),
        finished: false,
      })
      return reply(200, formatChallenge(room, newToken, true))
    }
    if (action === 'start' && req.method === 'POST') {
      const caller = token ? room.participants.find(p => p.token === token) : null
      if (!caller) return reply(409, { error: 'not member' })
      if (room.status === 'waiting') {
        if (!caller.is_host) return reply(409, { error: 'host only' })
        if (room.participants.length < 2) return reply(409, { error: 'needs players' })
        room.status = 'started'
        room.started_at = new Date().toISOString()
      }
      return reply(200, formatChallenge(room, token, false))
    }
    if (action === 'rematch' && req.method === 'POST') {
      const caller = token ? room.participants.find(p => p.token === token) : null
      if (!caller) return reply(409, { error: 'not member' })
      if (room.rematch_code && challengeState.has(room.rematch_code)) {
        const nextRoom = challengeState.get(room.rematch_code)
        const existing = nextRoom.participants.find(p => p.token === token)
        if (!existing && nextRoom.participants.length < 2) {
          const newToken = randomBytes(32).toString('hex')
          nextRoom.participants.push({
            id: nextRoom.participants.length + 1,
            token: newToken,
            player_name: caller.player_name,
            is_host: false,
            joined_at: new Date().toISOString(),
            finished: false,
          })
          return reply(200, formatChallenge(nextRoom, newToken, true))
        }
        return reply(200, formatChallenge(nextRoom, token, false))
      }
      const nextCode = 'REMA' + randomBytes(2).toString('hex').toUpperCase()
      const newToken = randomBytes(32).toString('hex')
      const nextRoom = {
        code: nextCode,
        theme: room.theme,
        difficulty: room.difficulty,
        status: 'waiting',
        started_at: null,
        participants: [{ id: 1, token: newToken, player_name: caller.player_name, is_host: true, joined_at: new Date().toISOString(), finished: false }],
        expires_at: new Date(Date.now() + 7 * 86400_000).toISOString(),
        board: room.board,
      }
      challengeState.set(nextCode, nextRoom)
      room.rematch_code = nextCode
      return reply(200, formatChallenge(nextRoom, newToken, true))
    }
    if (action === 'progress' && req.method === 'POST') {
      const caller = token ? room.participants.find(p => p.token === token) : null
      if (!caller) return reply(409, { error: 'not member' })
      const count = body?.filled_count
      if (typeof count !== 'number' || !Number.isInteger(count) || count < 0 || count > 9) return reply(400, { error: 'bad count' })
      if (!caller.finished) caller.filled_count = count
      return reply(200, { ok: true, filled_count: count })
    }
    return reply(404, { error: 'not found' })
  }
  const directChalMatch = /^\/challenges\/([A-Z0-9]{6,16})(?:\/(join|start|rematch|progress))?$/.exec(path)
  if (directChalMatch) return handleChallengeAction('', directChalMatch[1], directChalMatch[2])

  if (path === '/metrics/events' && req.method === 'POST') {
    return reply(202, { ok: true })
  }
  if (path === '/reminders/key' && req.method === 'GET') {
    return config.reminderKey ? reply(200, { public_key: config.reminderKey }) : reply(404, { error: 'reminders disabled' })
  }
  if (path === '/reminders' && req.method === 'POST') {
    if (!player || !Number.isInteger(body?.hour_utc)) return reply(400, { error: 'invalid reminder' })
    reminderState.set(player, body)
    return reply(200, { ok: true })
  }
  if (path === '/reminders/cancel' && req.method === 'POST') {
    reminderState.delete(player)
    return reply(200, { ok: true })
  }

  const leagueResults = (league, member) => {
    const session = sessionState.get(officialState.get(`${member.player}:${league.theme}`))?.session
    if (!session?.finished || today < league.window_start || today > league.window_end) return []
    return [{ play_date: today, difficulty: 'easy', correct: session.cell_results.filter(Boolean).length, duration_ms: session.duration_ms }]
  }
  const formatLeague = league => ({
    code: league.code,
    name: league.name,
    theme: league.theme,
    duration_kind: league.duration_kind || '7d',
    window_start: league.window_start || today,
    window_end: league.window_end || today,
    joined: Boolean(player && league.members.some(m => m.player === player)),
    standings: league.members.map(m => ({ ...m, results: leagueResults(league, m) })).map(m => ({
      id: m.id,
      player_name: m.player_name,
      is_self: Boolean(player && m.player === player),
      points: m.results.reduce((sum, r) => sum + r.correct, 0),
      wins: m.results.filter(r => r.correct === 9).length,
      ...(m.results.length ? { avg_duration_ms: m.results[0].duration_ms } : {}),
      results: m.results,
    })),
    created_at: league.created_at,
  })
  const leagueMatch = /^\/leagues\/([A-Z0-9]{6,16})(\/join)?$/.exec(path)
  if (leagueMatch) {
    const league = leagueState.get(leagueMatch[1])
    if (!league) return reply(404, { error: 'league not found' })
    if (!leagueMatch[2] && req.method === 'GET') return reply(200, formatLeague(league))
    if (leagueMatch[2] && req.method === 'POST') {
      const playerName = typeof body?.player_name === 'string' ? body.player_name.trim() : ''
      if (!playerName || !player) return reply(400, { error: 'invalid name' })
      if (nameRefused(playerName)) return reply(422, { error: 'name refused' })
      const existing = league.members.find(m => m.player === player)
      if (existing) existing.player_name = playerName
      else league.members.push({ id: league.members.length + 1, player, player_name: playerName })
      return reply(200, formatLeague(league))
    }
  }

  if (path === '/backups' && req.method === 'POST') {
    const code = 'BKUP' + randomBytes(2).toString('hex').toUpperCase()
    const record = {
      code,
      passport: body?.passport || {},
      history: body?.history || [],
      ...(body?.streak ? { streak: body.streak } : {}),
      expires_at: new Date(Date.now() + 24 * 3600_000).toISOString(),
    }
    backupState.set(code, record)
    return reply(201, { code: record.code, expires_at: record.expires_at })
  }
  const backupMatch = /^\/backups\/([A-Z0-9]{6,16})$/.exec(path)
  if (backupMatch && req.method === 'GET') {
    const record = backupState.get(backupMatch[1])
    if (!record) return reply(404, { error: 'backup not found' })
    return reply(200, record)
  }

  const [, , theme] = path.split('/')
  if (themes.includes(theme)) {
    if (req.method === 'GET' && path.endsWith('/dates')) {
      return reply(200, {
        theme,
        dates: [today, '2000-01-01', '2999-01-01'],
        difficulties: { [today]: 'easy', '2000-01-01': 'hard', '2999-01-01': 'medium' },
      })
    }
    if (req.method === 'GET' && path.endsWith('/daily/today')) {
      return reply(200, { id: 12, theme, play_date: today + 'T00:00:00Z', difficulty: 'easy', rows: theme === 'geography' ? rows : footballRows, columns: theme === 'geography' ? columns : footballColumns })
    }
    if (req.method === 'POST' && path.endsWith('/achievements')) {
      const ids = Array.isArray(body?.ids) ? body.ids : []
      return reply(200, {
        theme,
        groups: [{ slug: 'nato', label: 'OTAN', unlocked: ids.includes('USA') ? 1 : 0, total: 32, completed: false }],
      })
    }
    if (req.method === 'POST' && path.endsWith('/leagues')) {
      const name = typeof body?.name === 'string' ? body.name.trim() : ''
      const playerName = typeof body?.player_name === 'string' ? body.player_name.trim() : ''
      if (!name || !playerName || !player) return reply(400, { error: 'invalid league' })
      if (nameRefused(playerName)) return reply(422, { error: 'name refused' })
      const code = 'LEAG' + randomBytes(2).toString('hex').toUpperCase()
      const durationKind = ['7d', '30d', 'custom'].includes(body?.duration_kind) ? body.duration_kind : '7d'
      const windowStart = durationKind === 'custom' && body?.start_date ? body.start_date : today
      const windowEnd = durationKind === 'custom' && body?.end_date ? body.end_date : today
      const league = { code, name, theme, duration_kind: durationKind, window_start: windowStart, window_end: windowEnd, created_at: new Date().toISOString(), members: [{ id: 1, player, player_name: playerName }] }
      leagueState.set(code, league)
      return reply(201, formatLeague(league))
    }
    if (req.method === 'GET' && path.endsWith('/leaderboard')) {
      const dateMatch = /\/daily\/(\d{4}-\d{2}-\d{2})\/leaderboard$/.exec(path)
      const date = dateMatch ? dateMatch[1] : today
      const entries = date === today
        ? (leaderboardState.get(theme) || [{ position: 1, result_id: 83, player_name: 'LuaSul', duration_ms: 44000, attempts: 11 }])
        : []
      return reply(200, { theme, date, entries })
    }
    if (req.method === 'GET' && path.endsWith('/entities')) return reply(200, { theme, entities: theme === 'geography'
      ? countries.map(({ id, code, name, flag }) => ({ id, name, aliases: [], image_url: flag ? `https://flags.restcountries.com/v5/w160/${code}.png` : null }))
      : clubs.map((id, i) => ({ id, name: id, aliases: [id], image_url: i === 0 ? '/images/clubs/palmeiras.png' : 'https://untrusted.invalid/fixture.png' })) })
    if (req.method === 'GET' && path.endsWith('/facts')) {
      const locale = parsedUrl.searchParams.get('locale') || 'pt-BR'
      const ids = (parsedUrl.searchParams.get('ids') || '').split(',').map(v => v.trim()).filter(Boolean)
      const facts = {}
      for (const id of ids) {
        facts[id] = [
          { id: 1, entity_id: id, category: 'geography', fact_text: `Fato curado 1 sobre ${id} (${locale}).`, source: 'curated' },
          { id: 2, entity_id: id, category: 'culture', fact_text: `Fato curado 2 sobre ${id} (${locale}).`, source: 'curated' },
        ]
      }
      return reply(200, { theme, locale, facts })
    }
    if (req.method === 'POST' && path.endsWith('/challenges')) {
      const difficulty = body?.difficulty || 'any'
      const playerName = typeof body?.player_name === 'string' ? body.player_name.trim() : ''
      const isFootball = theme !== 'geography'
      const code = 'CHAL' + randomBytes(2).toString('hex').toUpperCase()
      const participants = []
      let token = ''
      if (playerName) {
        token = randomBytes(32).toString('hex')
        participants.push({ id: 1, token, player_name: playerName, is_host: true, joined_at: new Date().toISOString(), finished: false })
      }
      const room = {
        code,
        theme,
        difficulty,
        status: 'waiting',
        started_at: null,
        participants,
        expires_at: new Date(Date.now() + 7 * 86400_000).toISOString(),
        board: { id: 0, theme, rows: isFootball ? footballRows : rows, columns: isFootball ? footballColumns : columns },
      }
      challengeState.set(code, room)
      return reply(201, formatChallenge(room, token, Boolean(token)))
    }
    const chalActionMatch = /\/challenges\/([A-Z0-9]{6,16})(?:\/(join|start|rematch|progress))?$/.exec(path)
    if (chalActionMatch) {
      return handleChallengeAction(theme, chalActionMatch[1], chalActionMatch[2])
    }
    if (req.method === 'POST' && path.endsWith('/sessions')) {
      const modality = body?.modality === 'practice' ? 'practice' : body?.modality === 'challenge' ? 'challenge' : 'daily'
      const isChallenge = modality === 'challenge'
      const challengeCode = isChallenge ? String(body?.challenge_code || '').toUpperCase() : ''
      const challengeRoom = isChallenge ? challengeState.get(challengeCode) : null
      if (isChallenge && (!challengeRoom || challengeRoom.theme !== theme)) return reply(404, { error: 'challenge not found' })
      if (isChallenge && challengeRoom.status !== 'started') return reply(409, { error: 'challenge waiting' })
      const date = body?.date ?? today
      if (config.noBoard || (modality === 'daily' && ![today, '2000-01-01'].includes(date))) return reply(404, { error: 'fixture-only-secret' })
      const officialKey = `${player}:${theme}`
      const current = sessionState.get(officialState.get(officialKey))?.session
      const forToday = Boolean(player) && modality === 'daily' && date === today
      if (forToday && current && !current.finished) return reply(201, current)
      const isFootball = theme !== 'geography'
      const rowClues = isFootball ? footballRows : (date === '2000-01-01' ? [category('europe', 'Europa', 'continent'), ...rows.slice(1)] : rows)
      const colClues = isFootball ? footballColumns : columns
      const id = randomBytes(32).toString('hex')
      const official = forToday && !current
      const session = { id, theme, modality, official, ...(challengeCode ? { challenge_code: challengeCode } : {}), attempts: 0, duration_ms: 2500, won: false, finished: false,
        board: { id: 12, theme, ...(modality !== 'daily' ? {} : { play_date: date + 'T00:00:00Z' }), rows: rowClues, columns: colClues, candidates: ['fixture-only-answer'] },
        matrix: Array.from({ length: 3 }, () => ['', '', '']),
      }
      const participantToken = String(req.headers['x-challenge-participant'] || '')
      if (challengeRoom && participantToken) {
        const participant = challengeRoom.participants.find(p => p.token === participantToken && !p.finished)
        if (participant) participant.sessionId = id
      }
      if (official) officialState.set(officialKey, id)
      sessionState.set(id, { session, playerName: null, challengeRoom })
      return reply(201, session)
    }
  }
  const match = /^\/sessions\/([a-f0-9]{64})(\/(?:guesses|submit|result|facts|preview-facts|review))?$/.exec(path)
  const recordEntry = match && sessionState.get(match[1])
  const session = recordEntry?.session
  if (session && !match[2] && req.method === 'GET') return reply(200, session)
  if (session && match[2] === '/preview-facts' && req.method === 'GET') {
    const locale = parsedUrl.searchParams.get('locale') || 'pt-BR'
    const entityId = (parsedUrl.searchParams.get('entity_id') || '').toUpperCase()
    if (!entityId) return reply(400, { error: 'entity_id required' })
    const facts = {
      [entityId]: [
        { id: 1, entity_id: entityId, category: 'geography', fact_text: `Fato curado 1 sobre ${entityId} (${locale}).`, source: 'curated' },
        { id: 2, entity_id: entityId, category: 'culture', fact_text: `Fato curado 2 sobre ${entityId} (${locale}).`, source: 'curated' },
      ],
    }
    return reply(200, { theme: session.theme, locale, facts })
  }
  if (session && match[2] === '/facts' && req.method === 'GET') {
    if (!session.finished && session.modality !== 'practice') return reply(409, { error: 'facts not ready' })
    const locale = parsedUrl.searchParams.get('locale') || 'pt-BR'
    const entityId = parsedUrl.searchParams.get('entity_id') || ''
    const facts = {}
    for (const id of new Set(session.matrix.flat().filter(Boolean))) {
      if (entityId && id !== entityId) continue
      facts[id] = [
        { id: 1, entity_id: id, category: 'capital', fact_text: `Fato 1 sobre ${id} (${locale}).`, source: 'derived' },
        { id: 2, entity_id: id, category: 'geography', fact_text: `Fato 2 sobre ${id} (${locale}).`, source: 'curated' },
      ]
    }
    return reply(200, { theme: session.theme, locale, facts })
  }
  if (session && match[2] === '/review' && req.method === 'GET') {
    if (!session.finished) return reply(409, { error: 'review not ready' })
    const sample = session.theme === 'geography' ? ['BRA', 'ARG', 'URY'] : ['palmeiras-sp', 'santos-sp']
    const examples = Array.from({ length: 9 }, () => sample)
    const rarity = session.modality === 'daily'
      ? session.matrix.flat().map((id, idx) => session.cell_results?.[idx] ? { entity_id: id, pick_count: 3, total_picks: 12, percentage: 25 } : null)
      : undefined
    return reply(200, { theme: session.theme, modality: session.modality, examples, ...(rarity ? { rarity } : {}), ...(session.official ? { better_than: 72 } : {}) })
  }
  if (session && match[2] === '/guesses' && req.method === 'POST') {
    if (session.official) return reply(400, { error: 'official boards are submitted at once' })
    if (config.failGuess || config.failValidation) return reply(500, { error: 'postgres://fixture-only-secret' })
    if (!body || Object.keys(body).sort().join(',') !== 'answer_id,column,row'
      || ![0, 1, 2].includes(body.row) || ![0, 1, 2].includes(body.column)) return reply(400, { error: 'bad guess' })
    if (session.finished) return reply(200, { session, correct: false, reason: 'finished' })
    session.attempts++
    if (session.matrix.flat().includes(body.answer_id)) return reply(200, { session, correct: false, reason: 'repeated' })
    const correct = body.answer_id !== 'AFG'
    if (correct) session.matrix[body.row][body.column] = body.answer_id
    session.won = session.matrix.flat().every(Boolean)
    if (session.won) { session.finished = true; session.cell_results = Array(9).fill(true) }
    return reply(200, { session, correct, ...(correct ? {} : { reason: 'incorrect' }) })
  }
  if (session && match[2] === '/submit' && req.method === 'POST') {
    if (config.failGuess || config.failValidation) return reply(500, { error: 'postgres://fixture-only-secret' })
    if (session.finished) return reply(409, { error: 'already finished' })
    if (!body || !Array.isArray(body.matrix) || body.matrix.length !== 3 || body.matrix.some(r => !Array.isArray(r) || r.length !== 3)) {
      return reply(400, { error: 'bad matrix' })
    }
    const flat = body.matrix.flat()
    if (new Set(flat).size !== 9) return reply(400, { error: 'duplicate' })
    const cell_results = flat.map(id => id !== 'AFG')
    const won = cell_results.every(Boolean)
    session.matrix = body.matrix
    session.attempts += 9
    session.won = won
    session.finished = true
    session.cell_results = cell_results
    if (recordEntry.challengeRoom) {
      const participant = recordEntry.challengeRoom.participants.find(p => p.sessionId === session.id && !p.finished)
      if (participant) {
        participant.finished = true
        participant.won = won
        participant.correct_count = cell_results.filter(Boolean).length
        participant.duration_ms = session.duration_ms
      }
    }
    return reply(200, { won, cell_results, session })
  }
  if (session && match[2] === '/result' && req.method === 'POST') {
    if (!session.won || !session.official) return reply(409, { error: 'not eligible' })
    const name = typeof body?.player_name === 'string' ? body.player_name.trim() : ''
    if (!name || name.length > 40) return reply(400, { error: 'invalid name' })
    if (nameRefused(name)) return reply(422, { error: 'name refused' })
    if (recordEntry.playerName && recordEntry.playerName !== name) return reply(409, { error: 'already published' })
    recordEntry.playerName = name
    const list = leaderboardState.get(session.theme) || []
    if (!list.some(entry => entry.player_name === name)) {
      list.push({ position: list.length + 1, result_id: list.length + 1, player_name: name, duration_ms: session.duration_ms, attempts: session.attempts })
      leaderboardState.set(session.theme, list)
    }
    return reply(200, { id: 1, theme: session.theme, modality: session.modality, duration_ms: session.duration_ms, attempts: session.attempts, player_name: name })
  }
  reply(404, { error: 'not found' })
})
const port = Number(process.env.TEST_UPSTREAM_PORT || 8080)
server.listen(port, '127.0.0.1', () => console.log(`Test-only backend fixture listening on 127.0.0.1:${port}`))
