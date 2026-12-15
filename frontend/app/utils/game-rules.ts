// Only public clues enter the assistant; it never receives countries or verdicts.
export function reasoningHint(cell: number, attempt: number, rows: string[], columns: string[]) {
  const index = ((attempt % 3) + 3) % 3
  return [
    ['Releia a pista da linha: {clue}', rows[Math.floor(cell / 3)] || ''],
    ['Releia a pista da coluna: {clue}', columns[cell % 3] || ''],
    ['Cruze as duas condições e compare possibilidades mentalmente antes de escolher.', ''],
  ][index]!
}

const CATEGORY_HINTS: Record<string, string> = {
  africa: 'Pense em grandes bacias, desertos, arquipélagos do Índico ou do Atlântico e nações ao sul do Mediterrâneo.',
  asia: 'Inclui o Oriente Médio, o Cáucaso, a Ásia Central, o subcontinente indiano e arquipélagos do Pacífico.',
  europe: 'Lembre-se de microestados, países insulares do Atlântico e repúblicas dos Bálcãs e do Báltico.',
  'north-america': 'Além dos grandes territórios continentais, a região abrange a América Central e as ilhas do Caribe.',
  'south-america': 'Pense na região ao sul da América Central, incluindo nações de outros idiomas além dos ibéricos.',
  oceania: 'Reúne territórios continentais do sul do Pacífico e muitos arquipélagos da Polinésia, Melanésia e Micronésia.',
  english: 'Comum em antigas colônias britânicas e americanas na América, África, Caribe, Ásia e Oceania.',
  french: 'Muito presente na Europa ocidental, na África ocidental e central, no Caribe e em territórios ultramarinos.',
  spanish: 'Predomina em grande parte da América Latina, além da península ibérica e de um país africano.',
  arabic: 'Idioma oficial no norte da África, no Chifre da África e em boa parte do Oriente Médio.',
  portuguese: 'Presente em diferentes continentes por conta de países lusófonos na América, Europa, África e Ásia.',
  euro: 'Usado na zona do euro e em alguns microestados e territórios europeus que adotam a moeda.',
  'us-dollar': 'Além da economia norte-americana, é adotado oficialmente por territórios insulares e alguns países dolarizados.',
  commonwealth: 'Organização histórica de nações com laços britânicos, presente nos cinco continentes e com vários estados insulares.',
  eu: 'Bloco político e econômico europeu; lembre-se de que nem todo país da Europa faz parte dele.',
  nato: 'Aliança militar transatlântica que reúne países da América do Norte e de boa parte da Europa.',
  oecd: 'Fórum de economias desenvolvidas e emergentes na Europa, nas Américas e na região Ásia-Pacífico.',
  'left-driving': 'Herança histórica de sistemas rodoviários antigos; muito comum em ilhas, no sul da África e no sul da Ásia.',
  'right-driving': 'Padrão adotado pela maioria dos países continentais das Américas, da Europa, do norte da África e da Ásia.',
  landlocked: 'País cercado totalmente por terra, sem acesso direto ao oceano — frequente no interior da Europa, África e Ásia.',
  'has-coast': 'Inclui países continentais banhados por oceanos ou mares abertos e todas as nações insulares.',
  'north-hemisphere': 'Aqui vale o centro geográfico acima da Linha do Equador — inclui toda a Europa e quase toda a Ásia.',
  'south-hemisphere': 'Vale o centro geográfico abaixo da Linha do Equador — frequente no Cone Sul, sul da África e Oceania.',
  'east-hemisphere': 'Centro geográfico a leste do Meridiano de Greenwich — engloba quase toda a Ásia, Oceania e leste africano.',
  'west-hemisphere': 'Centro geográfico a oeste do Meridiano de Greenwich — inclui as Américas e o extremo oeste da Europa e África.',
  'population-10m': 'Nações com mais de dez milhões de habitantes; além dos gigantes globais, há vários países densos na Ásia e África.',
  'population-under-10m': 'Muitos países europeus, da América Central, do Caribe, do Oriente Médio e da Oceania ficam abaixo desse porte.',
  'area-500k': 'Territórios extensos, maiores que meio milhão de km² — compare mentalmente países continentais em cada região.',
  'area-under-500k': 'Abrange países de porte médio, pequenos estados e nações insulares abaixo de meio milhão de km².',
  'borders-5-plus': 'Pense em países encravados no interior de grandes continentes, cercados por vários vizinhos terrestres.',
  'borders-8-plus': 'Poucos países no mundo têm oito ou mais vizinhos terrestres; foque em grandes territórios continentais centrais.',
  'timezones-3-plus': 'Países muito largos no sentido leste-oeste ou com territórios ultramarinos costumam ter vários fusos.',
  'timezones-5-plus': 'Geralmente exige extensão continental enorme ou muitos territórios espalhados por diferentes oceanos.',
  independent: 'Estados soberanos reconhecidos internacionalmente; exclui territórios dependentes e regiões ultramarinas.',
  'non-independent': 'Inclui dependências, coletividades ultramarinas e territórios administrados por outra soberania.',
  'un-member': 'A quase totalidade dos estados soberanos do planeta integra a organização — observe raras exceções.',
  'not-un-member': 'Reúne principalmente territórios não independentes e alguns estados com status internacional especial.',
}

export function categoryHintKey(slug: string): string | null {
  return CATEGORY_HINTS[slug] ?? null
}

/**
 * Picks the next fact ID avoiding previously seen items until the cycle finishes.
 * When resetting the cycle, skips `lastShownId` if another option exists.
 */
export function pickNextFactId(factIds: number[], seenIds: number[], lastShownId?: number): { id: number; nextSeen: number[] } | null {
  if (factIds.length === 0) return null
  const available = new Set(factIds)
  const validSeen = seenIds.filter(id => available.has(id))
  const seenSet = new Set(validSeen)
  const unseen = factIds.filter(id => !seenSet.has(id))
  if (unseen.length > 0) {
    const chosen = unseen[0]!
    return { id: chosen, nextSeen: [...validSeen, chosen] }
  }
  const freshPool = factIds.length > 1 && lastShownId !== undefined
    ? factIds.filter(id => id !== lastShownId)
    : factIds
  const chosen = freshPool[0]!
  return { id: chosen, nextSeen: [chosen] }
}
