// Only public clues enter the assistant; it never receives countries or verdicts.
export function reasoningHint(cell: number, attempt: number, rows: string[], columns: string[]) {
  const index = ((attempt % 3) + 3) % 3
  return [
    ['Releia a pista da linha: {clue}', rows[Math.floor(cell / 3)] || ''],
    ['Releia a pista da coluna: {clue}', columns[cell % 3] || ''],
    ['Cruze as duas condições e compare possibilidades mentalmente antes de escolher.', ''],
  ][index]!
}

const CATEGORY_HINTS: Record<string, readonly string[]> = {
  africa: [
    'Pense em grandes bacias, desertos, arquipélagos do Índico ou do Atlântico e nações ao sul do Mediterrâneo.',
    'Lembre-se de países insulares africanos, do Magrebe ao norte e das repúblicas do interior continental.',
  ],
  asia: [
    'Inclui o Oriente Médio, o Cáucaso, a Ásia Central, o subcontinente indiano e arquipélagos do Pacífico.',
    'Considere também pequenos estados costeiros, monarquias do Golfo e nações montanhosas do Himalaia.',
  ],
  europe: [
    'Lembre-se de microestados, países insulares do Atlântico e repúblicas dos Bálcãs e do Báltico.',
    'A região abrange da península Ibérica e Escandinávia até o Cáucaso e ilhas do Mediterrâneo.',
  ],
  'north-america': [
    'Além dos grandes territórios continentais, a região abrange a América Central e as ilhas do Caribe.',
    'Muitos países caribenhos e territórios insulares contam nesta região — ótimos para cruzar com idioma ou tamanho.',
  ],
  'south-america': [
    'Pense na região ao sul da América Central, incluindo nações de outros idiomas além dos ibéricos.',
    'Considere países andinos, do Cone Sul, das Guianas e territórios do Atlântico Sul.',
  ],
  oceania: [
    'Reúne territórios continentais do sul do Pacífico e muitos arquipélagos da Polinésia, Melanésia e Micronésia.',
    'Inclui tanto grandes massas terrestres quanto microestados formados por atóis no Pacífico.',
  ],
  english: [
    'Comum em antigas colônias britânicas e americanas na América, África, Caribe, Ásia e Oceania.',
    'Lembre-se de que vários arquipélagos do Caribe e do Pacífico adotam esse idioma oficialmente.',
  ],
  french: [
    'Muito presente na Europa ocidental, na África ocidental e central, no Caribe e em territórios ultramarinos.',
    'Diversas ilhas do Índico e do Pacífico também mantêm esse idioma como oficial.',
  ],
  spanish: [
    'Predomina em grande parte da América Latina, além da península ibérica e de um país africano.',
    'Além da América do Sul e Central, há nações insulares caribenhas com esse idioma oficial.',
  ],
  arabic: [
    'Idioma oficial no norte da África, no Chifre da África e em boa parte do Oriente Médio.',
    'Também aparece em arquipélagos do Oceano Índico e na península Arábica.',
  ],
  portuguese: [
    'Presente em diferentes continentes por conta de países lusófonos na América, Europa, África e Ásia.',
    'Inclui nações insulares atlânticas, países da África austral e ocidental e um país no Sudeste Asiático.',
  ],
  euro: [
    'Usado na zona do euro e em alguns microestados e territórios europeus que adotam a moeda.',
    'Também circula oficialmente em departamentos ultramarinos situados fora da Europa.',
  ],
  'us-dollar': [
    'Além da economia norte-americana, é adotado oficialmente por territórios insulares e alguns países dolarizados.',
    'Pense em países da América Central, América do Sul e Micronésia que dolarizaram sua moeda.',
  ],
  commonwealth: [
    'Organização histórica de nações com laços britânicos, presente nos cinco continentes e com vários estados insulares.',
    'Inclui também alguns países africanos que ingressaram posteriormente, sem passado colonial britânico.',
  ],
  eu: [
    'Bloco político e econômico europeu; lembre-se de que nem todo país da Europa faz parte dele.',
    'Fique atento a países alpinos, nórdicos e dos Bálcãs que optaram por ficar fora do bloco.',
  ],
  nato: [
    'Aliança militar transatlântica que reúne países da América do Norte e de boa parte da Europa.',
    'Inclui também países nórdicos recentes na aliança e uma nação transcontinental no Mediterrâneo oriental.',
  ],
  oecd: [
    'Fórum de economias desenvolvidas e emergentes na Europa, nas Américas e na região Ásia-Pacífico.',
    'Além da maioria europeia, conta com membros latino-americanos e economias avançadas do Pacífico.',
  ],
  'african-union': [
    'Organização continental que reúne praticamente todos os estados soberanos da África.',
    'Abrange tanto países do norte africano quanto arquipélagos africanos no Atlântico e no Índico.',
  ],
  schengen: [
    'Área europeia de livre circulação sem controles internos de fronteira; não coincide exatamente com a União Europeia.',
    'Inclui alguns países europeus fora da UE e exclui certos membros insulares do bloco.',
  ],
  'arab-league': [
    'Bloco regional de países do norte da África, Chifre da África e Oriente Médio ligados por laços culturais e linguísticos.',
    'Estende-se do Atlântico norte-africano até o Golfo Pérsico e ilhas do Oceano Índico.',
  ],
  g20: [
    'Grupo das maiores economias mundiais presentes nos cinco continentes.',
    'Reúne grandes potências industriais e grandes economias emergentes das Américas, Ásia, Europa e África.',
  ],
  opec: [
    'Organização de grandes países exportadores de petróleo na África, no Oriente Médio e na América do Sul.',
    'Pense em economias petrolíferas do Golfo Pérsico, do norte e oeste africanos e do norte sul-americano.',
  ],
  asean: [
    'Associação de nações do Sudeste Asiático, combinando países continentais e grandes arquipélagos.',
    'Inclui tanto grandes populações tropicais quanto uma próspera cidade-estado e um sultanato insular.',
  ],
  brics: [
    'Grupo de grandes economias emergentes que começou com cinco membros e foi ampliado recentemente.',
    'Reúne grandes nações da América do Sul, Eurásia, Ásia, África e Oriente Médio.',
  ],
  g7: [
    'Fórum restrito de sete grandes economias industrializadas da América do Norte, Europa e Ásia.',
    'São poucas opções — pense nas maiores economias tradicionais do hemisfério norte.',
  ],
  caribbean: [
    'Região insular entre as Américas, com dezenas de estados independentes e territórios ultramarinos.',
    'Combina heranças linguísticas inglesa, espanhola, francesa e neerlandesa em ilhas tropicais.',
  ],
  'east-africa': [
    'Abrange o Chifre da África, a região dos Grandes Lagos e arquipélagos tropicais do Oceano Índico.',
    'Reúne tanto países costeiros voltados ao Índico quanto nações interiores de planalto.',
  ],
  'west-africa': [
    'Estende-se do Sahel ao Golfo da Guiné, com grande diversidade entre países francófonos, anglófonos e lusófonos.',
    'Inclui ainda um arquipélago atlântico ao largo da costa ocidental africana.',
  ],
  'western-asia': [
    'Engloba o Oriente Médio, a península Arábica, o Levante e países do Cáucaso.',
    'Região de encontro entre mares interiores, desertos extensos e montanhas elevadas.',
  ],
  'northern-europe': [
    'Inclui os países nórdicos, as repúblicas bálticas e as ilhas britânicas no Atlântico Norte.',
    'Muitos países dessa sub-região ficam em altas latitudes e possuem costas recortadas ou arquipélagos.',
  ],
  'southeast-asia': [
    'Situa-se entre o sul da Ásia, o leste asiático e a Oceania, dividindo-se entre península continental e milhares de ilhas.',
    'Abriga grandes arquipélagos vulcânicos e países cortados pelo rio Mekong.',
  ],
  'southern-europe': [
    'Abrange as penínsulas Ibérica, Itálica e Balcânica, além de ilhas e microestados mediterrâneos.',
    'Muitos países dessa sub-região são banhados pelo Mar Mediterrâneo ou pelo Adriático.',
  ],
  polynesia: [
    'Grande triângulo oceânico no Pacífico central e sul, repleto de ilhas vulcânicas e atóis de coral.',
    'Inclui nações independentes e territórios próximos à Linha Internacional de Data.',
  ],
  monarchy: [
    'Estados que mantêm um monarca como chefe de Estado, seja em monarquias constitucionais, parlamentares ou absolutas.',
    'Lembre-se dos reinos europeus, sultanatos e emirados asiáticos e dos reinos da Commonwealth.',
  ],
  republic: [
    'Países cuja chefia de Estado não é hereditária, adotando sistemas presidencialistas, semipresidencialistas ou parlamentares.',
    'É a forma de governo mais comum nas Américas, na África e em grande parte da Europa e Ásia.',
  ],
  'federal-state': [
    'Nações organizadas em estados, províncias, cantões ou repúblicas autônomas sob uma constituição federal.',
    'Frequente em países de grande extensão territorial ou forte diversidade regional e linguística.',
  ],
  'left-driving': [
    'Herança histórica de sistemas rodoviários antigos; muito comum em ilhas, no sul da África e no sul da Ásia.',
    'Além do mundo britânico e caribenho, inclui grandes países insulares do leste e sudeste asiático.',
  ],
  'right-driving': [
    'Padrão adotado pela maioria dos países continentais das Américas, da Europa, do norte da África e da Ásia.',
    'Quase todo o continente americano — com poucas exceções no norte sul-americano e Caribe — usa essa mão.',
  ],
  landlocked: [
    'País cercado totalmente por terra, sem acesso direto ao oceano — frequente no interior da Europa, África e Ásia.',
    'Na América do Sul há apenas dois exemplos; já na Ásia Central e na África interior existem vários.',
  ],
  'has-coast': [
    'Inclui países continentais banhados por oceanos ou mares abertos e todas as nações insulares.',
    'Mesmo países com faixas litorâneas muito curtas em golfos ou mares abertos entram nessa categoria.',
  ],
  'north-hemisphere': [
    'Aqui vale o centro geográfico acima da Linha do Equador — inclui toda a Europa e quase toda a Ásia.',
    'Também abrange toda a América do Norte e Central, além da metade norte da África.',
  ],
  'south-hemisphere': [
    'Vale o centro geográfico abaixo da Linha do Equador — frequente no Cone Sul, sul da África e Oceania.',
    'Atenção a países cortados pela Linha do Equador: o que conta é o lado do centro geográfico.',
  ],
  'east-hemisphere': [
    'Centro geográfico a leste do Meridiano de Greenwich — engloba quase toda a Ásia, Oceania e leste africano.',
    'Inclui também a maior parte da Europa continental e do Oriente Médio.',
  ],
  'west-hemisphere': [
    'Centro geográfico a oeste do Meridiano de Greenwich — inclui as Américas e o extremo oeste da Europa e África.',
    'Lembre-se de países atlânticos europeus e do extremo oeste africano que também ficam a oeste de Greenwich.',
  ],
  'population-10m': [
    'Nações com mais de dez milhões de habitantes; além dos gigantes globais, há vários países densos na Ásia e África.',
    'Vários países de área pequena, mas muito populosos na Europa e Ásia, ultrapassam essa marca.',
  ],
  'population-under-10m': [
    'Muitos países europeus, da América Central, do Caribe, do Oriente Médio e da Oceania ficam abaixo desse porte.',
    'Há também países extensos e pouco povoados na Ásia, África e Oceania abaixo dessa faixa.',
  ],
  'area-500k': [
    'Territórios extensos, maiores que meio milhão de km² — compare mentalmente países continentais em cada região.',
    'Na América do Sul e na África há diversos exemplos amplos acima desse tamanho.',
  ],
  'area-under-500k': [
    'Abrange países de porte médio, pequenos estados e nações insulares abaixo de meio milhão de km².',
    'A maior parte dos países da Europa, América Central, Caribe e Oceania se encaixa aqui.',
  ],
  'borders-5-plus': [
    'Pense em países encravados no interior de grandes continentes, cercados por vários vizinhos terrestres.',
    'Costuma incluir grandes países continentais e nações centrais da Europa, África e Ásia.',
  ],
  'borders-8-plus': [
    'Poucos países no mundo têm oito ou mais vizinhos terrestres; foque em grandes territórios continentais centrais.',
    'Pense nas maiores extensões continentais da Europa, Ásia, África e América do Sul.',
  ],
  'timezones-3-plus': [
    'Países muito largos no sentido leste-oeste ou com territórios ultramarinos costumam ter vários fusos.',
    'Arquipélagos extensos no Pacífico e grandes potências continentais costumam cumprir essa regra.',
  ],
  'timezones-5-plus': [
    'Geralmente exige extensão continental enorme ou muitos territórios espalhados por diferentes oceanos.',
    'São pouquíssimos países no mundo — lembre-se tanto dos gigantes continentais quanto dos que têm territórios ultramarinos.',
  ],
  independent: [
    'Estados soberanos reconhecidos internacionalmente; exclui territórios dependentes e regiões ultramarinas.',
    'Inclui desde grandes potências até pequenos estados soberanos insulares e microestados europeus.',
  ],
  'non-independent': [
    'Inclui dependências, coletividades ultramarinas e territórios administrados por outra soberania.',
    'Muitos ficam no Caribe, no Atlântico Sul, no Pacífico ou em regiões polares.',
  ],
  'un-member': [
    'A quase totalidade dos estados soberanos do planeta integra a organização — observe raras exceções.',
    'Quase todo país independente do catálogo cumpre esta condição.',
  ],
  'not-un-member': [
    'Reúne principalmente territórios não independentes e alguns estados com status internacional especial.',
    'Inclui territórios ultramarinos, dependências insulares e observadores permanentes.',
  ],
  'flag-star': [
    'Estrelas aparecem muito em bandeiras da África, da Ásia, das Américas e da Oceania.',
    'Vale uma estrela sozinha, várias em fila ou uma constelação inteira.',
  ],
  'flag-cross': [
    'Pense nos países nórdicos e nas ilhas que levam a bandeira britânica no canto.',
    'Repare nos brasões: muitas coroas e escudos trazem uma cruz pequena.',
  ],
  'flag-green': [
    'Verde é muito comum em bandeiras da África e de países de tradição islâmica.',
    'Qualquer detalhe verde serve, inclusive no brasão.',
  ],
  'flag-animal': [
    'Pense em águias, leões, aves e outros bichos, quase sempre dentro do brasão.',
    'Procure bem: em várias bandeiras o animal é um detalhe pequeno.',
  ],
  'neighbor-brazil': [
    'Só dois países sul-americanos não fazem fronteira com ele.',
    'Percorra o mapa do Cone Sul até as Guianas.',
  ],
  'neighbor-china': [
    'Os vizinhos vão do Himalaia às estepes da Ásia Central.',
    'Pense também no Sudeste Asiático continental e no extremo leste.',
  ],
  'neighbor-france': [
    'Pense nos Pireneus, nos Alpes e no rio Reno.',
    'Há microestados entre os vizinhos.',
  ],
  'neighbor-germany': [
    'Fica no centro da Europa, com vizinhos em todas as direções.',
    'Pense nos Alpes, no mar do Norte e no Báltico.',
  ],
  'neighbor-russia': [
    'Os vizinhos vão do Ártico europeu ao Pacífico.',
    'Pense também no Cáucaso e no enclave às margens do Báltico.',
  ],
  'no-land-border': [
    'Quase sempre são ilhas, mas algumas ilhas são divididas entre países.',
    'O Caribe e o Pacífico têm dezenas de exemplos.',
  ],
}

