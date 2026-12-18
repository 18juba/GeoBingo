export function isEditableElement(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) return false
  return target.matches('input,textarea,select') || target.isContentEditable
}

export function isEmptySearchInput(target: EventTarget | null): boolean {
  return target instanceof HTMLInputElement && target.type === 'search' && !target.value
}

export function hasOpenOverlay(): boolean {
  if (typeof document === 'undefined') return false
  return Boolean(
    document.querySelector(
      '[role="dialog"][data-state="open"],[role="alertdialog"][data-state="open"],[data-reka-popper-content-wrapper] > [data-state="open"]',
    ),
  )
}

export function shouldIgnoreGlobalKey(event: KeyboardEvent): boolean {
  if (event.defaultPrevented || event.ctrlKey || event.metaKey || event.altKey) return true
  if (hasOpenOverlay()) return true
  return isEditableElement(event.target)
}

export function shouldIgnoreGlobalEscape(event: KeyboardEvent): boolean {
  if (event.key !== 'Escape' || event.defaultPrevented || event.ctrlKey || event.metaKey || event.altKey || event.shiftKey) {
    return true
  }
  if (hasOpenOverlay()) return true
  return isEditableElement(event.target) && !isEmptySearchInput(event.target)
}

export function focusableItems(
  container: HTMLElement | null | undefined,
  selector = 'button:not(:disabled), a[href]',
): HTMLElement[] {
  if (!container) return []
  return Array.from(container.querySelectorAll<HTMLElement>(selector)).filter(
    el => !el.hasAttribute('disabled') && el.getAttribute('aria-disabled') !== 'true',
  )
}

export function moveFocusByArrow(
  event: KeyboardEvent,
  container: HTMLElement | null | undefined,
  options: {
    selector?: string
    orientation?: 'horizontal' | 'vertical' | 'both'
    wrap?: boolean
  } = {},
): HTMLElement | null {
  const orientation = options.orientation ?? 'horizontal'
  const wrap = options.wrap ?? true
  const items = focusableItems(container, options.selector)
  if (items.length <= 1) return null

  const active = document.activeElement as HTMLElement | null
  const current = items.indexOf(active as HTMLElement)
  if (current === -1) return null

  let next = current
  const allowH = orientation === 'horizontal' || orientation === 'both'
  const allowV = orientation === 'vertical' || orientation === 'both'

  if ((allowH && event.key === 'ArrowRight') || (allowV && event.key === 'ArrowDown')) {
    next = wrap ? (current + 1) % items.length : Math.min(items.length - 1, current + 1)
  } else if ((allowH && event.key === 'ArrowLeft') || (allowV && event.key === 'ArrowUp')) {
    next = wrap ? (current - 1 + items.length) % items.length : Math.max(0, current - 1)
  } else if (event.key === 'Home') {
    next = 0
  } else if (event.key === 'End') {
    next = items.length - 1
  } else {
    return null
  }

  event.preventDefault()
  const target = items[next] ?? null
  target?.focus()
  return target
}
