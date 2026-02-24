import { mount, flushPromises } from '@vue/test-utils'
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { createRouter, createWebHistory } from 'vue-router'
import UploadView from './UploadView.vue'

// Mock API to avoid real HTTP calls
vi.mock('../api/tasks.js', () => ({
  uploadAudio: vi.fn(),
  getTask: vi.fn(),
  retryTask: vi.fn(),
}))

function makeRouter() {
  const router = createRouter({
    history: createWebHistory(),
    routes: [{ path: '/', component: UploadView }],
  })
  router.push('/')
  return router
}

async function mountWithStore(storeOverrides = {}) {
  const pinia = createPinia()
  setActivePinia(pinia)
  const router = makeRouter()
  await router.isReady()

  const wrapper = mount(UploadView, {
    global: { plugins: [pinia, router] },
  })

  // Apply store overrides directly after mount
  const { useTaskStore } = await import('../stores/task.js')
  const store = useTaskStore()
  Object.assign(store, storeOverrides)

  await flushPromises()
  return { wrapper, store }
}

describe('UploadView error display (AC1, AC2, AC3)', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('shows TRANSCRIPTION_FAILED message and retry button (AC1, AC2)', async () => {
    const { wrapper, store } = await mountWithStore()
    store.taskId = 'task-123'
    store.status = 'failed'
    store.errorCode = 'TRANSCRIPTION_FAILED'
    store.errorMessage = 'Gemini API 暂时不可用'
    await flushPromises()

    expect(wrapper.text()).toContain('转录失败，Gemini API 暂时不可用，请点击重试')
    expect(wrapper.find('button').exists()).toBe(true)
    expect(wrapper.find('button').text()).toContain('重试')
    expect(wrapper.text()).not.toContain('请刷新页面重新上传')
  })

  it('shows TRANSCRIPTION_TIMEOUT message and retry button (AC2)', async () => {
    const { wrapper, store } = await mountWithStore()
    store.taskId = 'task-456'
    store.status = 'failed'
    store.errorCode = 'TRANSCRIPTION_TIMEOUT'
    store.errorMessage = 'Transcription timed out'
    await flushPromises()

    expect(wrapper.text()).toContain('转录失败，Gemini API 暂时不可用，请点击重试')
    expect(wrapper.find('button').exists()).toBe(true)
  })

  it('shows VIDEO_GENERATION_FAILED message and retry button (AC3)', async () => {
    const { wrapper, store } = await mountWithStore()
    store.taskId = 'task-789'
    store.status = 'failed'
    store.errorCode = 'VIDEO_GENERATION_FAILED'
    store.errorMessage = '视频生成失败'
    await flushPromises()

    expect(wrapper.text()).toContain('视频生成失败，请点击重试')
    expect(wrapper.find('button').exists()).toBe(true)
  })

  it('shows fallback message and refresh hint for unknown error code (AC1)', async () => {
    const { wrapper, store } = await mountWithStore()
    store.taskId = 'task-999'
    store.status = 'failed'
    store.errorCode = 'UNKNOWN_ERROR'
    store.errorMessage = '未知错误'
    await flushPromises()

    expect(wrapper.text()).toContain('未知错误')
    expect(wrapper.text()).toContain('请刷新页面重新上传')
    // Retry button should NOT appear for non-retryable errors
    const retryBtn = wrapper.findAll('button').find((b) => b.text().includes('重试'))
    expect(retryBtn).toBeUndefined()
  })
})
