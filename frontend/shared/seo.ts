export type SeoLocale = 'pt-BR' | 'en-US' | 'es-ES'

export const SITE_URL = 'https://geobingo.earth'
export const SITE_NAME = 'GeoBingo'
export const OG_IMAGE_PATH = '/images/og-cover.png'
export const OG_IMAGE_WIDTH = 1200
export const OG_IMAGE_HEIGHT = 630

export const INDEX_ROBOTS = 'index, follow, max-image-preview:large, max-snippet:-1, max-video-preview:-1'
export const NOINDEX_ROBOTS = 'noindex, follow'

export const OG_LOCALES: Record<SeoLocale, string> = {
  'pt-BR': 'pt_BR',
  'en-US': 'en_US',
  'es-ES': 'es_ES',
}

export const GUIDE_PATHS: Record<SeoLocale, string> = {
  'pt-BR': '/como-jogar',
  'en-US': '/en',
  'es-ES': '/es',
}

export const CREATORS = [
  {
    name: 'Stephany Oliveira',
    url: 'https://www.stephanyportfolio.work/',
    jobTitle: 'Frontend, UI/UX & Sound Design',
  },
  {
    name: 'Jorge Lucas',
    url: 'https://jorge-lucas.vercel.app/',
    jobTitle: 'Backend, Monitoring & Data Engineering',
  },
] as const

export interface AlternateLink {
  hreflang: string
  href: string
}

export interface SitemapImage {
  loc: string
  title: string
  caption?: string
}

export interface SitemapRoute {
  path: string
  changefreq: 'daily' | 'weekly' | 'monthly'
  priority: string
  alternates?: AlternateLink[]
  images?: SitemapImage[]
}

export interface GuideStep {
  title: string
  text: string
}

export interface GuideMode {
  title: string
  badge: string
  text: string
}

export interface GuideCategoryGroup {
  title: string
  items: readonly string[]
}

export interface GuideFaq {
  question: string
  answer: string
}

export interface GuideContent {
  locale: SeoLocale
  path: string
  metaTitle: string
  metaDescription: string
  ogImageAlt: string
  breadcrumbHome: string
  breadcrumbCurrent: string
  backToMenu: string
  eyebrow: string
  h1: string
  lead: string
  stats: readonly string[]
  ctaPlay: string
  ctaPractice: string
  ctaArchive: string
  ctaRanking: string
  ctaPassport: string
  howToTitle: string
  howToDescription: string
  steps: readonly GuideStep[]
  modesTitle: string
  modes: readonly GuideMode[]
  categoriesTitle: string
  categoriesLead: string
  categoryGroups: readonly GuideCategoryGroup[]
  assistantsTitle: string
  assistantsLead: string
  assistantEdson: { name: string; species: string; text: string }
  assistantGuilherme: { name: string; species: string; text: string }
  accessibilityNotes: readonly string[]
  faqTitle: string
  faqs: readonly GuideFaq[]
}

export function normalizeBaseUrl(baseUrl = SITE_URL): string {
  const trimmed = baseUrl.trim().replace(/\/+$/, '')
  return trimmed || SITE_URL
}

export function canonicalUrl(path: string, baseUrl = SITE_URL): string {
  const origin = normalizeBaseUrl(baseUrl)
  if (!path || path === '/') return `${origin}/`
  const cleanPath = path.startsWith('/') ? path : `/${path}`
  return `${origin}${cleanPath.replace(/\/+$/, '')}`
}

export function ogImageUrl(baseUrl = SITE_URL): string {
  return `${normalizeBaseUrl(baseUrl)}${OG_IMAGE_PATH}`
}

export function alternateOgLocales(locale: SeoLocale): string[] {
  return (Object.keys(OG_LOCALES) as SeoLocale[])
    .filter(item => item !== locale)
    .map(item => OG_LOCALES[item])
}

export function guideAlternateLinks(baseUrl = SITE_URL): AlternateLink[] {
  return [
    { hreflang: 'pt-BR', href: canonicalUrl(GUIDE_PATHS['pt-BR'], baseUrl) },
    { hreflang: 'en', href: canonicalUrl(GUIDE_PATHS['en-US'], baseUrl) },
    { hreflang: 'es', href: canonicalUrl(GUIDE_PATHS['es-ES'], baseUrl) },
    { hreflang: 'x-default', href: canonicalUrl(GUIDE_PATHS['en-US'], baseUrl) },
  ]
}

export function getSitemapRoutes(baseUrl = SITE_URL): SitemapRoute[] {
  const guideAlternates = guideAlternateLinks(baseUrl)
  const coverImage: SitemapImage = {
    loc: ogImageUrl(baseUrl),
    title: 'GeoBingo · Daily 3×3 Geography Grid Game',
    caption: 'Pixel-art daily geography puzzle with 258 countries, flags, 1v1 duels and country passport.',
  }
  const globeImage: SitemapImage = {
    loc: `${normalizeBaseUrl(baseUrl)}/images/globo.png`,
    title: 'GeoBingo Pixel Art Globe',
  }

  return [
    { path: '/', changefreq: 'daily', priority: '1.0', images: [coverImage, globeImage] },
    { path: '/como-jogar', changefreq: 'weekly', priority: '0.9', alternates: guideAlternates, images: [coverImage] },
    { path: '/en', changefreq: 'weekly', priority: '0.9', alternates: guideAlternates, images: [coverImage] },
    { path: '/es', changefreq: 'weekly', priority: '0.9', alternates: guideAlternates, images: [coverImage] },
    { path: '/game', changefreq: 'daily', priority: '0.9' },
    { path: '/ranking', changefreq: 'daily', priority: '0.8' },
    { path: '/rodadas', changefreq: 'daily', priority: '0.8' },
    { path: '/passaporte', changefreq: 'weekly', priority: '0.8' },
  ]
}

