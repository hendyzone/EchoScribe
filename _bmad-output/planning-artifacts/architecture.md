---
stepsCompleted: ['step-01-init', 'step-02-context', 'step-03-starter', 'step-04-decisions', 'step-05-patterns', 'step-06-structure', 'step-07-validation', 'step-08-complete']
lastStep: 8
status: 'complete'
completedAt: '2026-02-24'
inputDocuments:
  - '_bmad-output/planning-artifacts/prd.md'
  - 'docs/TECH_SUMMARY.md'
workflowType: 'architecture'
project_name: 'EchoScribe'
user_name: 'deng'
date: '2026-02-24'
---

# Architecture Decision Document

_This document builds collaboratively through step-by-step discovery. Sections are appended as we work through each architectural decision together._

---

## 项目上下文分析

### 需求概览

**功能需求（27条，6个功能域）：**

- **文件上传与管理**（FR1-FR5）：单 MP3 文件上传、状态反馈、任务自动创建、24h 保留提示、定时清理——架构需要完整的文件生命周期管理机制。

- **AI 转录与说话人识别**（FR6-FR8）：通过 OpenRouter 调用 Gemini 模型进行带时间戳转录及说话人区分——架构需要异步任务处理与外部 API 集成层。

- **任务状态管理**（FR9-FR11）：轮询机制（3-5s）、单会话单任务、多状态流转——任务状态机是核心架构骨干。

- **字幕校对**（FR12-FR17）：音频播放器 + 点击定位 + 说话人命名——前端状态复杂度较高，需要响应式状态管理。

- **视频合成与导出**（FR18-FR22）：ffmpeg 合成 MP3 + 字幕 + 背景图 → MP4，字幕含用户命名的说话人——长耗时异步任务，需队列和进度反馈。

- **错误处理与恢复**（FR23-FR24）：明确失败提示与重试——必须在重试时保持任务状态不丢失。

**非功能需求（13条）：**

- **性能**：上传 1s 内进入等待，校对页 2s 渲染，FCP ≤ 3s，轮询间隔 3-5s
- **安全**：API Key 通过环境变量、文件不直接暴露 URL（后端代理下载）、24h 自动删除
- **集成**：Gemini API 超时/限流需明确错误状态，超时阈值可配置，ffmpeg 路径可配置
- **可靠性**：视频生成成功率 ≥ 95%，重启后已完成任务文件不丢失，定时清理不中断进行中任务

### 规模与复杂度

- **主要技术域**：全栈 Web App + 异步任务处理 + 外部 AI/工具集成
- **复杂度级别**：中等
- **架构组件估算**：~8 个主要组件（上传处理、任务管理、转录服务、校对 API、视频合成、文件存储、定时清理、前端 SPA）

### 技术约束与依赖

- **已定技术栈（棕地）**：Vue3（Composition API）+ Vite + Pinia + Axios + Tailwind CSS；Go + Gin
- **外部 AI 服务**：OpenRouter API（google/gemini-3-flash-preview），受速率限制、超时影响，需健壮的错误处理
- **外部二进制工具**：ffmpeg，须在服务器环境预装，路径可配置
- **文件存储**：本地文件系统持久化（无对象存储）
- **无用户账号**：MVP 阶段无身份验证，无多租户
- **客户端范围**：仅桌面浏览器（Chrome/Edge/Firefox 最新版）
- **PRD vs TECH_SUMMARY 分歧**：PRD 明确为轮询（FR10），TECH_SUMMARY 描述 WebSocket 推送——需在架构阶段做出决策

### 识别的横切关注点

1. **任务状态机**：所有功能均围绕任务生命周期运转，是架构核心
2. **文件生命周期管理**：上传 → 处理中 → 输出 → 24h 后清理，横跨存储、任务管理、调度三个模块
3. **异步长耗时任务**：转录（API 调用）和视频合成（ffmpeg）均为长耗时操作，需任务队列与状态持久化
4. **错误恢复与重试**：API 失败不能丢失任务状态，重试需幂等
5. **安全文件访问**：所有文件访问须经后端代理，不暴露存储路径

---

## 项目脚手架评估

### 主要技术域

全栈 Web App（独立前后端结构）——技术栈已由 PRD 定义（棕地项目），需为前端（Vue3/Vite）和后端（Go/Gin）分别选择初始化方案。

### 目录结构规划

采用单仓库双子目录结构（Monorepo-light）：

```
EchoScribe/
├── frontend/       # Vue3 SPA
├── backend/        # Go REST 服务
└── docs/           # 项目文档
```

### 前端初始化：create-vue（官方脚手架）

