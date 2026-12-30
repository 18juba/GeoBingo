<script setup lang="ts">
defineOptions({ inheritAttrs: false })
const props = defineProps<{ still?: boolean }>()
const { settings } = useGameSettings()
</script>

<template>
  <img
    v-if="props.still || settings.reducedMotion"
    src="/images/globo.png"
    alt=""
    class="[image-rendering:pixelated]"
    v-bind="$attrs"
  >
  <picture v-else>
    <source srcset="/images/globo.png" media="(prefers-reduced-motion: reduce)">
    <img src="/images/globo.gif" alt="" class="[image-rendering:pixelated]" v-bind="$attrs">
  </picture>
</template>
