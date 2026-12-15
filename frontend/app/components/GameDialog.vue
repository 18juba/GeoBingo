<script setup lang="ts">
const open = defineModel<boolean>('open', { required: true })
defineProps<{ title: string; description: string; flow?: boolean }>()
const { restoreFocus } = useDialogFocus(open)
</script>

<template>
  <UModal v-model:open="open" :title="title" :description="description" :close="false"
    :content="{ onCloseAutoFocus: restoreFocus }"
    :ui="{
      content: ['w-[calc(100vw-32px)] max-w-[624px] max-h-[calc(100dvh-32px)] sm:max-h-[calc(100dvh-32px)] border-2 border-[#575b78] rounded-[11px] bg-transparent bg-[linear-gradient(115deg,#202236,#16172a)] text-[#f7f7fb] shadow-[0_24px_90px_#0006]', flow ? 'flex flex-col overflow-hidden [&>:not(.intro-scroll)]:shrink-0' : 'overflow-auto'].join(' '),
      overlay: 'bg-[rgb(7_8_19_/_0.77)] backdrop-filter-none',
    }">
    <template #content><slot /></template>
  </UModal>
</template>
