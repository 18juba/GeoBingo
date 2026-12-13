import { readFile, writeFile, access } from 'node:fs/promises'
const source = JSON.parse(await readFile(new URL('../../backend/countries.json', import.meta.url), 'utf8'))
const continents = { Africa: 'África', Asia: 'Ásia', Europe: 'Europa', Oceania: 'Oceania', 'North America': 'América do Norte', 'South America': 'América do Sul', Antarctica: 'Antártida' }
const countries = []
for (const item of source) {
  const code = item.codes?.iso2?.toLowerCase()
  if (!/^[A-Z]{3}$/.test(item.id) || !/^[a-z]{2}$/.test(code || '')) continue
  let flag = true
  try { await access(new URL(`../public/images/board/${code}.png`, import.meta.url)) } catch { flag = false }
  // Only public display metadata and the API identifier belong in the client catalog.
  countries.push({ id: item.id, code, name: item.name.translations?.por?.common || item.name.common,
    flag, capital: item.capital?.name || '', continent: continents[item.geography.continent] || item.geography.continent })
}
await writeFile(new URL('../app/utils/board-countries.json', import.meta.url), JSON.stringify(countries, null, 2) + '\n')
console.log(`Synced ${countries.length} public country entries`)
