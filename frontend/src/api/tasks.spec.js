import { describe, it, expect, beforeEach, afterEach } from 'vitest'
import MockAdapter from 'axios-mock-adapter'
import apiClient from './index.js'
import { checkHealth, getTask, uploadAudio } from './tasks.js'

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
