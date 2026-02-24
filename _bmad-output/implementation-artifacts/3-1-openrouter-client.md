# Story 3.1: OpenRouter API 客户端封装

Status: review

<!-- Note: Validation is optional. Run validate-create-story for quality check before dev-story. -->

## Story

As a 系统，
I want 通过封装好的客户端安全调用 OpenRouter/Gemini API，
so that 转录服务有可靠的 API 集成层，超时、限流、网络错误均有明确处理，不影响主流程。

## Acceptance Criteria

**AC1:** API Key 安全注入
Given 后端启动时读取环境变量
When `OPENROUTER_API_KEY` 已通过环境变量注入
Then `pkg/openrouter/client.go` 使用该 key 构建请求头，代码库中无任何硬编码 key（NFR5）

**AC2:** 超时可配置
Given 客户端发起 API 调用
When 请求超时时间由 `API_TIMEOUT_SECONDS` 环境变量控制
Then 超过配置时限后请求自动中断，返回 `TRANSCRIPTION_TIMEOUT` 错误（NFR9）

**AC3:** 服务端错误处理
Given Gemini API 返回 HTTP 5xx 或网络超时
When 客户端接收到错误响应
Then 返回结构化错误：`{code: "TRANSCRIPTION_FAILED" 或 "TRANSCRIPTION_TIMEOUT", retryable: true}`，不挂起调用方（NFR8）

**AC4:** 限流处理
Given Gemini API 返回限流（429）
When 客户端接收到响应
Then 返回 `{code: "TRANSCRIPTION_FAILED", retryable: true}`，调用方可据此决定重试策略

## Tasks / Subtasks

