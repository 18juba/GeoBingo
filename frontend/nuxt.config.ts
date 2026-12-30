// https://nuxt.com/docs/api/configuration/nuxt-config
const securityHeaders = {
  'X-Content-Type-Options': 'nosniff',
  'X-Frame-Options': 'DENY',
  'Referrer-Policy': 'strict-origin-when-cross-origin',
  'Permissions-Policy': 'camera=(), microphone=(), geolocation=()',
  'Content-Security-Policy': "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data: https://flags.restcountries.com https://flagcdn.com; font-src 'self'; connect-src 'self'; object-src 'none'; base-uri 'self'; frame-ancestors 'none'; form-action 'self'",
}

export default defineNuxtConfig({
  runtimeConfig: {
    reportsDirectory: '.data/reports',
    gameApiBase: 'http://127.0.0.1:8080',
    gameTimezone: 'America/Sao_Paulo',
    appOrigin: '',
    cookieSecure: '',
    trustProxy: false,
    public: {
      siteUrl: 'https://geobingo.earth',
      googleSiteVerification: '',
      bingSiteVerification: '',
    },
  },
  modules: ['@nuxt/ui'],
  css: ['@/assets/css/main.css'],
  colorMode: { preference: 'dark', fallback: 'dark' },
  compatibilityDate: '2025-07-15',
  devtools: { enabled: false },
  app: {
    head: {
      meta: [
        { name: 'application-name', content: 'GeoBingo' },
        { name: 'apple-mobile-web-app-title', content: 'GeoBingo' },
        { name: 'theme-color', content: '#0c0f1a' },
        { name: 'apple-mobile-web-app-capable', content: 'yes' },
        { name: 'apple-mobile-web-app-status-bar-style', content: 'black-translucent' },
      ],
      link: [
        { rel: 'preload', href: '/fonts/Jersey15-latin.woff2', as: 'font', type: 'font/woff2', crossorigin: 'anonymous' },
        { rel: 'icon', href: '/favicon.ico', type: 'image/x-icon', sizes: '16x16 24x24 32x32 48x48' },
        { rel: 'icon', href: '/images/pwa-192.png', type: 'image/png', sizes: '192x192' },
        { rel: 'manifest', href: '/manifest.webmanifest' },
        { rel: 'apple-touch-icon', href: '/images/pwa-192.png' },
        { rel: 'alternate', type: 'text/plain', href: 'https://geobingo.earth/llms.txt', title: 'GeoBingo LLMs.txt' },
      ],
    },
  },
  routeRules: {
    '/**': { headers: securityHeaders },
    '/sw.js': { headers: { 'Cache-Control': 'no-cache' } },
    '/robots.txt': { headers: { 'Cache-Control': 'public, max-age=3600' } },
    '/llms.txt': { headers: { 'Cache-Control': 'public, max-age=3600', 'Content-Type': 'text/plain; charset=utf-8' } },
    '/llms-full.txt': { headers: { 'Cache-Control': 'public, max-age=3600', 'Content-Type': 'text/plain; charset=utf-8' } },
    '/images/og-cover.png': { headers: { 'Cache-Control': 'public, max-age=86400' } },
    '/_nuxt/**': { headers: { 'Cache-Control': 'public, max-age=31536000, immutable' } },
    '/images/board/**': { headers: { 'Cache-Control': 'public, max-age=31536000, immutable' } },
    '/fonts/**': { headers: { 'Cache-Control': 'public, max-age=31536000, immutable' } },
    '/': { prerender: true },
    '/como-jogar': { prerender: true },
    '/en': { prerender: true },
    '/es': { prerender: true },
    '/reportar': { prerender: true },
    '/ranking': { prerender: true },
    '/rodadas': { prerender: true },
    '/passaporte': { prerender: true },
    '/configuracoes': { prerender: true },
  },
  nitro: {
    compressPublicAssets: true,
    prerender: {
      crawlLinks: false,
      routes: ['/', '/como-jogar', '/en', '/es', '/reportar', '/ranking', '/rodadas', '/passaporte', '/configuracoes'],
    },
  },
})
