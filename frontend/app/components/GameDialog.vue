<script setup lang="ts">
const open = defineModel<boolean>('open', { required: true })
const props = withDefaults(defineProps<{
  title: string
  description: string
  flow?: boolean
  dismissible?: boolean
  dismissOnOutside?: boolean
  showClose?: boolean
  closeLabel?: string
  size?: 'sm' | 'md' | 'lg'
  mobileTop?: boolean
  onCloseFocus?: (event: Event) => void
  onEscape?: (event: KeyboardEvent) => void
}>(), {
  flow: false,
  dismissible: true,
  dismissOnOutside: undefined,
  showClose: true,
  closeLabel: '',
  size: 'md',
  mobileTop: false,
})
const { t } = useI18n()
const { restoreFocus } = useDialogFocus(open)
const outsideAllowed = computed(() => props.dismissOnOutside ?? props.dismissible)
function handleCloseAutoFocus(event: Event) {
  if (props.onCloseFocus) props.onCloseFocus(event)
  else restoreFocus(event)
}
const contentBindings = computed(() => ({
  onCloseAutoFocus: handleCloseAutoFocus,
  onInteractOutside: (event: Event) => {
    if (!outsideAllowed.value) event.preventDefault()
  },
  onPointerDownOutside: (event: Event) => {
    if (!outsideAllowed.value) event.preventDefault()
  },
  onEscapeKeyDown: (event: KeyboardEvent) => {
    if (props.onEscape) {
      props.onEscape(event)
      return
    }
    if (!props.dismissible) event.preventDefault()
  },
}))
const sizeClasses = {
  sm: 'max-w-[500px]',
  md: 'max-w-[580px]',
  lg: 'max-w-[680px]',
}
</script>

<template>
  <UModal v-model:open="open" :title="title" :description="description" :dismissible="true" :close="false"
    :content="contentBindings"
    :ui="{
      content: [
        'w-[calc(100vw-32px)] max-h-[calc(100dvh-32px)] sm:max-h-[calc(100dvh-32px)] border border-[var(--color-border-strong)] ring-0 rounded-xl bg-[linear-gradient(115deg,#1d1f33,#16172a)] text-[var(--color-ink)] shadow-[0_24px_80px_#0008] focus:outline-none',
        sizeClasses[size],
        mobileTop && 'max-[600px]:top-2 max-[600px]:translate-y-0 max-[600px]:w-[calc(100vw-16px)] max-[600px]:max-h-[calc(100dvh-16px)]',
        flow ? 'flex flex-col overflow-hidden [&>:not(.dialog-scroll)]:shrink-0' : 'overflow-auto',
      ].filter(Boolean).join(' '),
      overlay: 'bg-[var(--color-overlay)] backdrop-filter-none',
    }">
    <template #content>
      <div v-if="showClose" class="modal-navigation">
        <ModalDismiss :label="closeLabel || t('Fechar')" close @dismiss="open = false" />
      </div>
      <slot />
    </template>
  </UModal>
</template>
