<script setup>
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { getTask } from '../api/tasks.js'

const route = useRoute()
const taskId = route.params.taskId

const isLoading = ref(true)
const isCompleted = ref(false)
const error = ref(null)

const downloadUrl = `${import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080'}/api/tasks/${taskId}/download`

onMounted(async () => {
  try {
    const data = await getTask(taskId)
    isCompleted.value = data.status === 'completed'
    if (!isCompleted.value) {
      error.value = { message: `任务状态：${data.status}，视频尚未生成完成` }
    }
  } catch (err) {
    error.value = err
  } finally {
    isLoading.value = false
  }
})
</script>

<template>
  <div class="min-h-screen bg-gray-50 flex items-center justify-center p-6">
    <div class="bg-white rounded-2xl shadow-md p-8 w-full max-w-md text-center">
      <!-- Loading -->
      <div v-if="isLoading" class="text-gray-400">检查视频状态中…</div>

      <!-- Error -->
      <div v-else-if="error" class="text-red-500">
        <div class="text-4xl mb-4">❌</div>
        <p class="font-medium">{{ error.message || '加载失败' }}</p>
        <a href="/" class="mt-4 inline-block text-sm text-blue-600 hover:underline">返回上传页</a>
      </div>

      <!-- Ready to download -->
      <div v-else>
        <div class="text-5xl mb-4">🎉</div>
        <h1 class="text-2xl font-bold text-gray-800 mb-2">视频生成完成！</h1>
        <p class="text-gray-500 mb-6 text-sm">您的字幕视频已准备就绪</p>

        <!-- 24h notice -->
        <div class="bg-amber-50 border border-amber-200 rounded-lg p-3 mb-6 text-sm text-amber-700">
          ⚠️ 文件将在 <strong>24 小时后</strong>自动删除，请及时下载
        </div>

        <!-- Download button — direct browser download -->
        <a
          :href="downloadUrl"
          download="echoscribe-video.mp4"
          class="block w-full bg-blue-600 text-white rounded-xl py-3 font-medium hover:bg-blue-700 transition-colors"
        >
          ⬇️ 下载 MP4 视频
        </a>

        <a href="/" class="mt-4 inline-block text-sm text-gray-400 hover:text-gray-600">
          返回上传新文件
        </a>
      </div>
    </div>
  </div>
</template>