**选择理由：** 官方维护、基于 Vite、原生支持 Pinia + Vue Router，是 Vue3 项目的标准初始化方案（create-vue v3.10.2）。

**初始化命令：**

```bash
npm create vue@latest frontend
```

**交互选项（推荐）：**

```
✔ TypeScript?          → No（PRD 未要求，保持 JS）
✔ JSX Support?         → No
✔ Vue Router?          → Yes（路由已在 PRD 中规划）
✔ Pinia?               → Yes（状态管理）
✔ Vitest?              → Yes（单元测试）
✔ ESLint + Prettier?   → Yes（代码规范）
```

**脚手架已提供的架构决策：**

- **构建工具**：Vite（HMR、快速构建）
- **状态管理**：Pinia（官方推荐，代替 Vuex）
- **路由**：Vue Router（SPA 路由，对应 `/`、`/review/:taskId`、`/download/:taskId`）
- **代码规范**：ESLint + Prettier
- **测试基础**：Vitest

**脚手架后需手动添加：**

```bash
cd frontend
npm install -D tailwindcss postcss autoprefixer
npx tailwindcss init -p
npm install axios
```

### 后端初始化：Go Modules + Gin

**选择理由：** Go 标准做法是 `go mod init` 后手动创建包结构，无官方脚手架工具。Gin 要求 Go ≥ 1.23。

**初始化命令：**

```bash
mkdir backend && cd backend
go mod init echoscribe/backend
go get github.com/gin-gonic/gin
go get github.com/gorilla/websocket
go get github.com/spf13/viper
go get go.uber.org/zap
go get github.com/go-resty/resty/v2
```

**包结构规划：**

```
backend/
├── cmd/server/main.go
├── internal/
│   ├── api/          # HTTP handlers
│   ├── service/      # 业务逻辑
│   ├── model/        # 数据模型
│   ├── ws/           # 轮询/推送处理
│   └── middleware/   # 中间件
├── pkg/
│   ├── openrouter/   # OpenRouter 客户端
│   └── audio/        # ffmpeg 封装
├── configs/
└── go.mod
```

**注意：** 项目初始化应作为第一个实现故事执行。

---

## 核心架构决策

### 决策优先级分析

**关键决策（阻断实现）：**
- 任务状态持久化：JSON 文件
- 前后端通信：HTTP 轮询
- 文件上传：简单单次上传（multipart/form-data）

**重要决策（塑造架构）：**
- API 错误处理：结构化 JSON 错误格式（含 code + retryable 字段）
- 文件下载安全：任务 ID（UUID v4）作为访问凭证，后端代理下载
- 部署方式：直接部署（裸机/VPS），Go 单二进制

**延后决策（Post-MVP）：**
- 数据库（SQLite/PostgreSQL）：Phase 2 任务历史列表时引入
- WebSocket 实时推送：Phase 2 用户体验优化时考虑
- 一次性签名下载 URL：Phase 2 用户账号体系落地时演进
- Docker 容器化：团队规模扩大或多环境部署时引入

---

### 数据架构

**决策：JSON 文件持久化任务状态**

- 每个任务创建时，在存储目录生成 `task.json`
- JSON 文件记录：taskId、状态、文件路径、说话人数据、创建时间、完成时间、错误信息
- 内存中维护 `sync.Map` 作为运行时缓存，读取优先走内存，写入同时更新内存和文件
- 服务重启时扫描存储目录，重建内存缓存（仅加载未过期任务）
- 定时清理任务同时删除 JSON 文件和媒体文件

**数据模型：**
```json
{
  "taskId": "uuid-v4",
  "status": "uploading|processing|transcribed|generating|completed|failed",
  "originalFile": "data/uploads/{taskId}/audio.mp3",
  "outputFile": "data/outputs/{taskId}/video.mp4",
  "speakers": [{"id": "S1", "name": "说话人1"}],
  "subtitles": [...],
  "errorCode": "TRANSCRIPTION_FAILED|...",
  "errorMessage": "...",
  "createdAt": "ISO8601",
  "completedAt": "ISO8601"
}
```

**存储目录结构：**
```
data/
├── uploads/{taskId}/
│   ├── audio.mp3
│   └── task.json
└── outputs/{taskId}/
    └── video.mp4
```

---

### 认证与安全

**决策：无认证（MVP）+ 任务 ID 作为访问凭证**

- MVP 阶段无用户身份验证
- 文件访问通过 `/api/tasks/:taskId/download` 端点代理，不暴露文件系统路径（满足 NFR7）
- taskId 使用 UUID v4（122 位随机熵），枚举攻击概率极低
- OpenRouter API Key 通过环境变量注入，绝不硬编码（满足 NFR5）
- 文件 24h 后自动删除（满足 NFR6）

