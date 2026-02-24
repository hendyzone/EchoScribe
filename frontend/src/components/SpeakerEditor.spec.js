import { mount } from '@vue/test-utils'
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import SpeakerEditor from './SpeakerEditor.vue'
import { useSubtitleStore } from '../stores/subtitle.js'

// Mock the API module — avoid real HTTP calls
vi.mock('../api/tasks.js', () => ({
  updateSpeakers: vi.fn().mockResolvedValue({ speakers: [] }),
  getSubtitles: vi.fn(),
}))

import { updateSpeakers } from '../api/tasks.js'

describe('SpeakerEditor', () => {
  let pinia

  beforeEach(() => {
    pinia = createPinia()
    setActivePinia(pinia)
    vi.clearAllMocks()
  })

  function mountWithSpeakers(speakers) {
    const store = useSubtitleStore()
    store.speakers = speakers
    return mount(SpeakerEditor, {
      props: { taskId: 'task-001' },
      global: { plugins: [pinia] },
    })
  }

  it('displays speaker list from store', () => {
    const wrapper = mountWithSpeakers([
      { id: 'S1', name: '说话人1' },
      { id: 'S2', name: '说话人2' },
    ])
    expect(wrapper.text()).toContain('说话人1')
    expect(wrapper.text()).toContain('说话人2')
  })

  it('shows empty message when no speakers', () => {
    const wrapper = mountWithSpeakers([])
    expect(wrapper.text()).toContain('暂无说话人')
  })

  it('enters edit mode when speaker name span is clicked (startEdit)', async () => {
    const wrapper = mountWithSpeakers([{ id: 'S1', name: 'Alice' }])
    // Display mode: span visible, input hidden
    expect(wrapper.find('input').exists()).toBe(false)
    // Click the name span to enter edit mode
    await wrapper.find('span.flex-1').trigger('click')
    // Edit mode: input becomes visible
    expect(wrapper.find('input').exists()).toBe(true)
    expect(wrapper.find('input').element.value).toBe('Alice')
  })

  it('enters edit mode when 编辑 button is clicked', async () => {
    const wrapper = mountWithSpeakers([{ id: 'S1', name: 'Bob' }])
    // Click the 编辑 button
    const editButton = wrapper.findAll('button').find((b) => b.text() === '编辑')
    expect(editButton).toBeTruthy()
    await editButton.trigger('click')
    expect(wrapper.find('input').exists()).toBe(true)
    expect(wrapper.find('input').element.value).toBe('Bob')
  })

  it('calls updateSpeakers and updateSpeakersLocally on confirmEdit with valid name', async () => {
    const store = useSubtitleStore()
    store.speakers = [
      { id: 'S1', name: 'Alice' },
      { id: 'S2', name: 'Bob' },
    ]
    const wrapper = mount(SpeakerEditor, {
      props: { taskId: 'task-001' },
      global: { plugins: [pinia] },
    })

    // Enter edit mode for S1
    await wrapper.find('span.flex-1').trigger('click')
    // Change name
    const input = wrapper.find('input')
    await input.setValue('张工')
    // Click 保存 button
    const saveButton = wrapper.findAll('button').find((b) => b.text() === '保存')
    await saveButton.trigger('click')

    // Wait for async operation
    await vi.waitFor(() => {
      expect(updateSpeakers).toHaveBeenCalledWith('task-001', [
        { id: 'S1', name: '张工' },
        { id: 'S2', name: 'Bob' },
      ])
    })
    // Store speakers updated locally
    expect(store.speakers[0].name).toBe('张工')
    // Edit mode exited
    expect(wrapper.find('input').exists()).toBe(false)
  })

  it('does not call updateSpeakers when name is empty string (cancelEdit)', async () => {
    const wrapper = mountWithSpeakers([{ id: 'S1', name: 'Alice' }])
    // Enter edit mode
    await wrapper.find('span.flex-1').trigger('click')
    // Clear the input (empty string)
    const input = wrapper.find('input')
    await input.setValue('')
    // Click 保存
    const saveButton = wrapper.findAll('button').find((b) => b.text() === '保存')
    await saveButton.trigger('click')

    // API NOT called
    expect(updateSpeakers).not.toHaveBeenCalled()
    // Edit mode exited (cancelEdit was called)
    expect(wrapper.find('input').exists()).toBe(false)
  })

  it('does not call updateSpeakers when name is whitespace only (cancelEdit)', async () => {
    const wrapper = mountWithSpeakers([{ id: 'S1', name: 'Alice' }])
    await wrapper.find('span.flex-1').trigger('click')
    const input = wrapper.find('input')
    await input.setValue('   ')
    const saveButton = wrapper.findAll('button').find((b) => b.text() === '保存')
    await saveButton.trigger('click')
    expect(updateSpeakers).not.toHaveBeenCalled()
    expect(wrapper.find('input').exists()).toBe(false)
  })

  it('exits edit mode on cancelEdit (取消 button click)', async () => {
    const wrapper = mountWithSpeakers([{ id: 'S1', name: 'Alice' }])
    // Enter edit mode
    await wrapper.find('span.flex-1').trigger('click')
    expect(wrapper.find('input').exists()).toBe(true)
    // Click 取消
    const cancelButton = wrapper.findAll('button').find((b) => b.text() === '取消')
    expect(cancelButton).toBeTruthy()
    await cancelButton.trigger('click')
    // Input gone — display mode restored
    expect(wrapper.find('input').exists()).toBe(false)
    expect(wrapper.text()).toContain('Alice')
    // API never called
    expect(updateSpeakers).not.toHaveBeenCalled()
  })

  it('exits edit mode on Escape key press', async () => {
    const wrapper = mountWithSpeakers([{ id: 'S1', name: 'Alice' }])
    await wrapper.find('span.flex-1').trigger('click')
    expect(wrapper.find('input').exists()).toBe(true)
    await wrapper.find('input').trigger('keyup.esc')
    expect(wrapper.find('input').exists()).toBe(false)
    expect(updateSpeakers).not.toHaveBeenCalled()
  })

  it('confirms edit on Enter key press', async () => {
    const store = useSubtitleStore()
    store.speakers = [{ id: 'S1', name: 'Alice' }]
    const wrapper = mount(SpeakerEditor, {
      props: { taskId: 'task-001' },
      global: { plugins: [pinia] },
    })
    await wrapper.find('span.flex-1').trigger('click')
    const input = wrapper.find('input')
    await input.setValue('新名称')
    await input.trigger('keyup.enter')

    await vi.waitFor(() => {
      expect(updateSpeakers).toHaveBeenCalledWith('task-001', [{ id: 'S1', name: '新名称' }])
    })
    expect(store.speakers[0].name).toBe('新名称')
  })
})
