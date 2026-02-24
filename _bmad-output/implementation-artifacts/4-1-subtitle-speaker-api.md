# Story 4.1: 后端字幕与说话人数据接口

Status: review

<!-- Note: Validation is optional. Run validate-create-story for quality check before dev-story. -->

## Story

As a 前端，
I want 通过 API 获取完整字幕列表与说话人数据，并能更新说话人名称，
so that 校对页有数据基础，用户修改说话人名称后可持久化保存。

## Acceptance Criteria

**AC1:** GET subtitles — 返回完整字幕与说话人数据
Given 任务 status 为 `transcribed`，task.json 含完整 subtitles 与 speakers
When `GET /api/tasks/:taskId/subtitles`
Then 返回 `200 OK`，响应体为 `{"data": {"speakers": [...], "subtitles": [...]}}`，2 秒内响应（NFR2）

**AC2:** PUT speakers — 更新说话人名称并持久化
Given 用户在前端修改说话人名称后提交
When `PUT /api/tasks/:taskId/speakers`，请求体为 `{"speakers": [{"id": "S1", "name": "张工"}, ...]}`
Then 返回 `200 OK`，task.json 中对应说话人 name 字段更新，sync.Map 缓存同步更新

**AC3:** 错误状态处理
Given taskId 不存在或任务尚未转录完成
When `GET /api/tasks/:taskId/subtitles`
Then 返回 `404` 或 `400`，含对应错误码

## Tasks / Subtasks

