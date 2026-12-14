import { translate } from '~/i18n/messages'
import { countryName as localizedName } from '~/utils/countries'

export function useI18n() {
  const { settings } = useGameSettings()
  const locale = computed(() => settings.value.interfaceLanguage)
  const t = (key: string, values?: Record<string, string | number>) => translate(locale.value, key, values)
  const countryName = (code: string, fallback?: string) => localizedName(code, locale.value, fallback)
  const formatDay = (day: string, withYear = false) => {
    const date = new Date(day + 'T12:00:00')
    return Number.isNaN(date.valueOf())
      ? day
      : new Intl.DateTimeFormat(locale.value, { day: '2-digit', month: 'long', ...(withYear ? { year: 'numeric' } : {}) }).format(date)
  }
  return { locale, t, countryName, formatDay }
}
