<script setup>
import { ref, computed } from 'vue'

const props = defineProps({
  taskId: { type: String, required: true },
})

const audioRef = ref(null)

const audioSrc = computed(() => {
  const base = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080'
  return `${base}/api/tasks/${props.taskId}/audio`
})

function seek(seconds) {
  if (audioRef.value) {
    audioRef.value.currentTime = seconds
    audioRef.value.play()
  }
}

defineExpose({ seek })
</script>

<template>
  <div class="audio-player">
    <audio ref="audioRef" :src="audioSrc" controls class="w-full rounded"></audio>
  </div>
</template>
