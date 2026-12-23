<script setup lang="ts">
import type { AssistantName, AssistantPose } from '~/utils/assistants'
withDefaults(defineProps<{ character: AssistantName; pose?: AssistantPose }>(), { pose: 'idle' })
</script>

<template>
  <span aria-hidden="true" class="assistant-sprite block shrink-0" :data-character="character" :data-pose="pose" />
</template>

<style scoped>
.assistant-sprite {
  /* Each row has eight frames. The last frame is also the reduced-motion pose. */
  background: url('../assets/assistants/edson.png') no-repeat 100% 0 / 800% 500%;
  image-rendering: pixelated;
}

.assistant-sprite[data-character="Guilherme"] {
  background-image: url('../assets/assistants/guilherme.png');
}

.assistant-sprite[data-pose="hint"] { background-position-y: 25%; }
.assistant-sprite[data-pose="explain"] { background-position-y: 50%; }
.assistant-sprite[data-pose="celebrate"] { background-position-y: 75%; }
.assistant-sprite[data-pose="encourage"] { background-position-y: 100%; }

@media (prefers-reduced-motion: no-preference) {
  .assistant-sprite { animation: react 770ms steps(7) backwards; }
  .assistant-sprite[data-pose="idle"] { animation: rest 4s steps(7) infinite; }
  .assistant-sprite[data-pose="celebrate"] { animation-duration: 630ms; }
  .assistant-sprite[data-pose="encourage"] { animation-duration: 910ms; }
  .assistant-sprite[data-result] { animation-delay: 450ms; }
}

@keyframes react {
  from { background-position-x: 0%; }
  to { background-position-x: 100%; }
}

@keyframes rest {
  0%, 60% { background-position-x: 0%; }
  85%, 100% { background-position-x: 100%; }
}
</style>
