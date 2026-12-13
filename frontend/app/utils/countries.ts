import { locales, type Locale } from '../i18n/messages'

const names = new Map(locales.map(locale => [locale, new Intl.DisplayNames([locale], { type: 'region' })]))
const aliases: Record<string, string[]> = {
  us: ['USA', 'US', 'Estados Unidos', 'United States of America', 'EEUU', 'EE. UU.'],
  gb: ['UK', 'United Kingdom', 'Reino Unido', 'Grã-Bretanha', 'Great Britain', 'Gran Bretaña'],
  br: ['Brasil', 'Brazil'], cz: ['Czech Republic', 'República Tcheca', 'República Checa'],
  ci: ['Ivory Coast', 'Costa do Marfim', 'Costa de Marfil', "Côte d’Ivoire"],
  cd: ['DR Congo', 'Democratic Republic of the Congo', 'Congo-Kinshasa'],
  cg: ['Republic of the Congo', 'Congo-Brazzaville'],
  sz: ['Swaziland', 'Suazilândia', 'Suazilandia'],
  va: ['Vatican City', 'Vaticano'], tr: ['Turkey', 'Türkiye', 'Turquia', 'Turquía'],
}
export const normalizeCountry = (value: string) => value.normalize('NFD').replace(/\p{Diacritic}/gu, '').toLowerCase().replace(/[^\p{L}\p{N}]+/gu, ' ').trim()
export function countryName(code: string, locale: Locale, fallback = code) {
  return names.get(locale)?.of(code.toUpperCase()) || fallback
}
export function countryAliases(country: { code: string; name: string }) {
  return [...new Set([country.name, country.code, ...locales.map(locale => countryName(country.code, locale)), ...(aliases[country.code] || [])])]
}
