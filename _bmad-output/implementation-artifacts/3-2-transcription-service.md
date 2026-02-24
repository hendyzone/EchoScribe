# Story 3.2: 转录服务异步处理与结果持久化

Status: review

<!-- Note: Validation is optional. Run validate-create-story for quality check before dev-story. -->

## Story

As a 系统，
I want 在后台异步调用 Gemini 转录 MP3，将带时间戳的转录结果与说话人标签持久化，
so that 转录完成后前端可通过轮询感知状态变更，并在校对页展示完整结果。

## Acceptance Criteria

**AC1:** 转录成功 — 更新 task.json 为 transcribed 状态
Given `POST /api/tasks` 已创建任务（status: processing），goroutine 已启动
When `transcription_service.go` 调用 OpenRouter 客户端成功获得转录结果
Then task.json 更新为：`status: "transcribed"`，`speakers: [{"id": "S1", "name": "说话人1"}, ...]`，`subtitles: [{index, speakerId, text, startTime, endTime}, ...]`（FR6, FR7, FR8）
And 服务重启后扫描 `data/uploads/` 目录，已完成任务的 task.json 完整可读，不丢失数据（NFR12）

**AC2:** 转录失败 — 更新 task.json 为 failed 状态
Given Gemini API 调用失败（超时或错误）
When transcription_service 捕获到错误
Then task.json 更新为：`status: "failed"`，`errorCode: "TRANSCRIPTION_FAILED"` 或 `"TRANSCRIPTION_TIMEOUT"`，`errorMessage: "<具体原因>"`

**AC3:** 前端轮询响应 transcribed 状态
Given task.json 已更新为 transcribed
When 前端轮询（Story 2.3 实现）检测到 status 变为 `transcribed`
Then useTaskStore 停止轮询，页面跳转至 `/review/:taskId`

**AC4:** 字幕数据结构符合规范
Given 字幕数据结构
When 查看 task.json subtitles 字段
Then 每条字幕含 `index`（整数）、`speakerId`（如 "S1"）、`text`（转录文字）、`startTime`（"HH:MM:SS,mmm"）、`endTime`（"HH:MM:SS,mmm"）

## Tasks / Subtasks

