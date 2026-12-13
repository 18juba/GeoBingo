import type { Ref } from 'vue'
export function useDialogFocus(open: Ref<boolean>) {
  let origin: HTMLElement | null = null
  watch(open, value => {
    if (value && import.meta.client && document.activeElement instanceof HTMLElement) origin = document.activeElement
  }, { flush: 'sync', immediate: true })
  function restoreFocus(event: Event) {
    event.preventDefault()
    const target = origin?.isConnected && origin !== document.body ? origin : document.querySelector<HTMLElement>('.cell.active,main button,main a')
    target?.focus({ preventScroll: true })
  }
  return { restoreFocus }
}