---

### API 与通信模式

**决策：REST API + HTTP 轮询 + 结构化错误格式**

**轮询策略（满足 FR10/NFR3）：**
- 前端在任务创建后，每 3-5s 轮询 `GET /api/tasks/:taskId`
- 任务终态（completed/failed）后前端停止轮询
- 单页面只有一个活跃任务（FR11）

**统一错误响应格式（满足 NFR8）：**
```json
{
  "error": {
    "code": "TRANSCRIPTION_FAILED",
    "message": "Gemini API 暂时不可用，请稍后重试",
    "retryable": true
  }
}
```

**错误码规范：**
- `UPLOAD_TOO_LARGE` — 文件超过大小限制
- `TRANSCRIPTION_FAILED` — Gemini API 调用失败（可重试）
- `TRANSCRIPTION_TIMEOUT` — Gemini API 超时（可重试）
- `VIDEO_GENERATION_FAILED` — ffmpeg 执行失败

**核心 API 端点：**

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/tasks | 上传 MP3，创建任务 |
| GET  | /api/tasks/:taskId | 查询任务状态（轮询） |
| GET  | /api/tasks/:taskId/subtitles | 获取字幕+说话人数据 |
| PUT  | /api/tasks/:taskId/speakers | 更新说话人名称 |
| POST | /api/tasks/:taskId/generate | 触发视频生成 |
| GET  | /api/tasks/:taskId/download | 代理下载 MP4 |
| POST | /api/tasks/:taskId/retry | 重试失败任务 |

---

### 前端架构

**决策：基于 Pinia 的任务状态中心 + 三页面路由**

**路由结构（对应 PRD）：**
- `/` — 上传页（文件选择 + 上传 + 轮询进度）
- `/review/:taskId` — 校对页（音频播放器 + 台词列表 + 说话人命名）
- `/download/:taskId` — 下载页（MP4 下载链接 + 有效期提示）

**Pinia Store 规划：**
- `useTaskStore` — 任务状态、轮询逻辑、错误信息
- `useSubtitleStore` — 字幕数据、说话人映射、校对状态

**轮询实现方式：**
- `useTaskStore` 内使用 `setInterval` 管理轮询生命周期
- 组件 `onUnmounted` 时清除定时器，防止内存泄漏
- 任务终态时自动停止轮询

---

### 基础设施与部署

**决策：直接部署（裸机/VPS）**

- Go 后端编译为单二进制文件
- 前端 `npm run build` 产出静态文件，由 Nginx 或 Go 后端托管
- ffmpeg 在目标服务器预装，路径通过环境变量配置（满足 NFR10）

**环境变量规范：**
```bash
# 后端
SERVER_PORT=8080
OPENROUTER_API_KEY=your_key_here
UPLOAD_DIR=./data/uploads
OUTPUT_DIR=./data/outputs
MAX_UPLOAD_SIZE=500MB
FFMPEG_PATH=/usr/bin/ffmpeg
API_TIMEOUT_SECONDS=300
CLEANUP_INTERVAL_HOURS=1
FILE_RETENTION_HOURS=24

# 前端
VITE_API_BASE_URL=http://localhost:8080
```

**CORS 策略：**
- 开发环境：Gin CORS 中间件允许 `localhost:5173`（Vite 开发服务器）
- 生产环境：前端静态文件由同一 Go 服务托管，无跨域问题

---

### 决策影响分析

**实现顺序建议：**
1. 项目初始化（前后端脚手架）
2. 文件上传 + 任务创建 + JSON 持久化
3. Gemini API 集成 + 转录流程
4. 轮询端点 + 前端状态管理
5. 校对页（字幕展示 + 说话人命名）
6. 视频合成（ffmpeg 集成）
7. 下载端点（后端代理）
8. 错误处理 + 重试机制
9. 定时清理任务

**组件间依赖关系：**
- 任务 JSON 文件是前后端所有操作的单一数据源
- 轮询端点是前端感知任务状态变化的唯一入口
- ffmpeg 路径配置影响本地开发、测试和生产部署三个环境

---

## 实现模式与一致性规则

### 识别的潜在冲突点（6 个）

API 命名、JSON 字段格式、响应包装结构、任务状态值、测试文件位置、错误处理边界

---

### 命名模式

**API 端点命名（复数 + kebab-case）：**
```
✅ POST   /api/tasks
✅ GET    /api/tasks/:taskId
✅ PUT    /api/tasks/:taskId/speakers
✅ POST   /api/tasks/:taskId/generate
❌ 禁止：/api/task（单数）
❌ 禁止：/api/get-task（动词前缀）
```

