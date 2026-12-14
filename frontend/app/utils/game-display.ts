export function localDay(date = new Date()) {
  return [date.getFullYear(), String(date.getMonth()+1).padStart(2,'0'), String(date.getDate()).padStart(2,'0')].join('-')
}
export function dayLabel(day: string) {
  const date = new Date(day+'T12:00:00')
  return Number.isNaN(date.valueOf()) ? day : new Intl.DateTimeFormat('pt-BR', { day: '2-digit', month: 'long' }).format(date)
}
export function durationLabel(seconds: number) {
  return [Math.floor(seconds/60),seconds%60].map(v => String(v).padStart(2,'0')).join(':')
}
export function translateCategoryLabel(
  category: { slug: string; label: string },
  t: (key: string, values?: Record<string, string | number>) => string,
) {
  if (category.slug.startsWith('defeated-') && category.label.startsWith('Venceu ')) {
    return t('Venceu {club}', { club: category.label.slice('Venceu '.length) })
  }
  return t(category.label)
}
