<script setup>
import { ref, watch, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import AudioPlayer from '../components/AudioPlayer.vue'
import SubtitleList from '../components/SubtitleList.vue'
import SpeakerEditor from '../components/SpeakerEditor.vue'
import { useSubtitleStore } from '../stores/subtitle.js'
import { useTaskStore } from '../stores/task.js'
import { generateVideo, uploadBackground } from '../api/tasks.js'

const route = useRoute()
const router = useRouter()
const taskId = route.params.taskId

const subtitleStore = useSubtitleStore()
const taskStore = useTaskStore()
const audioPlayerRef = ref(null)
const isGenerating = ref(false)
const generateError = ref(null)
const showSpeaker = ref(false)
const backgroundFile = ref(null)
const backgroundPreview = ref(null)

function onBackgroundChange(e) {
  const file = e.target.files[0]
  if (!file) return
  backgroundFile.value = file
  backgroundPreview.value = URL.createObjectURL(file)
}

onMounted(() => {
  subtitleStore.loadSubtitles(taskId)
})

function handleSeek(seconds) {
  audioPlayerRef.value?.seek(seconds)
}

async function triggerGenerate() {
  if (isGenerating.value) return
  isGenerating.value = true
  generateError.value = null
  try {
    if (backgroundFile.value) {
      await uploadBackground(taskId, backgroundFile.value)
    }
    await generateVideo(taskId, showSpeaker.value)
    // Restart polling to track generating → completed/failed
    taskStore.startPolling(taskId)
  } catch (err) {
    generateError.value = err.message || '视频生成请求失败，请重试'
    isGenerating.value = false
  }
}

// Navigate to download page when generation completes
watch(
  () => taskStore.status,
  (newStatus) => {
    if (newStatus === 'completed' && taskStore.taskId === taskId) {
      router.push(`/download/${taskId}`)
    }
    if (newStatus === 'failed' && isGenerating.value) {
      isGenerating.value = false
      generateError.value =
        taskStore.errorCode === 'VIDEO_GENERATION_FAILED'
          ? '视频生成失败，请点击重试'
          : taskStore.errorMessage || '生成失败，请重试'
    }
  },
)
</script>

<template>
  <div class="min-h-screen bg-gray-50">
    <div class="max-w-7xl mx-auto px-4 py-6">
      <h1 class="text-2xl font-bold text-gray-800 mb-6">字幕校对</h1>

      <!-- Loading -->
      <div v-if="subtitleStore.isLoading" class="text-center py-12 text-gray-400">加载字幕数据中…</div>

      <!-- Error loading -->
      <div v-else-if="subtitleStore.error" class="text-center py-12 text-red-500">
        加载失败：{{ subtitleStore.error.message || '未知错误' }}
      </div>

      <!-- Generating overlay -->
      <div v-else-if="isGenerating && taskStore.status === 'generating'" class="text-center py-12 text-purple-600">
        <div class="text-5xl mb-4">🎬</div>
        <p class="text-lg font-medium">正在合成视频，请稍候…</p>
        <p class="text-sm text-gray-400 mt-2">每 4 秒自动刷新状态</p>
      </div>

      <!-- Main layout -->
      <div v-else class="flex gap-6">
        <!-- Left panel: AudioPlayer + SpeakerEditor + Generate buttons -->
        <div class="w-80 flex-shrink-0 space-y-4">
          <!-- Audio player -->
          <div class="bg-white rounded-xl shadow-sm p-4">
            <h2 class="text-sm font-semibold text-gray-500 uppercase tracking-wide mb-3">音频播放器</h2>
            <AudioPlayer ref="audioPlayerRef" :taskId="taskId" />
            <p class="text-xs text-gray-400 mt-2">点击台词可跳转到对应时间点</p>
          </div>

          <!-- Speaker editor -->
          <div class="bg-white rounded-xl shadow-sm p-4">
            <SpeakerEditor :taskId="taskId" />
          </div>

          <!-- Generate actions -->
          <div class="bg-white rounded-xl shadow-sm p-4 space-y-3">
            <h2 class="text-sm font-semibold text-gray-500 uppercase tracking-wide">生成视频</h2>
            <!-- Background image upload -->
            <div>
              <label class="block text-sm text-gray-600 mb-1">背景图片（可选，JPG / PNG）</label>
              <label class="flex items-center justify-center w-full h-24 border-2 border-dashed border-gray-300 rounded-lg cursor-pointer hover:border-blue-400 transition-colors overflow-hidden">
                <img v-if="backgroundPreview" :src="backgroundPreview" class="h-full w-full object-cover" />
                <span v-else class="text-sm text-gray-400">点击上传背景图</span>
                <input type="file" accept="image/jpeg,image/png" class="hidden" @change="onBackgroundChange" :disabled="isGenerating" />
              </label>
            </div>
            <!-- Show speaker option -->
            <label class="flex items-center gap-2 text-sm text-gray-600 cursor-pointer select-none">
              <input type="checkbox" v-model="showSpeaker" class="rounded" />
              在字幕中显示说话人
            </label>
            <div v-if="generateError" class="text-sm text-red-600 bg-red-50 rounded p-2">
              {{ generateError }}
            </div>
            <button
              class="w-full bg-blue-600 text-white rounded-lg py-2.5 font-medium hover:bg-blue-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
              :disabled="isGenerating"
              @click="triggerGenerate"
            >
              {{ isGenerating ? '生成中…' : '✅ 确认校对，生成视频' }}
            </button>
            <button
              class="w-full bg-gray-100 text-gray-600 rounded-lg py-2.5 text-sm hover:bg-gray-200 disabled:opacity-50 transition-colors"
              :disabled="isGenerating"
              @click="triggerGenerate"
            >
              ⏭ 跳过校对，直接生成
            </button>
          </div>
        </div>

        <!-- Right panel: Subtitle list -->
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
