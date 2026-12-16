<script setup lang="ts">
defineOptions({ inheritAttrs: false })

const props = withDefaults(defineProps<{
  variant?: 'default' | 'accent' | 'search'
  size?: 'sm' | 'md' | 'lg'
  font?: 'display' | 'body'
  invalid?: boolean
  leadingIcon?: string
  clearable?: boolean
  clearLabel?: string
  wrapperClass?: string
}>(), {
  variant: 'default',
  size: 'md',
  font: 'display',
  invalid: false,
  leadingIcon: '',
  clearable: false,
  clearLabel: '',
  wrapperClass: '',
})

const modelValue = defineModel<string>({ default: '' })
const emit = defineEmits<{ clear: [] }>()

const inputEl = ref<HTMLInputElement>()
defineExpose({
  el: inputEl,
  focus: (options?: FocusOptions) => inputEl.value?.focus(options),
  select: () => inputEl.value?.select(),
})

const wrapperStyles = computed(() => {
  if (props.invalid) return 'border-[var(--color-danger-border)]'
  if (props.variant === 'accent') return 'border-[var(--color-accent)] focus-within:border-[var(--color-focus)]'
  if (props.variant === 'search') return 'border-[var(--color-border-panel)] focus-within:border-[var(--color-accent)]'
  return 'border-[var(--color-border-input)] focus-within:border-[var(--color-accent)]'
})

const sizeStyles = {
  sm: 'min-h-11 px-3 py-1.5',
  md: 'min-h-12 px-3.5 py-2',
  lg: 'min-h-[54px] px-4 py-2',
}

const textStyles = computed(() => {
  if (props.font === 'body') return 'font-[var(--font-body)] text-[16px] leading-[1.4]'
  if (props.size === 'lg') return 'text-[28px] leading-[1.1]'
  if (props.size === 'md') return 'text-[24px] leading-[1.1]'
  return 'text-[22px] leading-[1.1]'
})

function onClear() {
  modelValue.value = ''
  emit('clear')
  inputEl.value?.focus()
}
</script>

<template>
  <div
    class="flex w-full min-w-0 items-center gap-2.5 rounded-md border-2 bg-[var(--color-surface-input)] motion-safe:transition-colors motion-safe:duration-150 focus-within:outline-[3px] focus-within:outline-offset-2 focus-within:outline-[var(--color-focus)]"
    :class="[wrapperStyles, sizeStyles[size], variant === 'search' && 'rounded-lg', wrapperClass]"
  >
    <UIcon
      v-if="leadingIcon"
      :name="leadingIcon"
      class="size-5 shrink-0 text-[#93a0be]"
      aria-hidden="true"
    />
    <input
      ref="inputEl"
      v-bind="$attrs"
      v-model="modelValue"
      :aria-invalid="invalid || undefined"
      class="w-full min-w-0 bg-transparent text-white placeholder:text-[var(--color-placeholder)] selection:bg-[var(--color-primary)] selection:text-white focus:outline-none"
      :class="textStyles"
    >
    <UiIconButton
      v-if="clearable && modelValue"
      icon="i-pixelarticons-close"
      :label="clearLabel"
      size="sm"
      variant="ghost"
      @click="onClear"
    />
    <slot name="trailing" />
  </div>
</template>