export function categoryHintKey(slug: string, attempt = 0): string | null {
  const hints = CATEGORY_HINTS[slug]
  if (!hints || hints.length === 0) return null
  const index = ((attempt % hints.length) + hints.length) % hints.length
  return hints[index] ?? null
}

export function allCategoryHintKeys(): string[] {
  return Object.values(CATEGORY_HINTS).flat()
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

function isoDayDiff(later: string, earlier: string): number {
  const a = Date.parse(`${later}T00:00:00Z`)
  const b = Date.parse(`${earlier}T00:00:00Z`)
  if (Number.isNaN(a) || Number.isNaN(b)) return 999
  return Math.round((a - b) / 86_400_000)
}

export interface DailyStreakRecord {
  current: number
  best: number
  last: string
  correct: number
}

/** Counts a finished daily board, won or lost. Repeated or older dates change nothing. */
export function recordDailyStreak(streak: DailyStreakRecord | null, date: string, correct: number): DailyStreakRecord {
  if (streak && date <= streak.last) return streak
  const current = streak && isoDayDiff(date, streak.last) === 1 ? streak.current + 1 : 1
  return { current, best: Math.max(current, streak?.best ?? 0), last: date, correct }
}

/** The streak survives until the end of the day after the last board. */
export function activeDailyStreak(streak: DailyStreakRecord | null, today: string): number {
  if (!streak) return 0
  const gap = isoDayDiff(today, streak.last)
  return gap === 0 || gap === 1 ? streak.current : 0
}

export function mergeDailyStreak(local: DailyStreakRecord | null, incoming: DailyStreakRecord): DailyStreakRecord {
  if (!local) return incoming
  const best = Math.max(local.best, incoming.best)
  const newest = incoming.last > local.last || (incoming.last === local.last && incoming.current > local.current) ? incoming : local
  return { ...newest, best }
}

export interface ShareCardOptions {
  title: string
  subtitle?: string
  timeText: string
  scoreText: string
  cells: readonly boolean[]
  rarityAvg?: number | null
  rarityLabel?: string
  streakText?: string
  url?: string
}

export function buildShareText(options: ShareCardOptions): string {
  const score = [options.scoreText, options.timeText]
  if (options.streakText) score.push(options.streakText)
  if (typeof options.rarityAvg === 'number' && options.rarityAvg > 0 && options.rarityLabel) {
    score.push(`${options.rarityLabel}: ${options.rarityAvg}%`)
  }
  const lines = [options.subtitle ? `${options.title} · ${options.subtitle}` : options.title, score.join(' · ')]
  for (let start = 0; start < options.cells.length; start += 3) {
    lines.push(options.cells.slice(start, start + 3).map(ok => ok ? '🟩' : '🟥').join(''))
  }
  if (options.url) lines.push('', options.url)
  return lines.join('\n')
}

export interface ChallengeDuelPlayer {
  id: number
  playerName: string
  isSelf: boolean
  finished: boolean
  correctCount?: number
  durationMs?: number
}

export interface ChallengeDuelOutcome {
  state: 'pending' | 'self-won' | 'opponent-won' | 'draw'
  winnerId: number | null
  reason: 'score' | 'time' | null
  self: ChallengeDuelPlayer | null
  opponent: ChallengeDuelPlayer | null
}

/**
 * Resolves a 1v1 challenge: most correct answers wins; ties are broken by fastest time.
 */
export function resolveChallengeDuel(participants: readonly ChallengeDuelPlayer[]): ChallengeDuelOutcome {
  const self = participants.find(p => p.isSelf) ?? participants[0] ?? null
  const opponent = participants.find(p => p !== self) ?? null
  if (!self || !opponent || !self.finished || !opponent.finished) {
    return { state: 'pending', winnerId: null, reason: null, self, opponent }
  }
  const selfScore = self.correctCount ?? 0
  const oppScore = opponent.correctCount ?? 0
  if (selfScore !== oppScore) {
    const selfWon = selfScore > oppScore
    return {
      state: selfWon ? 'self-won' : 'opponent-won',
      winnerId: selfWon ? self.id : opponent.id,
      reason: 'score',
      self,
      opponent,
    }
  }
  const selfTime = self.durationMs ?? Number.MAX_SAFE_INTEGER
  const oppTime = opponent.durationMs ?? Number.MAX_SAFE_INTEGER
  if (selfTime !== oppTime) {
    const selfWon = selfTime < oppTime
    return {
      state: selfWon ? 'self-won' : 'opponent-won',
      winnerId: selfWon ? self.id : opponent.id,
      reason: 'time',
      self,
      opponent,
    }
  }
  return { state: 'draw', winnerId: null, reason: null, self, opponent }
}

export interface RarityEntry {
  entityId: string
  pickCount: number
  totalPicks: number
  percentage: number
}

/**
 * Finds the rarest valid cell pick (lowest percentage, breaking ties by lowest pickCount).
 */
export function rarestCellPick(rarity: readonly (RarityEntry | null | undefined)[] | undefined): RarityEntry | null {
  if (!rarity || rarity.length === 0) return null
  let best: RarityEntry | null = null
  for (const entry of rarity) {
    if (!entry) continue
    if (
      !best
      || entry.percentage < best.percentage
      || (entry.percentage === best.percentage && entry.pickCount < best.pickCount)
    ) {
      best = entry
    }
  }
  return best
}

/**
 * Returns today's date in YYYY-MM-DD using the user's local timezone.
 */
export function localTodayISO(now = new Date()): string {
  const parts = new Intl.DateTimeFormat('en-CA', { year: 'numeric', month: '2-digit', day: '2-digit' }).formatToParts(now)
  const get = (type: string) => parts.find(p => p.type === type)?.value || ''
  return `${get('year')}-${get('month')}-${get('day')}`
}

export function formatCountdown(ms: number): string {
  const totalSeconds = Math.max(0, Math.floor(ms / 1000))
  const hours = Math.floor(totalSeconds / 3600)
  const mins = Math.floor((totalSeconds % 3600) / 60)
  const secs = totalSeconds % 60
  return [hours, mins, secs].map(v => String(v).padStart(2, '0')).join(':')
}

export interface ContinentBadge {
  continent: string
  unlocked: number
  total: number
  completed: boolean
}

export interface SuggestedPassportGoal {
  continent: string
  remaining: number
  unlocked: number
  total: number
}

export interface PassportProgress {
  totalUnlocked: number
  totalCountries: number
  continents: ContinentBadge[]
  suggestedGoal: SuggestedPassportGoal | null
}

const PASSPORT_CONTINENTS = ['África', 'América do Norte', 'América do Sul', 'Antártida', 'Ásia', 'Europa', 'Oceania'] as const

export function computePassportProgress(
  catalog: readonly { id: string; continent: string }[],
  discoveredIds: ReadonlySet<string>,
): PassportProgress {
  const counts = new Map<string, { unlocked: number; total: number }>()
  for (const name of PASSPORT_CONTINENTS) counts.set(name, { unlocked: 0, total: 0 })
  let totalUnlocked = 0
  for (const item of catalog) {
    const bucket = counts.get(item.continent) ?? { unlocked: 0, total: 0 }
    bucket.total++
    if (discoveredIds.has(item.id)) {
      bucket.unlocked++
      totalUnlocked++
    }
    counts.set(item.continent, bucket)
  }
  const continents: ContinentBadge[] = []
  for (const [continent, { unlocked, total }] of counts.entries()) {
    if (total <= 0) continue
    continents.push({ continent, unlocked, total, completed: unlocked >= total })
  }
  const unfinished = continents.filter(c => !c.completed)
  let suggestedGoal: SuggestedPassportGoal | null = null
  for (const cont of unfinished) {
    const remaining = cont.total - cont.unlocked
    if (
      !suggestedGoal
      || remaining < suggestedGoal.remaining
      || (remaining === suggestedGoal.remaining && cont.unlocked > suggestedGoal.unlocked)
    ) {
      suggestedGoal = { continent: cont.continent, remaining, unlocked: cont.unlocked, total: cont.total }
    }
  }
  return { totalUnlocked, totalCountries: catalog.length, continents, suggestedGoal }
}

const CATEGORY_CRITERIA: Record<string, string> = {
  'north-hemisphere': 'Pelo centro geográfico.',
  'south-hemisphere': 'Pelo centro geográfico.',
  'east-hemisphere': 'Pelo centro geográfico.',
  'west-hemisphere': 'Pelo centro geográfico.',
  independent: 'Apenas estados soberanos.',
  'non-independent': 'Territórios sem soberania plena.',
  'un-member': 'Apenas membros plenos da ONU.',
  'not-un-member': 'Não membros plenos da ONU.',
  europe: 'Inclui transcontinentais (REST Countries).',
  asia: 'Inclui transcontinentais (REST Countries).',
  'borders-5-plus': 'Fronteiras terrestres diretas.',
  'borders-8-plus': 'Fronteiras terrestres diretas.',
  'no-land-border': 'Fronteiras terrestres diretas.',
  'neighbor-brazil': 'Fronteiras terrestres diretas.',
  'neighbor-china': 'Fronteiras terrestres diretas.',
  'neighbor-france': 'Territórios ultramarinos contam à parte.',
  'neighbor-germany': 'Fronteiras terrestres diretas.',
  'neighbor-russia': 'Fronteiras terrestres diretas.',
  'flag-star': 'Vale a bandeira oficial, com brasão quando houver.',
  'flag-cross': 'Vale qualquer cruz, inclusive em brasões e coroas.',
  'flag-green': 'Vale a bandeira oficial, com brasão quando houver.',
  'flag-animal': 'Vale a bandeira oficial, com brasão quando houver.',
  'timezones-3-plus': 'Inclui territórios ultramarinos.',
  'timezones-5-plus': 'Inclui territórios ultramarinos.',
  'population-10m': 'Estimativa REST Countries.',
  'population-under-10m': 'Estimativa REST Countries.',
  'area-500k': 'Área total REST Countries.',
  'area-under-500k': 'Área total REST Countries.',
}

export function categoryCriteriaKey(slug: string): string | null {
  return CATEGORY_CRITERIA[slug] ?? null
}

export function allCategoryCriteriaKeys(): string[] {
  return [...new Set(Object.values(CATEGORY_CRITERIA))]
}

export function difficultyBadgeTone(difficulty?: string | null): 'success' | 'warning' | 'danger' | 'neutral' {
  if (difficulty === 'easy') return 'success'
  if (difficulty === 'medium') return 'warning'
  if (difficulty === 'hard') return 'danger'
  return 'neutral'
}

export function difficultyLabelKey(difficulty?: string | null): string | null {
  if (difficulty === 'easy') return 'Fácil'
  if (difficulty === 'medium') return 'Média'
  if (difficulty === 'hard') return 'Difícil'
  return null
}
