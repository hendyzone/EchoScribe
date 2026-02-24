import { describe, it, expect } from 'vitest'
import { srtTimeToSeconds, secondsToDisplay } from './time.js'

describe('srtTimeToSeconds', () => {
  it('converts simple seconds', () => {
    expect(srtTimeToSeconds('00:00:01,000')).toBe(1)
  })
  it('converts minutes and seconds with milliseconds', () => {
    expect(srtTimeToSeconds('00:01:30,500')).toBe(90.5)
  })
  it('converts hours', () => {
    expect(srtTimeToSeconds('01:00:00,000')).toBe(3600)
  })
  it('converts zero', () => {
    expect(srtTimeToSeconds('00:00:00,000')).toBe(0)
  })
})

describe('secondsToDisplay', () => {
  it('formats under one minute', () => {
    expect(secondsToDisplay(45)).toBe('00:45')
  })
  it('formats minutes', () => {
    expect(secondsToDisplay(90)).toBe('01:30')
  })
  it('formats with hours', () => {
    expect(secondsToDisplay(3661)).toBe('01:01:01')
  })
  it('formats zero', () => {
    expect(secondsToDisplay(0)).toBe('00:00')
  })
})
