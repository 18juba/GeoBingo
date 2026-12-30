export function durationLabel(seconds: number) {
  const safe = Math.max(0, Math.floor(seconds))
  const hours = Math.floor(safe / 3600)
  const mins = Math.floor((safe % 3600) / 60)
  const secs = safe % 60
  if (hours > 0) {
    return [hours, mins, secs].map(v => String(v).padStart(2, '0')).join(':')
  }
  return [mins, secs].map(v => String(v).padStart(2, '0')).join(':')
}
export type FlagStyle = 'real' | 'pixelated'

export function optionImageCandidates(
  option: { code: string; flag: boolean; imageUrl?: string },
  flagStyle: FlagStyle = 'real',
): string[] {
  const local = option.flag ? `/images/board/${option.code}.png` : ''
  const remote = option.imageUrl || ''
  const ordered = flagStyle === 'pixelated' ? [local, remote] : [remote, local]
  return [...new Set(ordered.filter(Boolean))]
}
export function isLocalBoardImage(src: string): boolean {
  return src.startsWith('/images/board/')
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
