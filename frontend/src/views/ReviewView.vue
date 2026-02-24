<script setup>
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import AudioPlayer from '../components/AudioPlayer.vue'
import SubtitleList from '../components/SubtitleList.vue'
import { useSubtitleStore } from '../stores/subtitle.js'

const route = useRoute()
const taskId = route.params.taskId

const subtitleStore = useSubtitleStore()
const audioPlayerRef = ref(null)

onMounted(() => {
  subtitleStore.loadSubtitles(taskId)
})

function handleSeek(seconds) {
  audioPlayerRef.value?.seek(seconds)
}
</script>

<template>
  <div class="min-h-screen bg-gray-50">
    <div class="max-w-7xl mx-auto px-4 py-6">
      <h1 class="text-2xl font-bold text-gray-800 mb-6">字幕校对</h1>

      <!-- Loading -->
      <div v-if="subtitleStore.isLoading" class="text-center py-12 text-gray-400">
        加载字幕数据中…
      </div>

      <!-- Error -->
      <div v-else-if="subtitleStore.error" class="text-center py-12 text-red-500">
        加载失败：{{ subtitleStore.error.message || '未知错误' }}
      </div>

      <!-- Main layout -->
      <div v-else class="flex gap-6">
        <!-- Left: Audio player (sticky) -->
        <div class="w-80 flex-shrink-0">
          <div class="bg-white rounded-xl shadow-sm p-4 sticky top-6">
            <h2 class="text-sm font-semibold text-gray-500 uppercase tracking-wide mb-3">
              音频播放器
            </h2>
            <AudioPlayer ref="audioPlayerRef" :taskId="taskId" />
            <p class="text-xs text-gray-400 mt-3">点击台词条目可跳转到对应时间点</p>
          </div>
        </div>

        <!-- Right: Subtitle list -->
        <div class="flex-1 min-w-0">
          <div class="bg-white rounded-xl shadow-sm p-4">
            <h2 class="text-sm font-semibold text-gray-500 uppercase tracking-wide mb-3">
              台词列表（{{ subtitleStore.subtitles.length }} 条）
            </h2>
            <div v-if="subtitleStore.subtitles.length === 0" class="text-center py-8 text-gray-400">
              暂无字幕数据
            </div>
            <SubtitleList
              v-else
              :subtitles="subtitleStore.subtitles"
              :speakersMap="subtitleStore.speakersMap"
              @seek="handleSeek"
            />
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
