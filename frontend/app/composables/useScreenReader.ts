import { translate } from '~/i18n/messages'

export function useScreenReader() {
  const { settings, voiceSupported } = useGameSettings()
  const active = useState('reader-active', () => false)
  const paused = useState('reader-paused', () => false)
  const last = useState<string[]>('reader-last', () => [])
  const generation = useState('reader-generation', () => 0)
  const t = (key: string, values?: Record<string, string | number>) => translate(settings.value.interfaceLanguage, key, values)
  function stop() {
    generation.value++
    if (import.meta.client && 'speechSynthesis' in window) window.speechSynthesis.cancel()
    active.value = paused.value = false
  }
  function read(texts: string[]) {
    if (!import.meta.client || !voiceSupported.value || !texts.length) return
    stop()
    last.value = texts
    const token = generation.value
    const chunks = texts.flatMap(text => text.match(/.{1,220}(?:\s|$)|\S{1,220}/g) || [])
    active.value = true
    function next(index: number) {
      if (token !== generation.value) return
      if (index >= chunks.length) { active.value = paused.value = false; return }
      const utterance = new SpeechSynthesisUtterance(chunks[index])
      utterance.lang = settings.value.language
      utterance.onend = () => next(index + 1)
      utterance.onerror = () => { if (token === generation.value) active.value = paused.value = false }
      window.speechSynthesis.speak(utterance)
    }
    next(0)
  }
  function visible(element: Element, includeTools = false) {
    if (element.closest('[hidden],[inert],[aria-hidden="true"],.sr-only,script,style')) return false
    if (!includeTools && element.closest('[data-reader-tools]')) return false
    if (!(element instanceof HTMLElement) || element.getClientRects().length === 0) return false
    const style = getComputedStyle(element)
    return style.visibility !== 'hidden' && style.clipPath !== 'inset(50%)' && !style.clip.startsWith('rect(0px')
  }
  function label(element: Element) {
    const ids = element.getAttribute('aria-labelledby')?.split(/\s+/)
    return element.getAttribute('aria-label') || ids?.map(id => document.getElementById(id)?.textContent || '').join(' ')
      || (element instanceof HTMLInputElement || element instanceof HTMLTextAreaElement || element instanceof HTMLSelectElement
        ? Array.from(element.labels || []).map(item => item.textContent).join(' ') || element.getAttribute('placeholder') : '')
      || element.textContent || ''
  }
  function describe(element: Element) {
    const name = label(element).trim()
    if (element.matches('input,textarea,select')) {
      const field = element as HTMLInputElement
      return t('Campo: {label}. Valor: {value}', { label: name, value: field.value || t('vazio') })
    }
    if (element.matches('button,[role="button"],[role="switch"]')) {
      const isDisabled = (element as HTMLButtonElement).disabled || element.getAttribute('aria-disabled') === 'true'
      const state = [element.getAttribute('aria-pressed') === 'true' || element.getAttribute('aria-checked') === 'true' ? t('selecionado') : '',
        element.getAttribute('aria-checked') === 'false' ? t('Desativado') : '',
        isDisabled ? t('indisponível') : ''].filter(Boolean).join('. ')
      return t('Botão: {label}', { label: name }) + (state ? '. ' + state : '')
    }
    if (element.matches('a')) return t('Link: {label}', { label: name })
    if (element.matches('img')) return element.getAttribute('alt') || ''
    return name
  }
  function scope() {
    const dialogs = document.querySelectorAll<HTMLElement>('[role="dialog"][data-state="open"],[role="alertdialog"][data-state="open"]')
    return dialogs[dialogs.length - 1] || document.querySelector('main')
  }
  function readScreen() {
    const root = scope()
    if (!root) return
    const texts: string[] = []
    function visit(element: Element) {
      if (!visible(element, false)) return
      if (element.matches('button,a,input,textarea,select,img,[role="button"],[role="switch"],[role="option"]')) {
        const text = describe(element)
        if (text) texts.push(text)
        return
      }
      for (const child of element.childNodes) {
        if (child.nodeType === Node.TEXT_NODE && child.textContent?.trim()) texts.push(child.textContent.trim())
        else if (child instanceof Element) visit(child)
      }
    }
    visit(root)
    read(texts)
  }
  function togglePause() {
    if (!active.value || !import.meta.client || !('speechSynthesis' in window)) return
    if (paused.value) window.speechSynthesis.resume()
    else window.speechSynthesis.pause()
    paused.value = !paused.value
  }
  return { active, paused, last, stop, read, readScreen, togglePause, repeat: () => read(last.value), visible, describe, scope }
}
