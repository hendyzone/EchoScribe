<script setup>
import { ref } from 'vue'
import { updateSpeakers } from '../api/tasks.js'
import { useSubtitleStore } from '../stores/subtitle.js'

const props = defineProps({
  taskId: { type: String, required: true },
})

const subtitleStore = useSubtitleStore()
const editingId = ref(null)
const editingName = ref('')
const isSaving = ref(false)

function startEdit(speaker) {
  editingId.value = speaker.id
  editingName.value = speaker.name
}

async function confirmEdit(speaker) {
  const trimmed = editingName.value.trim()
  if (!trimmed) {
    cancelEdit()
    return
  }
  isSaving.value = true
  try {
    const newSpeakers = subtitleStore.speakers.map((sp) =>
      sp.id === speaker.id ? { ...sp, name: trimmed } : sp,
    )
    await updateSpeakers(props.taskId, newSpeakers)
    subtitleStore.updateSpeakersLocally(newSpeakers)
  } finally {
    editingId.value = null
    editingName.value = ''
    isSaving.value = false
  }
}

function cancelEdit() {
  editingId.value = null
  editingName.value = ''
}
</script>

<template>
  <div class="speaker-editor">
    <h3 class="text-sm font-semibold text-gray-500 uppercase tracking-wide mb-3">说话人列表</h3>
    <div v-if="subtitleStore.speakers.length === 0" class="text-sm text-gray-400">暂无说话人</div>
    <div class="space-y-2">
      <div v-for="sp in subtitleStore.speakers" :key="sp.id" class="flex items-center gap-2">
        <span class="text-xs font-mono text-gray-400 w-8 flex-shrink-0">{{ sp.id }}</span>
        <!-- Edit mode -->
        <input
          v-if="editingId === sp.id"
          v-model="editingName"
          class="flex-1 text-sm border border-blue-300 rounded px-2 py-1 focus:outline-none focus:ring-1 focus:ring-blue-500"
          @keyup.enter="confirmEdit(sp)"
          @keyup.esc="cancelEdit"
          autofocus
        />
        <!-- Display mode -->
        <span
          v-else
          class="flex-1 text-sm text-gray-800 cursor-pointer hover:text-blue-600 transition-colors"
          @click="startEdit(sp)"
        >
          {{ sp.name }}
        </span>
        <!-- Actions -->
        <template v-if="editingId === sp.id">
          <button
            class="text-xs text-blue-600 hover:text-blue-800 transition-colors"
            :disabled="isSaving"
            @click="confirmEdit(sp)"
          >
            保存
          </button>
          <button class="text-xs text-gray-400 hover:text-gray-600 transition-colors" @click="cancelEdit">
            取消
          </button>
        </template>
        <button v-else class="text-xs text-gray-300 hover:text-blue-500 transition-colors" @click="startEdit(sp)">
          编辑
        </button>
      </div>
    </div>
  </div>
</template>
