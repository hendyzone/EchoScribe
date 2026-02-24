import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'
import { useTaskStore } from './task.js'

// Mock api/tasks module
vi.mock('../api/tasks.js', () => ({
  uploadAudio: vi.fn(),
  getTask: vi.fn(),
  retryTask: vi.fn(),
}))

import { uploadAudio, getTask, retryTask } from '../api/tasks.js'

beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
})

afterEach(() => {
  const store = useTaskStore()
  store.stopPolling()
})

describe('useTaskStore.upload', () => {
  it('sets taskId and status after successful upload', async () => {
    uploadAudio.mockResolvedValue({ taskId: 'task-1', status: 'processing' })
    getTask.mockResolvedValue({ taskId: 'task-1', status: 'processing', createdAt: '' })

    const store = useTaskStore()
    await store.upload(new File([''], 'test.mp3'))
    store.stopPolling()

    expect(store.taskId).toBe('task-1')
    expect(store.status).toBe('processing')
    expect(store.isUploading).toBe(false)
  })

  it('sets error state when upload fails', async () => {
    uploadAudio.mockRejectedValue({ code: 'INVALID_FORMAT', message: '仅支持 MP3', retryable: false })

    const store = useTaskStore()
    await store.upload(new File([''], 'test.txt'))

    expect(store.errorCode).toBe('INVALID_FORMAT')
    expect(store.taskId).toBeNull()
  })

  it('blocks second upload if task is in-progress', async () => {
    uploadAudio.mockResolvedValue({ taskId: 'task-1', status: 'processing' })
    getTask.mockResolvedValue({ taskId: 'task-1', status: 'processing', createdAt: '' })

    const store = useTaskStore()
    await store.upload(new File([''], 'test.mp3'))
    store.stopPolling()

    // Attempt second upload while task is active
    uploadAudio.mockClear()
    await store.upload(new File([''], 'test2.mp3'))
    expect(uploadAudio).not.toHaveBeenCalled()
  })
})

describe('useTaskStore polling', () => {
  it('polling timer is managed only inside the store', () => {
    const store = useTaskStore()
    getTask.mockResolvedValue({ taskId: 'x', status: 'processing', createdAt: '' })
    store.startPolling('x')
    expect(store.taskId).toBe('x')
    store.stopPolling()
  })

  it('captures errorCode and errorMessage when polling receives failed status', async () => {
    vi.useFakeTimers()
    getTask.mockResolvedValue({
      taskId: 'task-fail',
      status: 'failed',
      createdAt: '2026-02-24T10:00:00Z',
      errorCode: 'TRANSCRIPTION_FAILED',
      errorMessage: 'Gemini API 暂时不可用',
    })

    const store = useTaskStore()
    store.startPolling('task-fail')
    vi.advanceTimersByTime(4000)
    await Promise.resolve()
    await Promise.resolve()

    expect(store.errorCode).toBe('TRANSCRIPTION_FAILED')
    expect(store.errorMessage).toBe('Gemini API 暂时不可用')
    expect(store.status).toBe('failed')
    store.stopPolling()
    vi.useRealTimers()
  })
})

describe('useTaskStore.reset', () => {
  it('clears all state', async () => {
    uploadAudio.mockResolvedValue({ taskId: 'task-1', status: 'processing' })
    getTask.mockResolvedValue({ status: 'processing', createdAt: '' })
    const store = useTaskStore()
    await store.upload(new File([''], 'a.mp3'))
    store.reset()
    expect(store.taskId).toBeNull()
    expect(store.status).toBeNull()
  })
})

describe('useTaskStore.retry', () => {
  it('calls retryTask with current taskId, clears error state, sets processing, restarts polling', async () => {
    retryTask.mockResolvedValue({ status: 'processing' })
    getTask.mockResolvedValue({ taskId: 'task-1', status: 'processing', createdAt: '' })

    const store = useTaskStore()
    // Simulate a failed task state
    store.$patch({
      taskId: 'task-1',
      status: 'failed',
      errorCode: 'TRANSCRIPTION_FAILED',
      errorMessage: 'Gemini API 暂时不可用',
    })

    await store.retry()
    store.stopPolling()

    expect(retryTask).toHaveBeenCalledWith('task-1')
    expect(store.errorCode).toBeNull()
    expect(store.errorMessage).toBeNull()
    expect(store.status).toBe('processing')
  })

  it('does nothing if taskId is null', async () => {
    const store = useTaskStore()
    await store.retry()
    expect(retryTask).not.toHaveBeenCalled()
  })
})