function escapeXml(value: string): string {
  return value
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;')
    .replaceAll('"', '&quot;')
    .replaceAll("'", '&apos;')
}

export function buildSitemapXml(lastmodDate: string, baseUrl = SITE_URL): string {
  const routes = getSitemapRoutes(baseUrl)
  const lines = [
    '<?xml version="1.0" encoding="UTF-8"?>',
    '<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:xhtml="http://www.w3.org/1999/xhtml" xmlns:image="http://www.google.com/schemas/sitemap-image/1.1">',
  ]

  for (const route of routes) {
    lines.push('  <url>')
    lines.push(`    <loc>${escapeXml(canonicalUrl(route.path, baseUrl))}</loc>`)
    lines.push(`    <lastmod>${escapeXml(lastmodDate)}</lastmod>`)
    lines.push(`    <changefreq>${route.changefreq}</changefreq>`)
    lines.push(`    <priority>${route.priority}</priority>`)
    if (route.alternates) {
      for (const alt of route.alternates) {
        lines.push(`    <xhtml:link rel="alternate" hreflang="${escapeXml(alt.hreflang)}" href="${escapeXml(alt.href)}" />`)
      }
    }
    if (route.images) {
      for (const img of route.images) {
        lines.push('    <image:image>')
        lines.push(`      <image:loc>${escapeXml(img.loc)}</image:loc>`)
        lines.push(`      <image:title>${escapeXml(img.title)}</image:title>`)
        if (img.caption) {
          lines.push(`      <image:caption>${escapeXml(img.caption)}</image:caption>`)
        }
        lines.push('    </image:image>')
      }
    }
    lines.push('  </url>')
  }

  lines.push('</urlset>')
  return `${lines.join('\n')}\n`
}

const GAME_SCHEMA_COPY: Record<SeoLocale, {
  description: string
  keywords: string
  featureList: readonly string[]
}> = {
  'pt-BR': {
    description: 'GeoBingo é um jogo diário gratuito de geografia em grade 3×3 no navegador. Cruze pistas de 66 categorias entre 258 países e territórios, jogue no modo diário, treino ou duelo 1v1, colecione bandeiras em pixel art no Passaporte e desbloqueie 2.322 curiosidades.',
    keywords: 'GeoBingo, jogo de geografia, jogo diário de geografia, bingo de países, grade 3x3 geografia, quiz de países, jogo de bandeiras, passaporte de países, duelo de geografia 1v1, pixel art, Wordle de geografia',
    featureList: [
      'Desafio diário em grade 3×3 com validação atômica, cronômetro, sequência diária e raridade de escolhas',
      'Modo treino ilimitado com níveis de dificuldade (Qualquer, Fácil, Média, Difícil) e validação casa a casa',
      'Duelo 1v1 entre amigos com código ou link compartilhável na mesma cartela',
      'Passaporte colecionável com 258 países e territórios em bandeiras pixel art e 2.322 curiosidades curadas',
      'Arquivo de cartelas passadas e ranking diário por data',
      'Dois assistentes (Edson e Guilherme) com dicas conceituais sem spoilers',
      'Gratuito, sem cadastro, instalável como PWA e disponível em Português, Inglês e Espanhol',
    ],
  },
  'en-US': {
    description: 'GeoBingo is a free daily 3×3 geography grid puzzle game played directly in the browser. Cross-match clues across 66 categories and 258 countries and territories, play Daily Challenge, Practice, or 1v1 Friend Duels, collect pixel-art flags in your Passport, and unlock 2,322 curated trivia facts.',
    keywords: 'GeoBingo, daily geography game, 3x3 country grid game, geography trivia puzzle, world flags game, country passport, 1v1 geography duel, pixel art geography game, browser puzzle game, free geography quiz',
    featureList: [
      'Daily 3×3 geography board with atomic server validation, timer, daily streaks, and pick rarity stats',
      'Unlimited Practice mode with selectable difficulty (Any, Easy, Medium, Hard) and instant cell validation',
      '1v1 Friend Duel mode via shareable room code or link on the exact same 3×3 board',
      'Collectible Country Passport with 258 countries and territories, pixel-art flags, and 2,322 curated facts',
      'Past daily boards archive and filterable daily leaderboard',
      'Two bird assistants (Edson and Guilherme) offering spoiler-free conceptual hints',
      'Free to play with no account required, PWA installable, in English, Portuguese, and Spanish',
    ],
  },
  'es-ES': {
    description: 'GeoBingo es un juego diario gratuito de geografía en cuadrícula 3×3 en el navegador. Combina pistas de 66 categorías entre 258 países y territorios, juega Desafío diario, Práctica o Duelos 1v1 con amigos, colecciona banderas en pixel art en el Pasaporte y desbloquea 2.322 curiosidades.',
    keywords: 'GeoBingo, juego de geografía, juego diario de geografía, bingo de países, cuadrícula 3x3 países, quiz de geografía, banderas en pixel art, pasaporte de países, duelo de geografía 1v1',
    featureList: [
      'Desafío diario en cuadrícula 3×3 con validación atómica, cronómetro, racha diaria y rareza de elecciones',
      'Modo práctica ilimitado con niveles de dificultad (Cualquiera, Fácil, Media, Difícil) y validación casilla a casilla',
      'Duelo 1v1 con amigos mediante código o enlace compartido en el mismo cartón',
      'Pasaporte coleccionable con 258 países y territorios en banderas pixel art y 2.322 curiosidades curadas',
      'Archivo de cartones anteriores y clasificación diaria por fecha',
      'Dos asistentes (Edson y Guilherme) con pistas conceptuales sin spoilers',
      'Gratis, sin registro, instalable como PWA y disponible en Español, Portugués e Inglés',
    ],
  },
}

