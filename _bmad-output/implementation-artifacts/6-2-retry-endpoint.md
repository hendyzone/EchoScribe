# Story 6.2: 后端重试端点与前端重试交互

Status: review

<!-- Note: Validation is optional. Run validate-create-story for quality check before dev-story. -->

## Story

As a 用户，
I want 在任务失败后点击重试按钮重新发起处理，
so that 遇到临时性 API 故障时无需重新上传文件，任务状态可从失败恢复。

## Acceptance Criteria

**AC1:** 重试端点重置任务并重启处理
Given task status 为 `failed`，用户点击"重试"按钮
When 前端发起 `POST /api/tasks/:taskId/retry`
Then 返回 `200 OK`，响应体 `{"data": {"status": "processing"}}`
And task.json status 重置为 `processing`，errorCode 与 errorMessage 清空
And goroutine 重新异步启动转录流程（FR24）
And 前端 useTaskStore 重启轮询，页面显示"处理中"状态

**AC2:** 非 failed 状态不可重试
Given `POST /api/tasks/:taskId/retry` 被调用
When 任务当前 status 不是 `failed`（例如 `processing`、`completed`）
Then 返回 `400 Bad Request`
And 响应体 `{"error": {"code": "INVALID_STATE", "message": "任务当前状态不允许重试", "retryable": false}}`

**AC3:** 重试后再次失败仍可再次重试
Given 重试后转录再次失败
When task.json status 更新为 `failed`
Then 前端再次展示错误提示与重试按钮，支持多次重试（状态机循环：failed → processing → failed → ...）

## Tasks / Subtasks

