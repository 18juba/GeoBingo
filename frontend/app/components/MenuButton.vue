<script setup lang="ts">
import { NuxtLink } from '#components'
defineProps<{ to?: string; playIcon?: boolean; shortcut?: string; primary?: boolean; status?: string }>()
const id = useId()
</script>

<template>
  <div class="group relative">
    <component
      :is="to ? NuxtLink : 'button'"
      :to="to"
      :type="to ? undefined : 'button'"
      :aria-keyshortcuts="shortcut || undefined"
      :aria-labelledby="id + '-label'"
      :aria-describedby="status ? id + '-status' : undefined"
      class="relative flex min-h-[64px] w-full cursor-pointer flex-col items-center justify-center gap-1.5 overflow-hidden rounded-md bg-transparent px-6 py-2 font-sans text-[29px] leading-none tracking-[4px] no-underline
        focus-visible:outline-[3px] focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)]
        before:absolute before:inset-0 before:origin-right before:scale-x-0 before:rounded-md
        before:bg-[linear-gradient(90deg,transparent_0%,transparent_45%,rgba(255,255,255,.05)_70%,rgba(255,255,255,.12)_100%)]
        before:content-['']
        hover:before:scale-x-100 focus-visible:before:scale-x-100
        motion-safe:transition-colors motion-safe:duration-200
        motion-safe:before:transition-transform motion-safe:before:duration-500 motion-safe:before:ease-out
        max-[480px]:min-h-[54px] max-[480px]:text-[24px]"
      :class="primary
        ? 'min-h-[84px] text-[var(--color-ink)] max-[480px]:min-h-[72px]'
        : 'text-[#c5c4c9] hover:text-[#f1f0f3] focus-visible:text-[#f1f0f3]'"
    >
      <span :id="id + '-label'" class="relative z-10"><slot /></span>
      <span
        v-if="primary"
        :id="id + '-status'"
        class="relative z-10 min-h-[1em] text-[18px] tracking-[0.5px] text-[var(--color-ink-muted)] tabular-nums group-hover:text-[var(--color-ink-soft)] group-focus-within:text-[var(--color-ink-soft)] motion-safe:transition-colors motion-safe:duration-200 max-[480px]:text-[16px]"
      >{{ status }}</span>
    </component>

    <UiKbd
      v-if="shortcut"
      aria-hidden="true"
      class="pointer-events-none absolute top-1/2 left-5 z-10 -translate-y-1/2 opacity-50 group-focus-within:border-[var(--color-border-strong)] group-focus-within:text-[var(--color-accent-soft)] group-focus-within:opacity-100 group-hover:opacity-100 motion-safe:transition-opacity motion-safe:duration-150"
    >
      {{ shortcut }}
    </UiKbd>

    <span
      v-if="playIcon"
      aria-hidden="true"
      class="pointer-events-none absolute top-1/2 right-8 z-10 h-0 w-0 -translate-y-1/2 translate-x-1 border-solid border-y-[10px] border-l-[17px] border-y-transparent border-l-[#dedde1] opacity-0
        group-hover:translate-x-0 group-hover:opacity-100
        group-focus-within:translate-x-0 group-focus-within:opacity-100
        motion-safe:transition-[opacity,transform] motion-safe:duration-200 motion-safe:ease-out
        max-[480px]:right-5"
    />
  </div>
</template>