**JSON 字段命名（camelCase，前端优先）：**
```json
✅ {"taskId": "...", "createdAt": "...", "errorCode": "..."}
❌ 禁止：{"task_id": "...", "created_at": "..."}（snake_case）
```

**Go 代码命名（遵循 Go 惯例）：**
```go
✅ 导出类型：TaskService、TaskHandler、SpeakerInfo
✅ 私有变量：taskID、createdAt
✅ 常量：StatusProcessing、StatusCompleted
❌ 禁止：Task_Service、taskservice
```

**Vue 组件命名：**
```
✅ 文件名：AudioPlayer.vue、SubtitleList.vue（PascalCase）
✅ 模板中使用：<AudioPlayer />、<SubtitleList />
❌ 禁止：audio-player.vue、audioPlayer.vue
```

**任务状态值（固定枚举，小写）：**
```
uploading | processing | transcribed | generating | completed | failed
```

---

### 结构模式

**前端目录组织（按功能域）：**
```
frontend/src/
├── views/           # 页面组件（对应路由）
│   ├── UploadView.vue
│   ├── ReviewView.vue
│   └── DownloadView.vue
├── components/      # 可复用组件
│   ├── AudioPlayer.vue
│   ├── SubtitleList.vue
│   └── SpeakerEditor.vue
├── stores/          # Pinia stores
│   ├── task.js      # useTaskStore
│   └── subtitle.js  # useSubtitleStore
├── api/             # Axios 请求封装（一个文件对应一个资源）
│   └── tasks.js     # 所有 /api/tasks/* 请求
└── utils/           # 纯函数工具
```

**后端目录组织（按职责分层）：**
```
backend/internal/
├── api/             # Handler 层：仅处理 HTTP 请求/响应
├── service/         # 业务逻辑层：不含 HTTP 细节
├── model/           # 数据模型：Task、Speaker、Subtitle
└── middleware/      # 跨切面：CORS、Logger、Recovery
```

**测试文件位置：**
- 前端：与源文件并置，`AudioPlayer.spec.js`（Vitest 默认）
- 后端：与源文件并置，`task_service_test.go`（Go 惯例）

---

### 格式模式

**API 成功响应包装（统一结构）：**
```json
// 单对象
{"data": {"taskId": "...", "status": "processing"}}

// 列表（MVP 暂未使用，为一致性备用）
{"data": [...], "total": 10}
```

**API 错误响应（统一结构）：**
```json
{"error": {"code": "TRANSCRIPTION_FAILED", "message": "...", "retryable": true}}
```

**日期时间格式（ISO 8601，UTC）：**
```
✅ "2026-02-24T10:30:00Z"
❌ 禁止：Unix 时间戳、本地时区字符串
```

**HTTP 状态码使用规范：**
```
200 — 成功（GET、PUT、POST 有返回体）
201 — 资源创建成功（POST /api/tasks）
400 — 客户端参数错误（文件格式、大小超限）
404 — 任务不存在
500 — 服务端错误（Gemini API 失败、ffmpeg 失败）
```

---

### 通信模式

**前端轮询实现规范（useTaskStore）：**
```javascript
// ✅ 正确：在 store action 中管理轮询生命周期
startPolling(taskId) {
  this.pollingTimer = setInterval(async () => {
    await this.fetchTaskStatus(taskId)
    if (['completed', 'failed'].includes(this.status)) {
      this.stopPolling()
    }
  }, 4000)
},
stopPolling() {
  clearInterval(this.pollingTimer)
  this.pollingTimer = null
}
// ❌ 禁止：在 Vue 组件内直接管理 setInterval
```

**后端异步任务启动规范：**
```go
// ✅ 正确：HTTP 响应后用 goroutine 异步执行
func (h *TaskHandler) CreateTask(c *gin.Context) {
    task := h.service.CreateTask(...)
    c.JSON(201, gin.H{"data": task})
    go h.service.ProcessTask(task.ID) // 异步，不阻塞响应
}
```

---

### 过程模式

**前端错误处理（Axios 拦截器集中处理）：**
```javascript
// api/index.js — 统一拦截，转换为业务错误对象
axios.interceptors.response.use(
  res => res.data.data,
  err => {
    const { code, message, retryable } = err.response?.data?.error ?? {}
    return Promise.reject({ code, message, retryable })
  }
)
// ✅ 组件/store 只处理业务逻辑，不处理 HTTP 细节
// ❌ 禁止：在每个请求函数中单独 try/catch HTTP 错误
```