- [x] Task 1: 验证 `GetSubtitles` handler 实现 (AC: #1, #3)
  - [x] 1.1 确认 `GET /api/tasks/:taskId/subtitles` 已在 `router.go` 注册
  - [x] 1.2 确认 handler 在 status=processing 时返回 400 NOT_TRANSCRIBED
  - [x] 1.3 确认 handler 在 taskId 不存在时返回 404 TASK_NOT_FOUND
  - [x] 1.4 确认 handler 在 status=transcribed/generating/completed 时返回 speakers + subtitles
  - [x] 1.5 确认响应格式为 `{"data": {"speakers": [...], "subtitles": [...]}}`

- [x] Task 2: 验证 `UpdateSpeakers` handler 实现 (AC: #2)
  - [x] 2.1 确认 `PUT /api/tasks/:taskId/speakers` 已在 `router.go` 注册
  - [x] 2.2 确认 handler 解析请求体 `{"speakers": [...]}`，更新 task.Speakers
  - [x] 2.3 确认调用 `taskSvc.UpdateTask(task)` 将更新写入 task.json 且 sync.Map 缓存同步
  - [x] 2.4 确认响应为 `{"data": {"speakers": [...]}}`

- [x] Task 3: 补充缺失测试 (AC: #1, #3)
  - [x] 3.1 新增 `TestGetSubtitles_Success`：直接插入 status=transcribed 的任务（含 speakers/subtitles），断言 200 + 正确数据返回
  - [x] 3.2 新增 `TestGetSubtitles_NotFound`：对不存在的 taskId 请求，断言 404 TASK_NOT_FOUND
  - [x] 3.3 运行 `go test ./internal/api/...` 全部通过
  - [x] 3.4 运行 `go test ./...` 全部通过，无回归

## Dev Notes

### ⚠️ 重要：代码已预先存在

根据 git 提交 `72b8eb1 feat(backend): subtitle/speaker API handlers and tests (Story 4.1)`，本 Story 的核心实现代码**已存在**于代码库中。dev-story 执行时应：
1. 逐条 AC 验证现有实现是否符合要求
2. **关键缺口**：`TestGetSubtitles_Success` 和 `TestGetSubtitles_NotFound` 不存在，**必须新增**
3. 若实现完整且所有测试通过 → 直接标记 Tasks 为已完成

### 额外实现：ServeAudio 端点

commit `72b8eb1` 同时新增了 `ServeAudio` 端点（`GET /api/tasks/:taskId/audio`），用于 Story 4.2 前端音频播放器直接流式读取原始 MP3。本 Story 无需为此端点编写额外测试（属于 Story 4.2 范畴）。

### 技术栈

| 层次 | 技术 | 说明 |
|------|------|------|
| HTTP Handler | `internal/api/task_handler.go` | 本 Story 核心文件 |
| 路由注册 | `internal/api/router.go` | 所有 7 个端点均已注册 |
| 数据持久化 | `internal/service/task_service.go` → `internal/storage/task_store.go` | UpdateTask 写入 task.json + sync.Map |
| 数据模型 | `internal/model/task.go` | Speaker/Subtitle 结构体 |

### 现有文件位置

```
backend/
├── internal/api/
│   ├── task_handler.go       # GetSubtitles + UpdateSpeakers + ServeAudio（已实现）
│   ├── task_handler_test.go  # 含部分 Story 4.1 测试（需补充）
│   └── router.go             # 全部路由已注册
└── internal/model/
    └── task.go               # Speaker/Subtitle 类型定义
```

### GetSubtitles 实现详解

```go
// GET /api/tasks/:taskId/subtitles
func (h *TaskHandler) GetSubtitles(c *gin.Context) {
    taskID := c.Param("taskId")
    task, err := h.taskSvc.GetTask(taskID)
    if err != nil {
        respondError(c, 404, "TASK_NOT_FOUND", "任务不存在", false)
        return
    }
    // 允许的状态：transcribed / generating / completed（校对页可能在生成过程中打开）
    if task.Status != StatusTranscribed && task.Status != StatusGenerating &&
        task.Status != StatusCompleted {
        respondError(c, 400, "NOT_TRANSCRIBED", "任务尚未转录完成", false)
        return
    }
    c.JSON(200, gin.H{
        "data": gin.H{
            "speakers":  task.Speakers,  // []model.Speaker
            "subtitles": task.Subtitles, // []model.Subtitle
        },
    })
}
```

**关键设计决策：** 允许 `generating` 和 `completed` 状态访问字幕——用户触发视频生成后可能还在校对页查看字幕。

### UpdateSpeakers 实现详解

```go
// PUT /api/tasks/:taskId/speakers
func (h *TaskHandler) UpdateSpeakers(c *gin.Context) {
    taskID := c.Param("taskId")
    task, err := h.taskSvc.GetTask(taskID)
    if err != nil {
        respondError(c, 404, "TASK_NOT_FOUND", "任务不存在", false)
        return
    }
    var body struct {
        Speakers []model.Speaker `json:"speakers"`
    }
    if err := c.ShouldBindJSON(&body); err != nil {
        respondError(c, 400, "INVALID_REQUEST", "请求格式错误", false)
        return
    }
    task.Speakers = body.Speakers
    if err := h.taskSvc.UpdateTask(task); err != nil {  // 写 task.json + 更新 sync.Map
        respondError(c, 500, "INTERNAL_ERROR", "更新失败", false)
        return
    }
    c.JSON(200, gin.H{"data": gin.H{"speakers": task.Speakers}})
}
```

**缓存同步说明：** `taskSvc.UpdateTask(task)` 调用 `store.Save(task)`，该方法同时写 task.json 和更新 `sync.Map`（`s.cache.Store(task.TaskID, task)`）。满足 AC2 的缓存同步要求。

### 路由注册（已完成）

```go
// router.go — 全部 8 个端点已注册（含 audio）
tasks.GET("/:taskId/subtitles", taskHandler.GetSubtitles)   // Story 4.1
tasks.PUT("/:taskId/speakers", taskHandler.UpdateSpeakers)  // Story 4.1
tasks.GET("/:taskId/audio", taskHandler.ServeAudio)         // Story 4.2 提前实现
```

### 测试覆盖现状

**已有测试（task_handler_test.go）：**

| 测试名 | 覆盖 AC | 状态 |
|--------|---------|------|
| `TestGetSubtitles_NotTranscribed` | AC3（status=processing → 400） | ✓ 已存在 |
| `TestUpdateSpeakers_Success` | AC2（更新 speakers → 200） | ✓ 已存在 |

**缺失测试（必须新增）：**

| 测试名 | 覆盖 AC | 说明 |
|--------|---------|------|
| `TestGetSubtitles_Success` | AC1 | status=transcribed 时返回实际 speakers/subtitles |
| `TestGetSubtitles_NotFound` | AC3 | taskId 不存在 → 404 |

### TestGetSubtitles_Success 实现思路

```go
func TestGetSubtitles_Success(t *testing.T) {
    router, store, _ := setupRouterWithStore(t)

    // 直接插入 transcribed 任务（含字幕数据）
    task := &model.Task{
        TaskID: "test-subtitles-task",
        Status: model.StatusTranscribed,
        Speakers: []model.Speaker{
            {ID: "S1", Name: "说话人1"},
            {ID: "S2", Name: "说话人2"},
        },
        Subtitles: []model.Subtitle{
            {Index: 1, SpeakerID: "S1", Text: "大家好", StartTime: "00:00:01,000", EndTime: "00:00:03,000"},
        },
        CreatedAt: time.Now().UTC().Format(time.RFC3339),
    }
    store.Save(task)

    req, _ := http.NewRequest(http.MethodGet, "/api/tasks/test-subtitles-task/subtitles", nil)
    w := httptest.NewRecorder()
    router.ServeHTTP(w, req)

    // 断言：200 + 正确 speakers/subtitles 数据
    if w.Code != 200 { ... }
    // 解析并验证 speakers/subtitles 字段
}
```

### 现有测试中的 setupRouterWithStore 辅助函数

```go
// task_handler_test.go 已定义
func setupRouterWithStore(t *testing.T) (*gin.Engine, *storage.TaskStore, *service.TaskService) {
    // 返回 router + store + taskSvc（允许测试直接操作 store）
    dir := t.TempDir()
    store, _ := storage.New(filepath.Join(dir, "uploads"), filepath.Join(dir, "outputs"))
    taskSvc := service.NewTaskService(store, logger)
    return SetupRouter(logger, taskSvc, 0), store, taskSvc
}
// ← 已存在，新测试直接使用此函数即可，无需重复定义
```

### 架构约束（必须遵守）

- `api/` 层只处理 HTTP 请求/响应、参数绑定、状态码；不含业务逻辑
- 所有错误响应必须通过 `respondError()` helper，格式为 `{"error": {"code": "...", "message": "...", "retryable": false}}`
- JSON 字段全部 camelCase：`speakerId`、`startTime`、`endTime`
- 成功响应统一用 `{"data": ...}` 包装
- `UpdateSpeakers` 更新操作**不校验**任务状态——用户可在任何状态下修改说话人名称（架构决策）
- `GetSubtitles` 允许 `transcribed | generating | completed` 三种状态——校对页在生成过程中仍可查看字幕

### 与相邻 Story 的接口关系

- **上游 Story 3.2**：`TranscriptionService.Process()` 在 task.json 写入 speakers + subtitles，本 Story 的 `GetSubtitles` 直接读取这些字段
- **下游 Story 4.2**（前端校对页）：
  - `GET /api/tasks/:taskId/subtitles` → useSubtitleStore 加载数据
  - `GET /api/tasks/:taskId/audio` → `<audio>` 元素 src（由本 Story 提前实现的 ServeAudio 提供）
- **下游 Story 4.3**（说话人命名）：
  - `PUT /api/tasks/:taskId/speakers` → SpeakerEditor 组件提交更新

### 测试运行命令

```bash
cd backend
go test ./internal/api/... -v      # 仅 API 层测试
go test ./...                       # 全量回归测试
```

### Project Structure Notes

- 测试文件 `task_handler_test.go` 使用 `package api`（内部测试，可访问包内辅助函数）
- 新增测试直接追加到 `task_handler_test.go` 末尾，无需新建文件
- `setupRouterWithStore` 已定义，新测试直接使用
- `time.Time` 格式：`time.Now().UTC().Format(time.RFC3339)` 用于 `CreatedAt` 字段

### References

- [Source: _bmad-output/planning-artifacts/epics.md#Story 4.1]
- [Source: _bmad-output/planning-artifacts/epics.md#Epic 4: 字幕校对工作台]
- [Source: _bmad-output/planning-artifacts/architecture.md#API 与通信模式]
- [Source: _bmad-output/planning-artifacts/architecture.md#架构边界]
- [Source: _bmad-output/planning-artifacts/architecture.md#所有 AI 代理必须遵守]
- [Source: backend/internal/api/task_handler.go]
- [Source: backend/internal/api/router.go]
- [Source: backend/internal/api/task_handler_test.go]
- [Source: backend/internal/model/task.go]
- [Source: backend/internal/service/task_service.go]

## Dev Agent Record

### Agent Model Used

claude-sonnet-4-6 (dev-story workflow, 2026-02-24)

### Debug Log References

（无）

### Completion Notes List

- **验证模式执行**：核心实现由 git commit `72b8eb1` 预先完成。逐条 AC 验证全部通过。
- **AC1 ✅**：`GetSubtitles` handler 在 status=transcribed 时返回 `{"data": {"speakers":[...],"subtitles":[...]}}` 200 响应。`TestGetSubtitles_Success` 断言 speakers 数量、ID、subtitles 的 speakerId/text/startTime 字段全部正确。
- **AC2 ✅**：`UpdateSpeakers` handler 解析 speakers JSON、调用 `taskSvc.UpdateTask()` 同步 task.json 和 sync.Map 缓存、返回 200。`TestUpdateSpeakers_Success`（已有）覆盖此路径。
- **AC3 ✅**：`GetSubtitles` 在 status=processing 返回 400 NOT_TRANSCRIBED（已有测试）；新增 `TestGetSubtitles_NotFound` 断言非存在 taskId 返回 404 TASK_NOT_FOUND。
- **架构细节**：`GetSubtitles` 允许 transcribed/generating/completed 三种状态（用户触发视频生成后仍可查看字幕）；`ServeAudio` 端点（Story 4.2 提前实现）已在同一 commit 中完成，无需额外处理。
- **新增测试 2 个**：`TestGetSubtitles_Success` + `TestGetSubtitles_NotFound`，追加至 `task_handler_test.go`。
- **全量回归**：`go test ./...` 10个包全部通过，无回归。

### File List

- `backend/internal/api/task_handler_test.go`（新增 `TestGetSubtitles_Success` + `TestGetSubtitles_NotFound` 两个测试）

## Change Log

- 2026-02-24：Story 4.1 文件由 create-story workflow 创建。核心实现已由 git commit `72b8eb1` 预先完成，dev-story 应以验证模式执行，重点补充 `TestGetSubtitles_Success` 和 `TestGetSubtitles_NotFound`。
- 2026-02-24：dev-story workflow 验证模式执行完毕。全 AC 通过；新增 2 个测试覆盖缺失的 AC1/AC3 路径；`go test ./...` 全部通过。Story 状态更新为 review。
