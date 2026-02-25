# EchoScribe

AI 驱动的音频转录与字幕视频生成平台。上传 MP3，自动识别说话人、生成双语字幕，并合成带字幕的 MP4 视频。

---

## 功能特性

- **AI 转录**：通过 OpenRouter 调用 Gemini 模型，自动识别多说话人（S1、S2…）并生成带时间戳的字幕
- **双语字幕**：每条字幕同时输出原文和中文翻译，格式为 `(原文)\n译文`
- **长音频支持**：自动将音频拆分为 5 分钟片段逐片转录，结果时间戳无缝拼接
- **字幕校对**：转录完成后可在线编辑说话人名称，边播放边核对
- **视频合成**：MP3 + 背景图 + SRT 字幕 → MP4（无背景图时自动生成纯黑背景）
- **自定义选项**：可上传背景图，可选是否在字幕中显示说话人名称
- **自动清理**：文件保留 24 小时后自动删除

---

## 技术栈

| 层 | 技术 |
|----|------|
| 前端 | Vue 3 (Composition API) · Vite · Pinia · Axios · Tailwind CSS |
| 后端 | Go · Gin · go-resty · Viper · zap |
| AI   | OpenRouter → Google Gemini |
| 音视频 | ffmpeg |

---

## 快速开始

### 前置依赖

- [Go 1.22+](https://go.dev/dl/)
- [Node.js 20+](https://nodejs.org/)
- [ffmpeg](https://ffmpeg.org/download.html)（需在系统 PATH 中）
- OpenRouter API Key（[申请地址](https://openrouter.ai/)）

### 后端

```bash
cd backend
cp .env.example .env
# 编辑 .env，填写 OPENROUTER_API_KEY
go mod tidy
go run cmd/server/main.go
# 服务启动在 http://localhost:8080
```

### 前端

```bash
cd frontend
cp .env.example .env
npm install
npm run dev
# 开发服务器启动在 http://localhost:5173
```

---

## 配置说明

### 后端 `backend/.env`

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `SERVER_PORT` | `8080` | HTTP 监听端口 |
| `OPENROUTER_API_KEY` | — | OpenRouter API Key（必填） |
| `OPENROUTER_PROXY` | （空） | 可选代理，支持 `http://`、`https://`、`socks5://` |
| `UPLOAD_DIR` | `./data/uploads` | 上传文件存储目录 |
| `OUTPUT_DIR` | `./data/outputs` | 生成视频存储目录 |
| `MAX_UPLOAD_SIZE` | `500MB` | 最大上传文件大小，支持 KB/MB/GB |
| `FFMPEG_PATH` | `ffmpeg` | ffmpeg 可执行文件路径 |
| `API_TIMEOUT_SECONDS` | `300` | OpenRouter 请求超时（秒） |
| `CLEANUP_INTERVAL_HOURS` | `1` | 定时清理任务执行间隔（小时） |
| `FILE_RETENTION_HOURS` | `24` | 文件保留时长（小时） |

### 前端 `frontend/.env`

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `VITE_API_BASE_URL` | `http://localhost:8080` | 后端 API 地址 |

---

## API 文档

所有接口统一响应格式：

```json
// 成功
{ "data": { ... } }

// 失败
{ "error": { "code": "ERROR_CODE", "message": "描述", "retryable": true } }
```

| 方法 | 路径 | 说明 |
|------|------|------|
| `POST` | `/api/tasks` | 上传 MP3，创建转录任务 |
| `GET` | `/api/tasks/:taskId` | 查询任务状态 |
| `GET` | `/api/tasks/:taskId/subtitles` | 获取转录结果（说话人 + 字幕列表） |
| `PUT` | `/api/tasks/:taskId/speakers` | 更新说话人显示名称 |
| `GET` | `/api/tasks/:taskId/audio` | 获取原始音频文件 |
| `POST` | `/api/tasks/:taskId/background` | 上传背景图片（JPG / PNG） |
| `POST` | `/api/tasks/:taskId/generate` | 触发视频合成，Body: `{"showSpeaker": bool}` |
| `POST` | `/api/tasks/:taskId/retry` | 重试失败的任务 |
| `GET` | `/api/tasks/:taskId/download` | 下载生成的 MP4 |
| `GET` | `/health` | 健康检查 |

### 任务状态流转

```
uploading → processing → transcribed → generating → completed
                              ↓
                            failed ──(retry)──▶ processing
```

---

## 项目结构

```
EchoScribe/
├── backend/
│   ├── cmd/server/main.go          # 入口，依赖注入
│   ├── configs/config.go           # 配置加载（Viper）
│   ├── internal/
│   │   ├── api/                    # HTTP handler + 路由
│   │   ├── model/                  # 数据结构（Task / Speaker / Subtitle）
│   │   ├── service/                # 业务逻辑（转录 / 视频 / 任务）
│   │   ├── storage/                # JSON 文件持久化
│   │   ├── middleware/             # Recovery / Logger / CORS
│   │   └── scheduler/              # 定时清理任务
│   └── pkg/
│       ├── openrouter/             # Gemini API 客户端
│       └── audio/                  # ffmpeg 封装（分片 / 合成）
└── frontend/
    └── src/
        ├── views/                  # UploadView / ReviewView / DownloadView
        ├── components/             # AudioPlayer / SubtitleList / SpeakerEditor
        ├── stores/                 # Pinia（task / subtitle）
        └── api/                    # Axios 封装
```

---

## 使用流程

1. 在首页上传 MP3 文件
2. 等待 AI 转录完成（进度自动刷新）
3. 在校对页面：
   - 播放音频核对字幕内容
   - 编辑说话人名称
   - 可选上传背景图片
   - 可选勾选"在字幕中显示说话人"
4. 点击"生成视频"，等待 MP4 合成完成
5. 下载视频（文件保留 24 小时）

---

## 开发

```bash
# 后端测试
cd backend && go test ./...

# 前端测试
cd frontend && npm run test:unit

# 前端代码检查
cd frontend && npm run lint
```

---

## 注意事项

- 所有状态以 JSON 文件存储，无需数据库
- 文件超过保留期限后由定时任务自动清除，下载前请及时保存
- 如 Gemini 模型存在地区限制，可通过 `OPENROUTER_PROXY` 配置代理
- 长音频（> 5 分钟）会自动拆分处理，单次 API 调用不超过 5 分钟
