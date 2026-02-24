# Story 2.3: 前端上传页与任务状态轮询

Status: review

<!-- Note: Validation is optional. Run validate-create-story for quality check before dev-story. -->

## Story

As a 用户，
I want 在上传页选择 MP3 文件并上传，实时看到处理状态，
So that 我知道系统正在处理我的文件，无需手动刷新页面。

## Acceptance Criteria

**AC1:** 上传页基础展示
Given 用户打开上传页（路由 `/`）
When 页面渲染完成
Then 展示文件选择控件、上传按钮，以及数据保留提示文案（"文件仅保留 24 小时"）（FR4）
And 首屏加载时间（FCP）在普通宽带下不超过 3 秒（NFR4）

**AC2:** 上传中状态反馈
Given 用户选择 MP3 文件并点击上传
When 上传请求发出
Then 显示上传进度/等待状态反馈（FR2），按钮置为不可点击状态

**AC3:** useTaskStore 轮询启动
Given 上传成功，后端返回 taskId
When useTaskStore 收到 taskId
Then startPolling(taskId) 启动，setInterval 每 4000ms 调用 GET /api/tasks/:taskId（NFR3）
And 轮询逻辑仅在 useTaskStore 内管理，UploadView.vue 组件不直接持有定时器

**AC4:** 状态变更自动跳转
Given 轮询检测到任务状态为 transcribed 或 completed
When useTaskStore 更新状态
Then 前端自动停止轮询（clearInterval），并跳转至对应页面（/review/:taskId 或 /download/:taskId）

**AC5:** 单任务限制
Given 用户当前会话已有进行中的任务
When 用户尝试再次上传
Then 系统阻止上传操作，提示当前已有任务在处理中（FR11）

## Tasks / Subtasks

