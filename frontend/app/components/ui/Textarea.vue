<script setup lang="ts">
defineOptions({ inheritAttrs: false })

withDefaults(defineProps<{
  invalid?: boolean
  rows?: number
}>(), {
  invalid: false,
  rows: 4,
})

const modelValue = defineModel<string>({ default: '' })
const textareaEl = ref<HTMLTextAreaElement>()
defineExpose({
  el: textareaEl,
  focus: (options?: FocusOptions) => textareaEl.value?.focus(options),
})
</script>

<template>
  <textarea
    ref="textareaEl"
    v-bind="$attrs"
    v-model="modelValue"
    :rows="rows"
    :aria-invalid="invalid || undefined"
    class="min-w-0 w-full resize-y rounded-md border-2 bg-[var(--color-surface-input)] px-3.5 py-2 font-[var(--font-body)] text-[16px] leading-[1.4] text-white placeholder:text-[var(--color-placeholder)] motion-safe:transition-colors motion-safe:duration-150 focus:outline-none focus-visible:outline-[3px] focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)]"
    :class="invalid ? 'border-[var(--color-danger-border)]' : 'border-[var(--color-border-input)] focus:border-[var(--color-accent)]'"
  />
</template>
