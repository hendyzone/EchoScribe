import { defineStore } from 'pinia'
import { ref } from 'vue'
import { uploadAudio, getTask, retryTask } from '../api/tasks.js'

export const useTaskStore = defineStore('task', () => {
  const taskId = ref(null)
  const status = ref(null)
  const createdAt = ref(null)
  const errorCode = ref(null)
  const errorMessage = ref(null)
  const isUploading = ref(false)
  let pollingTimer = null

  function startPolling(id) {
    taskId.value = id
    stopPolling()
    pollingTimer = setInterval(async () => {
      try {
        const data = await getTask(id)
        status.value = data.status
        createdAt.value = data.createdAt
        if (data.status === 'failed') {
          errorCode.value = data.errorCode ?? null
          errorMessage.value = data.errorMessage ?? null
        }
        if (['completed', 'failed', 'transcribed'].includes(data.status)) {
          stopPolling()
        }
      } catch (err) {
        errorCode.value = err.code
        errorMessage.value = err.message
        stopPolling()
      }
    }, 4000)
  }

  function stopPolling() {
    if (pollingTimer) {
      clearInterval(pollingTimer)
      pollingTimer = null
    }
  }

  async function upload(file) {
    if (isUploading.value || (taskId.value && !['completed', 'failed'].includes(status.value))) {
      return
    }
    isUploading.value = true
    errorCode.value = null
    errorMessage.value = null
    try {
      const data = await uploadAudio(file)
      taskId.value = data.taskId
      status.value = data.status
      startPolling(data.taskId)
    } catch (err) {
      errorCode.value = err.code
      errorMessage.value = err.message
    } finally {
      isUploading.value = false
    }
  }

  async function retry() {
    if (!taskId.value) return
    errorCode.value = null
    errorMessage.value = null
    await retryTask(taskId.value)
    status.value = 'processing'
    startPolling(taskId.value)
  }

  function reset() {
    stopPolling()
    taskId.value = null
    status.value = null
    createdAt.value = null
    errorCode.value = null
    errorMessage.value = null
    isUploading.value = false
  }

  return { taskId, status, createdAt, errorCode, errorMessage, isUploading, upload, startPolling, stopPolling, retry, reset }
})
