import apiClient from './index.js'

/**
 * Check backend health status.
 * NOTE: /health returns {"status":"ok"} (not wrapped in {"data":...}),
 * so we bypass the interceptor's data unwrapping by using the raw axios instance approach.
 * The interceptor returns res.data.data for success, which is undefined for /health.
 * We therefore resolve true on any 2xx response.
 */
export function checkHealth() {
  return apiClient.get('/health').then(() => ({ status: 'ok' })).catch((err) => {
    return Promise.reject(err)
  })
}

/**
 * Upload an MP3 file and create a transcription task.
 * @param {File} file - MP3 file to upload
 * @returns {Promise<{taskId: string, status: string}>}
 */
export function uploadAudio(file) {
  const form = new FormData()
  form.append('audio', file)
  return apiClient.post('/api/tasks', form, {
    headers: { 'Content-Type': 'multipart/form-data' },
  })
}

/**
 * Get the current status of a task.
 * @param {string} taskId
 * @returns {Promise<{taskId: string, status: string, createdAt: string}>}
 */
export function getTask(taskId) {
  return apiClient.get(`/api/tasks/${taskId}`)
}

/**
 * Get subtitles and speakers for a completed transcription task.
 * @param {string} taskId
 * @returns {Promise<{speakers: Array, subtitles: Array}>}
 */
export function getSubtitles(taskId) {
  return apiClient.get(`/api/tasks/${taskId}/subtitles`)
}

/**
 * Update speaker display names.
 * @param {string} taskId
 * @param {Array<{id: string, name: string}>} speakers
 */
export function updateSpeakers(taskId, speakers) {
  return apiClient.put(`/api/tasks/${taskId}/speakers`, { speakers })
}

/**
 * Upload a background image for video generation.
 * @param {string} taskId
 * @param {File} file - JPG or PNG image file
 */
export function uploadBackground(taskId, file) {
  const form = new FormData()
  form.append('background', file)
  return apiClient.post(`/api/tasks/${taskId}/background`, form, {
    headers: { 'Content-Type': 'multipart/form-data' },
  })
}

/**
 * Trigger video generation for a task.
 * @param {string} taskId
 * @param {boolean} showSpeaker - whether to prefix subtitles with speaker name
 */
export function generateVideo(taskId, showSpeaker = false) {
  return apiClient.post(`/api/tasks/${taskId}/generate`, { showSpeaker })
}

/**
 * Retry a failed task.
 * @param {string} taskId
 */
export function retryTask(taskId) {
  return apiClient.post(`/api/tasks/${taskId}/retry`)
}
