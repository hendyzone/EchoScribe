# Story 1.2: 后端工程初始化与基础中间件

Status: review

<!-- Note: Validation is optional. Run validate-create-story for quality check before dev-story. -->

## Story

As a 开发者，
I want 初始化 Go 后端工程并搭建分层目录结构与基础中间件，
so that 后端服务可本地启动，所有后续功能开发有统一的结构基础和配置框架。

## Acceptance Criteria

**AC1:**
Given 开发者在 `backend/` 目录下执行初始化命令
When `go mod init echoscribe/backend` 并安装 gin、viper、zap、resty/v2
Then 目录结构包含 `cmd/server/main.go`、`internal/api/`、`internal/service/`、`internal/model/`、`internal/storage/`、`internal/scheduler/`、`internal/middleware/`、`pkg/openrouter/`、`pkg/audio/`、`configs/`

**AC2:**
Given 后端工程已初始化
When `go run cmd/server/main.go` 执行
Then 服务在 `SERVER_PORT`（默认 8080）启动成功，控制台打印启动日志

**AC3:**
Given 后端服务已启动
When 调用 `GET /health`
Then 返回 `200 OK`，响应体为 `{"status": "ok"}`

**AC4:**
Given 后端工程已初始化
When 查看 `backend/.env.example`
Then 文件包含所有 9 个环境变量：`SERVER_PORT`、`OPENROUTER_API_KEY`、`UPLOAD_DIR`、`OUTPUT_DIR`、`MAX_UPLOAD_SIZE`、`FFMPEG_PATH`、`API_TIMEOUT_SECONDS`、`CLEANUP_INTERVAL_HOURS`、`FILE_RETENTION_HOURS`

**AC5:**
Given 后端服务已启动
When CORS 中间件生效
Then 开发环境下来自 `http://localhost:5173` 的请求包含正确的 CORS 响应头（Access-Control-Allow-Origin, Access-Control-Allow-Methods, Access-Control-Allow-Headers）

## Tasks / Subtasks

