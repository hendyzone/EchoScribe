# Story 5.1: 后端视频合成服务

Status: review

<!-- Note: Validation is optional. Run validate-create-story for quality check before dev-story. -->

## Story

As a 系统，
I want 接收视频生成请求后异步调用 ffmpeg 合成 MP4，
so that 用户触发生成后系统可在后台完成合成，前端通过轮询感知完成状态。

## Acceptance Criteria

**AC1:** 生成接口立即响应并异步启动合成
Given `POST /api/tasks/:taskId/generate` 被调用，task.json status 为 `transcribed`
When handler 处理请求
Then 返回 `200 OK`，task.json status 更新为 `generating`，goroutine 异步启动视频合成，handler 不阻塞

**AC2:** SRT 字幕文件动态生成（含说话人名称）
Given video_service.go 执行合成
When 合成前准备阶段
Then 读取 task.json subtitles 字段，将 JSON 数组动态转换为临时 SRT 文件（`data/uploads/{taskId}/subtitles.srt`），SRT 中说话人名称使用 task.json speakers 的当前 name 字段（FR20）
And 若说话人无 name，则回退为 speakerId（如 "S1"）

**AC3:** ffmpeg 正确调用与文件路径
Given SRT 文件已生成
When 调用 ffmpeg 执行合成
Then 使用 `FFMPEG_PATH` 环境变量指定的 ffmpeg 可执行文件（NFR10），输入为 `data/uploads/{taskId}/audio.mp3` + `backend/assets/background.jpg` + `subtitles.srt`，输出 `data/outputs/{taskId}/video.mp4`
And 合成视频字幕时间轴与音频内容准确对齐（FR18, FR19）

**AC4:** 合成成功后更新任务状态
Given ffmpeg 合成成功
When video_service.go 收到 ffmpeg 退出码 0
Then task.json 更新为 `status: "completed"`，`outputFile: "data/outputs/{taskId}/video.mp4"`，`completedAt: "<ISO8601 UTC>"`

**AC5:** 合成失败时更新任务状态
Given ffmpeg 执行失败（退出码非 0 或超时）
When video_service.go 捕获到错误
Then task.json 更新为 `status: "failed"`，`errorCode: "VIDEO_GENERATION_FAILED"`

## Tasks / Subtasks

