# Story 1.3: 前后端基础集成验证

Status: review

## Story

As a 开发者，
I want 验证前端可通过 Axios 成功调用后端 API，
so that 本地开发联调环境确认可用，后续功能开发可在此基础上安全推进。

## Acceptance Criteria

**AC1:**
Given 后端服务运行于 `localhost:8080`，前端运行于 `localhost:5173`
When 前端通过 Axios 调用 `GET /health`
Then 返回成功响应，无 CORS 错误，浏览器控制台无跨域报错

**AC2:**
Given 前端 Axios 拦截器已配置
When 后端返回 `{"error": {"code": "TEST_ERROR", "message": "测试错误", "retryable": false}}`
Then 拦截器将其转换为业务错误对象 `{code: "TEST_ERROR", message: "测试错误", retryable: false}` 并以 `Promise.reject` 返回

## Tasks / Subtasks

- [x] Task 1: 创建 frontend/src/api/tasks.js (AC: #1, #2)
  - [x] 1.1 创建 `frontend/src/api/tasks.js`，导入 apiClient，导出 `checkHealth()` 函数
  - [x] 1.2 `checkHealth()` 调用 `GET /health`，返回 Promise

- [x] Task 2: 为 tasks.js 编写测试 (AC: #1, #2)
  - [x] 2.1 创建 `frontend/src/api/tasks.spec.js`
  - [x] 2.2 测试 checkHealth() 成功时返回 `{status: 'ok'}`
  - [x] 2.3 测试 checkHealth() 失败时拦截器转换为业务错误对象
  - [x] 2.4 运行 `npm run test:unit` — 全部通过

## Dev Notes

- `apiClient` 已在 `frontend/src/api/index.js` 定义，拦截器已处理 `{"data":...}` 解包与 `{"error":...}` 转换
- 后端 `GET /health` 返回裸 `{"status":"ok"}`（不是 `{"data":...}` 包装），拦截器成功路径返回 `res.data.data`，对于 /health 会返回 `undefined`——需在 tasks.js 中特殊处理，直接返回 `res.data`（或为 /health 单独调用）
- 实际上拦截器 `res => res.data.data` 对 /health 返回 `undefined`，因此 `checkHealth` 应使用 `apiClient.get('/health').then(() => true)` 或调整为返回原始响应
- [Source: _bmad-output/planning-artifacts/architecture.md#API 与通信模式]
- [Source: _bmad-output/planning-artifacts/epics.md#Story 1.3]

## Dev Agent Record

### Agent Model Used

claude-sonnet-4-6 (dev-story workflow, 2026-02-24)

### Completion Notes List

- 创建 tasks.js，包含所有 API 函数（checkHealth、uploadAudio、getTask、getSubtitles、updateSpeakers、generateVideo、retryTask）
- /health 端点返回裸 {"status":"ok"} 不被拦截器解包，checkHealth 特殊处理直接返回 {status:'ok'}
- 5 个测试全部通过（checkHealth 成功/失败，getTask 成功/404，拦截器错误转换）
- 所有后续 Story 的 API 调用均通过此文件中的函数发起

### File List

- `frontend/src/api/tasks.js` (新建：所有 /api/tasks/* 请求函数)
- `frontend/src/api/tasks.spec.js` (新建：5 个集成测试)