export function buildGameEntityNode(locale: SeoLocale, baseUrl = SITE_URL): Record<string, unknown> {
  const origin = normalizeBaseUrl(baseUrl)
  const copy = GAME_SCHEMA_COPY[locale]
  return {
    '@type': ['VideoGame', 'WebApplication'],
    '@id': `${origin}/#game`,
    name: SITE_NAME,
    alternateName: ['Geo Bingo', 'GeoBingo Earth'],
    url: `${origin}/`,
    image: ogImageUrl(origin),
    description: copy.description,
    applicationCategory: 'GameApplication',
    applicationSubCategory: 'Geography Puzzle and Trivia Game',
    operatingSystem: 'Any (Web Browser)',
    browserRequirements: 'Requires JavaScript and a modern HTML5 web browser',
    gamePlatform: ['Web Browser', 'Desktop', 'Mobile Web', 'PWA'],
    playMode: ['SinglePlayer', 'MultiPlayer'],
    numberOfPlayers: {
      '@type': 'QuantitativeValue',
      minValue: 1,
      maxValue: 2,
    },
    genre: ['Geography', 'Puzzle', 'Trivia', 'Educational', 'Daily Grid Game'],
    inLanguage: ['pt-BR', 'en-US', 'es-ES'],
    isAccessibleForFree: true,
    offers: {
      '@type': 'Offer',
      price: '0',
      priceCurrency: 'USD',
      availability: 'https://schema.org/InStock',
    },
    creator: CREATORS.map(person => ({
      '@type': 'Person',
      name: person.name,
      url: person.url,
      jobTitle: person.jobTitle,
    })),
    featureList: copy.featureList,
    keywords: copy.keywords,
  }
}

export function buildWebsiteNode(locale: SeoLocale, baseUrl = SITE_URL): Record<string, unknown> {
  const origin = normalizeBaseUrl(baseUrl)
  return {
    '@type': 'WebSite',
    '@id': `${origin}/#website`,
    name: SITE_NAME,
    alternateName: ['Geo Bingo', 'GeoBingo Earth'],
    url: `${origin}/`,
    inLanguage: ['pt-BR', 'en-US', 'es-ES'],
    description: GAME_SCHEMA_COPY[locale].description,
    about: { '@id': `${origin}/#game` },
  }
}

export function buildBreadcrumbNode(items: Array<{ name: string; path: string }>, baseUrl = SITE_URL): Record<string, unknown> {
  return {
    '@type': 'BreadcrumbList',
    itemListElement: items.map((item, index) => ({
      '@type': 'ListItem',
      position: index + 1,
      name: item.name,
      item: canonicalUrl(item.path, baseUrl),
    })),
  }
}

export function buildHomeJsonLd(locale: SeoLocale, baseUrl = SITE_URL): Record<string, unknown> {
  return {
    '@context': 'https://schema.org',
    '@graph': [
      buildWebsiteNode(locale, baseUrl),
      buildGameEntityNode(locale, baseUrl),
    ],
  }
}

export function buildPageJsonLd(options: {
  pageType: 'WebPage' | 'CollectionPage'
  path: string
  name: string
  description: string
  locale: SeoLocale
  breadcrumbs: Array<{ name: string; path: string }>
  baseUrl?: string
}): Record<string, unknown> {
  const origin = normalizeBaseUrl(options.baseUrl)
  const url = canonicalUrl(options.path, origin)
  return {
    '@context': 'https://schema.org',
    '@graph': [
      {
        '@type': options.pageType,
        '@id': `${url}#webpage`,
        url,
        name: options.name,
        description: options.description,
        inLanguage: options.locale,
        isPartOf: { '@id': `${origin}/#website` },
        about: { '@id': `${origin}/#game` },
      },
      buildBreadcrumbNode(options.breadcrumbs, origin),
    ],
  }
}