- [x] Task 1: 创建 backend/ 目录并初始化 Go 模块 (AC: #1)
  - [x] 1.1 在项目根目录创建 `backend/` 目录
  - [x] 1.2 在 `backend/` 下运行 `go mod init echoscribe/backend`，确认 Go 版本 ≥ 1.23
  - [x] 1.3 安装依赖：`go get github.com/gin-gonic/gin github.com/spf13/viper go.uber.org/zap github.com/go-resty/resty/v2`
  - [x] 1.4 运行 `go mod tidy` 确保 go.sum 生成正确

- [x] Task 2: 创建完整目录脚手架 (AC: #1)
  - [x] 2.1 创建 `backend/cmd/server/` 目录
  - [x] 2.2 创建 `backend/internal/api/` 目录
  - [x] 2.3 创建 `backend/internal/service/` 目录
  - [x] 2.4 创建 `backend/internal/model/` 目录
  - [x] 2.5 创建 `backend/internal/storage/` 目录
  - [x] 2.6 创建 `backend/internal/scheduler/` 目录
  - [x] 2.7 创建 `backend/internal/middleware/` 目录
  - [x] 2.8 创建 `backend/pkg/openrouter/` 目录
  - [x] 2.9 创建 `backend/pkg/audio/` 目录
  - [x] 2.10 创建 `backend/configs/` 目录
  - [x] 2.11 创建 `backend/assets/` 目录（用于存放 background.jpg，Story 5.1 使用）

- [x] Task 3: 实现 Viper 配置加载 (AC: #2, #4)
  - [x] 3.1 创建 `backend/configs/config.go`，使用 Viper 从 `.env` 文件和环境变量加载配置
  - [x] 3.2 定义 Config 结构体，包含所有 9 个环境变量字段（含类型与默认值）
  - [x] 3.3 创建 `backend/.env.example`，包含全部 9 个环境变量（含注释说明）
  - [x] 3.4 创建 `backend/.env`（本地开发用，不提交 git），内容同 .env.example

- [x] Task 4: 实现三个基础中间件 (AC: #5)
  - [x] 4.1 创建 `backend/internal/middleware/cors.go`，允许 `http://localhost:5173` 跨域访问
  - [x] 4.2 创建 `backend/internal/middleware/logger.go`，使用 zap 记录请求方法、路径、状态码、耗时
  - [x] 4.3 创建 `backend/internal/middleware/recovery.go`，捕获 panic，返回 500，记录 panic 详情日志

- [x] Task 5: 实现路由注册与 health 端点 (AC: #3)
  - [x] 5.1 创建 `backend/internal/api/router.go`，注册中间件与路由（含 GET /health）
  - [x] 5.2 在 router.go 中实现 health handler（内联，返回 `{"status": "ok"}`）
  - [x] 5.3 预留 `/api/tasks` 路由组占位（空路由组，不实现 handler，后续 Story 2.1 填充）

- [x] Task 6: 定义核心数据模型 (AC: #1)
  - [x] 6.1 创建 `backend/internal/model/task.go`，定义 Task、Speaker、Subtitle 结构体
  - [x] 6.2 定义任务状态枚举常量（6 个状态值）
  - [x] 6.3 定义错误码常量（4 个错误码）
  - [x] 6.4 确保所有 JSON tag 使用 camelCase（`taskId`, `createdAt` 等）

- [x] Task 7: 实现服务启动入口 (AC: #2)
  - [x] 7.1 创建 `backend/cmd/server/main.go`，初始化 Viper 配置，构建 Gin Engine
  - [x] 7.2 注册路由（调用 api.SetupRouter），在 SERVER_PORT 启动服务
  - [x] 7.3 使用 zap 打印服务启动日志（含端口号）
  - [x] 7.4 更新项目根目录 `.gitignore`，添加 `backend/.env`、`data/` 等后端忽略规则

- [x] Task 8: 验证与测试 (AC: #2, #3, #5)
  - [x] 8.1 运行 `go run cmd/server/main.go`，验证服务在 8080 端口启动
  - [x] 8.2 执行 `curl http://localhost:8080/health`，验证返回 `{"status":"ok"}`
  - [x] 8.3 执行 `curl -H "Origin: http://localhost:5173" http://localhost:8080/health -v`，验证 CORS 响应头存在
  - [x] 8.4 运行 `go vet ./...` 确保无代码错误
  - [x] 8.5 运行 `go build ./...` 确保所有包可编译

## Dev Notes

### 技术栈版本与约束

- **Go 版本**: ≥ 1.23（Gin v1.x 要求；架构约束）
- **模块名**: `echoscribe/backend`（`go mod init echoscribe/backend`，必须精确匹配）
- **Gin**: `github.com/gin-gonic/gin`（HTTP 框架，路由注册、中间件、请求绑定）
- **Viper**: `github.com/spf13/viper`（配置加载，读取 .env 文件与环境变量）
- **Zap**: `go.uber.org/zap`（结构化日志，替代标准库 log）
- **Resty v2**: `github.com/go-resty/resty/v2`（HTTP 客户端，用于调用 OpenRouter API，本 Story 仅安装，Story 3.1 实际使用）
- **禁止**: 在 Story 1.2 中引入 gorilla/websocket（架构已决定使用 HTTP 轮询，WebSocket 为 Post-MVP）

### 完整目录结构（本 Story 需创建的所有目录与占位文件）

```
backend/
├── cmd/server/
│   └── main.go                  ← 服务启动入口（本 Story 实现）
├── internal/
│   ├── api/
│   │   ├── router.go            ← 路由注册（本 Story 实现）
│   │   └── task_handler.go      ← 占位文件（Story 2.1+ 实现，本 Story 可创建空文件或直接留目录）
│   ├── service/
│   │   ├── task_service.go      ← 占位（Story 2.1）
│   │   ├── transcription_service.go ← 占位（Story 3.2）
│   │   └── video_service.go     ← 占位（Story 5.1）
│   ├── model/
│   │   └── task.go              ← 数据模型（本 Story 实现）
│   ├── storage/
│   │   └── task_store.go        ← 占位（Story 2.1）
│   ├── scheduler/
│   │   └── cleanup.go           ← 占位（Story 6.4）
│   └── middleware/
│       ├── cors.go              ← CORS 中间件（本 Story 实现）
│       ├── logger.go            ← 请求日志中间件（本 Story 实现）
│       └── recovery.go          ← Panic 恢复中间件（本 Story 实现）
├── pkg/
│   ├── openrouter/
│   │   └── client.go            ← 占位（Story 3.1）
│   └── audio/
│       └── ffmpeg.go            ← 占位（Story 5.1）
├── configs/
│   └── config.go                ← Viper 配置加载（本 Story 实现）
├── assets/
│   └── .gitkeep                 ← 保持目录，background.jpg 由 Story 5.1 添加
├── go.mod
├── go.sum
└── .env.example
```

> ⚠️ 占位文件只需包含 `package xxx` 声明，确保 `go build ./...` 通过即可，不要添加实际逻辑。

### Viper 配置实现规范

**`backend/configs/config.go` 必须实现以下精确结构：**

```go
package configs

import (
    "github.com/spf13/viper"
)

type Config struct {
    ServerPort           string `mapstructure:"SERVER_PORT"`
    OpenRouterAPIKey     string `mapstructure:"OPENROUTER_API_KEY"`
    UploadDir            string `mapstructure:"UPLOAD_DIR"`
    OutputDir            string `mapstructure:"OUTPUT_DIR"`
    MaxUploadSize        string `mapstructure:"MAX_UPLOAD_SIZE"`
    FFmpegPath           string `mapstructure:"FFMPEG_PATH"`
    APITimeoutSeconds    int    `mapstructure:"API_TIMEOUT_SECONDS"`
    CleanupIntervalHours int    `mapstructure:"CLEANUP_INTERVAL_HOURS"`
    FileRetentionHours   int    `mapstructure:"FILE_RETENTION_HOURS"`
}

func Load() (*Config, error) {
    viper.SetConfigFile(".env")
    viper.AutomaticEnv()

    // 设置默认值
    viper.SetDefault("SERVER_PORT", "8080")
    viper.SetDefault("UPLOAD_DIR", "./data/uploads")
    viper.SetDefault("OUTPUT_DIR", "./data/outputs")
    viper.SetDefault("MAX_UPLOAD_SIZE", "500MB")
    viper.SetDefault("FFMPEG_PATH", "/usr/bin/ffmpeg")
    viper.SetDefault("API_TIMEOUT_SECONDS", 300)
    viper.SetDefault("CLEANUP_INTERVAL_HOURS", 1)
    viper.SetDefault("FILE_RETENTION_HOURS", 24)

    _ = viper.ReadInConfig() // .env 不存在时不报错，优先读取环境变量

    var cfg Config
    if err := viper.Unmarshal(&cfg); err != nil {
        return nil, err
    }
    return &cfg, nil
}
```

### .env.example 规范

`backend/.env.example` 必须包含全部 9 个环境变量（精确字段名）：

```bash
# 服务端口（默认 8080）
SERVER_PORT=8080

# OpenRouter API Key（必须通过环境变量注入，禁止硬编码）
OPENROUTER_API_KEY=your_openrouter_api_key_here

# 文件存储目录
UPLOAD_DIR=./data/uploads
OUTPUT_DIR=./data/outputs

# 上传文件大小限制
MAX_UPLOAD_SIZE=500MB

# ffmpeg 可执行文件路径（部署时根据服务器环境调整）
FFMPEG_PATH=/usr/bin/ffmpeg

# Gemini API 超时阈值（秒）
API_TIMEOUT_SECONDS=300

# 定时清理间隔（小时）
CLEANUP_INTERVAL_HOURS=1

# 文件保留时长（小时，超过此时限自动删除）
FILE_RETENTION_HOURS=24
```

> ⚠️ 安全提醒：`backend/.env`（含实际密钥）必须加入 .gitignore，禁止提交至代码库（满足 NFR5）

### CORS 中间件实现规范

**`backend/internal/middleware/cors.go`：**

```go
package middleware

import (
    "github.com/gin-gonic/gin"
    "net/http"
)

func CORS() gin.HandlerFunc {
    return func(c *gin.Context) {
        c.Writer.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
        c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
        c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

        if c.Request.Method == http.MethodOptions {
            c.AbortWithStatus(http.StatusNoContent)
            return
        }
        c.Next()
    }
}
```

> ⚠️ 生产环境说明：前端静态文件由同一 Go 服务托管时无跨域问题，CORS 头仅开发阶段（localhost:5173）需要。生产环境可通过环境变量控制允许的 Origin，本 Story 暂时硬编码开发域名。

### Logger 中间件实现规范

**`backend/internal/middleware/logger.go`：**

```go
package middleware

import (
    "time"
    "go.uber.org/zap"
    "github.com/gin-gonic/gin"
)

func Logger(logger *zap.Logger) gin.HandlerFunc {
    return func(c *gin.Context) {
        start := time.Now()
        c.Next()
        logger.Info("http request",
            zap.String("method", c.Request.Method),
            zap.String("path", c.Request.URL.Path),
            zap.Int("status", c.Writer.Status()),
            zap.Duration("latency", time.Since(start)),
        )
    }
}
```

### Recovery 中间件实现规范

**`backend/internal/middleware/recovery.go`：**

```go
package middleware

import (
    "net/http"
    "go.uber.org/zap"
    "github.com/gin-gonic/gin"
)

func Recovery(logger *zap.Logger) gin.HandlerFunc {
    return func(c *gin.Context) {
        defer func() {
            if err := recover(); err != nil {
                logger.Error("panic recovered",
                    zap.Any("error", err),
                    zap.String("path", c.Request.URL.Path),
                )
                c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
                    "error": gin.H{
                        "code":      "INTERNAL_ERROR",
                        "message":   "服务器内部错误",
                        "retryable": false,
                    },
                })
            }
        }()
        c.Next()
    }
}
```

> ⚠️ 错误响应格式必须严格遵守：`{"error": {"code": "...", "message": "...", "retryable": true/false}}`，禁止使用其他格式（架构约束）

### Router 实现规范

**`backend/internal/api/router.go`：**

```go
package api

import (
    "net/http"
    "echoscribe/backend/internal/middleware"
    "github.com/gin-gonic/gin"
    "go.uber.org/zap"
)

func SetupRouter(logger *zap.Logger) *gin.Engine {
    r := gin.New() // 不使用 gin.Default()，手动注册中间件保证顺序

    // 注册中间件（顺序重要：Recovery > Logger > CORS）
    r.Use(middleware.Recovery(logger))
    r.Use(middleware.Logger(logger))
    r.Use(middleware.CORS())

    // Health 端点
    r.GET("/health", func(c *gin.Context) {
        c.JSON(http.StatusOK, gin.H{"status": "ok"})
    })

    // API 路由组（占位，handler 由后续 Story 填充）
    api := r.Group("/api")
    {
        tasks := api.Group("/tasks")
        _ = tasks // Story 2.1+ 添加具体 handler
    }

    return r
}
```

> ⚠️ 使用 `gin.New()` 而非 `gin.Default()`，后者会自动注册 gin 内置的 Logger 和 Recovery，与我们的 zap 中间件冲突

### main.go 实现规范

**`backend/cmd/server/main.go`：**

```go
package main

import (
    "fmt"
    "log"
    "echoscribe/backend/configs"
    "echoscribe/backend/internal/api"
    "go.uber.org/zap"
)

func main() {
    // 加载配置
    cfg, err := configs.Load()
    if err != nil {
        log.Fatalf("配置加载失败: %v", err)
    }

    // 初始化 zap logger
    logger, err := zap.NewProduction()
    if err != nil {
        log.Fatalf("Logger 初始化失败: %v", err)
    }
    defer logger.Sync()

    // 初始化路由
    router := api.SetupRouter(logger)

    // 启动服务
    addr := fmt.Sprintf(":%s", cfg.ServerPort)
    logger.Info("服务启动", zap.String("port", cfg.ServerPort))
    if err := router.Run(addr); err != nil {
        logger.Fatal("服务启动失败", zap.Error(err))
    }
}
```

### Task 数据模型规范

**`backend/internal/model/task.go`：**

```go
package model

// 任务状态枚举（6 个固定值，禁止使用未定义值）
type TaskStatus string

const (
    StatusUploading   TaskStatus = "uploading"
    StatusProcessing  TaskStatus = "processing"
    StatusTranscribed TaskStatus = "transcribed"
    StatusGenerating  TaskStatus = "generating"
    StatusCompleted   TaskStatus = "completed"
    StatusFailed      TaskStatus = "failed"
)

// 错误码枚举（4 个固定值）
type ErrorCode string

const (
    ErrUploadTooLarge        ErrorCode = "UPLOAD_TOO_LARGE"
    ErrTranscriptionFailed   ErrorCode = "TRANSCRIPTION_FAILED"
    ErrTranscriptionTimeout  ErrorCode = "TRANSCRIPTION_TIMEOUT"
    ErrVideoGenerationFailed ErrorCode = "VIDEO_GENERATION_FAILED"
)

// Task 主任务结构体
type Task struct {
    TaskID       string     `json:"taskId"`
    Status       TaskStatus `json:"status"`
    OriginalFile string     `json:"originalFile,omitempty"`
    OutputFile   string     `json:"outputFile,omitempty"`
    Speakers     []Speaker  `json:"speakers,omitempty"`
    Subtitles    []Subtitle `json:"subtitles,omitempty"`
    ErrorCode    ErrorCode  `json:"errorCode,omitempty"`
    ErrorMessage string     `json:"errorMessage,omitempty"`
    CreatedAt    string     `json:"createdAt"`   // ISO 8601 UTC
    CompletedAt  string     `json:"completedAt,omitempty"` // ISO 8601 UTC
}

// Speaker 说话人信息
type Speaker struct {
    ID   string `json:"id"`   // 例："S1", "S2"
    Name string `json:"name"` // 用户设定的显示名称
}

// Subtitle 字幕条目
type Subtitle struct {
    Index     int    `json:"index"`
    SpeakerID string `json:"speakerId"`
    Text      string `json:"text"`
    StartTime string `json:"startTime"` // 格式："HH:MM:SS,mmm"
    EndTime   string `json:"endTime"`   // 格式："HH:MM:SS,mmm"
}
```

> ⚠️ 所有 JSON tag 必须使用 camelCase，禁止 snake_case（架构强制规则）
> ⚠️ 日期时间字段存储 ISO 8601 UTC 格式字符串，禁止 Unix 时间戳或本地时区字符串

### 通用错误响应 Helper

后续所有 handler 必须使用统一的 respondError helper。在 `backend/internal/api/router.go` 或单独的 `backend/internal/api/helpers.go` 中定义（本 Story 可预先创建）：

```go
// respondError 统一错误响应格式
func respondError(c *gin.Context, status int, code, message string, retryable bool) {
    c.JSON(status, gin.H{
        "error": gin.H{
            "code":      code,
            "message":   message,
            "retryable": retryable,
        },
    })
}
```

> ⚠️ 禁止在 handler 中手写不同格式的错误响应——所有错误必须通过 respondError 发出

### 后端异步任务启动模式（本 Story 建立规范，后续 Story 遵循）

```go
// ✅ 正确：HTTP 响应返回后，goroutine 异步执行业务逻辑
func (h *TaskHandler) CreateTask(c *gin.Context) {
    task := h.service.CreateTask(...)
    c.JSON(201, gin.H{"data": task})
    go h.service.ProcessTask(task.TaskID) // 异步，不阻塞响应线程
}

// ❌ 禁止：handler 内同步等待长耗时操作
```

### .gitignore 需补充的后端规则

在项目根目录 `.gitignore` 中添加：

```
# Backend
backend/.env
backend/.env.local
data/
*.exe
backend/echoscribe
```

### 架构分层边界（所有后续 Story 必须严格遵守）

| 层级 | 文件位置 | 职责 | 禁止事项 |
|------|---------|------|---------|
| Handler | `internal/api/` | HTTP 请求绑定、参数校验、返回响应 | 不含业务逻辑、不直接读写文件 |
| Service | `internal/service/` | 业务逻辑、状态转换、goroutine 启动 | 不含 HTTP 细节（gin.Context） |
| Storage | `internal/storage/` | JSON 文件读写、sync.Map 缓存管理 | 单一文件 I/O 入口，其他层不直接操作文件 |
| Pkg | `pkg/` | 外部系统客户端封装 | 不含业务状态、不依赖 internal 包 |

### 环境变量完整说明

| 变量名 | 类型 | 默认值 | 说明 |
|--------|------|--------|------|
| SERVER_PORT | string | 8080 | HTTP 服务监听端口 |
| OPENROUTER_API_KEY | string | — | OpenRouter API 密钥（必须通过环境变量注入，禁止硬编码） |
| UPLOAD_DIR | string | ./data/uploads | 上传文件存储目录 |
| OUTPUT_DIR | string | ./data/outputs | 输出 MP4 存储目录 |
| MAX_UPLOAD_SIZE | string | 500MB | 最大上传文件大小 |
| FFMPEG_PATH | string | /usr/bin/ffmpeg | ffmpeg 可执行文件路径 |
| API_TIMEOUT_SECONDS | int | 300 | Gemini API 调用超时阈值（秒） |
| CLEANUP_INTERVAL_HOURS | int | 1 | 定时清理任务执行间隔（小时） |
| FILE_RETENTION_HOURS | int | 24 | 文件保留时长（小时，超时自动删除） |

### API 响应格式规范（供 health 端点与后续 handler 参考）

```json
// 成功响应（GET /health）
{"status": "ok"}

// 标准成功响应（包装格式，后续 Story 2.1+ 使用）
{"data": {"taskId": "...", "status": "processing"}}

// 错误响应（统一格式，所有错误必须遵循）
{"error": {"code": "UPLOAD_TOO_LARGE", "message": "文件超过大小限制", "retryable": false}}
```

> ⚠️ /health 端点返回裸 `{"status": "ok"}`，不用 `{"data": ...}` 包装（特殊约定）

### Project Structure Notes

**本 Story 在整体项目中的位置：**

```
EchoScribe/
├── frontend/    ← Story 1.1 已完成（Status: review）
├── backend/     ← 本 Story 创建
├── data/        ← 运行时生成，.gitignore 忽略
└── docs/
```

**与已有代码的对齐：**
- 前端 `frontend/src/api/index.js` 已配置 Axios 拦截器，期望后端返回 `{"data": ...}` 或 `{"error": ...}` 格式
- 前端 `VITE_API_BASE_URL=http://localhost:8080`，与后端默认端口 8080 匹配
- Story 1.3 将验证 GET /health 的前后端联调，本 Story 的 /health 端点是其前置条件

**命名检测：不能与前端冲突的要点：**
- Go 函数命名 PascalCase（`SetupRouter`），不会与 Vue 文件命名规范（`AudioPlayer.vue`）产生任何冲突
- JSON 字段 camelCase 与前端 JS 变量命名一致（`taskId`, `createdAt`）

### References

- [Source: _bmad-output/planning-artifacts/epics.md#Story 1.2: 后端工程初始化与基础中间件]
- [Source: _bmad-output/planning-artifacts/architecture.md#后端初始化：Go Modules + Gin]
- [Source: _bmad-output/planning-artifacts/architecture.md#完整项目目录结构]
- [Source: _bmad-output/planning-artifacts/architecture.md#命名模式 — Go 代码命名]
- [Source: _bmad-output/planning-artifacts/architecture.md#结构模式 — 后端目录组织]
- [Source: _bmad-output/planning-artifacts/architecture.md#通信模式 — 后端异步任务启动规范]
- [Source: _bmad-output/planning-artifacts/architecture.md#过程模式 — 后端错误处理]
- [Source: _bmad-output/planning-artifacts/architecture.md#基础设施与部署 — 环境变量规范]
- [Source: _bmad-output/planning-artifacts/architecture.md#认证与安全]
- [Source: _bmad-output/planning-artifacts/architecture.md#API 与通信模式]
- [Source: _bmad-output/planning-artifacts/architecture.md#所有 AI 代理必须遵守]
- [Source: _bmad-output/implementation-artifacts/1-1-frontend-scaffold.md#Tailwind CSS v4 配置说明]

## Previous Story Intelligence

**Story 1.1 关键学习（已完成，Status: review）：**

1. **版本偏差规律**：架构文档写的 create-vue v3.10.2，实际安装为 v3.21.1。同理，本 Story 安装 Go 依赖时请使用 `go get` 获取最新稳定版，不必执着于文档中的特定版本号（go.mod 将自动锁定实际版本）。

2. **工具命令验证**：Story 1.1 中 `npx tailwindcss init -p` 在 Tailwind v4 中不存在，导致需要调整方案。本 Story 注意：`go mod tidy` 和 `go vet ./...` 是标准 Go 工具，行为稳定，可放心使用。

3. **已建立的前端 API 契约**（必须确保后端兼容）：
   - 前端 Axios 拦截器期望成功响应格式：`{"data": ...}`（自动解包）
   - 前端 Axios 拦截器期望错误响应格式：`{"error": {"code": "...", "message": "...", "retryable": true/false}}`
   - **本 Story 的 respondError helper 和后续所有 handler 必须严格遵守此格式**

4. **已创建的文件（后续 Story 需了解）**：
   - `frontend/src/api/index.js` — Axios 实例 + 拦截器（所有 API 调用的统一入口）
   - `frontend/src/api/index.spec.js` — 4 个拦截器单元测试（已通过）
   - `frontend/.env.example` — 含 `VITE_API_BASE_URL=http://localhost:8080`
   - `frontend/src/router/index.js` — 仅含 `/` 路由（ReviewView, DownloadView 待后续 Story 填充）

5. **Tailwind CSS v4 实际安装**（与架构文档偏差，下游 Story 参考）：
   - 安装的是 `@tailwindcss/vite` 而非 `tailwindcss postcss autoprefixer`
   - `main.css` 使用 `@import "tailwindcss";` 而非旧版三条 @tailwind 指令

## Git Intelligence

**最近提交（仅 1 次初始提交）：**

- `c848304` — "Initial commit: EchoScribe project setup"

**分析**：代码库目前仅有初始化提交，无实际代码模式可参考。本 Story 将是首个功能性实现提交。

**建议提交策略**：完成本 Story 后单次提交，提交信息建议参考：
`feat(backend): initialize Go backend scaffold with Gin, Viper, Zap and base middleware`

## Dev Agent Record

### Agent Model Used

claude-sonnet-4-6 (dev-story workflow, 2026-02-24)

### Debug Log References

- 测试文件初始版本引用了不存在的 `ginEngine`/`ginContext` 类型 → 修正为直接使用 `*gin.Engine` 的 `ServeHTTP` 接口，将测试路由通过 `r.GET` 注册

### Completion Notes List

- Go 模块初始化：`echoscribe/backend`，Go 版本符合 ≥1.23 要求
- 实际安装版本：gin v1.11.0、viper v1.21.0、zap v1.27.1、resty/v2 v2.17.2
- 使用 `gin.New()`（非 `gin.Default()`）手动注册中间件，中间件顺序：Recovery → Logger → CORS
- configs/config.go：Viper 加载，`.env` 文件可选，优先读取系统环境变量
- 所有占位文件（task_handler.go、task_service.go 等）包含 `package xxx` 声明确保 `go build ./...` 通过
- respondError helper 已在 router.go 定义，后续所有 handler 必须使用
- 全量测试通过：5 个测试（TestHealthEndpoint、TestCORSHeaders、TestCORSPreflightRequest、TestRecoveryMiddleware、TestDefaultConfig）
- `go build ./...` 通过，`go vet ./...` 无报告
- 根目录 .gitignore 已补充后端忽略规则（backend/.env、data/、二进制产物）

### File List

- `backend/go.mod` (新建：Go 模块声明)
- `backend/go.sum` (新建：依赖校验)
- `backend/cmd/server/main.go` (新建：服务启动入口)
- `backend/internal/api/router.go` (新建：路由注册 + respondError helper)
- `backend/internal/api/task_handler.go` (新建：占位，package api)
- `backend/internal/api/router_test.go` (新建：health、CORS、recovery 测试)
- `backend/internal/service/task_service.go` (新建：占位)
- `backend/internal/service/transcription_service.go` (新建：占位)
- `backend/internal/service/video_service.go` (新建：占位)
- `backend/internal/model/task.go` (新建：Task/Speaker/Subtitle 结构体 + 状态/错误码常量)
- `backend/internal/storage/task_store.go` (新建：占位)
- `backend/internal/scheduler/cleanup.go` (新建：占位)
- `backend/internal/middleware/cors.go` (新建：CORS 中间件)
- `backend/internal/middleware/logger.go` (新建：zap 请求日志中间件)
- `backend/internal/middleware/recovery.go` (新建：Panic 恢复中间件)
- `backend/pkg/openrouter/client.go` (新建：占位)
- `backend/pkg/audio/ffmpeg.go` (新建：占位)
- `backend/configs/config.go` (新建：Viper 配置加载)
- `backend/configs/config_test.go` (新建：默认值测试)
- `backend/assets/.gitkeep` (新建：保持 assets/ 目录)
- `backend/.env.example` (新建：9 个环境变量模板)
- `.gitignore` (修改：添加后端忽略规则 data/、backend/.env 等)

### Change Log

| 日期 | 变更描述 |
|------|---------|
| 2026-02-24 | 故事文件创建（create-story workflow）|
| 2026-02-24 | 实现完成：Go 后端脚手架 + 三个中间件 + /health 端点 + 数据模型 + Viper 配置（dev-story workflow）|