**后端错误处理（统一 helper 函数）：**
```go
// ✅ 使用统一的 respondError helper
func respondError(c *gin.Context, status int, code, message string, retryable bool) {
    c.JSON(status, gin.H{"error": gin.H{
        "code": code, "message": message, "retryable": retryable,
    }})
}
// ❌ 禁止：在 handler 中手写不同格式的错误响应
```

**加载状态命名规范（前端）：**
```javascript
// ✅ 语义化状态名：isUploading、isProcessing、isGenerating
// ❌ 禁止：loading、isLoading（语义不明）
```

---

### 所有 AI 代理必须遵守

- 所有 API 端点使用复数名词，camelCase 路径参数名
- 所有 JSON 字段使用 camelCase
- 任务状态值只能是已定义的 6 个枚举值之一：`uploading | processing | transcribed | generating | completed | failed`
- 所有日期时间使用 ISO 8601 UTC 格式
- 所有 API 响应使用 `{"data": ...}` 或 `{"error": ...}` 包装
- 前端轮询逻辑只能在 `useTaskStore` 中实现，组件不直接管理定时器
- 后端 handler 层不包含业务逻辑，service 层不包含 HTTP 细节

---

## 项目结构与边界

### 完整项目目录结构

```
EchoScribe/
├── .gitignore
├── README.md
│
├── frontend/                          # Vue3 SPA
│   ├── index.html
│   ├── package.json
│   ├── vite.config.js
│   ├── tailwind.config.js
│   ├── postcss.config.js
│   ├── .eslintrc.cjs
│   ├── .prettierrc
│   ├── .env.example
│   ├── public/
│   │   └── favicon.ico
│   └── src/
│       ├── main.js                    # 应用入口
│       ├── App.vue
│       ├── router/
│       │   └── index.js              # Vue Router：3条路由定义
│       ├── views/                     # 页面组件（对应路由）
│       │   ├── UploadView.vue        # / — 上传+轮询进度
│       │   ├── ReviewView.vue        # /review/:taskId — 校对页
│       │   └── DownloadView.vue      # /download/:taskId — 下载页
│       ├── components/               # 可复用UI组件
│       │   ├── AudioPlayer.vue       # 原生audio播放器+进度条
│       │   ├── SubtitleList.vue      # 台词列表容器
│       │   ├── SubtitleItem.vue      # 单条台词（说话人+文本+时间戳）
│       │   ├── SpeakerEditor.vue     # 说话人命名编辑器
│       │   └── UploadProgress.vue    # 上传进度反馈
│       ├── stores/                   # Pinia状态管理
│       │   ├── task.js              # useTaskStore（轮询逻辑在此）
│       │   └── subtitle.js          # useSubtitleStore（字幕+说话人）
│       ├── api/                      # Axios封装
│       │   ├── index.js             # Axios实例+拦截器（统一错误处理）
│       │   └── tasks.js             # 所有/api/tasks/*请求函数
│       ├── utils/
│       │   └── time.js              # 时间戳格式化工具
│       └── assets/
│           └── main.css             # Tailwind CSS入口
│
├── backend/                          # Go REST服务
│   ├── go.mod
│   ├── go.sum
│   ├── .env.example
│   ├── cmd/
│   │   └── server/
│   │       └── main.go              # 服务启动入口
│   ├── internal/
│   │   ├── api/
│   │   │   ├── router.go            # Gin路由注册
│   │   │   └── task_handler.go      # 所有/api/tasks/*处理器
│   │   ├── service/
│   │   │   ├── task_service.go      # 任务生命周期业务逻辑
│   │   │   ├── transcription_service.go  # Gemini转录调用+解析
│   │   │   └── video_service.go     # ffmpeg合成视频业务逻辑
│   │   ├── model/
│   │   │   └── task.go             # Task/Speaker/Subtitle结构体
│   │   ├── storage/
│   │   │   └── task_store.go       # JSON文件持久化+sync.Map缓存
│   │   ├── scheduler/
│   │   │   └── cleanup.go          # 24h定时清理任务
│   │   └── middleware/
│   │       ├── cors.go             # CORS中间件
│   │       ├── logger.go           # 请求日志中间件
│   │       └── recovery.go         # Panic恢复中间件
│   ├── pkg/
│   │   ├── openrouter/
│   │   │   └── client.go           # OpenRouter API客户端
│   │   └── audio/
│   │       └── ffmpeg.go           # ffmpeg命令封装
│   └── configs/
│       └── config.go               # Viper配置加载
│
├── data/                            # 运行时数据（gitignore）
│   ├── uploads/
│   │   └── {taskId}/
│   │       ├── audio.mp3
│   │       └── task.json
│   └── outputs/
│       └── {taskId}/
│           └── video.mp4
│
└── docs/
    └── TECH_SUMMARY.md
```

