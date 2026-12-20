<script setup lang="ts">
defineOptions({ inheritAttrs: false })
</script>

<template>
  <picture>
    <source srcset="/images/globo.png" media="(prefers-reduced-motion: reduce)">
    <img src="/images/globo.gif" alt="" class="[image-rendering:pixelated]" v-bind="$attrs">
  </picture>
</template>