export function buildGuideJsonLd(content: GuideContent, baseUrl = SITE_URL): Record<string, unknown> {
  const origin = normalizeBaseUrl(baseUrl)
  const url = canonicalUrl(content.path, origin)
  return {
    '@context': 'https://schema.org',
    '@graph': [
      {
        '@type': 'WebPage',
        '@id': `${url}#webpage`,
        url,
        name: content.metaTitle,
        description: content.metaDescription,
        inLanguage: content.locale,
        isPartOf: { '@id': `${origin}/#website` },
        about: { '@id': `${origin}/#game` },
        primaryImageOfPage: {
          '@type': 'ImageObject',
          url: ogImageUrl(origin),
          width: OG_IMAGE_WIDTH,
          height: OG_IMAGE_HEIGHT,
        },
      },
      buildGameEntityNode(content.locale, origin),
      buildBreadcrumbNode(
        [
          { name: content.breadcrumbHome, path: '/' },
          { name: content.breadcrumbCurrent, path: content.path },
        ],
        origin,
      ),
      {
        '@type': 'HowTo',
        name: content.howToTitle,
        description: content.howToDescription,
        inLanguage: content.locale,
        image: ogImageUrl(origin),
        step: content.steps.map((step, index) => ({
          '@type': 'HowToStep',
          position: index + 1,
          name: step.title,
          text: step.text,
        })),
      },
      {
        '@type': 'FAQPage',
        inLanguage: content.locale,
        mainEntity: content.faqs.map(faq => ({
          '@type': 'Question',
          name: faq.question,
          acceptedAnswer: {
            '@type': 'Answer',
            text: faq.answer,
          },
        })),
      },
    ],
  }
}

