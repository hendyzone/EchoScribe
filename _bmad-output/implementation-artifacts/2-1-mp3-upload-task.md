# Story 2.1: 后端 MP3 接收与任务创建

Status: review

## Story

As a 系统，
I want 接收用户上传的 MP3 文件并创建持久化任务，
so that 任务生命周期管理有稳固的数据基础，后续转录流程可基于此启动。

## Acceptance Criteria

**AC1:**
Given 用户发送 `POST /api/tasks`（multipart/form-data，含 MP3 文件）
When 文件格式为 MP3 且大小在限制范围内（MAX_UPLOAD_SIZE）
Then 返回 `201 Created`，响应体为 `{"data": {"taskId": "<uuid-v4>", "status": "processing"}}`
And 文件保存至 `data/uploads/{taskId}/audio.mp3`，`data/uploads/{taskId}/task.json` 创建完毕，status 为 `processing`

**AC2:**
Given 用户上传非 MP3 格式文件或超出大小限制
When `POST /api/tasks`
Then 返回 `400 Bad Request`，响应体为 `{"error": {"code": "UPLOAD_TOO_LARGE", "message": "...", "retryable": false}}`

**AC3:**
Given handler 完成任务创建并返回 HTTP 响应
When goroutine 异步处理逻辑启动
Then HTTP handler 立即返回，不阻塞响应线程；task.json 中 taskId 为有效 UUID v4 格式

## Tasks / Subtasks

- [x] Task 1: 安装 uuid 依赖 (AC: #1, #3)
  - [x] 1.1 在 backend/ 运行 `go get github.com/google/uuid`

- [x] Task 2: 实现 task_store.go (AC: #1)
  - [x] 2.1 定义 TaskStore 结构体，包含 sync.Map 和 uploadDir/outputDir 字段
  - [x] 2.2 实现 Save(task) — 写入 task.json，同时更新 sync.Map
  - [x] 2.3 实现 GetByID(taskId) — 优先读 sync.Map，缺失时从文件读取
  - [x] 2.4 实现 New(uploadDir, outputDir) 构造函数，服务启动时扫描已有 task.json 重建缓存

- [x] Task 3: 实现 task_service.go (AC: #1, #3)
  - [x] 3.1 定义 TaskService 结构体（持有 TaskStore 引用）
  - [x] 3.2 实现 CreateTask(file multipart.File, filename string) — 生成 UUID，保存文件，创建 task.json，返回 Task
  - [x] 3.3 实现 processAsync(taskId string) stub — 占位 goroutine，暂不做实际转录（Story 3.2 实现）

- [x] Task 4: 实现 task_handler.go (AC: #1, #2)
  - [x] 4.1 定义 TaskHandler 结构体（持有 TaskService 引用）
  - [x] 4.2 实现 CreateTask handler — 绑定 multipart 文件，校验类型（audio/mpeg 或 .mp3 扩展名），调用 service.CreateTask，响应 201
  - [x] 4.3 文件大小校验：超出 MAX_UPLOAD_SIZE 返回 400 UPLOAD_TOO_LARGE
  - [x] 4.4 在 router.go 注册 POST /api/tasks → handler.CreateTask

- [x] Task 5: 编写测试 (AC: #1, #2, #3)
  - [x] 5.1 task_store_test.go：测试 Save/GetByID，验证文件写入与缓存读取
  - [x] 5.2 task_handler_test.go：测试 POST /api/tasks 成功（201 + taskId + status=processing）
  - [x] 5.3 task_handler_test.go：测试上传非 MP3 返回 400
  - [x] 5.4 运行 `go test ./...` — 全部通过

## Dev Notes

- UUID v4：`github.com/google/uuid` → `uuid.New().String()`
- 文件路径：`{UPLOAD_DIR}/{taskId}/audio.mp3`，`{UPLOAD_DIR}/{taskId}/task.json`
- task.json 字段：taskId, status("processing"), originalFile, createdAt(ISO8601 UTC), speakers:[], subtitles:[]
- goroutine 启动模式：`go service.processAsync(task.TaskID)` — handler 返回 201 后立即异步启动
- MAX_UPLOAD_SIZE 默认 500MB，Gin 需设置 `router.MaxMultipartMemory`（8MB 内存，其余落盘）
- MP3 校验：检查文件名后缀（`.mp3`）或 Content-Type（`audio/mpeg`）
- [Source: architecture.md#数据架构], [Source: epics.md#Story 2.1]

## Dev Agent Record

### Agent Model Used

claude-sonnet-4-6

### Completion Notes List

- 故事文件中所有任务（Task 1-5）的代码在调用 dev-story 时已预先存在，整体架构完整。
- **新增实现 Task 4.3**：`TaskHandler` 增加 `maxUploadSize int64` 字段；`SetupRouter` 新增同名参数并设置 `r.MaxMultipartMemory = 8<<20`；`main.go` 新增 `parseSize()` 函数解析 "500MB" 等字符串为字节数；handler 的 `CreateTask` 在格式校验后增加大小校验，超限返回 400 / `UPLOAD_TOO_LARGE`。
- **新增测试** `TestCreateTask_TooLarge`：使用 10 字节限制验证 400 + `UPLOAD_TOO_LARGE` 响应码。
- `go test ./...` 全部通过，`go build ./...` 编译无错误。
- AC1 ✅：POST /api/tasks 返回 201 + taskId（uuid v4）+ status=processing，文件落盘到 data/uploads/{taskId}/audio.mp3，task.json 同目录创建。
- AC2 ✅：非 MP3 格式返回 400 INVALID_FORMAT；超限返回 400 UPLOAD_TOO_LARGE。
- AC3 ✅：handler 返回 201 后立即 `go s.processAsync(taskId)` 异步启动，不阻塞响应。

### File List

- backend/internal/api/task_handler.go （修改：添加 maxUploadSize 字段、大小校验逻辑）
- backend/internal/api/router.go （修改：添加 maxUploadSize 参数、设置 MaxMultipartMemory）
- backend/internal/api/router_test.go （修改：更新 SetupRouter 调用签名）
- backend/internal/api/task_handler_test.go （修改：更新辅助函数签名、新增 TestCreateTask_TooLarge、setupRouterWithMaxSize）
- backend/cmd/server/main.go （修改：新增 parseSize 函数、传入 maxUploadSize）
- backend/internal/storage/task_store.go （已存在，未修改）
- backend/internal/service/task_service.go （已存在，未修改）
- backend/internal/storage/task_store_test.go （已存在，未修改）

## Change Log

- 2026-02-24：实现 Task 4.3 文件大小校验（UPLOAD_TOO_LARGE），完成 Story 2.1 全部 AC，故事状态更新为 review。