import { describe, it, expect, beforeEach } from 'vitest'
import axios from 'axios'

// We test the interceptor logic directly by simulating what it does,
// since apiClient is created at module load time with import.meta.env.
// We create a fresh axios instance with the same interceptor logic for testing.

function createTestClient() {
  const client = axios.create({
    baseURL: 'http://localhost:8080',
  })

  client.interceptors.response.use(
    (res) => res.data.data,
    (err) => {
      const errorData = err.response?.data?.error ?? {}
      const { code, message, retryable } = errorData
      return Promise.reject({ code, message, retryable })
    },
  )

  return client
}

describe('API client interceptors', () => {
  let client
  let mockAdapter

  beforeEach(async () => {
    const MockAdapter = (await import('axios-mock-adapter')).default
    client = createTestClient()
    mockAdapter = new MockAdapter(client)
  })

  it('成功响应：拦截器解包 data.data 层', async () => {
    mockAdapter.onGet('/api/tasks/123').reply(200, { data: { taskId: '123', status: 'processing' } })

    const result = await client.get('/api/tasks/123')

    expect(result).toEqual({ taskId: '123', status: 'processing' })
  })

  it('错误响应：拦截器转换为业务错误对象 {code, message, retryable}', async () => {
    mockAdapter.onGet('/api/tasks/bad').reply(400, {
      error: { code: 'TEST_ERROR', message: '测试错误', retryable: false },
    })

    await expect(client.get('/api/tasks/bad')).rejects.toEqual({
      code: 'TEST_ERROR',
      message: '测试错误',
      retryable: false,
    })
  })

  it('错误响应含 retryable: true 时正确传递', async () => {
    mockAdapter.onGet('/api/tasks/fail').reply(500, {
      error: { code: 'TRANSCRIPTION_FAILED', message: 'Gemini API 暂时不可用', retryable: true },
    })

    await expect(client.get('/api/tasks/fail')).rejects.toEqual({
      code: 'TRANSCRIPTION_FAILED',
      message: 'Gemini API 暂时不可用',
      retryable: true,
    })
  })

  it('网络错误（无 response）：reject 含 undefined 字段但不抛出非预期错误', async () => {
    mockAdapter.onGet('/api/tasks/network-error').networkError()

    await expect(client.get('/api/tasks/network-error')).rejects.toMatchObject({
      code: undefined,
      message: undefined,
      retryable: undefined,
    })
  })
})