- [x] Task 1: 验证 `internal/service/transcription_service.go` 实现 (AC: #1, #2, #4)
  - [x] 1.1 确认 `Process(taskID)` 方法读取 `{uploadDir}/{taskId}/audio.mp3` 并调用 `client.Transcribe()`
  - [x] 1.2 确认转录成功后将 `openrouter.SpeakerResult[]` 映射为 `model.Speaker[]`，`openrouter.SubtitleResult[]` 映射为 `model.Subtitle[]`
  - [x] 1.3 确认调用 `taskSvc.UpdateTask(task)` 将 `status: "transcribed"` + speakers + subtitles 写入 task.json
  - [x] 1.4 确认错误路径：`ErrTranscriptionTimeout` → `model.ErrTranscriptionTimeout`，其他错误 → `model.ErrTranscriptionFailed`
  - [x] 1.5 确认失败路径调用 `updateFailed(taskID, errCode, msg)` 将 status 设为 `"failed"` 并写入 errorCode/errorMessage/completedAt

- [x] Task 2: 验证 `task_service.go` 的 `processAsync` 集成 (AC: #1)
  - [x] 2.1 确认 `SetTranscriptionService(ts)` 方法存在并正确赋值
  - [x] 2.2 确认 `processAsync(taskID)` 在 `transcriptionSvc != nil` 时调用 `transcriptionSvc.Process(taskID)`
  - [x] 2.3 确认 `CreateTask` 在返回响应后通过 `go s.processAsync(taskID)` 启动异步处理

- [x] Task 3: 验证 `main.go` 集成 (AC: #1)
  - [x] 3.1 确认 OPENROUTER_API_KEY 已配置时，`service.NewTranscriptionService(orClient, taskSvc, cfg.UploadDir, logger)` 被初始化
  - [x] 3.2 确认 `taskSvc.SetTranscriptionService(transcriptionSvc)` 被调用完成服务注入
  - [x] 3.3 确认 key 为空时记录 Warn 日志而不是 panic

- [x] Task 4: 新增 `transcription_service_test.go` 单元测试 (AC: #1, #2, #4)
  - [x] 4.1 测试转录成功：mock openrouter.Client 返回有效 TranscribeResult，断言 task.json status=transcribed、speakers/subtitles 正确写入
  - [x] 4.2 测试 `ErrTranscriptionTimeout`：mock 返回 `openrouter.ErrTranscriptionTimeout`，断言 task.json errorCode="TRANSCRIPTION_TIMEOUT"
  - [x] 4.3 测试 `ErrTranscriptionFailed`：mock 返回 `openrouter.ErrTranscriptionFailed`，断言 task.json errorCode="TRANSCRIPTION_FAILED"
  - [x] 4.4 运行 `go test ./internal/service/...` 全部通过
  - [x] 4.5 运行 `go test ./...` 全部通过，无回归

## Dev Notes

### ⚠️ 重要：代码已预先存在

根据 git 提交 `570f3f7 feat(backend): OpenRouter client and transcription service (Stories 3.1, 3.2)`，本 Story 的核心实现代码**已存在**于代码库中。dev-story 执行时应：
1. 逐条 AC 验证现有实现是否符合要求
2. **关键缺口**：`transcription_service_test.go` 不存在，**必须新增**
3. 若实现完整且所有测试通过 → 直接标记 Tasks 为已完成

### 技术栈

| 层次 | 技术 | 说明 |
|------|------|------|
| 转录服务 | `internal/service/transcription_service.go` | 本 Story 核心文件 |
| OpenRouter 客户端 | `pkg/openrouter/client.go` | Story 3.1 实现，调用 Gemini API |
| 任务服务 | `internal/service/task_service.go` | 通过 `SetTranscriptionService` 注入 |
| 数据持久化 | `internal/storage/task_store.go` | `Save()` 写入 task.json + 更新 sync.Map |
| 日志 | `go.uber.org/zap` | 结构化日志记录转录生命周期事件 |

### 现有文件位置

```
backend/
├── internal/service/
│   ├── transcription_service.go   # 本 Story 核心（已实现）
│   └── task_service.go            # processAsync + SetTranscriptionService（已实现）
├── internal/model/
│   └── task.go                    # Speaker, Subtitle, TaskStatus 等类型定义
├── internal/storage/
│   └── task_store.go              # JSON 持久化
├── pkg/openrouter/
│   └── client.go                  # Transcribe() + TranscribeResult（Story 3.1）
└── cmd/server/
    └── main.go                    # 服务注入逻辑
```

### TranscriptionService 完整实现详解

```go
// TranscriptionService 依赖项：
// - client: *openrouter.Client（Story 3.1）
// - taskSvc: *TaskService（UpdateTask + GetTask）
// - uploadDir: string（音频文件路径基础目录）
// - logger: *zap.Logger

// Process(taskID string) 执行流程：
// 1. 构建 audioPath = filepath.Join(uploadDir, taskID, "audio.mp3")
// 2. result, err := client.Transcribe(audioPath)
// 3a. 成功路径：
//    - 映射 result.Speakers → []model.Speaker（ID + Name）
//    - 映射 result.Subtitles → []model.Subtitle（Index/SpeakerID/Text/StartTime/EndTime）
//    - task.Status = StatusTranscribed
//    - task.Speakers = speakers
//    - task.Subtitles = subtitles
//    - taskSvc.UpdateTask(task) → 写入 task.json
//    - zap.Info("转录完成", taskId, speakersCount, subtitlesCount)
// 3b. 失败路径：
//    - errors.Is(err, ErrTranscriptionTimeout) → errCode = model.ErrTranscriptionTimeout
//    - else → errCode = model.ErrTranscriptionFailed
//    - zap.Error("转录失败", taskId, errorCode, err)
//    - updateFailed(taskID, errCode, err.Error())

// updateFailed(taskID, code, msg) 执行流程：
// 1. task = taskSvc.GetTask(taskID)
// 2. task.Status = StatusFailed
// 3. task.ErrorCode = code
// 4. task.ErrorMessage = msg
// 5. task.CompletedAt = time.Now().UTC().Format(time.RFC3339)
// 6. taskSvc.UpdateTask(task)
```

### task_service.go 集成关键点

```go
// 后构造注入模式（避免循环依赖）：
type TaskService struct {
    store            *storage.TaskStore
    logger           *zap.Logger
    transcriptionSvc *TranscriptionService // set after construction
    videoSvc         *VideoService
}

// main.go 中的注入顺序（关键！）：
taskSvc := service.NewTaskService(store, logger)
// ... 先创建 taskSvc
if cfg.OpenRouterAPIKey != "" {
    orClient := openrouter.New(cfg.OpenRouterAPIKey, cfg.APITimeoutSeconds)
    transcriptionSvc := service.NewTranscriptionService(orClient, taskSvc, cfg.UploadDir, logger)
    taskSvc.SetTranscriptionService(transcriptionSvc) // 后注入
}

// CreateTask 中的异步启动（HTTP 响应后立即返回）：
go s.processAsync(taskID) // ← 不阻塞 HTTP 响应线程（NFR1）
```

### 错误映射规则（已实现）

| OpenRouter 错误 | model.ErrorCode | retryable |
|----------------|-----------------|-----------|
| `ErrTranscriptionTimeout` | `ErrTranscriptionTimeout` | true |
| `ErrTranscriptionFailed` | `ErrTranscriptionFailed` | true |

### task.json 写入后的数据结构（转录成功）

```json
{
  "taskId": "uuid-v4",
  "status": "transcribed",
  "originalFile": "data/uploads/{taskId}/audio.mp3",
  "speakers": [
    {"id": "S1", "name": "说话人1"},
    {"id": "S2", "name": "说话人2"}
  ],
  "subtitles": [
    {
      "index": 1,
      "speakerId": "S1",
      "text": "大家好，欢迎收听本期节目",
      "startTime": "00:00:01,000",
      "endTime": "00:00:03,500"
    }
  ],
  "createdAt": "2026-02-24T10:30:00Z"
}
```

### task.json 写入后的数据结构（转录失败）

```json
{
  "taskId": "uuid-v4",
  "status": "failed",
  "errorCode": "TRANSCRIPTION_FAILED",
  "errorMessage": "<具体错误原因>",
  "completedAt": "2026-02-24T10:35:00Z",
  "createdAt": "2026-02-24T10:30:00Z"
}
```

### 前置 Story 3.1 的关键接口（TranscribeResult 数据结构）

```go
// pkg/openrouter/client.go（Story 3.1 实现）
type TranscribeResult struct {
    Speakers  []SpeakerResult  `json:"speakers"`
    Subtitles []SubtitleResult `json:"subtitles"`
}
type SpeakerResult struct {
    ID   string `json:"id"`   // "S1", "S2"
    Name string `json:"name"` // "说话人1"（默认）
}
type SubtitleResult struct {
    Index     int    `json:"index"`
    SpeakerID string `json:"speakerId"`
    Text      string `json:"text"`
    StartTime string `json:"startTime"` // "HH:MM:SS,mmm"
    EndTime   string `json:"endTime"`
}

// 哨兵错误（errors.Is() 匹配）：
var ErrTranscriptionFailed  = errors.New("transcription failed")
var ErrTranscriptionTimeout = errors.New("transcription timeout")
```

### 来自 Story 3.1 的实施经验

- 测试使用 `httptest.NewServer` 模拟 OpenRouter API，无需真实网络请求
- `errors.Is()` 用于哨兵错误匹配，`errors.As()` 不适用
- `transcription_service_test.go` 需要 mock `*openrouter.Client`，可通过创建接口或使用 `httptest.Server` 模拟
- `task_store` 在测试中应使用临时目录（`os.TempDir()`），测试后清理

### 架构约束（必须遵守）

- `service/` 层只处理业务逻辑，不包含 HTTP 细节
- `TranscriptionService` 不直接操作文件系统，通过 `taskSvc.UpdateTask()` 和 `taskSvc.GetTask()` 访问数据
- 异步 goroutine 内的 panic 会静默失败 — 日志记录关键节点是唯一的可观测性手段
- `pkg/openrouter/client.go` 不依赖 `internal/` 包（避免循环依赖）
- **JSON 字段必须 camelCase**：`speakerId`（非 `speaker_id`），`startTime`（非 `start_time`）
- **时间格式必须 ISO 8601 UTC**：`"2026-02-24T10:30:00Z"`（非本地时区字符串）

### 环境变量（来自 configs/config.go + Viper）

| 环境变量 | 默认值 | 说明 |
|---------|-------|------|
| `OPENROUTER_API_KEY` | 无（必须配置，否则降级） | API 密钥 |
| `API_TIMEOUT_SECONDS` | `300`（5 分钟） | Gemini 请求超时 |
| `UPLOAD_DIR` | `./data/uploads` | 音频文件存储路径 |

### 测试运行命令

```bash
cd backend
go test ./internal/service/... -v        # 仅转录/任务服务测试
go test ./...                             # 全量回归测试
```

### 与后续 Story 的数据接口

本 Story 完成后，task.json 的 subtitles 和 speakers 字段将被以下 Story 消费：
- **Story 4.1**（`GET /api/tasks/:taskId/subtitles`）：直接从 task.json 返回 subtitles + speakers
- **Story 5.1**（视频合成）：读取 subtitles 转换为 SRT 文件，speakers.name 用于字幕显示
- **Story 6.2**（重试）：`RetryTask` 重置状态后再次调用 `processAsync` → `TranscriptionService.Process()`

### Project Structure Notes

- `transcription_service.go` 位于 `internal/service/`（业务逻辑层），与 `task_service.go` 同包
- 后构造注入（`SetTranscriptionService`）是避免 `TaskService` ↔ `TranscriptionService` 循环依赖的架构决策
- 转录服务测试（`transcription_service_test.go`）应在 `internal/service/` 目录下创建（Go 惯例：测试与源码并置）
- 整个异步转录流程由 `task_service.go` 的 `go s.processAsync(taskID)` 触发，`TranscriptionService.Process()` 是纯业务逻辑，不处理 goroutine 管理

### References

- [Source: _bmad-output/planning-artifacts/epics.md#Story 3.2]
- [Source: _bmad-output/planning-artifacts/epics.md#Epic 3: AI 转录与说话人识别]
- [Source: _bmad-output/planning-artifacts/architecture.md#数据架构]
- [Source: _bmad-output/planning-artifacts/architecture.md#服务边界]
- [Source: _bmad-output/planning-artifacts/architecture.md#所有 AI 代理必须遵守]
- [Source: _bmad-output/implementation-artifacts/3-1-openrouter-client.md]
- [Source: backend/internal/service/transcription_service.go]
- [Source: backend/internal/service/task_service.go]
- [Source: backend/internal/model/task.go]
- [Source: backend/pkg/openrouter/client.go]
- [Source: backend/cmd/server/main.go]

## Dev Agent Record

### Agent Model Used

claude-sonnet-4-6 (dev-story workflow, 2026-02-24)

### Debug Log References

（无）

### Completion Notes List

- **验证模式执行**：核心实现代码已由 git commit `570f3f7` 预先完成。逐条 AC 验证通过：AC1/AC2/AC4 全部满足。AC3 依赖前端轮询（Story 2.3 已实现）。
- **AC1 ✅**：`Process()` 成功路径：`client.Transcribe()` → 映射 Speaker/Subtitle → `taskSvc.UpdateTask(task)` 写入 status=transcribed。`TestProcess_Success_UpdatesStatusTranscribed` 通过。
- **AC2 ✅**：失败路径：`errors.Is(err, ErrTranscriptionTimeout)` 精确分流，`updateFailed()` 写入 status=failed + errorCode + errorMessage + completedAt。2个失败场景测试通过。
- **AC4 ✅**：字幕 index/speakerId/text/startTime/endTime 字段均在测试中断言正确映射。
- **接口重构**：为使 `TranscriptionService` 可测试，引入 `Transcriber` 接口。`*openrouter.Client` 自动满足该接口，`main.go` 无需改动。
- **新增测试**：`transcription_service_test.go`（4个测试）：Success、TranscriptionTimeout、TranscriptionFailed、UnknownError 全部通过。
- **额外覆盖**：新增 `TestProcess_UnknownError_FallsBackToTranscriptionFailed` 测试，确保非哨兵错误回退到 `TRANSCRIPTION_FAILED`。
- **全量回归**：`go test ./...` 全部通过，无回归（10个包）。

### File List

- `backend/internal/service/transcription_service.go`（引入 `Transcriber` 接口；`client` 字段类型从 `*openrouter.Client` 改为 `Transcriber`；`NewTranscriptionService` 参数类型同步更新）
- `backend/internal/service/transcription_service_test.go`（新建：4个测试，mock Transcriber，覆盖 AC1/AC2/AC4）

## Change Log

- 2026-02-24：Story 3.2 文件由 create-story workflow 创建。核心实现已由 git commit `570f3f7` 预先完成，dev-story 应以验证模式执行，重点补充 `transcription_service_test.go`。
- 2026-02-24：dev-story workflow 验证模式执行完毕。全 AC 通过；引入 `Transcriber` 接口实现可测试性；新增 `transcription_service_test.go`（4个测试）；`go test ./...` 全部通过。Story 状态更新为 review。
