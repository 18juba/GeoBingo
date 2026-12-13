import { describe, expect, test } from 'bun:test'
import catalog from '../app/utils/board-countries.json'
import { reasoningHint } from '../app/utils/game-rules'
import { countryAliases, countryName, normalizeCountry } from '../app/utils/countries'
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
  test('hints use only the displayed row/column clues', () => {
    const rows = ['row 1','row 2','row 3'], columns = ['column 1','column 2','column 3']
    for (let cell = 0; cell < 9; cell++) {
      expect(reasoningHint(cell,0,rows,columns)[1]).toBe(rows[Math.floor(cell/3)])
      expect(reasoningHint(cell,1,rows,columns)[1]).toBe(columns[cell%3])
      expect(reasoningHint(cell,2,rows,columns)[1]).toBe('')
    }
  })
})
describe('languages and country identity', () => {
  test('every resource supports both translations and preserves parameters', () => {
    for (const [key, translations] of Object.entries(messages)) for (const text of translations) {
      expect(text.length).toBeGreaterThan(0)
      expect(text.match(/\{\w+\}/g)?.sort() || []).toEqual(key.match(/\{\w+\}/g)?.sort() || [])
    }
    expect(translate('en-US', '{count} de 9 respostas corretas.', { count: 7 })).toBe('7 of 9 answers correct.')
  })
  test('search accepts all supported languages, aliases and accents', () => {
    const brazil = catalog.find(p => p.code === 'br')!
    expect(countryAliases(brazil).map(normalizeCountry)).toContain('brazil')
    expect(countryAliases(brazil).map(normalizeCountry)).toContain('brasil')
    const usa = catalog.find(p => p.code === 'us')!
    for (const term of ['USA', 'Estados Unidos', 'United States']) {
      expect(countryAliases(usa).some(value => normalizeCountry(value) === normalizeCountry(term))).toBe(true)
    }
    for (const locale of locales) for (const country of catalog) expect(countryName(country.code, locale)).toBeTruthy()
  })
})