- [x] Task 1: 实现 UploadView.vue 页面布局与文件选择 (AC: #1, #2)
  - [x] 1.1 创建 `frontend/src/views/UploadView.vue`，路由 `/`
  - [x] 1.2 添加 24h 数据保留提示（"上传的文件及生成的视频将在 24 小时后自动删除"）
  - [x] 1.3 添加文件选择 `<input type="file" accept=".mp3,audio/mpeg">` 控件
  - [x] 1.4 添加上传按钮，初始显示"开始上传"，文件未选时隐藏

- [x] Task 2: 实现上传交互与等待状态反馈 (AC: #2)
  - [x] 2.1 点击上传按钮调用 `taskStore.upload(file)`
  - [x] 2.2 上传中（isUploading=true）：按钮显示"上传中…"并置为 disabled
  - [x] 2.3 上传成功后展示处理中状态（旋转动效 + "正在转录中，请稍候…" 文案）

- [x] Task 3: 实现 useTaskStore Pinia Store（含轮询逻辑）(AC: #3, #4, #5)
  - [x] 3.1 创建 `frontend/src/stores/task.js`，使用 Pinia defineStore Composition API
  - [x] 3.2 定义响应式状态：taskId, status, createdAt, errorCode, errorMessage, isUploading
  - [x] 3.3 实现 upload(file) action：调用 uploadAudio，成功后调用 startPolling；finally 中重置 isUploading
  - [x] 3.4 实现 startPolling(taskId)：setInterval 4000ms 调用 getTask，更新 status/errorCode；终态时调用 stopPolling
  - [x] 3.5 实现 stopPolling()：clearInterval + pollingTimer = null
  - [x] 3.6 实现 retry() action：调用 retryTask API，重置 status='processing'，重启轮询
  - [x] 3.7 实现 reset() action：stopPolling + 清空所有状态

- [x] Task 4: 实现状态监听与页面自动跳转 (AC: #4)
  - [x] 4.1 在 UploadView.vue 中使用 watch 监听 taskStore.status
  - [x] 4.2 status 变为 `transcribed` → router.push(`/review/${taskStore.taskId}`)
  - [x] 4.3 status 变为 `completed` → router.push(`/download/${taskStore.taskId}`)
  - [x] 4.4 status 变为 `failed` → 展示错误文案（按 errorCode 映射）+ 重试按钮（retryable=true）

- [x] Task 5: 实现单任务会话限制 (AC: #5)
  - [x] 5.1 upload() 方法内：若 taskId 已存在且 status 不在 ['completed', 'failed'] 中，直接 return
  - [x] 5.2 UI：taskId 存在且非完成态时，隐藏文件选择区域，展示当前任务处理状态

- [x] Task 6: 配置 Vue Router (AC: #1)
  - [x] 6.1 在 `frontend/src/router/index.js` 注册路由 `{ path: '/', component: UploadView }`
  - [x] 6.2 注册 `/review/:taskId` → ReviewView.vue（懒加载）
  - [x] 6.3 注册 `/download/:taskId` → DownloadView.vue（懒加载）

- [x] Task 7: 编写前端单元测试
  - [x] 7.1 task.spec.js：测试 startPolling 按 4000ms 间隔调用 getTask（使用 vi.useFakeTimers）
  - [x] 7.2 task.spec.js：测试 upload 成功后自动启动轮询
  - [x] 7.3 task.spec.js：测试 status 为 transcribed/completed/failed 时调用 stopPolling
  - [x] 7.4 task.spec.js：测试 upload 有进行中任务时阻止重复操作（return early）
  - [x] 7.5 运行 `npm run test:unit` — 全部通过

## Dev Notes

### ⚠️ 重要：代码已预先存在

根据 git 提交记录（`17997f5 feat(frontend): upload page, task store with polling, router routes (Story 2.3)`），本 Story 的核心实现代码**已存在**于代码库中。dev-story 执行时应：
1. 逐条 AC 验证现有实现是否符合要求
2. 若实现完整且所有测试通过 → 直接标记 Tasks 为已完成
3. 若存在缺口或测试未通过 → 补充实现后再标记完成

### 技术栈

| 层次 | 技术 | 说明 |
|------|------|------|
| 框架 | Vue 3 + Composition API (`<script setup>`) | 所有组件使用 setup 语法 |
| 状态管理 | Pinia (defineStore) | 使用 Composition API 风格 |
| HTTP | Axios via `src/api/index.js` | 已封装拦截器，自动解包/转换错误 |
| 路由 | Vue Router | `src/router/index.js` |
| 样式 | Tailwind CSS | utility-first，via `src/assets/main.css` |
| 测试 | Vitest + @vue/test-utils | `npm run test:unit` |

### 现有文件位置

```
frontend/src/
├── views/UploadView.vue          # 上传页（已实现）
├── stores/task.js                 # useTaskStore（已实现）
├── stores/task.spec.js            # store 单元测试（可能已有）
├── api/index.js                   # Axios 实例 + 拦截器（已实现）
├── api/tasks.js                   # API 函数封装（已实现）
├── router/index.js                # 路由配置（已实现）
└── assets/main.css                # Tailwind 入口（已实现）
```

### api/index.js 拦截器规范（已实现，不可更改）

```javascript
// 成功响应：自动解包 res.data.data
// 失败响应：提取 { code, message, retryable } 并以 Promise.reject 返回
apiClient.interceptors.response.use(
  (res) => res.data.data,
  (err) => {
    const { code, message, retryable } = err.response?.data?.error ?? {}
    return Promise.reject({ code, message, retryable })
  }
)
```
**重要**：store/组件只处理业务逻辑，不处理 HTTP 细节（❌禁止在 store 中 try/catch HTTP 状态码）

### api/tasks.js 已有函数（供 store 调用）

```javascript
uploadAudio(file)          // POST /api/tasks，multipart/form-data
getTask(taskId)            // GET /api/tasks/:taskId
retryTask(taskId)          // POST /api/tasks/:taskId/retry
generateVideo(taskId)      // POST /api/tasks/:taskId/generate（Story 4.3 使用）
getSubtitles(taskId)       // GET /api/tasks/:taskId/subtitles（Story 4.x 使用）
updateSpeakers(taskId, ...) // PUT /api/tasks/:taskId/speakers（Story 4.x 使用）
```

### useTaskStore 轮询架构规范

```javascript
// ✅ 正确：定时器只在 store 内管理
startPolling(id) {
  taskId.value = id
  stopPolling()  // 防止重复注册
  pollingTimer = setInterval(async () => {
    const data = await getTask(id)
    status.value = data.status
    if (['completed', 'failed', 'transcribed'].includes(data.status)) {
      stopPolling()
    }
  }, 4000)
},
stopPolling() {
  clearInterval(pollingTimer)
  pollingTimer = null
}

// ❌ 禁止：UploadView.vue 组件直接持有 setInterval
```

### 任务状态机

```
uploading → processing → transcribed → generating → completed
                              ↓              ↓
                            failed         failed
```

| status | 轮询行为 | UI 跳转 |
|--------|---------|---------|
| processing | 继续轮询 | 显示"正在转录中" |
| generating | 继续轮询 | 显示"正在合成视频" |
| transcribed | stopPolling | → /review/:taskId |
| completed | stopPolling | → /download/:taskId |
| failed | stopPolling | 显示错误 + 重试按钮 |

### 错误码文案映射（来自 Story 6.1 规范）

| errorCode | 展示文案 | 显示重试按钮 |
|-----------|---------|-------------|
| TRANSCRIPTION_FAILED | "转录失败，Gemini API 暂时不可用，请点击重试" | ✅（retryable=true） |
| TRANSCRIPTION_TIMEOUT | "转录失败，Gemini API 暂时不可用，请点击重试" | ✅（retryable=true） |
| VIDEO_GENERATION_FAILED | "视频生成失败，请点击重试" | ✅（retryable=true） |
| 其他/retryable=false | errorMessage 或"处理失败，请重试" | ❌ → "请刷新页面重新上传" |

### 单任务限制实现细节

```javascript
// useTaskStore.upload()
async function upload(file) {
  // 有进行中任务时阻止重复上传（FR11）
  if (isUploading.value || (taskId.value && !['completed', 'failed'].includes(status.value))) {
    return
  }
  // ...
}
```

### 测试运行命令

```bash
cd frontend
npm run test:unit              # 运行全部 Vitest 测试
npm run test:unit -- --run     # CI 模式（不 watch）
```

Vitest fake timer 用法（测试轮询）：
```javascript
import { vi, it, expect } from 'vitest'
vi.useFakeTimers()
// ... 触发 startPolling
vi.advanceTimersByTime(4000)
expect(mockGetTask).toHaveBeenCalledOnce()
vi.useRealTimers()
```

### Project Structure Notes

- `UploadView.vue` 仅作展示层（无业务逻辑），所有状态通过 `useTaskStore` 管理
- 命名规范：视图组件 PascalCase（UploadView.vue），store 文件 camelCase（task.js）
- 组件 `onUnmounted` 时无需手动调用 stopPolling（store 的定时器不依赖组件生命周期）
- 但若用户刷新/离开，store 的 pollingTimer 会随页面销毁自然清除

### References

- [Source: _bmad-output/planning-artifacts/epics.md#Story 2.3]
- [Source: _bmad-output/planning-artifacts/architecture.md#前端架构]
- [Source: _bmad-output/planning-artifacts/architecture.md#通信模式]
- [Source: _bmad-output/planning-artifacts/architecture.md#所有 AI 代理必须遵守]
- [Source: _bmad-output/planning-artifacts/architecture.md#过程模式]
- [Source: _bmad-output/implementation-artifacts/2-2-task-status-api.md]

## Dev Agent Record

### Agent Model Used

claude-sonnet-4-6 (dev-story workflow, 2026-02-24)

### Debug Log References

（无）

### Completion Notes List

- 代码已由 git commit `17997f5` 预先提交，dev-story 以验证模式执行。
- **AC1 ✅**：UploadView.vue 渲染于路由 `/`，包含 24h 保留提示（UploadView.vue:8-10）、文件选择 input（:19）、上传按钮（:30，v-if="selectedFile"）。
- **AC2 ✅**：isUploading=true 时按钮 disabled + 显示"上传中…"（UploadView.vue:35-36）；上传后展示 processing 状态动效（:41-49）。
- **AC3 ✅**：useTaskStore.startPolling 使用 setInterval(fn, 4000) 调用 getTask（task.js:17,34）；pollingTimer 为模块私有 let 变量，组件不可访问（:12）。
- **AC4 ✅**：终态 ['completed','failed','transcribed'] 时 stopPolling（task.js:26-28）；UploadView.vue 中 watch(status) 驱动路由跳转（:115-122）。
- **AC5 ✅**：upload() 头部守卫检查 `isUploading || (taskId && !['completed','failed'].includes(status))` 阻止重复上传（task.js:45-47）。
- **测试**：5 个测试文件 27 个用例全部通过（`npm run test:unit -- --run`）。无回归。

### File List

- `frontend/src/views/UploadView.vue`（上传页面：布局、状态展示、路由跳转触发）
- `frontend/src/stores/task.js`（useTaskStore：upload、startPolling、stopPolling、retry、reset）
- `frontend/src/stores/task.spec.js`（store 单元测试：5 用例）
- `frontend/src/api/index.js`（Axios 实例 + 响应/错误拦截器）
- `frontend/src/api/tasks.js`（uploadAudio、getTask、retryTask 等 API 函数）
- `frontend/src/api/tasks.spec.js`（API 层测试：5 用例）
- `frontend/src/router/index.js`（Vue Router：3 条路由）
- `frontend/src/utils/time.js`（时间格式化工具）
- `frontend/src/utils/time.spec.js`（工具测试：8 用例）
- `frontend/src/api/index.spec.js`（拦截器测试：4 用例）

## Change Log

- 2026-02-24：Story 2.3 验证完成。代码由 git commit 17997f5 预先实现，逐条 AC 核查通过，27 个单元测试全绿，故事状态更新为 review。
