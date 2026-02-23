# EchoScribe 技术概要

## 项目概述

EchoScribe 是一个基于 AI 的音视频智能转录平台，支持上传多媒体文件，通过 OpenRouter 调用 `google/gemini-3-flash-preview` 模型直接进行语音识别并生成字幕。

---

## 技术架构

### 整体架构图

```
┌─────────────────────────────────────────────────────┐
│                    用户浏览器                          │
│              (Web 前端 - Vue.js 3)                    ��
└──────────────────┬──────────────────────────────────┘
                   │ HTTP/WebSocket
┌──────────────────▼──────────────────────────────────┐
│              Go 后端服务                              │
│         (Gin框架 + WebSocket)                         │
│  ┌──────────────────────────────────────────────┐   │
│  │  核心模块：                                    │   │
│  │  • 文件上传处理                                │   │
│  │  • 音频提取与预处理                            │   │
│  │  • 任务队列管理                                │   │
│  │  • WebSocket 实时推送                          │   │
│  │  • OpenRouter API 调用                         │   │
│  └──────────────────────────────────────────────┘   │
└──────────┬───────────────────────────────────────────┘
           │
┌──────────▼───────────────────────────────────────────┐
│              外部服务集成                              │
│  ┌──────────────────────────────────────────────┐   │
│  │ OpenRouter API                                │   │
│  │ 模型: google/google/gemini-3-flash-preview             │   │
│  │ 功能: 音频直接转文字（语音识别）               │   │
│  └──────────────────────────────────────────────┘   │
└──────────────────────────────────────────────────────┘
```

---

## 技术栈

### 🌐 前端（Web 端）

| 技术 | 说明 |
|------|------|
| **框架** | Vue.js 3 (Composition API) |
| **构建工具** | Vite |
| **UI 框架** | Tailwind CSS + Headless UI |
| **状态管理** | Pinia |
| **HTTP 客户端** | Axios |
| **实时通信** | WebSocket / Socket.io-client |
| **主要功能** | 文件上传、任务管理、实时进度、字幕展示与导出 |

### 🔧 后端（Go）

| 技术 | 说明 |
|------|------|
| **框架** | Gin Web Framework |
| **WebSocket** | gorilla/websocket |
| **文件处理** | io、multipart、os |
| **音频处理** | 调用 ffmpeg 进行音视频分离 |
| **任务队列** | channel + goroutine 池 或 Asynq |
| **HTTP 客户端** | resty（调用 OpenRouter API） |
| **配置管理** | Viper |
| **日志** | logrus / zap |

### 🤖 外部 AI 服务

| 服务 | 用途 |
|------|------|
| **OpenRouter API** | 调用 `google/gemini-3-flash-preview` 模型直接进行音频 → 文字识别，生成带时间戳的字幕 |

---

## 核心功能模块

### 1️⃣ 文件上传与处理

- 支持格式：mp3、mp4、wav、m4a、webm 等
- 大文件分片上传
- 音视频分离提取（调用 ffmpeg）
- 音频格式转码（如需，转为 MP3/WAV）

### 2️⃣ 语音识别（字幕生成）

- 通过 OpenRouter API 调用 `google/gemini-3-flash-preview` 模型
- 直接上传音频文件进行语音识别
- 返回带时间戳的转录文本
- 输出格式：SRT / VTT / 纯文本

### 3️⃣ 实时进度推送

- WebSocket 推送任务状态
- 状态包括：上传中、处理中、识别中、完成、失败

### 4️⃣ 结果展示与导出

- 在线预览字幕
- 字幕与音频时间轴同步播放
- 导出格式：TXT、SRT、VTT、JSON

---

## 数据流程

