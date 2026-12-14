// https://nuxt.com/docs/api/configuration/nuxt-config
export default defineNuxtConfig({
  runtimeConfig: { reportsDirectory: '.data/reports', gameApiBase: 'http://127.0.0.1:8080', gameTimezone: 'America/Sao_Paulo' },
  modules: ['@nuxt/ui'],
  css: ['@/assets/css/main.css', '@/assets/css/game-intro.css'],
  colorMode: {preference: 'dark', fallback: 'dark'},
  compatibilityDate: '2025-07-15',
  devtools: { enabled: false },
  app: {
    head: {
      link: [{ rel: 'preload', href: '/fonts/Jersey15-latin.woff2', as: 'font', type: 'font/woff2', crossorigin: 'anonymous' }],
    },
  },
  routeRules: {
    '/': { prerender: true },
    '/reportar': { prerender: true },
    '/game': { prerender: true },
    '/ranking': { prerender: true },
    '/rodadas': { prerender: true },
    '/configuracoes': { prerender: true },
  },
  nitro: {
    compressPublicAssets: true,
    prerender: {
      crawlLinks: false,
      routes: ['/', '/reportar', '/game', '/ranking', '/rodadas', '/configuracoes'],
    },
  },
})
