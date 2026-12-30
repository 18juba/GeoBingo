<script setup lang="ts">
import { shouldIgnoreGlobalEscape } from '~/utils/keyboard'

defineProps<{ chevron?: boolean; label?: string }>()
const { t } = useI18n()

function onKeydown(event: KeyboardEvent) {
  if (shouldIgnoreGlobalEscape(event)) return
  event.preventDefault()
  void navigateTo('/')
}

onMounted(() => window.addEventListener('keydown', onKeydown))
onBeforeUnmount(() => window.removeEventListener('keydown', onKeydown))
</script>

<template>
  <div class="mb-6 flex w-fit items-center gap-2 short-desktop:mb-4">
    <NuxtLink
      to="/"
      aria-keyshortcuts="Escape"
      class="relative inline-flex min-h-11 w-fit items-center gap-1 rounded-md px-1 text-[26px] text-[var(--color-ink-muted)] hover:text-white focus-visible:outline-[3px] focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)] motion-safe:transition-colors motion-safe:duration-150"
    >
      {{ chevron ? '‹ ' : '' }}{{ label || t('Voltar ao menu') }}
    </NuxtLink>
    <UiKbd aria-hidden="true">Esc</UiKbd>
  </div>
</template>
