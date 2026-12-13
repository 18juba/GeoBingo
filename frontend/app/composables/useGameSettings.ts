import { locales, type Locale } from '~/i18n/messages'
export function useGameSettings(initialize = false) {
  const settings = useState('game-settings', () => ({ voice: false, language: 'pt-BR' as Locale, interfaceLanguage: 'pt-BR' as Locale, music: 50, effects: 75 }))
  const loaded = useState('settings-loaded', () => false)
  const storageError = useState('settings-storage-error', () => false)
  const voiceSupported = useState('voice-supported', () => false)
  if (initialize) {
    onMounted(() => {
      voiceSupported.value = 'speechSynthesis' in window
      if (loaded.value) return
      loaded.value = true
      try {
        const data = JSON.parse(localStorage.getItem('geobingo-settings') || '{}')
        if (typeof data.voice === 'boolean') settings.value.voice = data.voice
        const language = data.language === 'en' ? 'en-US' : data.language === 'es' ? 'es-ES' : data.language
        if (locales.includes(language)) settings.value.language = language
        if (locales.includes(data.interfaceLanguage)) settings.value.interfaceLanguage = data.interfaceLanguage
        for (const key of ['music','effects'] as const) {
          if (typeof data[key] === 'number' && Number.isFinite(data[key])) settings.value[key] = Math.max(0, Math.min(100, data[key]))
        }
      } catch { storageError.value = true }
    })
    watch(settings, value => {
      if (!import.meta.client || !loaded.value) return
      try { localStorage.setItem('geobingo-settings', JSON.stringify(value)) }
      catch { storageError.value = true }
      if (!value.voice && 'speechSynthesis' in window) window.speechSynthesis.cancel()
      document.querySelectorAll<HTMLAudioElement>('audio[data-audio]').forEach(audio => {
        audio.volume = (audio.dataset.audio === 'music' ? value.music : value.effects) / 100
      })
    }, { deep: true })
  }
  return { settings, storageError, voiceSupported }
}
