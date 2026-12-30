import { readFile, writeFile, access } from 'node:fs/promises'
const source = JSON.parse(await readFile(new URL('../../backend/countries.json', import.meta.url), 'utf8'))
const continents = { Africa: 'África', Asia: 'Ásia', Europe: 'Europa', Oceania: 'Oceania', 'North America': 'América do Norte', 'South America': 'América do Sul', Antarctica: 'Antártida' }
const countries = []
const passportDetails = {}
const safeHttpsUrl = (value, allowedHosts) => {
  if (typeof value !== 'string') return ''
  try {
    const parsed = new URL(value)
    if (parsed.protocol !== 'https:' || !allowedHosts.includes(parsed.hostname)) return ''
    return parsed.href
  } catch {
    return ''
  }
}
const flagSlugRe = /^https:\/\/flags\.restcountries\.com\/v5\/(?:w[0-9]+\/|svg\/)([a-z]{2}(?:-[a-z]{3})?|[a-z]{4,24}(?:-[a-z]{2,24})*)\.(?:png|svg)$/
const validCountryCodeRe = /^(?:[a-z]{2}(?:-[a-z]{3})?|[a-z]{4,24}(?:-[a-z]{2,24})*)$/
const resolveCountryCode = (item) => {
  const iso2 = item.codes?.iso2?.toLowerCase()
  if (iso2 && /^[a-z]{2}$/.test(iso2)) return iso2
  for (const url of [item.flag?.png, item.flag?.svg]) {
    if (typeof url !== 'string') continue
    const match = flagSlugRe.exec(url.trim())
    if (match?.[1] && match[1].length <= 32) return match[1]
  }
  return ''
}
for (const item of source) {
  const code = resolveCountryCode(item)
  if (!/^[A-Z]{3}$/.test(item.id) || !validCountryCodeRe.test(code)) continue
  let flag = true
  try { await access(new URL(`../public/images/board/${code}.png`, import.meta.url)) } catch { flag = false }
  // Only public display metadata and the API identifier belong in the client catalog.
  countries.push({ id: item.id, code, name: item.name.translations?.por?.common || item.name.common,
    flag, capital: item.capital?.name || '', continent: continents[item.geography.continent] || item.geography.continent })
  // Non-predicate metadata only for the passport country dialog (keeps board rules cheat-proof).
  const rawCall = Array.isArray(item.calling_codes) && typeof item.calling_codes[0] === 'string'
    ? item.calling_codes[0].trim()
    : ''
  const callingCode = rawCall ? (rawCall.startsWith('+') ? rawCall : `+${rawCall}`) : ''
  const tld = Array.isArray(item.tlds) && typeof item.tlds[0] === 'string' ? item.tlds[0].trim() : ''
  const wiki = safeHttpsUrl(item.links?.wikipedia, ['en.wikipedia.org'])
  const maps = safeHttpsUrl(item.links?.google_maps, ['goo.gl', 'maps.google.com', 'www.google.com'])
  passportDetails[item.id] = {
    ...(callingCode ? { callingCode } : {}),
    ...(tld ? { tld } : {}),
    ...(wiki ? { wiki } : {}),
    ...(maps ? { maps } : {}),
  }
}
await writeFile(new URL('../app/utils/board-countries.json', import.meta.url), JSON.stringify(countries, null, 2) + '\n')
await writeFile(new URL('../app/utils/passport-details.json', import.meta.url), JSON.stringify(passportDetails, null, 2) + '\n')
console.log(`Synced ${countries.length} public country entries and passport details`)
