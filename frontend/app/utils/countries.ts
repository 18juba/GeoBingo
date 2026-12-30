import { locales, type Locale } from '../i18n/messages'

const names = new Map(locales.map(locale => [locale, new Intl.DisplayNames([locale], { type: 'region' })]))
const aliases: Record<string, string[]> = {
  ae: ['UAE', 'EAU', 'Emirados', 'Emirados Árabes', 'Emirados Árabes Unidos', 'Dubai'],
  ag: ['Antígua', 'Antigua', 'Antigua and Barbuda'],
  aq: ['Antártida', 'Antártica', 'Antarctica'],
  ax: ['Aland', 'Åland', 'Ilhas Aland'],
  ba: ['Bósnia', 'Bosnia', 'Bosnia and Herzegovina'],
  br: ['Brasil', 'Brazil'],
  by: ['Belarus', 'Bielorrússia', 'Bielorrusia'],
  cd: ['RDC', 'DRC', 'DR Congo', 'Congo-Kinshasa', 'Zaire', 'Democratic Republic of the Congo'],
  cf: ['RCA', 'CAR', 'República Centro-Africana'],
  cg: ['Congo', 'Congo-Brazzaville', 'Republic of the Congo'],
  ch: ['Suíça', 'Suiza', 'Switzerland', 'Helvetia'],
  ci: ['Ivory Coast', 'Costa do Marfim', 'Costa de Marfil', "Côte d'Ivoire", 'Cote d Ivoire'],
  cv: ['Cabo Verde', 'Cape Verde'],
  cz: ['Czech Republic', 'Czechia', 'República Tcheca', 'República Checa', 'Tchéquia', 'Chequia'],
  de: ['Alemanha', 'Alemania', 'Germany', 'Deutschland'],
  do: ['República Dominicana', 'Dominicana', 'Dominican Republic'],
  eg: ['Egito', 'Egipto', 'Egypt'],
  es: ['Espanha', 'España', 'Spain'],
  et: ['Etiópia', 'Etiopía', 'Ethiopia', 'Abissínia', 'Abyssinia'],
  fk: ['Malvinas', 'Falklands', 'Ilhas Malvinas', 'Falkland Islands'],
  fm: ['Micronésia', 'Micronesia'],
  fo: ['Faroé', 'Feroe', 'Faroe Islands'],
  gb: ['UK', 'United Kingdom', 'Reino Unido', 'Inglaterra', 'England', 'Escócia', 'Scotland', 'Gales', 'Wales', 'Grã-Bretanha', 'Great Britain', 'Gran Bretaña'],
  gf: ['Guiana Francesa', 'Guayana Francesa', 'French Guiana', 'Guyane'],
  gl: ['Groenlândia', 'Groenlandia', 'Greenland'],
  gq: ['Guiné Equatorial', 'Guinea Ecuatorial', 'Equatorial Guinea'],
  gr: ['Grécia', 'Grecia', 'Greece', 'Hellas'],
  gs: ['Geórgia do Sul', 'South Georgia'],
  gw: ['Guiné-Bissau', 'Guinea-Bissau'],
  gy: ['Guiana', 'Guyana'],
  hk: ['Hong Kong', 'Hong Kong SAR'],
  ir: ['Irã', 'Irão', 'Irán', 'Iran', 'Pérsia', 'Persia'],
  jp: ['Japão', 'Japón', 'Japan', 'Nihon', 'Nippon'],
  kn: ['São Cristóvão', 'Saint Kitts', 'St Kitts'],
  kp: ['Coreia do Norte', 'Corea del Norte', 'North Korea', 'DPRK'],
  kr: ['Coreia do Sul', 'Corea del Sur', 'South Korea', 'ROK'],
  ky: ['Ilhas Cayman', 'Cayman', 'Caimão', 'Caimán'],
  lk: ['Sri Lanka', 'Ceilão', 'Ceilán', 'Ceylon'],
  ma: ['Marrocos', 'Marruecos', 'Morocco'],
  mh: ['Ilhas Marshall', 'Marshall Islands'],
  mk: ['Macedônia', 'Macedonia', 'Macedônia do Norte', 'North Macedonia', 'FYROM'],
  mm: ['Mianmar', 'Myanmar', 'Birmânia', 'Birmania', 'Burma'],
  mo: ['Macau', 'Macao'],
  nl: ['Holanda', 'Holland', 'Países Baixos', 'Países Bajos', 'Netherlands', 'The Netherlands'],
  nz: ['Nova Zelândia', 'Nueva Zelanda', 'New Zealand', 'Aotearoa'],
  pg: ['PNG', 'Papua', 'Papua-Nova Guiné', 'Papua New Guinea'],
  pr: ['Porto Rico', 'Puerto Rico'],
  ps: ['Palestina', 'Palestine'],
  ru: ['Rússia', 'Rusia', 'Russia'],
  sa: ['Arábia Saudita', 'Arabia Saudita', 'Saudi Arabia'],
  sb: ['Ilhas Salomão', 'Solomon Islands'],
  sj: ['Svalbard', 'Jan Mayen', 'Spitsbergen'],
  sr: ['Suriname', 'Surinam'],
  st: ['São Tomé', 'Sao Tome', 'São Tomé e Príncipe'],
  sz: ['Swaziland', 'Suazilândia', 'Suazilandia', 'Essuatíni', 'Eswatini'],
  tf: ['TAAF', 'Kerguelen', 'Terras Austrais'],
  th: ['Tailândia', 'Tailandia', 'Thailand', 'Sião', 'Siam'],
  tl: ['Timor-Leste', 'Timor Leste', 'East Timor'],
  tr: ['Turkey', 'Türkiye', 'Turquia', 'Turquía'],
  tt: ['Trinidad', 'Trinidad e Tobago', 'Trindade e Tobago', 'Trinidad and Tobago'],
  tw: ['Taiwan', 'Formosa', 'Taipei'],
  ua: ['Ucrânia', 'Ucrania', 'Ukraine'],
  us: ['EUA', 'USA', 'US', 'Estados Unidos', 'United States', 'United States of America', 'EEUU', 'EE. UU.'],
  va: ['Vaticano', 'Vatican', 'Vatican City', 'Santa Sé', 'Holy See'],
  vc: ['São Vicente', 'Saint Vincent', 'St Vincent'],
  vg: ['BVI', 'Ilhas Virgens Britânicas', 'British Virgin Islands'],
  vi: ['USVI', 'Ilhas Virgens Americanas', 'US Virgin Islands'],
  za: ['África do Sul', 'Sudáfrica', 'South Africa'],
}

export const normalizeCountry = (value: string) =>
  value.normalize('NFD').replace(/\p{Diacritic}/gu, '').toLowerCase().replace(/[^\p{L}\p{N}]+/gu, ' ').trim()

export function countryName(code: string, locale: Locale, fallback = code) {
  return names.get(locale)?.of(code.toUpperCase()) || fallback
}

export function wikipediaUrl(localizedName: string, locale: Locale, enWikiUrl?: string): string {
  if (locale === 'en-US' && enWikiUrl) return enWikiUrl
  const lang = locale === 'es-ES' ? 'es' : locale === 'pt-BR' ? 'pt' : 'en'
  const clean = localizedName.trim()
  if (!clean) return enWikiUrl || ''
  return `https://${lang}.wikipedia.org/wiki/Special:Search?search=${encodeURIComponent(clean)}`
}

export function countryAliases(country: { id?: string; code: string; name: string }) {
  return [
    ...new Set([
      country.name,
      country.code,
      ...(country.id ? [country.id] : []),
      ...locales.map(locale => countryName(country.code, locale)),
      ...(aliases[country.code] || []),
    ]),
  ]
}
