<script setup lang="ts">
import type { AssistantName, AssistantPose } from '~/utils/assistants'
withDefaults(defineProps<{ character: AssistantName; pose?: AssistantPose }>(), { pose: 'idle' })
</script>

<template>
  <span aria-hidden="true" class="assistant-sprite block shrink-0" :data-character="character" :data-pose="pose" />
</template>

<style scoped>
.assistant-sprite {
  background: url('/images/board/assistant-reactions.png') no-repeat 0 0 / 400% 100%;
  image-rendering: pixelated;
  transform-origin: 55% 90%;
}
.assistant-sprite[data-pose="idle"] {
  background: url('/images/board/assistant.png') no-repeat center / contain;
}
.assistant-sprite[data-pose="celebrate"] { background-position-x: calc(100% / 3); }
.assistant-sprite[data-pose="encourage"] { background-position-x: calc(200% / 3); }
.assistant-sprite[data-pose="explain"] { background-position-x: 100%; }

.assistant-sprite[data-character="Guilherme"] {
  background: url('/images/board/guilherme-sprites.png') no-repeat 0 0 / 500% 100%;
}
.assistant-sprite[data-character="Guilherme"][data-pose="hint"] { background-position-x: 25%; }
.assistant-sprite[data-character="Guilherme"][data-pose="explain"] { background-position-x: 50%; }
.assistant-sprite[data-character="Guilherme"][data-pose="celebrate"] { background-position-x: 75%; }
.assistant-sprite[data-character="Guilherme"][data-pose="encourage"] { background-position-x: 100%; }

@media (prefers-reduced-motion: no-preference) {
  .assistant-sprite[data-pose="idle"] { animation: breathe 4s steps(1) infinite; }
  .assistant-sprite[data-pose="hint"],
  .assistant-sprite[data-pose="explain"] { animation: nod 450ms steps(2) 2; }
  .assistant-sprite[data-pose="encourage"] { animation: nod 700ms steps(2); }
  .assistant-sprite[data-pose="celebrate"] { animation: hop 380ms steps(3) 2; }
}

@keyframes breathe {
  75%, 90% { transform: translateY(-1px); }
  95% { transform: none; }
}
@keyframes nod {
  50% { transform: rotate(6deg); }
}
@keyframes hop {
  45% { transform: translateY(-4px); }
}
</style>