export const GUIDE_CONTENT: Record<SeoLocale, GuideContent> = {
  'pt-BR': {
    locale: 'pt-BR',
    path: '/como-jogar',
    metaTitle: 'Como Jogar GeoBingo · Jogo Diário de Geografia 3×3 e FAQ',
    metaDescription: 'Aprenda como jogar GeoBingo: preencha a grade 3×3 com 258 países, enfrente o desafio diário, modo treino ou duelo 1v1, colecione bandeiras no Passaporte e leia as perguntas frequentes.',
    ogImageAlt: 'GeoBingo — Jogo diário de geografia em grade 3×3 com bandeiras em pixel art',
    breadcrumbHome: 'Início',
    breadcrumbCurrent: 'Como jogar',
    backToMenu: 'Voltar ao menu',
    eyebrow: 'Guia oficial · geobingo.earth',
    h1: 'Como jogar GeoBingo',
    lead: 'GeoBingo é um jogo diário gratuito de geografia em grade 3×3 jogado direto no navegador, sem cadastro. Em cada partida, você cruza pistas de linhas e colunas para escolher 9 países únicos entre 258 países e territórios do mundo.',
    stats: ['258 países e territórios', '66 categorias de geografia', '2.322 curiosidades curadas', 'Grátis · Sem cadastro'],
    ctaPlay: 'Jogar cartela de hoje',
    ctaPractice: 'Modo treino',
    ctaArchive: 'Cartelas passadas',
    ctaRanking: 'Ranking de hoje',
    ctaPassport: 'Passaporte',
    howToTitle: 'Regras em 3 passos',
    howToDescription: 'Veja como completar uma cartela 3×3 no GeoBingo.',
    steps: [
      {
        title: 'Leia as pistas da linha e da coluna',
        text: 'Cada cartela 3×3 combina três pistas horizontais e três verticais, como continentes, idiomas oficiais, moedas, blocos econômicos, população, área ou fronteiras.',
      },
      {
        title: 'Escolha 9 países únicos',
        text: 'Clique em uma casa e busque um país ou território que atenda às duas condições simultaneamente. Nenhum país pode ser repetido na mesma cartela.',
      },
      {
        title: 'Envie, descubra fatos e carimbe seu Passaporte',
        text: 'No Desafio Diário, todas as 9 respostas são validadas juntas ao enviar, liberando raridade das escolhas, ranking do dia e curiosidades. No Treino, cada casa é conferida na hora.',
      },
    ],
    modesTitle: 'Modos de jogo',
    modes: [
      {
        title: 'Desafio diário',
        badge: '1 cartela por dia',
        text: 'A mesma grade 3×3 para todos os jogadores do dia, com validação atômica no servidor, cronômetro, sequência de dias, raridade média das escolhas e ranking diário.',
      },
      {
        title: 'Modo treino',
        badge: 'Ilimitado',
        text: 'Jogue quantas cartelas quiser escolhendo a dificuldade (Qualquer, Fácil, Média ou Difícil), com validação instantânea casa a casa e curiosidades a cada acerto.',
      },
      {
        title: 'Duelo 1v1 com amigo',
        badge: 'Multiplayer',
        text: 'Crie uma sala com código ou link compartilhável para jogar exatamente a mesma cartela 3×3 contra um amigo. Vence quem fizer mais acertos, com desempate pelo menor tempo.',
      },
      {
        title: 'Passaporte e arquivo',
        badge: '258 bandeiras',
        text: 'Revisite cartelas passadas por data e carimbe as 258 bandeiras em pixel art no seu Passaporte conforme acerta novos países, desbloqueando curiosidades curadas por continente.',
      },
    ],
    categoriesTitle: 'Categorias de geografia',
    categoriesLead: 'As cartelas combinam 66 categorias verificadas para criar cruzamentos desafiadores e educativos.',
    categoryGroups: [
      {
        title: 'Continentes e sub-regiões',
        items: ['África', 'Ásia', 'Europa', 'América do Norte', 'América do Sul', 'Oceania', 'Caribe', 'África Oriental e Ocidental', 'Ásia Ocidental e Sudeste Asiático', 'Europa Setentrional e Meridional', 'Polinésia'],
      },
      {
        title: 'Idiomas e moedas',
        items: ['Inglês', 'Francês', 'Espanhol', 'Árabe', 'Português', 'Euro', 'Dólar americano'],
      },
      {
        title: 'Blocos e organizações',
        items: ['ONU', 'União Europeia', 'OTAN', 'OCDE', 'G20', 'G7', 'BRICS', 'ASEAN', 'OPEP', 'Commonwealth', 'Espaço Schengen', 'União Africana', 'Liga Árabe'],
      },
      {
        title: 'Geografia física e política',
        items: ['Possui litoral / Sem litoral', 'Hemisférios Norte, Sul, Oriental e Ocidental', 'População (acima ou abaixo de 10M)', 'Área (acima ou abaixo de 500 mil km²)', '5+ ou 8+ fronteiras terrestres', 'Vizinho do Brasil, da China, da França…', 'Sem fronteira terrestre', '3+ ou 5+ fusos horários', 'Monarquia, República ou Estado federal', 'Mão inglesa ou direita', 'País independente / Território'],
      },
      {
        title: 'Bandeiras',
        items: ['Estrela', 'Cruz', 'Verde', 'Animal'],
      },
    ],
    assistantsTitle: 'Assistentes e acessibilidade',
    assistantsLead: 'Durante a partida, escolha um assistente em pixel art para receber dicas conceituais sem spoilers e ler curiosidades sobre os países.',
    assistantEdson: {
      name: 'Edson',
      species: 'Pavão-azul · Índia',
      text: 'Calmo e observador, ajuda a cruzar pistas de linha e coluna passo a passo sem entregar a resposta.',
    },
    assistantGuilherme: {
      name: 'Guilherme',
      species: 'Jandaia-verdadeira · Brasil',
      text: 'Agitado e brincalhão, traz dicas rápidas e curiosidades geográficas enquanto você completa a cartela.',
    },
    accessibilityNotes: [
      'Navegação completa por teclado (setas, 1–9, digitar para buscar, H para dica, Ctrl+Enter para enviar).',
      'Funciona em desktop e celular, com suporte a PWA (instalável na tela inicial) e redução de movimento.',
      'Progresso salvo localmente com backup por código temporário de 24h em Configurações — sem precisar criar conta.',
    ],
    faqTitle: 'Perguntas frequentes',
    faqs: [
      {
        question: 'O que é o GeoBingo?',
        answer: 'GeoBingo é um jogo diário gratuito de geografia em grade 3×3 disponível em geobingo.earth. Você precisa escolher 9 países ou territórios únicos que satisfaçam simultaneamente as pistas de cada linha e coluna.',
      },
      {
        question: 'O GeoBingo é gratuito? Precisa criar conta?',
        answer: 'Sim, o GeoBingo é 100% gratuito e não exige cadastro nem login. Basta abrir o site no navegador do celular ou computador e começar a jogar imediatamente.',
      },
      {
        question: 'Qual a diferença entre o Desafio Diário e o Modo Treino?',
        answer: 'No Desafio Diário, todos jogam a mesma cartela do dia e as 9 respostas são avaliadas de forma atômica apenas ao enviar, garantindo integridade no ranking e nas estatísticas de raridade. No Modo Treino, você escolhe a dificuldade (Fácil, Média, Difícil ou Qualquer) e cada casa é validada instantaneamente.',
      },
      {
        question: 'Dá para jogar GeoBingo com amigos (multiplayer)?',
        answer: 'Sim. No modo Desafiar amigo, você gera um código ou link de sala 1v1 para jogar exatamente a mesma cartela 3×3 em tempo real. Vence quem acertar mais casas; em caso de empate, vence quem terminar no menor tempo.',
      },
      {
        question: 'Como o GeoBingo se compara a GeoGuessr, Wordle ou GeoGrid?',
        answer: 'Assim como Wordle e GeoGrid, o GeoBingo oferece um desafio diário rápido em grade lógica 3×3, mas se destaca pelo visual em pixel art com bandeiras exclusivas, assistentes com dicas conceituais sem spoilers, duelos 1v1 por link, modo treino com dificuldades, Passaporte colecionável de 258 países com 2.322 curiosidades curadas e interface completa em português, inglês e espanhol.',
      },
      {
        question: 'Como funciona o Passaporte de Países?',
        answer: 'Sempre que você acerta um país em uma partida (Desafio Diário, Treino, Cartelas Passadas ou Duelo), a bandeira dele em pixel art é carimbada no seu Passaporte, liberando curiosidades curadas sobre aquele país entre os 258 disponíveis.',
      },
      {
        question: 'Posso jogar cartelas de dias anteriores?',
        answer: 'Sim. Acesse Cartelas passadas para escolher qualquer data disponível no arquivo e jogar cartelas anteriores de geografia.',
      },
      {
        question: 'Como transfiro meu Passaporte e histórico para outro dispositivo?',
        answer: 'Em Configurações, clique em Exportar na seção Backup dos Dados para gerar um código temporário válido por 24 horas e importe-o no outro dispositivo, sem precisar de e-mail ou senha.',
      },
    ],
  },
  'en-US': {
    locale: 'en-US',
    path: '/en',
    metaTitle: 'GeoBingo · Free Daily 3×3 Geography Grid Game, Rules & FAQ',
    metaDescription: 'Play GeoBingo free in your browser: solve a daily 3×3 geography grid across 258 countries and territories, practice by difficulty, challenge friends 1v1, and collect pixel-art flags in your Passport.',
    ogImageAlt: 'GeoBingo — Daily 3×3 geography grid puzzle game with pixel-art country flags',
    breadcrumbHome: 'Home',
    breadcrumbCurrent: 'How to play',
    backToMenu: 'Back to menu',
    eyebrow: 'Official guide · geobingo.earth',
    h1: 'GeoBingo: Daily 3×3 Geography Grid Game',
    lead: 'GeoBingo is a free browser-based daily geography puzzle game with no login required. Match row and column clues across a 3×3 grid using 9 unique countries or territories out of 258 worldwide.',
    stats: ['258 countries & territories', '66 geography categories', '2,322 curated fun facts', 'Free · No account'],
    ctaPlay: "Play today's board",
    ctaPractice: 'Practice mode',
    ctaArchive: 'Past boards',
    ctaRanking: "Today's leaderboard",
    ctaPassport: 'Country passport',
    howToTitle: 'How to play in 3 steps',
    howToDescription: 'Learn how to complete a 3×3 geography board in GeoBingo.',
    steps: [
      {
        title: 'Read the row and column clues',
        text: 'Each 3×3 board combines three horizontal clues and three vertical clues covering continents, official languages, currencies, geopolitical blocs, population, area, borders, and more.',
      },
      {
        title: 'Pick 9 unique countries',
        text: 'Select any cell and search for a country or territory that satisfies both its row and column conditions. Each country can only be used once per board.',
      },
      {
        title: 'Submit, unlock trivia & stamp your Passport',
        text: 'In the Daily Challenge, all 9 answers are validated atomically when you submit, revealing pick rarity, leaderboard time, and facts. In Practice mode, every cell is checked instantly.',
      },
    ],
    modesTitle: 'Game modes',
    modes: [
      {
        title: 'Daily challenge',
        badge: '1 board per day',
        text: 'Everyone plays the same daily 3×3 geography board with atomic server-side validation, timer, daily streak tracking, average pick rarity, and a daily leaderboard.',
      },
      {
        title: 'Practice mode',
        badge: 'Unlimited',
        text: 'Play unlimited boards at your chosen difficulty (Any, Easy, Medium, or Hard) with instant cell-by-cell validation and country trivia unlocked on every correct guess.',
      },
      {
        title: '1v1 friend duel',
        badge: 'Multiplayer',
        text: 'Create a shareable room code or link to race a friend head-to-head on the exact same 3×3 board. Most correct answers wins, with fastest completion time as the tiebreaker.',
      },
      {
        title: 'Passport & archive',
        badge: '258 flags',
        text: 'Play past daily boards by date and stamp all 258 pixel-art country flags in your Country Passport as you discover them, unlocking curated geography facts across 7 continents.',
      },
    ],
    categoriesTitle: 'Geography categories covered',
    categoriesLead: 'Boards draw from 66 verified geographic, linguistic, economic, and civic categories.',
    categoryGroups: [
      {
        title: 'Continents & subregions',
        items: ['Africa', 'Asia', 'Europe', 'North America', 'South America', 'Oceania', 'Caribbean', 'East & West Africa', 'Western & Southeast Asia', 'Northern & Southern Europe', 'Polynesia'],
      },
      {
        title: 'Official languages & currencies',
        items: ['English', 'French', 'Spanish', 'Arabic', 'Portuguese', 'Euro', 'US Dollar'],
      },
      {
        title: 'Blocs & organizations',
        items: ['UN', 'European Union', 'NATO', 'OECD', 'G20', 'G7', 'BRICS', 'ASEAN', 'OPEC', 'Commonwealth', 'Schengen Area', 'African Union', 'Arab League'],
      },
      {
        title: 'Physical & civic traits',
        items: ['Coastline / Landlocked', 'Northern, Southern, Eastern & Western Hemispheres', 'Population (over or under 10M)', 'Area (over or under 500k km²)', '5+ or 8+ land borders', 'Borders Brazil, China, France…', 'No land border', '3+ or 5+ time zones', 'Monarchy, Republic, or Federal state', 'Left or right-hand driving', 'Independent / Non-independent'],
      },
      {
        title: 'Flags',
        items: ['Star', 'Cross', 'Green', 'Animal'],
      },
    ],
    assistantsTitle: 'Pixel-art assistants & accessibility',
    assistantsLead: 'Choose a bird assistant to get spoiler-free conceptual hints and discover curated facts while playing.',
    assistantEdson: {
      name: 'Edson',
      species: 'Indian peafowl · India',
      text: 'Calm and observant, guiding you through row and column intersections step by step without spoiling answers.',
    },
    assistantGuilherme: {
      name: 'Guilherme',
      species: 'Jandaya parakeet · Brazil',
      text: 'Lively and playful, sharing quick conceptual tips and country trivia as you complete your board.',
    },
    accessibilityNotes: [
      'Full keyboard navigation (arrow keys, 1–9, type-to-search, H for hint, Ctrl+Enter to submit).',
      'Built for desktop and mobile browsers, installable as a PWA, with reduced-motion support.',
      'Local progress can be transferred between devices using a 24-hour backup code in Settings — no account needed.',
    ],
    faqTitle: 'Frequently asked questions',
    faqs: [
      {
        question: 'What is GeoBingo?',
        answer: 'GeoBingo is a free daily 3×3 geography grid game at geobingo.earth. Players fill nine cells with nine unique countries or territories that each match both their row clue and column clue.',
      },
      {
        question: 'Is GeoBingo free and does it require an account?',
        answer: 'Yes. GeoBingo is completely free to play with no signup, login, or download required. It runs directly in any modern desktop or mobile browser.',
      },
      {
        question: 'How is the Daily Challenge different from Practice Mode?',
        answer: 'In the Daily Challenge, everyone plays the same board for the day and all 9 cells are validated atomically upon submission to protect the leaderboard and pick rarity stats. Practice Mode lets you play unlimited boards by difficulty (Easy, Medium, Hard, or Any) with instant cell-by-cell feedback.',
      },
      {
        question: 'Can I play GeoBingo multiplayer with friends?',
        answer: 'Yes. Choose Challenge a friend to create a 1v1 room code or invite link. Both players solve the exact same 3×3 geography board; the player with more correct cells wins, and ties are broken by the fastest time.',
      },
      {
        question: 'How does GeoBingo compare to GeoGuessr, Wordle, or GeoGrid?',
        answer: 'Like Wordle and GeoGrid, GeoBingo is a quick daily logic puzzle, focused on crossing geographic clues on a 3×3 country grid. It stands out with its custom pixel-art flag aesthetic, spoiler-free bird assistants, real-time 1v1 friend duels, selectable practice difficulties, a 258-country collectible Passport with 2,322 curated trivia facts, and native support for English, Portuguese, and Spanish.',
      },
      {
        question: 'How does the Country Passport work?',
        answer: 'Every time you correctly place a country in any mode, its pixelated flag is stamped into your Country Passport and unlocks curated geography facts for that nation out of 258 total entries.',
      },
      {
        question: 'Can I play past daily GeoBingo boards?',
        answer: 'Yes. Open Past boards to pick any available previous date from the archive and play earlier daily boards.',
      },
      {
        question: 'How can I move my Passport and game history to another device?',
        answer: 'Open Settings and use Data backup to generate a 24-hour transfer code, then import that code on your new device without creating an account.',
      },
    ],
  },
  'es-ES': {
    locale: 'es-ES',
    path: '/es',
    metaTitle: 'GeoBingo · Juego Diario de Geografía 3×3 Gratis, Reglas y FAQ',
    metaDescription: 'Juega GeoBingo gratis en el navegador: completa la cuadrícula diaria 3×3 con 258 países, practica por dificultad, reta a un amigo 1v1 y colecciona banderas en pixel art en tu Pasaporte.',
    ogImageAlt: 'GeoBingo — Juego diario de geografía en cuadrícula 3×3 con banderas en pixel art',
    breadcrumbHome: 'Inicio',
    breadcrumbCurrent: 'Cómo jugar',
    backToMenu: 'Volver al menú',
    eyebrow: 'Guía oficial · geobingo.earth',
    h1: 'GeoBingo: Juego Diario de Geografía 3×3',
    lead: 'GeoBingo es un juego diario gratuito de geografía en cuadrícula 3×3 para jugar directo en el navegador, sin registro. Cruza pistas de filas y columnas para elegir 9 países únicos entre 258 países y territorios del mundo.',
    stats: ['258 países y territorios', '66 categorías de geografía', '2.322 curiosidades curadas', 'Gratis · Sin registro'],
    ctaPlay: 'Jugar cartón de hoy',
    ctaPractice: 'Modo práctica',
    ctaArchive: 'Cartones anteriores',
    ctaRanking: 'Clasificación de hoy',
    ctaPassport: 'Pasaporte',
    howToTitle: 'Cómo jugar en 3 pasos',
    howToDescription: 'Aprende a completar un cartón 3×3 en GeoBingo.',
    steps: [
      {
        title: 'Lee las pistas de la fila y la columna',
        text: 'Cada cartón 3×3 combina tres pistas horizontales y tres verticales sobre continentes, idiomas oficiales, monedas, bloques geopolíticos, población, superficie o fronteras.',
      },
      {
        title: 'Elige 9 países únicos',
        text: 'Selecciona una casilla y busca un país o territorio que cumpla ambas condiciones a la vez. No puedes repetir ningún país en el mismo cartón.',
      },
      {
        title: 'Envía, descubre datos y sella tu Pasaporte',
        text: 'En el Desafío diario las 9 respuestas se evalúan juntas al enviar, mostrando la rareza de tus elecciones, el ranking del día y curiosidades. En Práctica cada casilla se valida al instante.',
      },
    ],
    modesTitle: 'Modos de juego',
    modes: [
      {
        title: 'Desafío diario',
        badge: '1 cartón al día',
        text: 'La misma cuadrícula 3×3 para todos los jugadores del día, con validación atómica en el servidor, cronómetro, racha diaria, rareza de elecciones y clasificación diaria.',
      },
      {
        title: 'Modo práctica',
        badge: 'Ilimitado',
        text: 'Juega todos los cartones que quieras eligiendo la dificultad (Cualquiera, Fácil, Media o Difícil), con validación instantánea casilla a casilla y curiosidades con cada acierto.',
      },
      {
        title: 'Duelo 1v1 con amigo',
        badge: 'Multijugador',
        text: 'Crea una sala con código o enlace para competir en exactamente el mismo cartón 3×3 contra un amigo. Gana quien consiga más aciertos, con desempate por el menor tiempo.',
      },
      {
        title: 'Pasaporte y archivo',
        badge: '258 banderas',
        text: 'Juega cartones anteriores por fecha y sella las 258 banderas en pixel art de tu Pasaporte conforme aciertas nuevos países, desbloqueando curiosidades curadas por continente.',
      },
    ],
    categoriesTitle: 'Categorías de geografía',
    categoriesLead: 'Los cartones combinan 66 categorías verificadas de geografía física, política, idiomas y bloques internacionales.',
    categoryGroups: [
      {
        title: 'Continentes y subregiones',
        items: ['África', 'Asia', 'Europa', 'América del Norte', 'América del Sur', 'Oceanía', 'Caribe', 'África Oriental y Occidental', 'Asia Occidental y Sudeste Asiático', 'Europa Septentrional y Meridional', 'Polinesia'],
      },
      {
        title: 'Idiomas oficiales y monedas',
        items: ['Inglés', 'Francés', 'Español', 'Árabe', 'Portugués', 'Euro', 'Dólar estadounidense'],
      },
      {
        title: 'Bloques y organizaciones',
        items: ['ONU', 'Unión Europea', 'OTAN', 'OCDE', 'G20', 'G7', 'BRICS', 'ASEAN', 'OPEP', 'Commonwealth', 'Espacio Schengen', 'Unión Africana', 'Liga Árabe'],
      },
      {
        title: 'Geografía física y cívica',
        items: ['Con litoral / Sin litoral', 'Hemisferios Norte, Sur, Oriental y Occidental', 'Población (más o menos de 10M)', 'Superficie (más o menos de 500 mil km²)', '5+ o 8+ fronteras terrestres', 'Vecino de Brasil, China, Francia…', 'Sin frontera terrestre', '3+ o 5+ husos horarios', 'Monarquía, República o Estado federal', 'Conducción por la izquierda o derecha', 'País independiente / Territorio'],
      },
      {
        title: 'Banderas',
        items: ['Estrella', 'Cruz', 'Verde', 'Animal'],
      },
    ],
    assistantsTitle: 'Asistentes y accesibilidad',
    assistantsLead: 'Elige tu asistente en pixel art para recibir pistas conceptuales sin spoilers y aprender curiosidades geográficas.',
    assistantEdson: {
      name: 'Edson',
      species: 'Pavo real común · India',
      text: 'Tranquilo y observador, te ayuda a cruzar las pistas de fila y columna paso a paso sin revelar la respuesta.',
    },
    assistantGuilherme: {
      name: 'Guilherme',
      species: 'Aratinga jandaya · Brasil',
      text: 'Inquieto y juguetón, comparte pistas rápidas y curiosidades mientras completas tu cartón.',
    },
    accessibilityNotes: [
      'Navegación completa por teclado (flechas, 1–9, escribir para buscar, H para pista, Ctrl+Enter para enviar).',
      'Funciona en ordenador y móvil, instalable como PWA y compatible con reducción de movimiento.',
      'Copia de seguridad por código temporal de 24 horas en Configuración para transferir tu progreso sin cuenta.',
    ],
    faqTitle: 'Preguntas frecuentes',
    faqs: [
      {
        question: '¿Qué es GeoBingo?',
        answer: 'GeoBingo es un juego diario gratuito de geografía en cuadrícula 3×3 disponible en geobingo.earth. Consiste en rellenar nueve casillas con nueve países o territorios únicos que cumplan simultáneamente las pistas de su fila y su columna.',
      },
      {
        question: '¿GeoBingo es gratis? ¿Necesito crear una cuenta?',
        answer: 'Sí, GeoBingo es totalmente gratuito y no requiere registro ni inicio de sesión. Puedes jugar al instante desde cualquier navegador moderno en móvil u ordenador.',
      },
      {
        question: '¿En qué se diferencia el Desafío diario del Modo práctica?',
        answer: 'En el Desafío diario todos juegan el mismo cartón del día y las 9 respuestas se comprueban juntas al enviar para proteger la clasificación y la rareza de elecciones. En el Modo práctica puedes jugar sin límite eligiendo dificultad (Fácil, Media, Difícil o Cualquiera) con validación inmediata casilla a casilla.',
      },
      {
        question: '¿Se puede jugar GeoBingo con amigos (multijugador)?',
        answer: 'Sí. En Desafiar a un amigo puedes crear un código o enlace de sala 1v1 para competir en el mismo cartón 3×3. Gana quien consiga más aciertos y el desempate se decide por el menor tiempo.',
      },
      {
        question: '¿En qué se diferencia GeoBingo de GeoGuessr, Wordle o GeoGrid?',
        answer: 'Al igual que Wordle y GeoGrid, GeoBingo ofrece un reto diario rápido en cuadrícula lógica 3×3, pero destaca por su estética pixel art con banderas propias, asistentes con pistas conceptuales sin spoilers, duelos 1v1 por enlace, práctica por dificultad, un Pasaporte coleccionable de 258 países con 2.322 curiosidades y soporte completo en español, portugués e inglés.',
      },
      {
        question: '¿Cómo funciona el Pasaporte de países?',
        answer: 'Cada vez que aciertas un país en cualquier modo de juego, su bandera en pixel art queda sellada en tu Pasaporte y desbloquea curiosidades curadas sobre ese país entre los 258 disponibles.',
      },
      {
        question: '¿Puedo jugar cartones de días anteriores?',
        answer: 'Sí. En Cartones anteriores puedes elegir cualquier fecha disponible en el archivo y jugar retos pasados.',
      },
      {
        question: '¿Cómo transfiero mi Pasaporte e historial a otro dispositivo?',
        answer: 'En Configuración, utiliza Copia de datos para generar un código temporal válido durante 24 horas e impórtalo en el otro dispositivo sin necesidad de correo ni contraseña.',
      },
    ],
  },
}
