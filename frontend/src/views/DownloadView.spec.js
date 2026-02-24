import { mount, flushPromises } from '@vue/test-utils'
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { createRouter, createWebHistory } from 'vue-router'
import DownloadView from './DownloadView.vue'

// Mock API — avoid real HTTP calls
vi.mock('../api/tasks.js', () => ({
  getTask: vi.fn(),
}))

import { getTask } from '../api/tasks.js'

// Build a router that provides route.params.taskId to the component
function makeRouter(taskId = 'task-001') {
  const router = createRouter({
    history: createWebHistory(),
    routes: [{ path: '/download/:taskId', component: DownloadView }],
  })
  // Navigate to the route so params are populated
  router.push(`/download/${taskId}`)
  return router
}

describe('DownloadView', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('shows loading state before getTask resolves', async () => {
    // Return a promise that never resolves so isLoading stays true
    getTask.mockReturnValue(new Promise(() => {}))
    const router = makeRouter('task-001')
    await router.isReady()
    const wrapper = mount(DownloadView, {
      global: { plugins: [router] },
    })
    // Before flushPromises: isLoading is true, loading text visible
    expect(wrapper.text()).toContain('检查视频状态中')
    expect(wrapper.find('a[download]').exists()).toBe(false)
  })

  it('shows download link and 24h notice when task is completed', async () => {
    getTask.mockResolvedValue({ status: 'completed' })
    const router = makeRouter('task-001')
    await router.isReady()
    const wrapper = mount(DownloadView, {
      global: { plugins: [router] },
    })
    await flushPromises()
    // Download anchor must be present
    expect(wrapper.find('a[download]').exists()).toBe(true)
    // 24h notice text visible
    expect(wrapper.text()).toContain('24 小时')
    // No error state
    expect(wrapper.find('.text-red-500').exists()).toBe(false)
  })

  it('shows error message when task status is not completed', async () => {
    getTask.mockResolvedValue({ status: 'generating' })
    const router = makeRouter('task-001')
    await router.isReady()
    const wrapper = mount(DownloadView, {
      global: { plugins: [router] },
    })
    await flushPromises()
    // Status value appears in error text
    expect(wrapper.text()).toContain('generating')
    // No download link
    expect(wrapper.find('a[download]').exists()).toBe(false)
    // "返回上传页" link visible
    expect(wrapper.text()).toContain('返回上传页')
  })

  it('shows error message when getTask throws', async () => {
    getTask.mockRejectedValue({ message: '网络错误' })
    const router = makeRouter('task-001')
    await router.isReady()
    const wrapper = mount(DownloadView, {
      global: { plugins: [router] },
    })
    await flushPromises()
    // Error message from thrown error object
    expect(wrapper.text()).toContain('网络错误')
    // No download link
    expect(wrapper.find('a[download]').exists()).toBe(false)
  })
})
