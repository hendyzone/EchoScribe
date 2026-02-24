<script setup>
import { srtTimeToSeconds } from '../utils/time.js'

const props = defineProps({
  subtitle: { type: Object, required: true },
  speakerName: { type: String, default: '' },
})

const emit = defineEmits(['seek'])

function handleClick() {
  const seconds = srtTimeToSeconds(props.subtitle.startTime)
  emit('seek', seconds)
}
</script>

<template>
  <div
    class="flex gap-3 px-3 py-2 rounded-lg cursor-pointer hover:bg-blue-50 transition-colors"
    @click="handleClick"
  >
    <span class="text-xs font-semibold text-blue-600 whitespace-nowrap mt-0.5 min-w-[4rem]">
      {{ speakerName || subtitle.speakerId }}
    </span>
    <div class="flex-1 min-w-0">
      <p class="text-sm text-gray-800 leading-relaxed">{{ subtitle.text }}</p>
      <p class="text-xs text-gray-400 mt-0.5">
        {{ subtitle.startTime }} → {{ subtitle.endTime }}
      </p>
    </div>
  </div>
</template>
