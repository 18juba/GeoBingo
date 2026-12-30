import { locales, type Locale } from '~/i18n/messages'
import { isAssistantName, type AssistantName } from '~/utils/assistants'
import type { FlagStyle } from '~/utils/game-display'

export function useGameSettings(initialize = false) {
  const settings = useState('game-settings', () => ({
    interfaceLanguage: 'pt-BR' as Locale,
    music: 50,
    effects: 75,
    assistant: null as AssistantName | null,
    flagStyle: 'real' as FlagStyle,
    reducedMotion: false,
  }))
  const loaded = useState('settings-loaded', () => false)
  const storageError = useState('settings-storage-error', () => false)

  function load() {
    if (!import.meta.client || loaded.value) return
    loaded.value = true
    try {
      const data = JSON.parse(localStorage.getItem('geobingo-settings') || '{}')
      if (locales.includes(data.interfaceLanguage)) settings.value.interfaceLanguage = data.interfaceLanguage
      if (isAssistantName(data.assistant)) settings.value.assistant = data.assistant
      if (data.flagStyle === 'real' || data.flagStyle === 'pixelated') settings.value.flagStyle = data.flagStyle
      if (typeof data.reducedMotion === 'boolean') settings.value.reducedMotion = data.reducedMotion
      for (const key of ['music', 'effects'] as const) {
        if (typeof data[key] === 'number' && Number.isFinite(data[key])) settings.value[key] = Math.max(0, Math.min(100, data[key]))
      }
    } catch { storageError.value = true }
  }

  if (initialize) {
    onMounted(load)
    watch(settings, value => {
      if (!import.meta.client || !loaded.value) return
      try {
        localStorage.setItem('geobingo-settings', JSON.stringify(value))
        storageError.value = false
      }
      catch { storageError.value = true }
    }, { deep: true })
  }
  return { settings, storageError, load }
}
