import { expect, test } from 'bun:test'
import { publicBoard, publicResult, submissionMatrix, isGameDate, normalizePlayerName } from '../shared/game-contract'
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
