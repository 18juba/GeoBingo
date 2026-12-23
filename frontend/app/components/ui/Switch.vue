<script setup lang="ts">
const checked = defineModel<boolean>({ required: true })
const props = withDefaults(defineProps<{
  id?: string
  disabled?: boolean
  labelOn: string
  labelOff: string
  size?: 'sm' | 'md'
}>(), {
  id: undefined,
  disabled: false,
  size: 'md',
})
</script>

<template>
  <button
    :id="id"
    type="button"
    role="switch"
    :aria-checked="checked"
    :disabled="disabled"
    class="flex cursor-pointer items-center leading-normal aria-checked:[&>span:first-child]:text-[#a6d88c] focus-visible:outline-[3px] focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)] disabled:cursor-default disabled:opacity-50"
    :class="props.size === 'sm' ? 'gap-2.5 text-[18px]' : 'gap-4 text-[22px]'"
    @click="checked = !checked"
  >
    <span>{{ checked ? labelOn : labelOff }}</span>
    <span
      class="shrink-0 rounded-2xl p-1 motion-safe:transition-colors motion-safe:duration-150"
      :class="[
        props.size === 'sm' ? 'h-6 w-11 !p-0.5' : 'h-8 w-[58px]',
        checked ? 'bg-[var(--color-primary)]' : 'bg-[#474a64]',
      ]"
      aria-hidden="true"
    >
      <i
        class="block rounded-full bg-white motion-safe:transition-transform motion-safe:duration-150"
        :class="[
          props.size === 'sm' ? 'size-5' : 'size-6',
          checked && (props.size === 'sm' ? 'translate-x-5' : 'translate-x-[26px]'),
        ]"
      />
    </span>
  </button>
</template>