```
用户上传文件
    │
    ▼
前端分片上传 ──► Go 后端接收
    │
    ▼
文件保存 + 创建任务记录
    │
    ▼
音频提取 (ffmpeg) ──► 获取纯音频
    │
    ▼
┌──────────────────────┐
│    任务队列处理       │
└──────────────────────┘
    │
    ▼
调用 OpenRouter API
(google/gemini-2.0-flash-exp)
上传音频 + 语音识别提示
    │
    ▼
返回转录文本 + 时间戳
    │
    ▼
解析为字幕格式 (SRT/VTT)
    │
    ▼
保存结果 ──► WebSocket 推送前端
```

---

## OpenRouter API 调用示例

```go
// 伪代码示例
func TranscribeAudio(audioFilePath string) (string, error) {
    client := resty.New()

    // 读取音频文件
    audioData, _ := os.ReadFile(audioFilePath)
    base64Audio := base64.StdEncoding.EncodeToString(audioData)

    // 调用 OpenRouter
    resp, _ := client.R().
        SetHeader("Authorization", "Bearer "+os.Getenv("OPENROUTER_API_KEY")).
        SetHeader("HTTP-Referer", "https://yourapp.com").
        SetBody(map[string]interface{}{
            "model": "google/gemini-3-flash-preview",
            "messages": []map[string]interface{}{
                {
                    "role": "user",
                    "content": []map[string]interface{}{
                        {
                            "type": "text",
                            "text": "请将这段音频转录为文字，并返回带时间戳的SRT格式字幕",
                        },
                        {
                            "type": "image_url",
                            "image_url": map[string]string{
                                "url": "data:audio/mp3;base64," + base64Audio,
                            },
                        },
                    },
                },
            },
        }).
        Post("https://openrouter.ai/api/v1/chat/completions")

    return resp.String(), nil
}
```

---

## 目录结构

```
EchoScribe/
├── backend/                    # Go 后端
│   ├── cmd/
│   │   └── server/
│   │       └── main.go
│   ├── internal/
│   │   ├── api/               # HTTP handlers
│   │   ├── service/           # 业务逻辑
│   │   ├── model/             # 数据模型
│   │   ├── ws/                # WebSocket 处理
│   │   └── middleware/        # 中间件
│   ├── pkg/
│   │   ├── openrouter/        # OpenRouter 客户端
│   │   └── audio/             # 音频处理工具 (ffmpeg)
│   ├── configs/
│   └── go.mod
│
├── frontend/                   # Vue 前端
│   ├── src/
│   │   ├── components/
│   │   ├── views/
│   │   ├── api/
│   │   ├── stores/
│   │   └── utils/
│   ├── public/
│   └── package.json
│
└── docs/                       # 文档
```

---

## 环境变量配置

### 后端 (.env)

```bash
SERVER_PORT=8080
OPENROUTER_API_KEY=your_key_here
UPLOAD_DIR=./uploads
MAX_UPLOAD_SIZE=500MB
FFMPEG_PATH=/usr/bin/ffmpeg
```

### 前端 (.env)

```bash
VITE_API_BASE_URL=http://localhost:8080
VITE_WS_BASE_URL=ws://localhost:8080/ws
```

---

## 快速启动

### 后端

```bash
cd backend
go mod tidy
go run cmd/server/main.go
```

### 前端

```bash
cd frontend
npm install
npm run dev
```

---

## API 端点设计（参考）

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/upload | 上传文件 |
| GET | /api/tasks/:id | 获取任务状态 |
| GET | /api/tasks/:id/result | 获取识别结果 |
| GET | /api/tasks/:id/download/:format | 下载字幕文件 |
| WS | /ws | WebSocket 连接 |

---

## 数据模型（参考）

### Task 任务

```go
type Task struct {
    ID          string    `json:"id"`
    FileName    string    `json:"fileName"`
    Status      string    `json:"status"` // uploading/processing/completed/failed
    Progress    int       `json:"progress"`
    Subtitles   string    `json:"subtitles"`
    CreatedAt   time.Time `json:"createdAt"`
    CompletedAt time.Time `json:"completedAt"`
}
```

---

## 许可证

MIT
