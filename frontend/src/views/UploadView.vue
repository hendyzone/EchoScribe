<template>
  <div class="min-h-screen bg-gray-50 flex flex-col items-center justify-center p-6">
    <div class="bg-white rounded-2xl shadow-md p-8 w-full max-w-md">
      <h1 class="text-2xl font-bold text-gray-800 mb-2">EchoScribe</h1>
      <p class="text-sm text-gray-500 mb-6">MP3 转录 · 说话人识别 · 视频生成</p>

      <!-- 24h retention notice -->
      <div class="bg-amber-50 border border-amber-200 rounded-lg p-3 mb-6 text-sm text-amber-700">
        ⚠️ 上传的文件及生成的视频将在 <strong>24 小时后</strong>自动删除
      </div>

      <!-- File picker -->
      <div v-if="!taskStore.taskId || ['completed','failed'].includes(taskStore.status)">
        <label
          class="block w-full border-2 border-dashed border-gray-300 rounded-xl p-8 text-center cursor-pointer hover:border-blue-400 transition-colors"
          :class="{ 'opacity-50 cursor-not-allowed': taskStore.isUploading }"
        >
          <input
            type="file"
            accept=".mp3,audio/mpeg"
            class="hidden"
            :disabled="taskStore.isUploading"
            @change="onFileChange"
          />
          <div class="text-4xl mb-2">🎵</div>
          <p class="text-gray-600 font-medium">点击选择 MP3 文件</p>
          <p class="text-xs text-gray-400 mt-1">支持格式：MP3，最大 500MB</p>
        </label>

        <button
          v-if="selectedFile"
          class="mt-4 w-full bg-blue-600 text-white rounded-xl py-3 font-medium hover:bg-blue-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
          :disabled="taskStore.isUploading"
          @click="doUpload"
        >
          {{ taskStore.isUploading ? '上传中…' : '开始上传' }}
        </button>
      </div>

      <!-- Processing status -->
      <div v-else class="text-center py-4">
        <div v-if="taskStore.status === 'processing'" class="text-blue-600">
          <div class="text-4xl mb-3 animate-spin">⚙️</div>
          <p class="font-medium">正在转录中，请稍候…</p>
          <p class="text-sm text-gray-400 mt-1">每 4 秒自动刷新状态</p>
        </div>
        <div v-else-if="taskStore.status === 'generating'" class="text-purple-600">
          <div class="text-4xl mb-3">🎬</div>
          <p class="font-medium">正在合成视频…</p>
        </div>
        <div v-else-if="taskStore.status === 'failed'" class="text-red-600">
          <div class="text-4xl mb-3">❌</div>
          <p class="font-medium">处理失败</p>
          <p class="text-sm mt-1">{{ errorDisplayMessage }}</p>
          <button
            v-if="isRetryable"
            class="mt-4 px-6 py-2 bg-red-100 text-red-700 rounded-lg hover:bg-red-200 transition-colors"
            @click="taskStore.retry()"
          >
            重试
          </button>
          <p v-else class="mt-3 text-xs text-red-400">请刷新页面重新上传</p>
        </div>
      </div>

      <!-- Error from upload -->
      <div v-if="taskStore.errorCode && !taskStore.taskId" class="mt-4 text-red-600 text-sm bg-red-50 rounded-lg p-3">
        {{ taskStore.errorMessage || '上传失败，请重试' }}
      </div>

      <p v-if="selectedFile && !taskStore.taskId" class="mt-3 text-sm text-gray-500 truncate">
        已选择：{{ selectedFile.name }}
      </p>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useTaskStore } from '../stores/task.js'

const taskStore = useTaskStore()
const router = useRouter()
const selectedFile = ref(null)

// Code-specific error messages per epic spec
const errorDisplayMessage = computed(() => {
  const code = taskStore.errorCode
  if (code === 'TRANSCRIPTION_FAILED' || code === 'TRANSCRIPTION_TIMEOUT') {
    return '转录失败，Gemini API 暂时不可用，请点击重试'
  }
  if (code === 'VIDEO_GENERATION_FAILED') {
    return '视频生成失败，请点击重试'
  }
  return taskStore.errorMessage || '处理失败，请重试'
})

const isRetryable = computed(() => {
  return ['TRANSCRIPTION_FAILED', 'TRANSCRIPTION_TIMEOUT', 'VIDEO_GENERATION_FAILED'].includes(
    taskStore.errorCode,
  )
})

function onFileChange(e) {
  selectedFile.value = e.target.files[0] || null
}

async function doUpload() {
  if (!selectedFile.value) return
  await taskStore.upload(selectedFile.value)
}

// Navigate to review when transcription is done
watch(() => taskStore.status, (newStatus) => {
  if (newStatus === 'transcribed' && taskStore.taskId) {
    router.push(`/review/${taskStore.taskId}`)
  }
  if (newStatus === 'completed' && taskStore.taskId) {
    router.push(`/download/${taskStore.taskId}`)
  }
})
</script>
