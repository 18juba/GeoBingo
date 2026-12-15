<script setup lang="ts">
const open = defineModel<boolean>('open', { required: true })
const props = withDefaults(defineProps<{
  title: string
  description: string
  flow?: boolean
  dismissible?: boolean
  size?: 'sm' | 'md' | 'lg'
  onCloseFocus?: (event: Event) => void
}>(), {
  flow: false,
  dismissible: true,
  size: 'md',
})
const { restoreFocus } = useDialogFocus(open)
function handleCloseAutoFocus(event: Event) {
  if (props.onCloseFocus) props.onCloseFocus(event)
  else restoreFocus(event)
}
const sizeClasses = {
  sm: 'max-w-[500px]',
  md: 'max-w-[580px]',
  lg: 'max-w-[640px]',
}
</script>

<template>
  <UModal v-model:open="open" :title="title" :description="description" :dismissible="dismissible" :close="false"
    :content="{ onCloseAutoFocus: handleCloseAutoFocus }"
    :ui="{
      content: [
        'w-[calc(100vw-32px)] max-h-[calc(100dvh-32px)] sm:max-h-[calc(100dvh-32px)] border-2 border-[var(--color-border-strong)] rounded-xl bg-[linear-gradient(115deg,#1d1f33,#16172a)] text-[var(--color-ink)] shadow-[0_24px_80px_#0008] focus:outline-none',
        sizeClasses[size],
        flow ? 'flex flex-col overflow-hidden [&>:not(.dialog-scroll)]:shrink-0' : 'overflow-auto',
      ].join(' '),
      overlay: 'bg-[var(--color-overlay)] backdrop-filter-none',
    }">
    <template #content><slot /></template>
  </UModal>
</template>