- [x] Task 1: 验证后端 RetryTask 处理器实现 (AC: #1, #2)
  - [x] 1.1 确认 `task_handler.go:RetryTask()` 调用 `h.taskSvc.RetryTask(taskID)`，失败时返回 INVALID_STATE/TASK_NOT_FOUND/INTERNAL_ERROR
  - [x] 1.2 确认 `task_service.go:RetryTask()` 正确重置 `task.Status = processing`、清空 `task.ErrorCode`、`task.ErrorMessage`、保存后调用 `go s.processAsync(taskID)`
  - [x] 1.3 确认路由 `POST /api/tasks/:taskId/retry` 在 `router.go` 中已注册

- [x] Task 2: 验证前端 retryTask API 与 useTaskStore.retry() (AC: #1, #3)
  - [x] 2.1 确认 `api/tasks.js:retryTask(taskId)` 向 `/api/tasks/${taskId}/retry` 发送 POST 请求
  - [x] 2.2 确认 `stores/task.js:retry()` 执行：清空 errorCode/errorMessage → 调用 retryTask → 设置 status='processing' → 重启 startPolling
  - [x] 2.3 确认重试按钮在 `UploadView.vue` 中绑定到 `taskStore.retry()`（Story 6.1 已实现 `v-if="isRetryable"`）

- [x] Task 3: 验证现有后端测试 (AC: #1, #2)
  - [x] 3.1 确认 `TestRetryTask_Success`（task_handler_test.go ~line 304）：failed 任务 POST retry → 200 + status=processing
  - [x] 3.2 确认 `TestRetryTask_NotFailed`（task_handler_test.go ~line 333）：non-failed 任务 POST retry → 400 + INVALID_STATE
  - [x] 3.3 运行 `cd backend && go test ./...` 全部通过

- [x] Task 4: 补充缺失的前端测试 (AC: #1, #3) ⚠️ 关键缺口
  - [x] 4.1 在 `api/tasks.spec.js` 新增 `describe('retryTask', ...)` 测试：
    - 成功：POST /api/tasks/:taskId/retry → 200，`retryTask('t1')` resolve
    - 失败：404/400 错误时，retryTask 以 `{code, message, retryable}` reject
  - [x] 4.2 在 `stores/task.spec.js` 新增 `describe('useTaskStore.retry', ...)` 测试：
    - 调用 `store.retry()` 后，retryTask 被以当前 taskId 调用
    - retry 后 status 变为 'processing'，errorCode/errorMessage 清空
    - retry 后 startPolling 被重启
  - [x] 4.3 运行 `npm run test:unit -- --run` 全部通过

## Dev Notes

### ⚠️ 重要：代码已预先存在

根据 git 提交 `52dbd10 feat(ops): retry endpoint, structured logs, scheduled cleanup (Stories 6.2-6.4)`，本 Story 的全部核心实现代码**已存在**。dev-story 执行时应：
1. 逐条 AC 验证现有实现是否符合要求
2. **关键缺口**：缺少前端 `retryTask` API 测试和 `useTaskStore.retry()` 单元测试，**必须补充**
3. 若实现完整且所有测试通过 → 直接标记 Tasks 为已完成

### 已实现的文件清单（commit 52dbd10）

```
backend/internal/api/
├── task_handler.go         # RetryTask handler (line ~163-183)
├── router.go               # POST /:taskId/retry 路由注册 (line ~40)
└── task_handler_test.go    # TestRetryTask_Success + TestRetryTask_NotFailed (line ~304-360)

backend/internal/service/
└── task_service.go         # RetryTask() 服务方法（末尾新增）

frontend/src/
├── api/tasks.js            # retryTask(taskId) 函数
└── stores/task.js          # retry() action（line ~64-71）
```

### 后端重试端点实现细节

```go
// backend/internal/api/task_handler.go — RetryTask handler
func (h *TaskHandler) RetryTask(c *gin.Context) {
    taskID := c.Param("taskId")
    task, err := h.taskSvc.GetTask(taskID)
    if err != nil {
        respondError(c, http.StatusNotFound, "TASK_NOT_FOUND", "任务不存在", false)
        return
    }
    if task.Status != model.StatusFailed {
        respondError(c, http.StatusBadRequest, "INVALID_STATE", "任务当前状态不允许重试", false)
        return
    }
    if err := h.taskSvc.RetryTask(taskID); err != nil {
        respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "重试失败: "+err.Error(), false)
        return
    }
    c.JSON(http.StatusOK, gin.H{"data": gin.H{"status": model.StatusProcessing}})
}
```

```go
// backend/internal/service/task_service.go — RetryTask service method
func (s *TaskService) RetryTask(taskID string) error {
    task, err := s.store.GetByID(taskID)
    if err != nil {
        return fmt.Errorf("get task: %w", err)
    }
    task.Status = model.StatusProcessing
    task.ErrorCode = ""
    task.ErrorMessage = ""
    if err := s.store.Save(task); err != nil {
        return fmt.Errorf("save task: %w", err)
    }
    go s.processAsync(taskID)
    return nil
}
```

**成功响应（200）：**
```json
{"data": {"status": "processing"}}
```

**非 failed 状态的错误响应（400）：**
```json
{"error": {"code": "INVALID_STATE", "message": "任务当前状态不允许重试", "retryable": false}}
```

### 前端重试实现细节

```javascript
// frontend/src/api/tasks.js
export function retryTask(taskId) {
  return apiClient.post(`/api/tasks/${taskId}/retry`)
}
```

```javascript
// frontend/src/stores/task.js — retry() action
async function retry() {
  if (!taskId.value) return
  errorCode.value = null
  errorMessage.value = null
  await retryTask(taskId.value)
  status.value = 'processing'
  startPolling(taskId.value)
}
```

**触发入口**（Story 6.1 已实现，确认即可）：
```html
<!-- UploadView.vue -->
<button v-if="isRetryable" @click="taskStore.retry()">重试</button>
```

### 缺失的前端测试（Task 4 - 必须补充）

```javascript
// api/tasks.spec.js — 新增 retryTask describe 块
describe('retryTask', () => {
  it('sends POST to /api/tasks/:taskId/retry', async () => {
    mock.onPost('/api/tasks/t1/retry').reply(200, {
      data: { status: 'processing' },
    })
    const result = await retryTask('t1')
    expect(result.status).toBe('processing')
  })

  it('rejects with INVALID_STATE when task is not failed', async () => {
    mock.onPost('/api/tasks/t2/retry').reply(400, {
      error: { code: 'INVALID_STATE', message: '任务当前状态不允许重试', retryable: false },
    })
    await expect(retryTask('t2')).rejects.toMatchObject({
      code: 'INVALID_STATE',
    })
  })
})
```

```javascript
// stores/task.spec.js — 新增 useTaskStore.retry describe 块
describe('useTaskStore.retry', () => {
  it('calls retryTask with current taskId, clears error state and restarts polling', async () => {
    retryTask.mockResolvedValue({ status: 'processing' })
    getTask.mockResolvedValue({ taskId: 'task-1', status: 'processing', createdAt: '' })

    const store = useTaskStore()
    // 模拟有失败任务
    store.taskId = 'task-1'  // 注意：Pinia setup store 需通过 $patch 或 action 设置
    store.errorCode = 'TRANSCRIPTION_FAILED'
    store.errorMessage = '失败'

    await store.retry()
    store.stopPolling()

    expect(retryTask).toHaveBeenCalledWith('task-1')
    expect(store.errorCode).toBeNull()
    expect(store.errorMessage).toBeNull()
    expect(store.status).toBe('processing')
  })
})
```

**注意**：Pinia setup store 中 ref 变量通过 `store.$patch({ taskId: 'task-1', errorCode: '...' })` 直接设置，参考 `task.spec.js` 现有测试模式。

### 与相邻 Story 的接口关系

- **上游 Story 6.1**：前端重试按钮（`v-if="isRetryable"` + `@click="taskStore.retry()"`）已在 `UploadView.vue` 实现，本 Story 提供后端端点响应
- **同 commit 6.3**：`transcription_service.go` 在本 commit 中新增了结构化日志（errorCode 字段），重试重启的转录过程会记录详细日志
- **下游 Story 6.3**：日志中间件与本 Story 重试端点协作，记录 POST /retry 的请求/响应日志
- **下游 Story 6.4**：cleanup.go 清理任务时会检查 status，重置为 processing 的任务不会被误删

### 任务状态机（与本 Story 相关）

```
failed → (POST /retry) → processing → transcribed → generating → completed
                                    ↘ failed → (可再次 POST /retry 无限循环)
```

- 仅 `failed` 状态可重试（handler 层守卫）
- 重试清空 errorCode/errorMessage，重用原有 taskId 和已上传音频文件（无需重新上传）
- `processAsync()` 重新执行完整转录→视频合成流程

### 架构约束（必须遵守）

- **重试只重启 processAsync**，不重新上传文件——音频文件仍在 `data/uploads/{taskId}/audio.mp3`
- **前端 retry() 在 store 层**，不在 UploadView 组件中处理 HTTP 逻辑（Architecture Rule 7）
- **respondError 统一格式**：`{"error": {"code": "...", "message": "...", "retryable": false}}`，不得自定义格式
- **状态检查在 handler 层**：`task.Status != model.StatusFailed` → 400，service 层不重复检查
- **异步处理模式**：`go s.processAsync(taskID)` 在 HTTP 响应返回后执行，不阻塞响应（Architecture Pattern）

### Project Structure Notes

- 本 Story 涉及文件：后端 handler + service 层，前端 api + store 层，无新增文件
- 测试文件位置：
  - 后端：`backend/internal/api/task_handler_test.go`（现有，含 TestRetryTask_Success）
  - 前端 API：`frontend/src/api/tasks.spec.js`（需新增 retryTask 测试）
  - 前端 Store：`frontend/src/stores/task.spec.js`（需新增 retry() 测试）
- 前端测试使用 axios-mock-adapter 拦截，参考 `tasks.spec.js` 现有 `generateVideo` describe 模式
- 后端测试使用 `setupRouterWithStore(t)` 注入真实 store，参考 `TestRetryTask_Success`（line ~304）

### References

- [Source: _bmad-output/planning-artifacts/epics.md#Story 6.2: 后端重试端点与前端重试交互]
- [Source: _bmad-output/planning-artifacts/epics.md#Epic 6: 错误处理、重试与系统运维]
- [Source: _bmad-output/planning-artifacts/architecture.md#API 与通信模式（重试端点）]
- [Source: _bmad-output/planning-artifacts/architecture.md#过程模式（异步任务处理）]
- [Source: _bmad-output/planning-artifacts/architecture.md#错误格式（respondError）]
- [Source: backend/internal/api/task_handler.go（RetryTask handler, line ~163-183）]
- [Source: backend/internal/api/router.go（POST /:taskId/retry, line ~40）]
- [Source: backend/internal/api/task_handler_test.go（TestRetryTask_Success, line ~304）]
- [Source: backend/internal/service/task_service.go（RetryTask service method）]
- [Source: frontend/src/api/tasks.js（retryTask function）]
- [Source: frontend/src/stores/task.js（retry() action, line ~64-71）]
- [Source: _bmad-output/implementation-artifacts/6-1-error-display.md（上游：重试按钮触发点）]

## Dev Agent Record

### Agent Model Used

claude-sonnet-4-6

### Debug Log References

### Completion Notes List

1. **Task 1 (后端验证)**: `RetryTask` handler（`task_handler.go:165-181`）正确调用 `h.taskSvc.RetryTask(taskID)`，状态非 `failed` 时返回 400/INVALID_STATE，任务不存在返回 404/TASK_NOT_FOUND。路由已在 `router.go:40` 注册。
2. **Task 2 (前端验证)**: `api/tasks.js:68-70` `retryTask(taskId)` POST 到正确端点；`stores/task.js:64-71` `retry()` action 完整实现（清空错误状态 → 调用 retryTask → 设置 processing → 重启 startPolling）；`UploadView.vue:55-61` 重试按钮绑定 `@click="taskStore.retry()"` 且 `v-if="isRetryable"`。
3. **Task 3 (后端测试)**: `TestRetryTask_Success`（line 304）和 `TestRetryTask_NotFailed`（line 333）均已存在且通过。后端全部 22 个测试通过（0 失败，0 回归）。
4. **Task 4 (前端测试补充)**:
   - 新增 `describe('retryTask', ...)` 至 `api/tasks.spec.js`：3 个测试（成功 200、INVALID_STATE 400、TASK_NOT_FOUND 404）
   - 新增 `describe('useTaskStore.retry', ...)` 至 `stores/task.spec.js`：2 个测试（正常重试流程、taskId 为 null 时无操作）
   - 前端全部 **62 个测试**通过（9 个测试文件，新增 5 个测试）

### File List

- `frontend/src/api/tasks.spec.js` — 新增 `describe('retryTask', ...)` 3 个测试（import 行增加 retryTask）
- `frontend/src/stores/task.spec.js` — 新增 `describe('useTaskStore.retry', ...)` 2 个测试

## Change Log

- 2026-02-24: 验证并补充 Story 6.2 实现。核心代码（RetryTask handler/service/路由、前端 retryTask API/retry() action/重试按钮）已预先存在于 commit 52dbd10，全部经验证符合 AC。补充缺失的前端测试：新增 `tasks.spec.js` retryTask API 测试（3 个）及 `task.spec.js` useTaskStore.retry() 测试（2 个）。后端 22 个测试、前端 62 个测试全部通过，无回归。
