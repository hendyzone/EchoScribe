import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { getSubtitles } from '../api/tasks.js'

export const useSubtitleStore = defineStore('subtitle', () => {
  const taskId = ref(null)
  const speakers = ref([])
  const subtitles = ref([])
  const isLoading = ref(false)
  const error = ref(null)

  const speakersMap = computed(() => {
    const map = {}
    speakers.value.forEach((sp) => {
      map[sp.id] = sp.name
    })
    return map
  })

  async function loadSubtitles(id) {
    taskId.value = id
    isLoading.value = true
    error.value = null
    try {
      const data = await getSubtitles(id)
      speakers.value = data.speakers ?? []
      subtitles.value = data.subtitles ?? []
    } catch (err) {
      error.value = err
    } finally {
      isLoading.value = false
    }
  }

  function updateSpeakersLocally(newSpeakers) {
    speakers.value = newSpeakers
  }

  function reset() {
    taskId.value = null
    speakers.value = []
    subtitles.value = []
    isLoading.value = false
    error.value = null
  }

  return { taskId, speakers, subtitles, isLoading, error, speakersMap, loadSubtitles, updateSpeakersLocally, reset }
})
