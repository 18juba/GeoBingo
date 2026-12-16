<script setup lang="ts">
const checked = defineModel<boolean>({ required: true })
withDefaults(defineProps<{
  id?: string
  disabled?: boolean
  labelOn: string
  labelOff: string
}>(), {
  id: undefined,
  disabled: false,
})
</script>

<template>
  <button
    :id="id"
    type="button"
    role="switch"
    :aria-checked="checked"
    :disabled="disabled"
    class="flex cursor-pointer items-center gap-4 text-[22px] leading-normal aria-checked:[&>span:first-child]:text-[#a6d88c] focus-visible:outline-[3px] focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)] disabled:cursor-default disabled:opacity-50"
    @click="checked = !checked"
  >
    <span>{{ checked ? labelOn : labelOff }}</span>
    <span
      class="h-8 w-[58px] shrink-0 rounded-2xl p-1 motion-safe:transition-colors motion-safe:duration-150"
      :class="checked ? 'bg-[var(--color-primary)]' : 'bg-[#474a64]'"
      aria-hidden="true"
    >
      <i
        class="block size-6 rounded-full bg-white motion-safe:transition-transform motion-safe:duration-150"
        :class="{ 'translate-x-[26px]': checked }"
      />
    </span>
  </button>
</template>
