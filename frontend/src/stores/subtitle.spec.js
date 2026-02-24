import { setActivePinia, createPinia } from 'pinia'
import { describe, it, expect, beforeEach, vi } from 'vitest'
import { useSubtitleStore } from './subtitle.js'

vi.mock('../api/tasks.js', () => ({
  getSubtitles: vi.fn(),
}))

import { getSubtitles } from '../api/tasks.js'

describe('useSubtitleStore', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.clearAllMocks()
  })

  it('loads subtitles successfully', async () => {
    getSubtitles.mockResolvedValue({
      speakers: [{ id: 'S1', name: '说话人1' }],
      subtitles: [
        { index: 1, speakerId: 'S1', text: 'Hello', startTime: '00:00:01,000', endTime: '00:00:02,000' },
      ],
    })
    const store = useSubtitleStore()
    await store.loadSubtitles('task-1')
    expect(store.speakers).toHaveLength(1)
    expect(store.subtitles).toHaveLength(1)
    expect(store.isLoading).toBe(false)
    expect(store.error).toBeNull()
  })

  it('sets error on load failure', async () => {
    getSubtitles.mockRejectedValue({ code: 'TASK_NOT_FOUND', message: '任务不存在' })
    const store = useSubtitleStore()
    await store.loadSubtitles('bad-id')
    expect(store.error).toBeTruthy()
    expect(store.isLoading).toBe(false)
  })

  it('builds speakersMap computed getter', async () => {
    getSubtitles.mockResolvedValue({
      speakers: [
        { id: 'S1', name: 'Alice' },
        { id: 'S2', name: 'Bob' },
      ],
      subtitles: [],
    })
    const store = useSubtitleStore()
    await store.loadSubtitles('task-1')
    expect(store.speakersMap).toEqual({ S1: 'Alice', S2: 'Bob' })
  })

  it('updateSpeakersLocally updates without API call', () => {
    const store = useSubtitleStore()
    store.updateSpeakersLocally([{ id: 'S1', name: 'New Name' }])
    expect(store.speakers[0].name).toBe('New Name')
    expect(getSubtitles).not.toHaveBeenCalled()
  })

  it('reset clears all state', async () => {
    getSubtitles.mockResolvedValue({ speakers: [{ id: 'S1', name: 'A' }], subtitles: [] })
    const store = useSubtitleStore()
    await store.loadSubtitles('task-1')
    store.reset()
    expect(store.speakers).toHaveLength(0)
    expect(store.subtitles).toHaveLength(0)
    expect(store.taskId).toBeNull()
  })
})
