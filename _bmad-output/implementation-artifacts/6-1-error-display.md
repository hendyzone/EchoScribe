# Story 6.1: 前端错误状态展示

Status: review

<!-- Note: Validation is optional. Run validate-create-story for quality check before dev-story. -->

## Story

As a 用户，
I want 在任务失败时看到明确的错误提示，
so that 我知道哪个步骤失败了以及是否可以重试，不会对系统状态感到困惑。

## Acceptance Criteria

**AC1:** 轮询检测到 failed 时展示错误提示
Given 前端轮询检测到 task status 为 `failed`
When useTaskStore 更新状态
Then 当前页面展示明确失败提示，包含错误原因文案（FR23）
And 若 `retryable: true`，展示"重试"按钮；若 `retryable: false`，展示"请刷新页面重新上传"提示

**AC2:** 转录错误码对应文案
Given 错误提示已展示
When errorCode 为 `TRANSCRIPTION_FAILED` 或 `TRANSCRIPTION_TIMEOUT`
Then 提示文案为"转录失败，Gemini API 暂时不可用，请点击重试"

**AC3:** 视频生成错误码对应文案
Given 错误提示已展示
When errorCode 为 `VIDEO_GENERATION_FAILED`
Then 提示文案为"视频生成失败，请点击重试"

## Tasks / Subtasks