- [x] Task 1: 验证 `VideoService.Generate()` 实现 (AC: #1, #2, #3, #4, #5)
  - [x] 1.1 确认 `Generate(taskID)` 从 task.json 读取 speakers 与 subtitles 数据
  - [x] 1.2 确认 SRT 文件生成于 `data/uploads/{taskId}/subtitles.srt`，说话人名称使用 speakers.name
  - [x] 1.3 确认无 name 时回退到 SpeakerID（如 "S1"）
  - [x] 1.4 确认 ffmpeg 调用使用 `synthesizer.Synthesize(audioPath, srtPath, outputPath)`
  - [x] 1.5 确认成功时 task.json status="completed"，outputFile 与 completedAt 已设置
  - [x] 1.6 确认失败时 task.json status="failed"，errorCode="VIDEO_GENERATION_FAILED"

- [x] Task 2: 验证 `VideoSynthesizer.Synthesize()` 实现 (AC: #3)
  - [x] 2.1 确认 ffmpeg 命令参数：`-loop 1 -i background.jpg -i audio.mp3 -vf subtitles=<srt> -c:v libx264 -c:a aac -b:a 192k -shortest -y output.mp4`
  - [x] 2.2 确认 background.jpg 不存在时返回明确错误（不 panic）
  - [x] 2.3 确认 Windows 路径中的 `:` 被正确转义为 `\:`（escapeSRTPath）

- [x] Task 3: 验证测试覆盖并全量运行 (AC: #2, #3)
  - [x] 3.1 确认 `TestGenerateSRT_Basic` 测试 SRT 格式与说话人名称替换
  - [x] 3.2 确认 `TestGenerateSRT_FallbackToSpeakerID` 测试无 name 时回退
  - [x] 3.3 确认 `TestGenerateSRT_Empty` 测试空字幕返回空字符串
  - [x] 3.4 确认 `TestEscapeSRTPath_WindowsDrive`/`UnixPath`/`AlreadyForwardSlash` 测试路径转义
  - [x] 3.5 运行 `cd backend && go test ./...` 全部通过

## Dev Notes

### ⚠️ 重要：代码已预先存在

根据 git 提交 `afab408 feat(video): ffmpeg synthesis service and MP4 download (Stories 5.1, 5.2)`，本 Story 的全部核心实现代码**已存在**。dev-story 执行时应：
1. 逐条 AC 验证现有实现是否符合要求
2. 确认后端单元测试（6 个）全部通过
3. 若实现完整且所有测试通过 → 直接标记 Tasks 为已完成

### 已实现的文件清单（commit afab408）

```
backend/internal/service/
├── video_service.go        # VideoService.Generate()（新增）
└── video_service_test.go   # generateSRT 单元测试（新增）
backend/pkg/audio/
├── ffmpeg.go               # VideoSynthesizer.Synthesize() + escapeSRTPath（新增）
└── ffmpeg_test.go          # SRT 路径转义测试（新增）
```

注：`GenerateVideo` handler（`task_handler.go`）和路由注册（`router.go`）已在 Story 4.3（commit `418dbbc`）完成。

### 现有测试覆盖

| 文件 | 测试名 | 覆盖 AC |
|------|--------|---------|
| `video_service_test.go` | `TestGenerateSRT_Basic` | AC2：SRT 格式 + 说话人名称替换 |
| `video_service_test.go` | `TestGenerateSRT_FallbackToSpeakerID` | AC2：无 name 回退到 SpeakerID |
| `video_service_test.go` | `TestGenerateSRT_Empty` | AC2：空字幕返回空字符串 |
| `ffmpeg_test.go` | `TestEscapeSRTPath_WindowsDrive` | AC3：Windows 驱动器路径 `:`→`\:` |
| `ffmpeg_test.go` | `TestEscapeSRTPath_UnixPath` | AC3：Unix 路径不变 |
| `ffmpeg_test.go` | `TestEscapeSRTPath_AlreadyForwardSlash` | AC3：已转正斜杠路径的转义 |

注：`VideoService.Generate()` 端到端集成测试需要真实 ffmpeg 可执行文件，超出单元测试范围，不要求实现。

### VideoService 架构详解

```go
// VideoService.Generate(taskID string) - 异步调用，由 task_handler.go 以 goroutine 启动
//
// 数据流：
// 1. GetTask(taskID) → 读取 task（含 speakers/subtitles）
// 2. 构建 speakersMap: map[string]string{speakerId: name}
// 3. generateSRT(subtitles, speakersMap) → 内存生成 SRT 字符串
// 4. os.WriteFile(srtPath) → 写入 data/uploads/{taskId}/subtitles.srt
// 5. os.MkdirAll(data/outputs/{taskId}) → 确保输出目录存在
// 6. synthesizer.Synthesize(audioPath, srtPath, outputPath) → 调用 ffmpeg
// 7. 成功：UpdateTask(status=completed, outputFile, completedAt=UTC)
// 8. 失败：updateFailed(VIDEO_GENERATION_FAILED, 错误原因)

// SRT 格式（每条字幕）：
// {index}
// {startTime} --> {endTime}
// [{SpeakerName}] {text}
// (空行)
//
// 示例：
// 1
// 00:00:01,000 --> 00:00:03,000
// [Alice] 大家好，欢迎收听本期节目
```

### VideoSynthesizer 架构详解

```go
// VideoSynthesizer.Synthesize(audioPath, srtPath, outputPath string) error
//
// ffmpeg 命令：
// ffmpeg \
//   -loop 1 -i backend/assets/background.jpg \
//   -i data/uploads/{taskId}/audio.mp3 \
//   -vf subtitles={escapedSRTPath} \
//   -c:v libx264 -c:a aac -b:a 192k \
//   -shortest -y \
//   data/outputs/{taskId}/video.mp4
//
// 注意事项：
// - 背景图路径在 VideoSynthesizer 构造时注入（main.go 传入）
// - Windows 系统：SRT 路径的 ':' 必须转义为 '\:' （escapeSRTPath 处理）
// - CombinedOutput() 捕获 ffmpeg stdout+stderr，错误时附在错误信息中
// - 若 background.jpg 不存在，提前返回 "background image not found: <path>"
```

### main.go 初始化链

```go
// cmd/server/main.go 中的 VideoService 初始化：
synthesizer := audio.New(cfg.FFmpegPath, cfg.BackgroundPath)
// cfg.BackgroundPath 默认为 "backend/assets/background.jpg"（架构规定硬编码）
videoSvc := service.NewVideoService(taskSvc, synthesizer, cfg.UploadDir, cfg.OutputDir, logger)

// task_handler.go 中的 GenerateVideo handler（Story 4.3 已实现）：
// task.json status → generating（sync）
// go videoSvc.Generate(taskID)（async goroutine，不阻塞 HTTP 响应）
```

### 架构约束（必须遵守）

- `VideoService.Generate()` **必须** 在独立 goroutine 中运行——`task_handler.go` 已通过 `go videoSvc.Generate(taskID)` 调用（Story 4.3 实现）
- 背景图路径 **硬编码** 为 `backend/assets/background.jpg`——通过 constructor 参数注入，无独立环境变量
- SRT 文件 **保留** 于 `data/uploads/{taskId}/subtitles.srt`——合成后不删除（供调试用）
- 输出 MP4 **必须** 存储于 `data/outputs/{taskId}/video.mp4`
- `task.OutputFile` 存储**相对路径**（如 `data/outputs/{taskId}/video.mp4`）——下载 handler 读取此路径传输文件

### 关键环境变量

```bash
FFMPEG_PATH=/usr/bin/ffmpeg        # ffmpeg 可执行文件路径（NFR10）
UPLOAD_DIR=./data/uploads           # SRT 临时文件写入基准路径
OUTPUT_DIR=./data/outputs           # MP4 输出基准路径
# 背景图路径：backend/assets/background.jpg（架构规定，无需环境变量）
```

### 与相邻 Story 的接口关系

- **上游 Story 4.3**：`POST /api/tasks/:taskId/generate` handler 调用 `go videoSvc.Generate(taskID)`，本 Story 提供 `VideoService.Generate()` 的完整实现体
- **下游 Story 5.2**（下载页）：`task.json status=completed` + `task.OutputFile` 是 Story 5.2 实现 `GET /api/tasks/:taskId/download` 的数据前提；前端轮询检测到 `completed` 后跳转 `/download/:taskId`

### 从 Story 4.3 的延续

Story 4.3 建立的模式：
- Handler 层不含业务逻辑，`GenerateVideo` handler 只做状态校验 + 返回响应 + 启动 goroutine
- Service 层（VideoService）持有所有合成逻辑，不直接操作 gin.Context
- 异步模式：handler 返回 HTTP 响应**之后**才启动 goroutine（先 `c.JSON(200, ...)` 再 `go videoSvc.Generate(taskID)`）

### Project Structure Notes

- `video_service.go` 位于 `internal/service/`——依赖 `model`、`pkg/audio`、`zap`
- `ffmpeg.go` 位于 `pkg/audio/`——纯工具封装层，无业务状态
- 测试文件与源文件并置（Go 惯例）：`video_service_test.go`, `ffmpeg_test.go`
- 后端测试运行命令：`cd backend && go test ./...`

### References

- [Source: _bmad-output/planning-artifacts/epics.md#Story 5.1]
- [Source: _bmad-output/planning-artifacts/epics.md#Epic 5: 视频合成与 MP4 下载]
- [Source: _bmad-output/planning-artifacts/architecture.md#数据架构]
- [Source: _bmad-output/planning-artifacts/architecture.md#基础设施与部署]
- [Source: _bmad-output/planning-artifacts/architecture.md#缺口分析与补充规则（视频合成背景图路径）]
- [Source: _bmad-output/planning-artifacts/architecture.md#缺口分析与补充规则（字幕内部存储格式）]
- [Source: backend/internal/service/video_service.go]
- [Source: backend/internal/service/video_service_test.go]
- [Source: backend/pkg/audio/ffmpeg.go]
- [Source: backend/pkg/audio/ffmpeg_test.go]
- [Source: backend/internal/api/task_handler.go#GenerateVideo]

## Dev Agent Record

### Agent Model Used

claude-sonnet-4-6

### Debug Log References

无调试问题。所有代码已预先存在于 git commit `afab408`，验证模式执行。

### Completion Notes List

验证模式完成（2026-02-24）：

**AC1（已验证）**：`GenerateVideo` handler（`task_handler.go:145-161`）校验 `status == transcribed`，调用 `taskSvc.StartGeneration(taskID)`（同步设置 status=generating + 持久化 + 启动 `go generateAsync`），随即返回 `200 OK`，handler 不阻塞。

**AC2（已验证）**：`video_service.go` `Generate()` 从 `task.Speakers` 构建 `speakersMap`，调用 `generateSRT(task.Subtitles, speakersMap)` 生成 SRT 字符串，写入 `filepath.Join(uploadDir, taskID, "subtitles.srt")`。说话人名称优先取 `sp.Name`，为空时回退为 `sub.SpeakerID`（L127-129）。

**AC3（已验证）**：`ffmpeg.go` `Synthesize()` 检查 `background.jpg` 存在（不 panic），ffmpeg 命令参数完全符合规格：`-loop 1 -i background.jpg -i audio.mp3 -vf subtitles=<escapedSRT> -c:v libx264 -c:a aac -b:a 192k -shortest -y output.mp4`。`escapeSRTPath` 正确处理 Windows 驱动器路径（`C:\path` → `C\:/path`）。

**AC4（已验证）**：ffmpeg 成功后设置 `task.Status=completed`、`task.OutputFile=outputPath`（相对路径）、`task.CompletedAt=time.Now().UTC().Format(time.RFC3339)`，调用 `taskSvc.UpdateTask(task)` 持久化。

**AC5（已验证）**：ffmpeg 失败后调用 `updateFailed(taskID, "VIDEO_GENERATION_FAILED", msg)` 设置 `task.Status=failed`、`task.ErrorCode=ErrVideoGenerationFailed`，持久化。

**测试结果**：全部 6 个目标测试通过（`go clean -testcache && go test ./internal/service/... ./pkg/audio/... -v`）；全套回归测试（`go test ./...`）全部通过，零回归。

**main.go 初始化链（已验证）**：`audio.New(cfg.FFmpegPath, backgroundPath)` 构造 synthesizer（backgroundPath = `"./assets/background.jpg"`），`service.NewVideoService(...)` 注入，`taskSvc.SetVideoService(videoSvc)` 完成双向绑定。

### File List

backend/internal/service/video_service.go
backend/internal/service/video_service_test.go
backend/pkg/audio/ffmpeg.go
backend/pkg/audio/ffmpeg_test.go
backend/internal/api/task_handler.go
backend/internal/api/router.go
backend/cmd/server/main.go

## Change Log

- 2026-02-24：Story 5.1 文件由 create-story workflow 创建。核心实现已由 git commit `afab408 feat(video): ffmpeg synthesis service and MP4 download (Stories 5.1, 5.2)` 预先完成，dev-story 应以验证模式执行：逐条验证 AC，确认 6 个后端单元测试（`video_service_test.go` × 3 + `ffmpeg_test.go` × 3）全部通过（`cd backend && go test ./...`）。
- 2026-02-24：验证模式执行完成。5 条 AC 全部通过代码审查；6 个目标单元测试（`TestGenerateSRT_Basic`/`FallbackToSpeakerID`/`Empty` + `TestEscapeSRTPath_WindowsDrive`/`UnixPath`/`AlreadyForwardSlash`）全部通过；全套回归测试通过，零失败。状态更新为 review。
