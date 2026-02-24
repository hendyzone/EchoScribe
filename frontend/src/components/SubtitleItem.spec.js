import { mount } from '@vue/test-utils'
import { describe, it, expect } from 'vitest'
import SubtitleItem from './SubtitleItem.vue'

describe('SubtitleItem', () => {
  const subtitle = {
    index: 1,
    speakerId: 'S1',
    text: '大家好，欢迎收听',
    startTime: '00:00:01,000',
    endTime: '00:00:03,500',
  }

  // AC2: click emits seek with correct seconds
  it('emits seek with converted seconds when clicked', async () => {
    const wrapper = mount(SubtitleItem, {
      props: { subtitle, speakerName: 'Alice' },
    })
    await wrapper.trigger('click')
    expect(wrapper.emitted('seek')).toBeTruthy()
    // srtTimeToSeconds('00:00:01,000') === 1
    expect(wrapper.emitted('seek')[0]).toEqual([1])
  })

  it('emits correct seconds for a subtitle at 01:30,500', async () => {
    const sub2 = { ...subtitle, startTime: '00:01:30,500' }
    const wrapper = mount(SubtitleItem, {
      props: { subtitle: sub2, speakerName: 'Bob' },
    })
    await wrapper.trigger('click')
    expect(wrapper.emitted('seek')[0]).toEqual([90.5])
  })

  // AC1: displays speakerName, text, and timestamps
  it('displays speakerName passed via prop', () => {
    const wrapper = mount(SubtitleItem, {
      props: { subtitle, speakerName: 'Bob' },
    })
    expect(wrapper.text()).toContain('Bob')
  })

  it('falls back to speakerId when speakerName is empty', () => {
    const wrapper = mount(SubtitleItem, {
      props: { subtitle, speakerName: '' },
    })
    expect(wrapper.text()).toContain('S1')
  })

  it('displays subtitle text', () => {
    const wrapper = mount(SubtitleItem, {
      props: { subtitle, speakerName: 'Alice' },
    })
    expect(wrapper.text()).toContain('大家好，欢迎收听')
  })

  it('displays start and end timestamps', () => {
    const wrapper = mount(SubtitleItem, {
      props: { subtitle, speakerName: 'Alice' },
    })
    expect(wrapper.text()).toContain('00:00:01,000')
    expect(wrapper.text()).toContain('00:00:03,500')
  })
})
