# Story 5.2: 下载页 UI 与后端代理下载

Status: review

<!-- Note: Validation is optional. Run validate-create-story for quality check before dev-story. -->

## Story

As a 用户，
I want 在下载页看到 MP4 下载链接及有效期提示，并可直接下载文件，
so that 我可以获取生成的视频文件，了解文件何时失效。

## Acceptance Criteria

**AC1:** 下载页渲染与 24h 提示
Given 前端轮询检测到 task status 为 `completed`（ReviewView.vue 的 watch 触发，Story 4.3 已实现）
When 用户进入 `/download/:taskId`
Then 页面展示 MP4 下载链接，并显示"文件将在 24 小时后删除"有效期提示（FR22）
And `onMounted` 调用 `getTask(taskId)` 验证任务状态为 `completed`，渲染成功状态 UI

**AC2:** 后端代理下载 MP4
Given 用户点击下载链接
When 浏览器发起 `GET /api/tasks/:taskId/download`
Then 后端验证 task.json 中 status=completed 且 outputFile 非空，以文件附件方式返回 MP4（`Content-Disposition: attachment; filename="echoscribe-video.mp4"`），不暴露服务器文件系统路径（NFR7，FR21）

**AC3:** 视频文件不存在时的错误处理
Given taskId 对应任务不存在，或任务 status 不为 `completed`，或 outputFile 为空
When `GET /api/tasks/:taskId/download`
Then 返回 `404 Not Found`，响应体含对应错误码（`TASK_NOT_FOUND` 或 `NOT_COMPLETED`）

**AC4:** 任务状态异常时的下载页错误展示
Given 用户直接访问 `/download/:taskId`，但任务状态不是 `completed`（如仍在生成中，或已失败）
When `onMounted` 调用 `getTask(taskId)` 返回非 completed 状态
Then 页面展示错误提示文案（含当前状态），提供"返回上传页"链接

## Tasks / Subtasks