- [x] Task 1: 创建 `pkg/openrouter/client.go` (AC: #1, #2)
  - [x] 1.1 定义 `Client` 结构体（包含 resty.Client + apiKey 字段）
  - [x] 1.2 实现 `New(apiKey string, timeoutSeconds int) *Client` 构造函数
  - [x] 1.3 配置 resty: BaseURL=`https://openrouter.ai/api/v1`, Timeout, Authorization Bearer header

- [x] Task 2: 实现 `Transcribe(audioPath string) (*TranscribeResult, error)` (AC: #3, #4)
  - [x] 2.1 读取 MP3 文件并 Base64 编码
  - [x] 2.2 构建包含音频 inline data URL 的 Gemini 请求体（model: `google/gemini-flash-1.5`）
  - [x] 2.3 处理 HTTP 429 → 返回 `ErrTranscriptionFailed`
  - [x] 2.4 处理 HTTP 5xx → 返回 `ErrTranscriptionFailed`
  - [x] 2.5 处理网络错误/超时 → 返回 `ErrTranscriptionTimeout`
  - [x] 2.6 解析 JSON 响应为 `TranscribeResult`（含 speakers + subtitles）

- [x] Task 3: 定义返回类型与哨兵错误
  - [x] 3.1 定义 `TranscribeResult`、`SpeakerResult`、`SubtitleResult` 结构体
  - [x] 3.2 定义 `ErrTranscriptionFailed`、`ErrTranscriptionTimeout` 哨兵错误

- [x] Task 4: 在 `main.go` 中集成 (AC: #1)
  - [x] 4.1 从 `cfg.OpenRouterAPIKey` 读取 key，`cfg.APITimeoutSeconds` 读取超时
  - [x] 4.2 若 key 为空则记录 Warn 日志并跳过初始化（降级处理）

## Dev Notes

### ⚠️ 重要：代码已预先存在

根据 git 提交 `570f3f7 feat(backend): OpenRouter client and transcription service (Stories 3.1, 3.2)`，本 Story 的核心实现代码**已存在**于代码库中。dev-story 执行时应：
1. 逐条 AC 验证现有实现是否符合要求
2. 若实现完整且所有测试通过 → 直接标记 Tasks 为已完成
3. 若存在缺口或测试未通过 → 补充实现后再标记完成

### 技术栈

| 层次 | 技术 | 说明 |
|------|------|------|
| HTTP 客户端 | `go-resty/resty/v2` | 封装 HTTP 请求，支持超时、重试配置 |
| 配置加载 | Viper via `configs/config.go` | 从 `.env` 文件或环境变量读取 |
| 日志 | `go.uber.org/zap` | 结构化日志，由上层 TranscriptionService 负责 |
| 编码 | `encoding/base64` 标准库 | 音频文件 Base64 编码后内联传输 |

### 现有文件位置

```
backend/
├── pkg/openrouter/
│   └── client.go               # OpenRouter 客户端（已实现）
├── internal/service/
│   └── transcription_service.go # 调用方（已实现）
├── configs/
│   └── config.go               # Viper 配置加载（已实现）
└── cmd/server/
    └── main.go                  # 服务启动入口（已集成）
```

### 现有实现详解：client.go

```go
package openrouter

// Client 使用 resty 封装 OpenRouter REST API
type Client struct {
    httpClient *resty.Client
    apiKey     string
}

// New 构造函数：通过参数接收 apiKey 和 timeoutSeconds
// ✅ 代码中无硬编码 key，key 由 main.go 从环境变量注入
func New(apiKey string, timeoutSeconds int) *Client

// Transcribe 主调用方法：
// 1. 读取 audioPath 文件
// 2. Base64 编码为内联 data URL（data:audio/mp3;base64,...）
// 3. POST /chat/completions 到 openrouter.ai
// 4. 解析 JSON 响应为 TranscribeResult
func (c *Client) Transcribe(audioPath string) (*TranscribeResult, error)
```

**错误映射规则（已实现）：**
| 错误类型 | 返回错误 | retryable |
|---------|---------|-----------|
| 网络超时/连接失败 | `ErrTranscriptionTimeout` | true |
| HTTP 429（限流） | `ErrTranscriptionFailed` | true |
| HTTP 5xx（服务端错误） | `ErrTranscriptionFailed` | true |
| HTTP 4xx（客户端错误） | `ErrTranscriptionFailed` | — |
| JSON 解析失败 | 普通 error | — |

**使用的 Gemini 模型：** `google/gemini-flash-1.5`
> 注：架构文档提到 `google/gemini-3-flash-preview`，但实际实现使用 `google/gemini-flash-1.5`，以稳定版本为准。

### TranscribeResult 数据结构

```go
type TranscribeResult struct {
    Speakers  []SpeakerResult  `json:"speakers"`
    Subtitles []SubtitleResult `json:"subtitles"`
}

type SpeakerResult struct {
    ID   string `json:"id"`   // 例："S1", "S2"
    Name string `json:"name"` // 例："说话人1"（默认）
}

type SubtitleResult struct {
    Index     int    `json:"index"`
    SpeakerID string `json:"speakerId"`
    Text      string `json:"text"`
    StartTime string `json:"startTime"` // 格式："HH:MM:SS,mmm"
    EndTime   string `json:"endTime"`   // 格式："HH:MM:SS,mmm"
}
```

### Gemini API 调用 Prompt（硬编码）

```
Please transcribe this audio file with the following requirements:
1. Identify and label different speakers as S1, S2, S3, etc.
2. Include accurate timestamps for each subtitle segment
3. Return the result as a JSON object with this exact structure:
{
  "speakers": [{"id": "S1", "name": "说话人1"}, ...],
  "subtitles": [
    {"index": 1, "speakerId": "S1", "text": "...", "startTime": "00:00:01,000", "endTime": "00:00:03,500"},
    ...
  ]
}
Use "HH:MM:SS,mmm" format for timestamps. Return only the JSON object, no markdown.
```

### main.go 集成方式

```go
// 仅在 OPENROUTER_API_KEY 已配置时初始化（降级处理）
if cfg.OpenRouterAPIKey != "" {
    orClient := openrouter.New(cfg.OpenRouterAPIKey, cfg.APITimeoutSeconds)
    transcriptionSvc := service.NewTranscriptionService(orClient, taskSvc, cfg.UploadDir, logger)
    taskSvc.SetTranscriptionService(transcriptionSvc)
} else {
    logger.Warn("OPENROUTER_API_KEY 未配置，转录功能不可用")
}
```

### 环境变量（来自 configs/config.go + Viper）

| 环境变量 | 默认值 | 说明 |
|---------|-------|------|
| `OPENROUTER_API_KEY` | 无（必须配置） | API 密钥，不可硬编码 |
| `API_TIMEOUT_SECONDS` | `300`（5 分钟） | HTTP 请求超时阈值 |

### 架构约束（必须遵守）

- `pkg/` 层是外部系统客户端，**无业务状态**，不直接操作 task.json
- `pkg/openrouter/client.go` 不依赖 `internal/` 包（避免循环依赖）
- 错误类型使用哨兵错误（`fmt.Errorf("...")` 作为包级变量），调用方用 `errors.Is()` 判断
- API Key 仅在 `New()` 构造时设置，不暴露在结构体外部

### 与 TranscriptionService 的接口

TranscriptionService（Story 3.2，`internal/service/transcription_service.go`）是该客户端的唯一调用方：
```go
result, err := s.client.Transcribe(audioPath)
if err != nil {
    errCode := model.ErrTranscriptionFailed
    if errors.Is(err, openrouter.ErrTranscriptionTimeout) {
        errCode = model.ErrTranscriptionTimeout
    }
    // 更新 task.json status → failed
}
```

### 与上游 Epic 2 的数据接口

- **输入**：`data/uploads/{taskId}/audio.mp3`（由 Story 2.1 CreateTask 创建）
- **输出**：`TranscribeResult`（由 Story 3.2 写入 task.json）

### 测试运行命令

```bash
cd backend
go test ./pkg/openrouter/... -v
go test ./...  # 运行全部 Go 测试
```

### Project Structure Notes

- `pkg/openrouter/` 是独立包，无 `internal/` 依赖，可单独测试
- 错误哨兵变量（`ErrTranscriptionFailed`、`ErrTranscriptionTimeout`）定义在同包，调用方通过 `errors.Is()` 匹配
- 音频通过 inline base64 data URL 传输，无需额外文件上传端点
- Prompt 硬编码于 `const transcriptionPrompt`，便于版本管理

### References

- [Source: _bmad-output/planning-artifacts/epics.md#Story 3.1]
- [Source: _bmad-output/planning-artifacts/epics.md#Epic 3: AI 转录与说话人识别]
- [Source: _bmad-output/planning-artifacts/architecture.md#架构边界]
- [Source: _bmad-output/planning-artifacts/architecture.md#所有 AI 代理必须遵守]
- [Source: _bmad-output/planning-artifacts/architecture.md#数据架构]
- [Source: backend/pkg/openrouter/client.go]
- [Source: backend/internal/service/transcription_service.go]
- [Source: backend/configs/config.go]
- [Source: backend/cmd/server/main.go]

## Dev Agent Record

### Agent Model Used

claude-sonnet-4-6 (dev-story workflow, 2026-02-24)

### Debug Log References

（无）

### Completion Notes List

- **検証モードで実行**：コードは git commit `570f3f7` で事前実装済み。各 AC・タスクを逐条検証。
- **AC1 ✅**：`OPENROUTER_API_KEY` → `New(cfg.OpenRouterAPIKey, cfg.APITimeoutSeconds)` で注入。`client.go` にハードコードなし（main.go:61-67）。`TestNew_SetsAuthorizationHeader` 通過。
- **AC2 ✅**：`resty.SetTimeout(time.Duration(timeoutSeconds) * time.Second)` でタイムアウト設定（client.go:22-25）。ネットワークエラー時 `ErrTranscriptionTimeout` 返却（client.go:92-93）。`TestTranscribe_NetworkError_ReturnsTranscriptionTimeout` 通過。
- **AC3 ✅**：HTTP 5xx → `ErrTranscriptionFailed`（client.go:97-99）、ネットワークエラー → `ErrTranscriptionTimeout`（client.go:92-93）。テスト通過。
- **AC4 ✅**：HTTP 429 → `ErrTranscriptionFailed`（client.go:94-96）。`TestTranscribe_RateLimit_ReturnsTranscriptionFailed` 通過。
- **テスト追加**：`pkg/openrouter/client_test.go` を新規作成。11テスト全通過。httptest.Server を使用した完全なユニットテストカバレッジ。
- **全体回帰**：`go test ./...` 全パッケージ通過、回帰なし。

### File List

- `backend/pkg/openrouter/client.go`（OpenRouter 客户端：Client、New、Transcribe、TranscribeResult、哨兵错误）
- `backend/pkg/openrouter/client_test.go`（新規作成：11テスト、httptest.Server で全エラーシナリオカバー）
- `backend/internal/service/transcription_service.go`（調用方：Process、updateFailed）
- `backend/configs/config.go`（Viper 配置：OPENROUTER_API_KEY、API_TIMEOUT_SECONDS）
- `backend/cmd/server/main.go`（初始化集成：key 注入、降级处理）

## Change Log

- 2026-02-24：Story 3.1 文件由 create-story workflow 创建。代码已由 git commit `570f3f7` 预先实现，dev-story 应以验证模式执行。
- 2026-02-24：dev-story workflow 以验证模式执行完毕。全 AC 通过，新增 `client_test.go`（11テスト）。Story 状态更新为 review。
