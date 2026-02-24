# Story 2.1: 后端 MP3 接收与任务创建

Status: ready-for-dev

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

- [ ] Task 1: 安装 uuid 依赖 (AC: #1, #3)
  - [ ] 1.1 在 backend/ 运行 `go get github.com/google/uuid`

- [ ] Task 2: 实现 task_store.go (AC: #1)
  - [ ] 2.1 定义 TaskStore 结构体，包含 sync.Map 和 uploadDir/outputDir 字段
  - [ ] 2.2 实现 Save(task) — 写入 task.json，同时更新 sync.Map
  - [ ] 2.3 实现 GetByID(taskId) — 优先读 sync.Map，缺失时从文件读取
  - [ ] 2.4 实现 New(uploadDir, outputDir) 构造函数，服务启动时扫描已有 task.json 重建缓存

- [ ] Task 3: 实现 task_service.go (AC: #1, #3)
  - [ ] 3.1 定义 TaskService 结构体（持有 TaskStore 引用）
  - [ ] 3.2 实现 CreateTask(file multipart.File, filename string) — 生成 UUID，保存文件，创建 task.json，返回 Task
  - [ ] 3.3 实现 processAsync(taskId string) stub — 占位 goroutine，暂不做实际转录（Story 3.2 实现）

- [ ] Task 4: 实现 task_handler.go (AC: #1, #2)
  - [ ] 4.1 定义 TaskHandler 结构体（持有 TaskService 引用）
  - [ ] 4.2 实现 CreateTask handler — 绑定 multipart 文件，校验类型（audio/mpeg 或 .mp3 扩展名），调用 service.CreateTask，响应 201
  - [ ] 4.3 文件大小校验：超出 MAX_UPLOAD_SIZE 返回 400 UPLOAD_TOO_LARGE
  - [ ] 4.4 在 router.go 注册 POST /api/tasks → handler.CreateTask

- [ ] Task 5: 编写测试 (AC: #1, #2, #3)
  - [ ] 5.1 task_store_test.go：测试 Save/GetByID，验证文件写入与缓存读取
  - [ ] 5.2 task_handler_test.go：测试 POST /api/tasks 成功（201 + taskId + status=processing）
  - [ ] 5.3 task_handler_test.go：测试上传非 MP3 返回 400
  - [ ] 5.4 运行 `go test ./...` — 全部通过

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

{{agent_model_name_version}}

### Completion Notes List

### File List