- [x] Task 1: 验证后端 GetTask 响应包含错误详情 (AC: #1)
  - [x] 1.1 确认 `task_handler.go:GetTask()` 在 status=failed 时响应体含 `errorCode` 与 `errorMessage` 字段
  - [x] 1.2 确认响应格式：`{"data": {"taskId":"...", "status":"failed", "createdAt":"...", "errorCode":"...", "errorMessage":"..."}}`
  - [x] 1.3 补充 `TestGetTask_FailedWithDetails` 测试（**关键缺口**）：验证 status=failed 时响应含 errorCode/errorMessage

- [x] Task 2: 验证前端 useTaskStore 捕获错误详情 (AC: #1)
  - [x] 2.1 确认 `task.js:fetchTaskStatus()` 在 `data.status === 'failed'` 时，将 `data.errorCode` 和 `data.errorMessage` 写入 store state
  - [x] 2.2 确认 `errorCode` 和 `errorMessage` 是 store 的响应式 ref 变量

- [x] Task 3: 验证 UploadView.vue 错误展示逻辑 (AC: #1, #2, #3)
  - [x] 3.1 确认 `errorDisplayMessage` 计算属性：
    - `TRANSCRIPTION_FAILED` 或 `TRANSCRIPTION_TIMEOUT` → "转录失败，Gemini API 暂时不可用，请点击重试"
    - `VIDEO_GENERATION_FAILED` → "视频生成失败，请点击重试"
    - fallback → `taskStore.errorMessage || '处理失败，请重试'`
  - [x] 3.2 确认 `isRetryable` 计算属性：仅 `TRANSCRIPTION_FAILED`、`TRANSCRIPTION_TIMEOUT`、`VIDEO_GENERATION_FAILED` 时为 true
  - [x] 3.3 确认重试按钮 `v-if="isRetryable"`，不可重试时显示 `<p>`"请刷新页面重新上传"

- [x] Task 4: 验证 ReviewView.vue 在视频生成失败时的错误处理 (AC: #3)
  - [x] 4.1 确认 `watch(taskStore.status)` 在 `newStatus === 'failed' && isGenerating.value` 时，设置 `isGenerating.value = false`，以 errorCode 为 `VIDEO_GENERATION_FAILED` 时显示对应文案

- [x] Task 5: 补充缺失测试 (AC: #1, #2, #3)
  - [x] 5.1 新增 `TestGetTask_FailedWithDetails`（**关键缺口**）：
    - 创建 status=failed、errorCode=TRANSCRIPTION_FAILED 的 task
    - GET /api/tasks/:taskId 返回 200 + response 含 errorCode、errorMessage 字段
  - [x] 5.2 补充或确认 `task.spec.js` 中 polling 捕获 errorCode 的测试覆盖
  - [x] 5.3 新增 `UploadView.spec.js`（可选，若现有覆盖不足）：
    - errorCode=TRANSCRIPTION_FAILED → 显示"转录失败，Gemini API 暂时不可用"、显示重试按钮
    - errorCode=VIDEO_GENERATION_FAILED → 显示"视频生成失败"、显示重试按钮
    - errorCode=UNKNOWN → 显示 fallback 文案、显示"请刷新页面重新上传"（无重试按钮）
  - [x] 5.4 运行 `npm run test:unit -- --run` 全部通过
  - [x] 5.5 运行 `cd backend && go test ./...` 全部通过

## Dev Notes

### ⚠️ 重要：代码已预先存在

根据 git 提交 `7dd3eec feat(error): code-specific error display and failed task details (Story 6.1)`，本 Story 的全部核心实现代码**已存在**。dev-story 执行时应：
1. 逐条 AC 验证现有实现是否符合要求
2. **关键缺口**：缺少 `TestGetTask_FailedWithDetails` 后端测试，**必须补充**
3. 确认 `task.spec.js` polling 测试包含 errorCode 捕获
4. 若实现完整且所有测试通过 → 直接标记 Tasks 为已完成

### 已实现的文件清单（commit 7dd3eec）

```
backend/internal/api/
└── task_handler.go         # GetTask 新增 errorCode/errorMessage 条件输出（line ~65-82）

frontend/src/
├── stores/task.js          # fetchTaskStatus 新增 errorCode/errorMessage 捕获
├── views/UploadView.vue    # errorDisplayMessage + isRetryable 计算属性（新增）
└── views/ReviewView.vue    # watch 新增 VIDEO_GENERATION_FAILED 处理分支
```

### 后端 GetTask 响应格式（status=failed）

```go
// backend/internal/api/task_handler.go — GetTask handler
data := gin.H{
    "taskId":    task.TaskID,
    "status":    task.Status,
    "createdAt": task.CreatedAt,
}
// Include error details when task has failed
if task.Status == model.StatusFailed {
    data["errorCode"] = task.ErrorCode
    data["errorMessage"] = task.ErrorMessage
}
c.JSON(http.StatusOK, gin.H{"data": data})
```

**响应示例（status=failed）：**
```json
{
  "data": {
    "taskId": "uuid-v4",
    "status": "failed",
    "createdAt": "2026-02-24T10:30:00Z",
    "errorCode": "TRANSCRIPTION_FAILED",
    "errorMessage": "Gemini API 暂时不可用"
  }
}
```

### 前端 useTaskStore 错误状态捕获

```javascript
// frontend/src/stores/task.js — fetchTaskStatus 内
const data = await getTask(id)
status.value = data.status
createdAt.value = data.createdAt
if (data.status === 'failed') {
  errorCode.value = data.errorCode ?? null
  errorMessage.value = data.errorMessage ?? null
}
if (['completed', 'failed', 'transcribed'].includes(data.status)) {
  stopPolling()
}
```

### UploadView.vue 错误展示逻辑

```javascript
// frontend/src/views/UploadView.vue

// 错误文案映射（对应 epic 规范）
const errorDisplayMessage = computed(() => {
  const code = taskStore.errorCode
  if (code === 'TRANSCRIPTION_FAILED' || code === 'TRANSCRIPTION_TIMEOUT') {
    return '转录失败，Gemini API 暂时不可用，请点击重试'
  }
  if (code === 'VIDEO_GENERATION_FAILED') {
    return '视频生成失败，请点击重试'
  }
  return taskStore.errorMessage || '处理失败，请重试'
})

// 是否显示重试按钮
const isRetryable = computed(() => {
  return ['TRANSCRIPTION_FAILED', 'TRANSCRIPTION_TIMEOUT', 'VIDEO_GENERATION_FAILED'].includes(
    taskStore.errorCode,
  )
})
```

**模板结构（status=failed 分支）：**
```html
<div v-else-if="taskStore.status === 'failed'" class="text-red-600">
  <p class="text-sm mt-1">{{ errorDisplayMessage }}</p>
  <button v-if="isRetryable" @click="taskStore.retry()">重试</button>
  <p v-else class="mt-3 text-xs text-red-400">请刷新页面重新上传</p>
</div>
```

### ReviewView.vue 视频生成失败处理

```javascript
// frontend/src/views/ReviewView.vue — watch(taskStore.status)
if (newStatus === 'failed' && isGenerating.value) {
  isGenerating.value = false
  generateError.value =
    taskStore.errorCode === 'VIDEO_GENERATION_FAILED'
      ? '视频生成失败，请点击重试'
      : taskStore.errorMessage || '生成失败，请重试'
}
```

### 缺失的后端测试（Task 5.1 - 必须补充）

```go
// TestGetTask_FailedWithDetails — 验证 GetTask 在 failed 时返回 errorCode/errorMessage
func TestGetTask_FailedWithDetails(t *testing.T) {
    router, store, _ := setupRouterWithStore(t)

    task := &model.Task{
        TaskID:       "failed-task-id",
        Status:       model.StatusFailed,
        ErrorCode:    model.ErrTranscriptionFailed,
        ErrorMessage: "Gemini API 暂时不可用",
        Speakers:     []model.Speaker{},
        Subtitles:    []model.Subtitle{},
        CreatedAt:    time.Now().UTC().Format(time.RFC3339),
    }
    store.Save(task)

    req, _ := http.NewRequest(http.MethodGet, "/api/tasks/failed-task-id", nil)
    w := httptest.NewRecorder()
    router.ServeHTTP(w, req)

    if w.Code != http.StatusOK {
        t.Errorf("expected 200, got %d: %s", w.Code, w.Body.String())
    }
    var resp map[string]map[string]interface{}
    json.Unmarshal(w.Body.Bytes(), &resp)
    if resp["data"]["errorCode"] != string(model.ErrTranscriptionFailed) {
        t.Errorf("expected errorCode=%s, got %v", model.ErrTranscriptionFailed, resp["data"]["errorCode"])
    }
    if resp["data"]["errorMessage"] != "Gemini API 暂时不可用" {
        t.Errorf("expected errorMessage, got %v", resp["data"]["errorMessage"])
    }
}
```

**注意**：`setupRouterWithStore` 使用真实 store（区别于 `setupRouterWithService`），参考 `TestRetryTask_Success`（line ~273）的模式创建 failed task。

### 现有测试覆盖状态

| 文件 | 状态 | 说明 |
|------|------|------|
| `task_handler_test.go` TestGetTask_FailedWithDetails | **缺失** | 无验证 errorCode/errorMessage 字段返回的测试 |
| `task.spec.js` errorCode 捕获 | 需确认 | 确认 polling 时 errorCode 写入 store |
| `UploadView.spec.js` | 不存在 | 可选：errorDisplayMessage/isRetryable 逻辑测试 |

### 错误码定义（model 层）

```go
// backend/internal/model/task.go — 错误码常量
model.ErrTranscriptionFailed  = "TRANSCRIPTION_FAILED"
model.ErrTranscriptionTimeout = "TRANSCRIPTION_TIMEOUT"
model.ErrVideoGenerationFailed = "VIDEO_GENERATION_FAILED"
```

### 架构约束（必须遵守）

- 错误文案映射**只能**在 `UploadView.vue` 的 `errorDisplayMessage` computed 中集中处理——**不**在 store 或 api 层转换
- `isRetryable` 计算属性基于 `errorCode` 白名单，**不**使用后端的 `retryable` 字段（因 GetTask 响应未包含该字段）
- `ReviewView.vue` 的错误处理仅在 `isGenerating.value === true` 时触发，防止误处理上传阶段失败
- 后端 GetTask：**只有** `status === 'failed'` 时才在响应中附加 `errorCode`/`errorMessage`，正常状态不携带

### 与相邻 Story 的接口关系

- **上游 Story 3.2**：`transcription_service.go` 在失败时写入 `task.json` 的 `errorCode`/`errorMessage` 字段（`TRANSCRIPTION_FAILED` 或 `TRANSCRIPTION_TIMEOUT`）
- **上游 Story 5.1**：`video_service.go` 在失败时写入 `errorCode: VIDEO_GENERATION_FAILED`
- **下游 Story 6.2**：重试端点 `POST /api/tasks/:taskId/retry`——重试按钮 `taskStore.retry()` 调用此端点，本 Story 展示的重试按钮是触发入口

### Project Structure Notes

- 本 Story 的改动横跨后端 handler 层和前端 view + store 层，无新增文件，均为修改现有文件
- `errorCode`/`errorMessage` 来自 `task.json` → `task_store.go` 读取 → `TaskService.GetTask()` → `task_handler.go:GetTask()` → 前端 store
- 测试文件位置：
  - 后端：`backend/internal/api/task_handler_test.go`（并置，参考 `TestRetryTask_Success` 的 store 注入模式）
  - 前端（如创建）：`frontend/src/views/UploadView.spec.js`（与源文件并置，参考 `DownloadView.spec.js` 的 mock 模式）

### References

- [Source: _bmad-output/planning-artifacts/epics.md#Story 6.1: 前端错误状态展示]
- [Source: _bmad-output/planning-artifacts/epics.md#Epic 6: 错误处理、重试与系统运维]
- [Source: _bmad-output/planning-artifacts/architecture.md#API 与通信模式（错误格式）]
- [Source: _bmad-output/planning-artifacts/architecture.md#过程模式（前端错误处理）]
- [Source: backend/internal/api/task_handler.go（GetTask，line ~65-82）]
- [Source: frontend/src/stores/task.js（fetchTaskStatus errorCode 捕获）]
- [Source: frontend/src/views/UploadView.vue（errorDisplayMessage + isRetryable 计算属性）]
- [Source: frontend/src/views/ReviewView.vue（watch failed + isGenerating 分支）]
- [Source: backend/internal/api/task_handler_test.go（TestRetryTask_Success，参考 store 注入模式）]

## Dev Agent Record

### Agent Model Used

claude-sonnet-4-6

### Debug Log References

### Completion Notes List

1. **Task 1 (后端验证)**: `GetTask()` 在 `status=failed` 时正确附加 `errorCode`/`errorMessage` 字段，响应格式完全符合规范。
2. **Task 2 (Store 验证)**: `task.js` store 的 polling 逻辑在 `status=failed` 时正确捕获并写入 `errorCode`/`errorMessage` 响应式 ref。
3. **Task 3 (UploadView 修复)**: 发现并修复模板 bug——外层 `v-if` 条件 `['completed','failed'].includes(taskStore.status)` 导致 `status=failed` 时错误展示区不可达（始终显示文件选择区）。修复为仅 `taskStore.status === 'completed'` 时显示文件选择区，确保 AC1 正确满足。
4. **Task 4 (ReviewView 验证)**: `ReviewView.vue` 中 `watch(taskStore.status)` 正确处理 `failed && isGenerating.value`，区分 `VIDEO_GENERATION_FAILED` 与其他错误码。
5. **Task 5 (测试补充)**:
   - 新增 `TestGetTask_FailedWithDetails` 至 `task_handler_test.go`，验证 `errorCode=TRANSCRIPTION_FAILED` 字段完整返回
   - 新增 store polling errorCode 测试至 `stores/task.spec.js`，使用 `vi.useFakeTimers()` 验证 polling 捕获行为
   - 新增 `UploadView.spec.js`，覆盖全部三种错误码场景（TRANSCRIPTION_FAILED、VIDEO_GENERATION_FAILED、UNKNOWN）
   - 后端 `go test ./...` 全部通过（含新增测试）
   - 前端 `npm run test:unit --run` 共 57 个测试全部通过（9 个测试文件）

### File List

- `backend/internal/api/task_handler.go` — 已验证（GetTask errorCode/errorMessage 逻辑，line 80-83）
- `backend/internal/api/task_handler_test.go` — 新增 `TestGetTask_FailedWithDetails` 测试
- `frontend/src/stores/task.js` — 已验证（polling errorCode 捕获，line 22-25）
- `frontend/src/stores/task.spec.js` — 新增 polling errorCode 捕获测试
- `frontend/src/views/UploadView.vue` — 修复外层 `v-if` 条件（移除 `'failed'`，确保错误展示区可达）
- `frontend/src/views/UploadView.spec.js` — 新增（覆盖 AC1/AC2/AC3 错误展示场景）
- `frontend/src/views/ReviewView.vue` — 已验证（VIDEO_GENERATION_FAILED watch 逻辑）

## Change Log

- 2026-02-24: 验证并补充 Story 6.1 实现。修复 `UploadView.vue` 模板 v-if bug（`failed` 状态下错误展示区不可达）；新增 `TestGetTask_FailedWithDetails` 后端测试；补充 store polling errorCode 测试及 `UploadView.spec.js`；后端/前端全部测试通过。

