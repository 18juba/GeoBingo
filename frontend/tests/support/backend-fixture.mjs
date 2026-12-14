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
const sessionState = new Map()
let calls = [], config = {}

const server = createServer(async (req, res) => {
  let raw = ''
  for await (const chunk of req) raw += chunk
  const path = new URL(req.url, 'http://localhost').pathname
  const reply = (status, body) => { res.writeHead(status, { 'content-type': 'application/json', 'set-cookie': 'fixture-upstream-only=1' }); res.end(JSON.stringify(body)) }
  if (path === '/__test/reset') { calls = []; config = {}; sessionState.clear(); return reply(200, {}) }
  if (path === '/__test/calls') return reply(200, calls)
  if (path === '/__test/config') { config = JSON.parse(raw || '{}'); return reply(200, {}) }
  const body = raw ? JSON.parse(raw) : null
  calls.push({ path, method: req.method, body, cookie: req.headers.cookie, authorization: req.headers.authorization })
  if (path === '/health/live') return reply(200, { status: 'alive', private: 'fixture-only-internal' })
  const [, , theme] = path.split('/')
  if (themes.includes(theme)) {
    if (req.method === 'GET' && path.endsWith('/dates')) return reply(200, { theme, dates: [today, '2000-01-01', '2999-01-01'] })
    if (req.method === 'GET' && path.endsWith('/leaderboard')) return reply(200, { theme, date: today, entries: [{ position: 1, result_id: 83, player_name: 'LuaSul', duration_ms: 44000, attempts: 11 }] })
    if (req.method === 'GET' && path.endsWith('/entities')) return reply(200, { theme, entities: theme === 'geography'
      ? countries.map(({ id, name }) => ({ id, name, aliases: [] }))
      : clubs.map(id => ({ id, name: id, aliases: [id], image_url: 'https://untrusted.invalid/fixture.png' })) })
    if (req.method === 'POST' && path.endsWith('/sessions')) {
      const practice = body?.modality === 'practice'
      const date = body?.date ?? today
      if (config.noBoard || (!practice && ![today, '2000-01-01'].includes(date))) return reply(404, { error: 'fixture-only-secret' })
      const rowClues = date === '2000-01-01' ? [category('europe', 'Europa', 'continent'), ...rows.slice(1)] : rows
      const id = randomBytes(32).toString('hex')
      const session = { id, theme, modality: practice ? 'practice' : 'daily', attempts: 0, duration_ms: 2500, won: false,
        board: { id: 12, theme, ...(practice ? {} : { play_date: date + 'T00:00:00Z' }), rows: rowClues, columns, candidates: ['fixture-only-answer'] },
        matrix: Array.from({ length: 3 }, () => ['', '', '']),
      }
      sessionState.set(id, session)
      return reply(201, session)
    }
  }
  const match = /^\/sessions\/([a-f0-9]{64})(\/guesses)?$/.exec(path)
  const session = match && sessionState.get(match[1])
  if (session && !match[2] && req.method === 'GET') return reply(200, session)
  if (session && match[2] && req.method === 'POST') {
    if (config.failGuess || config.failValidation) return reply(500, { error: 'postgres://fixture-only-secret' })
    if (!body || Object.keys(body).sort().join(',') !== 'answer_id,column,row'
      || ![0, 1, 2].includes(body.row) || ![0, 1, 2].includes(body.column)) return reply(400, { error: 'bad guess' })
    session.attempts++
    const correct = body.answer_id !== 'AFG'
    if (correct) session.matrix[body.row][body.column] = body.answer_id
    session.won = session.matrix.flat().every(Boolean)
    return reply(200, { session, correct })
  }
  reply(404, { error: 'not found' })
})
const port = Number(process.env.TEST_UPSTREAM_PORT || 8080)
server.listen(port, '127.0.0.1', () => console.log(`Test-only backend fixture listening on 127.0.0.1:${port}`))