---

### 架构边界

**API 边界（后端对外）：**

| 方法 | 路径 | Handler | Service |
|------|------|---------|---------|
| POST | /api/tasks | task_handler.go:CreateTask | task_service.go:CreateTask |
| GET  | /api/tasks/:taskId | task_handler.go:GetTask | storage:GetByID |
| GET  | /api/tasks/:taskId/subtitles | task_handler.go:GetSubtitles | storage:GetByID |
| PUT  | /api/tasks/:taskId/speakers | task_handler.go:UpdateSpeakers | task_service.go:UpdateSpeakers |
| POST | /api/tasks/:taskId/generate | task_handler.go:GenerateVideo | video_service.go:Generate |
| GET  | /api/tasks/:taskId/download | task_handler.go:DownloadVideo | （文件流式传输） |
| POST | /api/tasks/:taskId/retry | task_handler.go:RetryTask | task_service.go:Retry |

**组件边界（前端）：**
- `views/` ←→ `stores/`：视图通过 store actions 触发操作，通过 store state 读取数据
- `stores/` ←→ `api/`：store 调用 api 函数，api 层不知道 store 存在
- `components/` ←→ `stores/`：组件可直接读取 store state，事件通过 emit 传给 view
- 轮询生命周期：只在 `useTaskStore` 中管理，组件不持有定时器引用

**服务边界（后端）：**
- `api/` 层：只处理 HTTP 请求/响应、参数绑定、状态码
- `service/` 层：业务逻辑、状态转换、goroutine 启动
- `storage/` 层：JSON 读写、sync.Map 缓存、与文件系统交互
- `pkg/` 层：外部系统客户端（OpenRouter、ffmpeg），无业务状态

**数据边界：**
- `task.json` 是任务的单一数据源（Single Source of Truth）
- `sync.Map` 是运行时只读缓存，以 JSON 文件为准
- Handler 层不直接读写文件，必须通过 `task_store.go`

---

### 需求到结构的映射

| 功能域 | 主要 FR | 前端位置 | 后端位置 |
|--------|---------|---------|---------|
| 文件上传与管理 | FR1-FR5 | UploadView.vue, useTaskStore | task_handler.go, task_service.go, storage/ |
| AI转录与说话人识别 | FR6-FR8 | — | transcription_service.go, pkg/openrouter/ |
| 任务状态管理（轮询） | FR9-FR11 | useTaskStore（setInterval） | task_handler.go:GetTask |
| 字幕校对 | FR12-FR17 | ReviewView.vue, AudioPlayer.vue, SubtitleList.vue, SpeakerEditor.vue, useSubtitleStore | task_handler.go:GetSubtitles/UpdateSpeakers |
| 视频合成与导出 | FR18-FR22 | DownloadView.vue | video_service.go, pkg/audio/ffmpeg.go, task_handler.go:Download |
| 错误处理与恢复 | FR23-FR24 | api/index.js（拦截器）, useTaskStore | middleware/recovery.go, task_service.go:Retry |
| 系统运维 | FR25-FR27 | — | middleware/logger.go, scheduler/cleanup.go, configs/config.go |

---

### 集成点

**内部通信（后端异步流程）：**
```
CreateTask (sync)
  → 创建 task.json (status: uploading)
  → 返回 201 响应
  → go ProcessTask() (async goroutine)
      → 调用 OpenRouter API
      → 更新 task.json (status: transcribed)

GenerateVideo (sync)
  → 更新 task.json (status: generating)
  → 返回 200 响应
  → go GenerateVideo() (async goroutine)
      → 执行 ffmpeg 命令
      → 更新 task.json (status: completed|failed)
```

**外部集成：**
- OpenRouter API（`pkg/openrouter/client.go`）：超时阈值由 `API_TIMEOUT_SECONDS` 控制
- ffmpeg（`pkg/audio/ffmpeg.go`）：路径由 `FFMPEG_PATH` 环境变量控制
- 本地文件系统（`internal/storage/`）：路径由 `UPLOAD_DIR`、`OUTPUT_DIR` 控制