- [x] Task 1: 验证 `DownloadView.vue` 实现 (AC: #1, #4)
  - [x] 1.1 确认 `onMounted` 调用 `getTask(taskId)`，`isCompleted = data.status === 'completed'`
  - [x] 1.2 确认成功状态渲染：标题文案 + 24h 警告框 + 下载按钮（`<a :href="downloadUrl" download="echoscribe-video.mp4">`）
  - [x] 1.3 确认 `downloadUrl` 构造：`${VITE_API_BASE_URL}/api/tasks/${taskId}/download`
  - [x] 1.4 确认错误状态渲染：显示 `error.message`，包含"返回上传页"链接
  - [x] 1.5 确认加载状态渲染：`v-if="isLoading"` 占位文案

- [x] Task 2: 验证 `DownloadVideo` handler 实现 (AC: #2, #3)
  - [x] 2.1 确认 `GET /api/tasks/:taskId/download` 已在 `router.go` 注册
  - [x] 2.2 确认 handler 在 taskId 不存在时返回 404 TASK_NOT_FOUND
  - [x] 2.3 确认 handler 在 status≠completed 或 outputFile 为空时返回 404 NOT_COMPLETED
  - [x] 2.4 确认 handler 调用 `c.FileAttachment(task.OutputFile, "echoscribe-video.mp4")` 传输文件

- [x] Task 3: 补充缺失测试 (AC: #1, #2, #3, #4)
  - [x] 3.1 新增 `DownloadView.spec.js`（**关键缺口**）：
    - 加载状态：mount 后显示 loading 文案
    - 成功状态：getTask 返回 completed → 下载链接可见，24h 提示可见
    - 错误状态：getTask 返回非 completed → 错误文案含状态值，显示返回链接
    - API 错误：getTask 抛出异常 → 错误提示可见
  - [x] 3.2 在 `task_handler_test.go` 中新增后端下载测试：
    - `TestDownloadVideo_TaskNotFound`：taskId 不存在 → 404 TASK_NOT_FOUND
    - `TestDownloadVideo_NotCompleted`：task status=processing → 404 NOT_COMPLETED
    - `TestDownloadVideo_Success`：status=completed + 存在真实临时文件 → 200 + Content-Disposition header
  - [x] 3.3 运行 `npm run test:unit -- --run` 全部通过
  - [x] 3.4 运行 `cd backend && go test ./...` 全部通过

## Dev Notes

### ⚠️ 重要：代码已预先存在

根据 git 提交 `afab408 feat(video): ffmpeg synthesis service and MP4 download (Stories 5.1, 5.2)`，本 Story 的全部核心实现代码**已存在**。dev-story 执行时应：
1. 逐条 AC 验证现有实现是否符合要求
2. **关键缺口**：`DownloadView.vue` 无任何组件级测试，**必须新增 `DownloadView.spec.js`**
3. `task_handler_test.go` 缺少 `DownloadVideo` 的覆盖，**必须补充**
4. 若实现完整且所有测试通过 → 直接标记 Tasks 为已完成

### 已实现的文件清单（commit afab408）

```
frontend/src/
└── views/DownloadView.vue       # 下载页（新增）

backend/internal/api/
├── task_handler.go              # DownloadVideo handler（新增，line 183-197）
└── router.go                    # GET /:taskId/download 路由（新增）
```

注：`ReviewView.vue` 中 `watch(taskStore.status)` 在 completed 时跳转 `/download/:taskId`，已在 Story 4.3（commit `418dbbc`）实现。

### 现有测试覆盖状态

| 文件 | 状态 | 说明 |
|------|------|------|
| `DownloadView.spec.js` | **缺失** | 无任何前端组件测试 |
| `task_handler_test.go` TestDownload* | **缺失** | 无 DownloadVideo handler 测试 |

### DownloadView.vue 架构详解

```javascript
// 路由：/download/:taskId
// 挂载时：调用 getTask(taskId) 验证任务状态
onMounted(async () => {
  try {
    const data = await getTask(taskId)
    isCompleted.value = data.status === 'completed'
    if (!isCompleted.value) {
      error.value = { message: `任务状态：${data.status}，视频尚未生成完成` }
    }
  } catch (err) {
    error.value = err
  } finally {
    isLoading.value = false
  }
})

// 下载链接（直接 href，不需要 JS 函数，浏览器原生下载）
const downloadUrl = `${import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080'}/api/tasks/${taskId}/download`

// 模板结构：
// v-if="isLoading"   → 加载文案
// v-else-if="error"  → 错误提示 + 返回上传页链接
// v-else             → 成功 UI：24h 警告框 + <a :href="downloadUrl" download="echoscribe-video.mp4">

// 24h 警告框关键文案：
// "文件将在 24 小时后自动删除，请及时下载"
```

### DownloadVideo Handler 架构详解

```go
// GET /api/tasks/:taskId/download
func (h *TaskHandler) DownloadVideo(c *gin.Context) {
    taskID := c.Param("taskId")
    task, err := h.taskSvc.GetTask(taskID)
    if err != nil {
        respondError(c, 404, "TASK_NOT_FOUND", "任务不存在", false)
        return
    }
    if task.Status != model.StatusCompleted || task.OutputFile == "" {
        respondError(c, 404, "NOT_COMPLETED", "视频尚未生成完成", false)
        return
    }
    c.FileAttachment(task.OutputFile, "echoscribe-video.mp4")
    // Gin 的 FileAttachment 自动设置 Content-Type + Content-Disposition
    // 若文件不存在，Gin 内部返回 404（无需手动检查文件存在性）
}
```

### DownloadView.spec.js 实现思路（Task 3.1）

```javascript
// frontend/src/views/DownloadView.spec.js
import { mount, flushPromises } from '@vue/test-utils'
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { createRouter, createWebHistory } from 'vue-router'
import DownloadView from './DownloadView.vue'

// Mock API
vi.mock('../api/tasks.js', () => ({
  getTask: vi.fn(),
}))
import { getTask } from '../api/tasks.js'

// Mock router with :taskId param
function makeRouter(taskId = 'task-001') {
  return createRouter({
    history: createWebHistory(),
    routes: [{ path: '/download/:taskId', component: DownloadView }],
  })
}

describe('DownloadView', () => {
  beforeEach(() => vi.clearAllMocks())

  it('shows loading state before getTask resolves', async () => {
    getTask.mockReturnValue(new Promise(() => {})) // never resolves
    const wrapper = mount(DownloadView, { global: { plugins: [makeRouter()] } })
    // onMounted 是 async，但在 flushPromises 之前状态应为 isLoading=true
    expect(wrapper.text()).toContain('检查视频状态中')
  })

  it('shows download link and 24h notice when task is completed', async () => {
    getTask.mockResolvedValue({ status: 'completed' })
    const wrapper = mount(DownloadView, { global: { plugins: [makeRouter()] } })
    await flushPromises()
    expect(wrapper.find('a[download]').exists()).toBe(true)
    expect(wrapper.text()).toContain('24 小时')
  })

  it('shows error when task is not completed', async () => {
    getTask.mockResolvedValue({ status: 'generating' })
    const wrapper = mount(DownloadView, { global: { plugins: [makeRouter()] } })
    await flushPromises()
    expect(wrapper.text()).toContain('generating')
    expect(wrapper.find('a[download]').exists()).toBe(false)
  })

  it('shows error when getTask throws', async () => {
    getTask.mockRejectedValue({ message: '网络错误' })
    const wrapper = mount(DownloadView, { global: { plugins: [makeRouter()] } })
    await flushPromises()
    expect(wrapper.text()).toContain('网络错误')
  })
})
```

**注意**：`DownloadView.vue` 使用 `useRoute()` 获取 `taskId`，因此 `mount` 时必须注入带正确路径的 router（确保 `route.params.taskId` 有值）。

### task_handler_test.go 补充测试思路（Task 3.2）

```go
// TestDownloadVideo_TaskNotFound
func TestDownloadVideo_TaskNotFound(t *testing.T) {
    // taskSvc 不包含此 taskId
    // GET /api/tasks/nonexistent/download
    // 期望：404 + {"error": {"code": "TASK_NOT_FOUND"}}
}

// TestDownloadVideo_NotCompleted
func TestDownloadVideo_NotCompleted(t *testing.T) {
    // task.Status = StatusProcessing
    // 期望：404 + {"error": {"code": "NOT_COMPLETED"}}
}

// TestDownloadVideo_Success
func TestDownloadVideo_Success(t *testing.T) {
    // 创建临时 MP4 文件（os.CreateTemp），task.Status = StatusCompleted
    // 期望：200 + Content-Disposition: attachment; filename="echoscribe-video.mp4"
    // defer os.Remove(tmpFile) 清理
}
```

### 架构约束（必须遵守）

- 下载通过 `c.FileAttachment()` 实现——**不**暴露文件系统路径，浏览器收到的 URL 仅含 taskId（NFR7）
- `downloadUrl` 在前端通过 `<a href>` 实现原生浏览器下载——**不**需要 JS fetch 函数，`tasks.js` 中无 `downloadVideo` API 函数
- `DownloadView.vue` 使用 `getTask` 验证状态，与 `useTaskStore` 解耦——组件不依赖 store 的 polling 状态

### 与相邻 Story 的接口关系

- **上游 Story 4.3**：`ReviewView.vue` 中 `watch(taskStore.status)` 在 completed 时调用 `router.push('/download/:taskId')`，触发本 Story 的页面导航
- **上游 Story 5.1**：`VideoService.Generate()` 成功时设置 `task.OutputFile`，是 `DownloadVideo` handler 读取文件路径的前提
- **下游 Epic 6**：若下载时文件已被清理（cleanup.go 删除），`c.FileAttachment` 会收到 404（文件不存在），用户看到错误提示（Story 6.1 的错误展示逻辑与此联动）

### 从前置 Story 的延续

Story 4.3 建立的模式（watch + router.push）已覆盖 AC1 的导航触发逻辑，本 Story 聚焦：
- `DownloadView.vue` 的独立页面逻辑（直接访问 `/download/:taskId` 时的健壮性）
- `DownloadVideo` handler 的文件传输

### 前端测试运行命令

```bash
cd frontend
npm run test:unit -- --run   # CI 模式（非 watch），全量运行
```

### Project Structure Notes

- `DownloadView.spec.js` 放在 `frontend/src/views/DownloadView.spec.js`（与源文件并置）
- `DownloadView.vue` 使用 `useRoute()`，测试需注入带路由的 router plugin
- 后端 `TestDownloadVideo_Success` 需要创建真实临时文件（`os.CreateTemp`）供 `c.FileAttachment` 读取
- 后端测试运行命令：`cd backend && go test ./...`

### References

- [Source: _bmad-output/planning-artifacts/epics.md#Story 5.2]
- [Source: _bmad-output/planning-artifacts/epics.md#Epic 5: 视频合成与 MP4 下载]
- [Source: _bmad-output/planning-artifacts/architecture.md#API 与通信模式]
- [Source: _bmad-output/planning-artifacts/architecture.md#认证与安全（NFR7 代理下载）]
- [Source: frontend/src/views/DownloadView.vue]
- [Source: backend/internal/api/task_handler.go#DownloadVideo（line 183-197）]
- [Source: backend/internal/api/router.go（line 41）]
- [Source: backend/internal/api/task_handler_test.go（参考现有 handler 测试模式）]

## Dev Agent Record

### Agent Model Used

claude-sonnet-4-6

### Debug Log References

无异常或调试项。所有测试首次运行即通过。

### Completion Notes List

- **验证模式执行**：核心实现代码已由 git commit `afab408` 预先完成，本次 dev-story 以验证模式运行。
- **AC1 已验证**：`DownloadView.vue` `onMounted` 调用 `getTask(taskId)`，`isCompleted = data.status === 'completed'`，24h 警告框文案"文件将在 24 小时后自动删除"，`<a :href="downloadUrl" download="echoscribe-video.mp4">` 均正确实现。
- **AC2 已验证**：`DownloadVideo` handler 调用 `c.FileAttachment(task.OutputFile, "echoscribe-video.mp4")`，Gin 自动设置 `Content-Disposition: attachment`，不暴露服务器路径。
- **AC3 已验证**：taskId 不存在返回 404 TASK_NOT_FOUND，status≠completed 返回 404 NOT_COMPLETED。
- **AC4 已验证**：`DownloadView.vue` 错误状态显示 `error.message` 含当前状态，并含"返回上传页"链接。
- **路由已验证**：`router.go` line 41 `tasks.GET("/:taskId/download", taskHandler.DownloadVideo)` 已注册。
- **新增 `DownloadView.spec.js`**（4 个测试）：加载状态、completed 成功状态、非 completed 错误状态、getTask 抛出异常——使用 `createRouter + createWebHistory + router.push` 注入带 `route.params.taskId` 的 router，`await router.isReady()` 确保路由就绪后挂载组件。
- **新增后端测试**（3 个）：`TestDownloadVideo_TaskNotFound`、`TestDownloadVideo_NotCompleted`、`TestDownloadVideo_Success`——Success 使用 `os.CreateTemp` 创建真实临时 MP4 文件，验证响应 200 + `Content-Disposition` header 含 `echoscribe-video.mp4`。
- **前端测试**：`npm run test:unit -- --run` 全部通过，8 test files, 52 tests passed。
- **后端测试**：`go test ./...` 全部通过，`echoscribe/backend/internal/api` 0.179s。

### File List

- `frontend/src/views/DownloadView.vue` (已有，验证通过，未修改)
- `frontend/src/views/DownloadView.spec.js` (新增)
- `backend/internal/api/task_handler.go` (已有，验证通过，未修改)
- `backend/internal/api/router.go` (已有，验证通过，未修改)
- `backend/internal/api/task_handler_test.go` (修改，新增 TestDownloadVideo_* 3 个测试)

## Change Log

- 2026-02-24：Story 5.2 文件由 create-story workflow 创建。核心实现已由 git commit `afab408` 预先完成，dev-story 应以验证模式执行。**关键缺口**：缺少 `DownloadView.spec.js`（前端组件测试）和 `TestDownloadVideo_*`（后端 handler 测试），必须补充。
- 2026-02-24：dev-story 验证模式完成。新增 `frontend/src/views/DownloadView.spec.js`（4 个测试）；在 `backend/internal/api/task_handler_test.go` 中新增 `TestDownloadVideo_TaskNotFound`、`TestDownloadVideo_NotCompleted`、`TestDownloadVideo_Success` 3 个测试。前端 52 tests passed，后端 `go test ./...` 全部通过。Story 状态更新为 review。
