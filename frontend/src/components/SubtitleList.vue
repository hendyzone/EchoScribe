<script setup>
import SubtitleItem from './SubtitleItem.vue'

const props = defineProps({
  subtitles: { type: Array, default: () => [] },
  speakersMap: { type: Object, default: () => ({}) },
})

const emit = defineEmits(['seek'])
</script>

<template>
  <div class="subtitle-list divide-y divide-gray-100">
    <SubtitleItem
      v-for="sub in subtitles"
      :key="sub.index"
      :subtitle="sub"
      :speakerName="speakersMap[sub.speakerId] || sub.speakerId"
      @seek="(s) => emit('seek', s)"
    />
  </div>
</template>