**完整数据流：**
```
用户上传 MP3
  → [前端] POST /api/tasks (multipart/form-data)
  → [后端] 保存 data/uploads/{taskId}/audio.mp3
  → [后端] 创建 task.json (status: processing)，异步启动转录
  → [后端] OpenRouter 返回结果 → 写入字幕到 task.json (status: transcribed)
  → [前端] 轮询检测 transcribed → 跳转 /review/:taskId
  → 用户校对 → PUT speakers → 更新 task.json
  → 用户确认 → POST generate → 异步启动 ffmpeg
  → [后端] ffmpeg 完成 → 写入 data/outputs/{taskId}/video.mp4
              → 更新 task.json (status: completed)
  → [前端] 轮询检测 completed → 跳转 /download/:taskId
  → 用户下载 → GET download → 后端流式传输 MP4
  → [调度器] 每小时扫描，删除超过 24h 的任务目录
```

---

### 开发工作流

**本地开发启动：**
```bash
# 后端
cd backend && go run cmd/server/main.go

# 前端（另一终端）
cd frontend && npm run dev  # 监听 localhost:5173
```

**构建与部署：**
```bash
# 前端构建
cd frontend && npm run build  # 输出到 frontend/dist/

# 后端编译
cd backend && go build -o echoscribe cmd/server/main.go

# 部署：将 echoscribe 二进制 + frontend/dist/ + .env 上传至服务器
```

---

## 架构验证结果

### 一致性验证 ✅

**决策兼容性：**
- Vue3 + Vite + Pinia + Vue Router + Tailwind CSS + Axios：官方推荐组合，无冲突 ✅
- Go + Gin + resty + Viper + zap：成熟生产组合，无版本冲突 ✅
- JSON 文件持久化 + sync.Map：Go 标准库原生支持，无额外依赖 ✅
- HTTP 轮询（4s）+ Gin REST：最简通信模式，无复杂度风险 ✅

**模式一致性：**
- camelCase JSON 字段与 Vue/JS 生态一致 ✅
- Go 导出类型 PascalCase，私有 camelCase（符合 Go 惯例）✅
- API 端点复数命名贯穿所有 7 个端点 ✅
- `{"data":...}` / `{"error":...}` 包装在成功/失败路径均有覆盖 ✅
- `useTaskStore` 独占轮询管理，无泄漏风险 ✅

**结构对齐：**
- `api/` 层与 `service/` 层边界清晰，无业务逻辑泄漏 ✅
- `task_store.go` 是文件 I/O 的唯一入口，其他层不直接操作文件 ✅
- 前端 `api/index.js` 拦截器集中处理 HTTP 错误，上层只处理业务错误 ✅

---

### 需求覆盖验证 ✅

**功能需求覆盖（27/27）：**
- FR1-FR5（上传与管理）：`task_handler.go:CreateTask` + `storage/` + `scheduler/cleanup.go` ✅
- FR6-FR8（AI转录）：`transcription_service.go` + `pkg/openrouter/client.go` ✅
- FR9-FR11（任务状态管理）：`task_handler.go:GetTask` + `useTaskStore:setInterval` ✅
- FR12-FR17（字幕校对）：`ReviewView.vue` + `AudioPlayer.vue` + `SpeakerEditor.vue` + 对应后端端点 ✅
- FR18-FR22（视频合成）：`video_service.go` + `pkg/audio/ffmpeg.go` + `task_handler.go:Download` ✅
- FR23-FR24（错误恢复）：结构化错误格式 + `task_handler.go:RetryTask` ✅
- FR25-FR27（运维）：`middleware/logger.go` + `scheduler/cleanup.go` + `configs/config.go` ✅

**非功能需求覆盖（13/13）：**
- NFR1（上传 1s 入队）：handler 立即返回，goroutine 异步处理 ✅
- NFR2（校对页 2s 渲染）：GET subtitles 从 JSON 文件直接返回完整数据 ✅
- NFR3（3-5s 轮询）：`setInterval(4000)` in useTaskStore ✅
- NFR4（FCP ≤3s）：Vite 构建优化 + Tailwind CSS 按需裁剪 ✅
- NFR5（API Key 环境变量）：`configs/config.go` via Viper ✅
- NFR6（24h 自动删除）：`scheduler/cleanup.go` ✅
- NFR7（不暴露文件路径）：`/api/tasks/:taskId/download` 代理下载 ✅
- NFR8（Gemini 失败明确错误）：结构化错误 + `retryable: true` ✅
- NFR9（超时可配置）：`API_TIMEOUT_SECONDS` 环境变量 ✅
- NFR10（ffmpeg 路径可配置）：`FFMPEG_PATH` 环境变量 ✅
- NFR11（≥95% 视频成功率）：错误处理 + 重试机制覆盖 ✅
- NFR12（重启后文件不丢失）：JSON 文件持久化，非纯内存 ✅
- NFR13（清理不中断进行中任务）：cleanup.go 检查状态后跳过活跃任务（见缺口补充）✅

---

### 实现就绪性验证 ✅

