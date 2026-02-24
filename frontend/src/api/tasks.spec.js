import { describe, it, expect, beforeEach, afterEach } from 'vitest'
import MockAdapter from 'axios-mock-adapter'
import apiClient from './index.js'
import { checkHealth, getTask, uploadAudio, updateSpeakers, generateVideo, retryTask } from './tasks.js'

let mock

beforeEach(() => {
  mock = new MockAdapter(apiClient)
})

afterEach(() => {
  mock.restore()
})

describe('checkHealth', () => {
  it('resolves with {status: ok} when backend returns 200', async () => {
    mock.onGet('/health').reply(200, { status: 'ok' })
    const result = await checkHealth()
    expect(result).toEqual({ status: 'ok' })
  })

  it('rejects with business error object when backend returns error format', async () => {
    mock.onGet('/health').reply(500, {
      error: { code: 'TEST_ERROR', message: '测试错误', retryable: false },
    })
    await expect(checkHealth()).rejects.toMatchObject({
      code: 'TEST_ERROR',
      message: '测试错误',
      retryable: false,
    })
  })
})

describe('getTask', () => {
  it('returns task data on success', async () => {
    mock.onGet('/api/tasks/abc-123').reply(200, {
      data: { taskId: 'abc-123', status: 'processing', createdAt: '2026-02-24T10:00:00Z' },
    })
    const result = await getTask('abc-123')
    expect(result).toMatchObject({ taskId: 'abc-123', status: 'processing' })
  })

  it('rejects with TASK_NOT_FOUND when task does not exist', async () => {
    mock.onGet('/api/tasks/nonexistent').reply(404, {
      error: { code: 'TASK_NOT_FOUND', message: '任务不存在', retryable: false },
    })
    await expect(getTask('nonexistent')).rejects.toMatchObject({
      code: 'TASK_NOT_FOUND',
    })
  })
})

describe('Axios interceptor error transformation (AC2)', () => {
  it('transforms {"error": {...}} format into business error object', async () => {
    mock.onGet('/api/tasks/test').reply(400, {
      error: { code: 'TEST_ERROR', message: '测试错误', retryable: false },
    })
    await expect(getTask('test')).rejects.toMatchObject({
      code: 'TEST_ERROR',
      message: '测试错误',
      retryable: false,
    })
  })
})

describe('updateSpeakers', () => {
  it('sends PUT to /api/tasks/:taskId/speakers with speakers array', async () => {
    mock.onPut('/api/tasks/t1/speakers').reply(200, {
      data: { speakers: [{ id: 'S1', name: '张工' }] },
    })
    const result = await updateSpeakers('t1', [{ id: 'S1', name: '张工' }])
    expect(result.speakers[0].name).toBe('张工')
  })

  it('sends correct request body with speakers array', async () => {
    let capturedBody
    mock.onPut('/api/tasks/t2/speakers').reply((config) => {
      capturedBody = JSON.parse(config.data)
      return [200, { data: { speakers: capturedBody.speakers } }]
    })
    await updateSpeakers('t2', [
      { id: 'S1', name: 'Alice' },
      { id: 'S2', name: 'Bob' },
    ])
    expect(capturedBody).toEqual({
      speakers: [
        { id: 'S1', name: 'Alice' },
        { id: 'S2', name: 'Bob' },
      ],
    })
  })

  it('rejects with error when task not found', async () => {
    mock.onPut('/api/tasks/bad-id/speakers').reply(404, {
      error: { code: 'TASK_NOT_FOUND', message: '任务不存在', retryable: false },
    })
    await expect(updateSpeakers('bad-id', [])).rejects.toMatchObject({
      code: 'TASK_NOT_FOUND',
    })
  })
})

describe('generateVideo', () => {
  it('sends POST to /api/tasks/:taskId/generate', async () => {
    mock.onPost('/api/tasks/t1/generate').reply(200, {
      data: { status: 'generating' },
    })
    const result = await generateVideo('t1')
    expect(result.status).toBe('generating')
  })

  it('rejects with INVALID_STATE when task is not transcribed', async () => {
    mock.onPost('/api/tasks/t2/generate').reply(400, {
      error: { code: 'INVALID_STATE', message: '任务尚未转录完成，无法生成视频', retryable: false },
    })
    await expect(generateVideo('t2')).rejects.toMatchObject({
      code: 'INVALID_STATE',
    })
  })
})

describe('retryTask', () => {
  it('sends POST to /api/tasks/:taskId/retry and returns processing status', async () => {
    mock.onPost('/api/tasks/t1/retry').reply(200, {
      data: { status: 'processing' },
    })
    const result = await retryTask('t1')
    expect(result.status).toBe('processing')
  })

  it('rejects with INVALID_STATE when task is not in failed status', async () => {
    mock.onPost('/api/tasks/t2/retry').reply(400, {
      error: { code: 'INVALID_STATE', message: '任务当前状态不允许重试', retryable: false },
    })
    await expect(retryTask('t2')).rejects.toMatchObject({
      code: 'INVALID_STATE',
      message: '任务当前状态不允许重试',
      retryable: false,
    })
  })

  it('rejects with TASK_NOT_FOUND when task does not exist', async () => {
    mock.onPost('/api/tasks/nonexistent/retry').reply(404, {
      error: { code: 'TASK_NOT_FOUND', message: '任务不存在', retryable: false },
    })
    await expect(retryTask('nonexistent')).rejects.toMatchObject({
      code: 'TASK_NOT_FOUND',
    })
  })
})