**决策完整性：** 所有关键决策均有版本和理由记录 ✅
**结构完整性：** 具体到每个文件（非占位符），FR 到文件的映射完整 ✅
**模式完整性：** 6 个冲突点全部覆盖，含代码示例 ✅

---

### 缺口分析与补充规则

**重要缺口（已在验证阶段补充）：**

**1. NFR13 清理安全策略**

`scheduler/cleanup.go` 必须遵守以下规则：
- 扫描任务目录时，读取 `task.json` 检查 `status` 字段
- 若 `status` 为 `processing` 或 `generating`，跳过删除
- 极端情况处理：若任务停留在活跃状态超过 2 小时（`createdAt` + 7200s），视为僵尸任务，强制清理

**2. 视频合成背景图路径**

- 默认背景图存放于 `backend/assets/background.jpg`（PRD F14 写死）
- `pkg/audio/ffmpeg.go` 硬编码引用此路径，不需要环境变量配置

**3. 字幕内部存储格式**

字幕以 JSON 数组形式存储在 `task.json` 的 `subtitles` 字段中：

```json
"subtitles": [
  {
    "index": 1,
    "speakerId": "S1",
    "text": "大家好，欢迎收听本期节目",
    "startTime": "00:00:01,000",
    "endTime": "00:00:03,500"
  }
]
```

- `video_service.go` 在调用 ffmpeg 前，将此格式动态转换为临时 SRT 文件
- 临时 SRT 文件生成于 `data/uploads/{taskId}/subtitles.srt`，合成完成后保留（供调试）

---

### 架构完整性检查清单

**✅ 需求分析**
- [x] 项目上下文深入分析
- [x] 规模与复杂度评估（中等，27 FR / 13 NFR）
- [x] 技术约束识别（棕地、ffmpeg 依赖、OpenRouter 限流）
- [x] 横切关注点映射（5 个）

**✅ 架构决策**
- [x] 关键决策含理由记录（6 个决策）
- [x] 技术栈完整规定（前后端全栈）
- [x] 通信模式定义（HTTP 轮询 4s）
- [x] 安全策略覆盖所有 NFR

**✅ 实现模式**
- [x] 命名规范建立（API、JSON、Go、Vue 四个层面）
- [x] 结构模式定义（前后端目录组织）
- [x] 通信模式规范（轮询 + goroutine 异步）
- [x] 过程模式文档化（错误处理、加载状态）

**✅ 项目结构**
- [x] 完整目录结构定义（具体到每个文件）
- [x] 组件边界建立（handler/service/storage/pkg）
- [x] 集成点映射（7 个 API 端点、2 个外部服务）
- [x] 需求到结构映射完整（7 个功能域全覆盖）

---

### 架构就绪性评估

**总体状态：可实现（READY FOR IMPLEMENTATION）**

**信心级别：高**——所有 27 条 FR 和 13 条 NFR 均有架构支撑，无阻断性缺口，3 个重要缺口已在验证阶段补充完整。

**核心优势：**
- 技术选型保守稳健，与 PRD 约定完全一致
- 任务状态机设计清晰（6 个状态），是系统可靠性的基础
- JSON 文件持久化简单有效，满足 NFR12 且零外部依赖
- 分层架构（handler/service/storage/pkg）边界清晰，AI 代理不会产生职责混淆
- 所有 AI 代理强制规则明确（7 条），最大化实现一致性

**未来增强方向（Phase 2）：**
- 引入 SQLite 替代 JSON 文件，支持任务历史列表
- WebSocket 推送替代轮询，提升实时体验
- Docker 容器化，解决 ffmpeg 环境一致性问题
- 用户账号体系 + 一次性签名下载 URL

---

### 实现移交指南

**AI 代理工作准则：**
- 严格遵循所有架构决策，不得自行选择替代方案
- 所有实现模式强制执行，尤其是错误格式和命名规范
- 遇到架构文档未覆盖的情况，遵循最近的相关决策原则
- 本文档是唯一的架构权威来源

**第一个实现优先级：**
```bash
# 步骤 1：前端脚手架
npm create vue@latest frontend
# → 选择：Router=Yes, Pinia=Yes, Vitest=Yes, ESLint+Prettier=Yes, TypeScript=No

# 步骤 2：前端补充依赖
cd frontend
npm install -D tailwindcss postcss autoprefixer && npx tailwindcss init -p
npm install axios

# 步骤 3：后端初始化
mkdir backend && cd backend && go mod init echoscribe/backend

# 步骤 4：后端依赖
go get github.com/gin-gonic/gin github.com/spf13/viper go.uber.org/zap github.com/go-resty/resty/v2
```
