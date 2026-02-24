---
stepsCompleted: ['step-01-validate-prerequisites', 'step-02-design-epics', 'step-03-create-stories', 'step-04-final-validation']
inputDocuments:
  - '_bmad-output/planning-artifacts/prd.md'
  - '_bmad-output/planning-artifacts/architecture.md'
---

# EchoScribe - Epic Breakdown

## Overview

This document provides the complete epic and story breakdown for EchoScribe, decomposing the requirements from the PRD and Architecture requirements into implementable stories.

## Requirements Inventory

### Functional Requirements

FR1: 用户可选择并上传单个 MP3 音频文件
FR2: 用户可在上传过程中查看上传状态反馈
FR3: 系统在文件上传完成后自动创建并启动转录任务
FR4: 用户可在上传页面查看文件保留时限说明（24小时）
FR5: 系统在文件超过保留期限后自动清理相关文件
FR6: 系统可将 MP3 音频转录为带时间戳的文字内容
FR7: 系统可自动识别并区分音频中的不同说话人
FR8: 系统可将转录文字与说话人标签按时间顺序关联输出
FR9: 用户可查看当前任务处理状态（处理中 / 转录完成 / 生成完成 / 失败）
FR10: 系统通过轮询机制向前端持续更新任务状态
FR11: 系统在同一会话中仅处理单个任务
FR12: 用户可在校对页面播放原始 MP3 音频（播放 / 暂停 / 进度拖拽）
FR13: 用户可查看与音频时间轴对应的完整台词列表，含说话人标签与时间戳
FR14: 用户可点击任意台词条目使音频跳转至对应时间点
FR15: 用户可修改任意说话人的显示名称
FR16: 用户可跳过校对步骤直接触发视频生成
FR17: 用户可在完成校对后确认并触发视频生成
FR18: 系统可将 MP3 音频、字幕数据与默认背景图合成为 MP4 视频文件
FR19: 合成视频的字幕时间轴与音频内容保持准确对齐
FR20: 合成视频的字幕显示用户设定的说话人名称
FR21: 用户可下载系统生成的 MP4 视频文件
FR22: 系统向用户展示 MP4 下载链接及文件有效期提示
FR23: 系统在转录或视频生成失败时向用户展示明确失败提示
FR24: 用户可在任务失败后触发重试，重新发起处理流程
FR25: 系统记录任务处理过程中的关键操作与错误日志
FR26: 系统支持通过环境变量配置 API 密钥、存储路径等运行参数
FR27: 系统支持定时批量清理过期文件

### NonFunctional Requirements

NFR1: 文件上传请求在用户操作后 1 秒内进入等待处理状态
NFR2: 校对页面在转录完成后 2 秒内完成渲染，展示完整台词列表
NFR3: 前端轮询间隔 3-5 秒
NFR4: 首屏加载时间（FCP）在普通宽带环境下不超过 3 秒
NFR5: OpenRouter API Key 通过环境变量注入，不硬编码于代码库
NFR6: 用户上传的音频文件及生成的 MP4 在 24 小时后自动删除
NFR7: 文件存储路径不直接暴露于 URL，下载通过后端转发
NFR8: Gemini API 调用失败时（超时、限流、网络错误）返回明确错误状态，不挂起任务
NFR9: API 调用超时阈值可通过配置文件设定
NFR10: ffmpeg 可执行路径通过环境变量配置，支持不同部署环境
NFR11: 正常服务条件下，视频生成成功率 ≥ 95%
NFR12: 服务重启后，已完成任务的文件不丢失（文件系统持久化）
NFR13: 定时清理任务不中断正在进行的转录或生成任务

### Additional Requirements

- 【架构-初始化】项目初始化作为第一个实现故事：前端使用 `npm create vue@latest`（含 Router/Pinia/Vitest/ESLint+Prettier，不含 TypeScript），后端使用 `go mod init echoscribe/backend` + Gin 等依赖，单仓库双子目录结构（frontend/ + backend/）
- 【架构-数据模型】任务状态机 6 个枚举值：`uploading | processing | transcribed | generating | completed | failed`；任务状态以 JSON 文件（task.json）持久化，内存 sync.Map 作为运行时读取缓存
- 【架构-通信】前端轮询固定间隔 4000ms，轮询生命周期仅在 useTaskStore 中管理（setInterval/clearInterval），组件不直接持有定时器
- 【架构-错误格式】所有 API 错误响应统一格式：`{"error": {"code": "...", "message": "...", "retryable": true/false}}`；定义错误码：UPLOAD_TOO_LARGE、TRANSCRIPTION_FAILED、TRANSCRIPTION_TIMEOUT、VIDEO_GENERATION_FAILED
- 【架构-安全下载】文件访问通过 `/api/tasks/:taskId/download` 后端代理，taskId 使用 UUID v4（122 位随机熵），不暴露文件系统路径
- 【架构-后端异步】handler 返回 HTTP 响应后立即启动 goroutine 异步执行转录或视频合成，不阻塞响应线程
- 【架构-背景图】默认背景图硬编码路径 `backend/assets/background.jpg`，ffmpeg.go 直接引用，无需环境变量配置（对应 PRD F14）
- 【架构-字幕格式】字幕以 JSON 数组形式存储在 task.json 的 subtitles 字段；视频合成前动态转换为临时 SRT 文件（data/uploads/{taskId}/subtitles.srt）
- 【架构-清理策略】定时清理需读取 task.json 检查 status，跳过 processing/generating 状态任务；创建超过 2 小时仍处于活跃状态的任务视为僵尸任务，强制清理
- 【架构-前端错误处理】Axios 拦截器在 api/index.js 集中处理 HTTP 错误，转换为业务错误对象；组件和 store 只处理业务逻辑，不处理 HTTP 细节
- 【架构-环境变量】后端环境变量：SERVER_PORT、OPENROUTER_API_KEY、UPLOAD_DIR、OUTPUT_DIR、MAX_UPLOAD_SIZE、FFMPEG_PATH、API_TIMEOUT_SECONDS、CLEANUP_INTERVAL_HOURS、FILE_RETENTION_HOURS；前端：VITE_API_BASE_URL

### FR Coverage Map

FR1: Epic 2 - 单 MP3 文件上传
FR2: Epic 2 - 上传状态反馈
FR3: Epic 2 - 上传完成后自动创建并启动转录任务
FR4: Epic 2 - 上传页展示 24h 数据保留提示
FR5: Epic 6 - 系统自动清理超期文件
FR6: Epic 3 - AI 将音频转录为带时间戳文字
FR7: Epic 3 - AI 自动识别并区分说话人
FR8: Epic 3 - 转录文字与说话人标签按时间关联输出
FR9: Epic 2 - 用户可查看任务处理状态
FR10: Epic 2 - 前端轮询机制持续更新任务状态
FR11: Epic 2 - 单会话仅处理单个任务
FR12: Epic 4 - 校对页音频播放（播放/暂停/进度拖拽）
FR13: Epic 4 - 台词列表含说话人标签与时间戳
FR14: Epic 4 - 点击台词跳转对应音频时间点
FR15: Epic 4 - 修改说话人显示名称
FR16: Epic 4 - 跳过校对直接触发视频生成
FR17: Epic 4 - 确认校对后触发视频生成
FR18: Epic 5 - MP3 + 字幕 + 背景图合成 MP4
FR19: Epic 5 - 字幕时间轴与音频准确对齐
FR20: Epic 5 - 字幕显示用户设定的说话人名称
FR21: Epic 5 - 用户下载生成的 MP4 文件
FR22: Epic 5 - 展示下载链接及文件有效期提示
FR23: Epic 6 - 转录或视频生成失败时展示明确提示
FR24: Epic 6 - 任务失败后支持重试
FR25: Epic 6 - 记录关键操作与错误日志
FR26: Epic 1 - 通过环境变量配置 API 密钥与存储路径
FR27: Epic 6 - 定时批量清理过期文件

## Epic List

### Epic 1: 项目初始化与基础架构搭建
建立前后端可运行工程基础：create-vue 脚手架（含 Router/Pinia/Vitest/ESLint+Prettier）+ Tailwind CSS + Axios；Go 后端 go mod init + Gin/Viper/Zap 依赖；单仓库 frontend/ + backend/ 目录结构；CORS/Logger/Recovery 中间件注册；.env.example 环境变量模板；开发者可在本地成功启动前后端服务并互通。
**FRs covered:** FR26

### Epic 2: MP3 上传与任务状态管理
用户可在上传页选择并上传单个 MP3 文件，查看 24h 数据保留提示，上传完成后系统自动创建任务并通过前端轮询（4s间隔）实时感知任务状态（处理中/转录完成/失败），单会话同一时刻只处理一个任务。
**FRs covered:** FR1, FR2, FR3, FR4, FR9, FR10, FR11
**NFRs addressed:** NFR1, NFR3, NFR4, NFR7

### Epic 3: AI 转录与说话人识别
系统通过 OpenRouter 调用 Gemini API 对上传的 MP3 进行带时间戳转录，自动识别并区分多位说话人，将转录文字与说话人标签按时间顺序持久化到 task.json；前端轮询检测到 transcribed 状态后跳转校对页。
**FRs covered:** FR6, FR7, FR8
**NFRs addressed:** NFR5, NFR8, NFR9, NFR12

### Epic 4: 字幕校对工作台
用户在校对页可播放原始 MP3（播放/暂停/进度拖拽），查看与音频时间轴对应的完整台词列表（含说话人标签与时间戳），点击台词条目跳转音频时间点，修改任意说话人显示名称，选择跳过校对或确认校对后触发视频生成。
**FRs covered:** FR12, FR13, FR14, FR15, FR16, FR17
**NFRs addressed:** NFR2

### Epic 5: 视频合成与 MP4 下载
用户触发生成后，系统调用 ffmpeg 将 MP3 + 字幕数据（动态转换为 SRT）+ 默认背景图合成 MP4，字幕时间轴与音频精确对齐、显示用户设定的说话人名称；合成完成后提供下载链接与 24h 有效期提示，用户可下载 MP4。
**FRs covered:** FR18, FR19, FR20, FR21, FR22
**NFRs addressed:** NFR10, NFR11

### Epic 6: 错误处理、重试与系统运维
系统在转录或视频生成失败时展示明确错误提示（含结构化错误码），用户可一键重试重新发起处理流程；系统记录关键操作与错误日志供运维监控；定时清理任务安全删除超过 24h 的过期文件（跳过活跃任务，超 2h 僵尸任务强制清理）。
**FRs covered:** FR5, FR23, FR24, FR25, FR27
**NFRs addressed:** NFR6, NFR13

---

## Epic 1: 项目初始化与基础架构搭建

建立前后端可运行工程基础，开发者可在本地成功启动并互通，为所有后续功能开发提供统一结构基础与配置框架。

### Story 1.1: 前端工程脚手架搭建

As a 开发者，
I want 初始化 Vue3 前端工程并配置 Tailwind CSS 与 Axios，
So that 前端开发环境可立即投入使用，团队成员 `npm run dev` 即可看到运行中的应用。

**Acceptance Criteria:**

**Given** 开发者在项目根目录下执行脚手架命令
**When** `npm create vue@latest frontend`（选择 Router=Yes, Pinia=Yes, Vitest=Yes, ESLint+Prettier=Yes, TypeScript=No）并安装 Tailwind CSS、Axios
**Then** `frontend/` 目录包含 `src/views/`、`src/stores/`、`src/api/`、`src/components/`、`src/utils/` 子目录
**And** `npm run dev` 启动成功，浏览器访问 `localhost:5173` 可看到 Vue 默认页面

**Given** 前端工程已初始化
**When** 查看 `frontend/src/api/index.js`
**Then** 文件存在，包含 Axios 实例创建及响应拦截器（统一处理 `{"error": {...}}` 格式），拦截器将 HTTP 错误转换为业务错误对象 `{code, message, retryable}`

**Given** 前端工程已初始化
**When** 查看 `frontend/.env.example`
**Then** 文件存在，包含 `VITE_API_BASE_URL=http://localhost:8080` 配置项

### Story 1.2: 后端工程初始化与基础中间件

As a 开发者，
I want 初始化 Go 后端工程并搭建分层目录结构与基础中间件，
So that 后端服务可本地启动，所有后续功能开发有统一的结构基础和配置框架。

**Acceptance Criteria:**

**Given** 开发者在 `backend/` 目录下执行初始化命令
**When** `go mod init echoscribe/backend` 并安装 gin、viper、zap、resty/v2
**Then** 目录结构包含 `cmd/server/main.go`、`internal/api/`、`internal/service/`、`internal/model/`、`internal/storage/`、`internal/scheduler/`、`internal/middleware/`、`pkg/openrouter/`、`pkg/audio/`、`configs/`

**Given** 后端工程已初始化
**When** `go run cmd/server/main.go` 执行
**Then** 服务在 `SERVER_PORT`（默认 8080）启动成功，控制台打印启动日志

**Given** 后端服务已启动
**When** 调用 `GET /health`
**Then** 返回 `200 OK`，响应体为 `{"status": "ok"}`

**Given** 后端工程已初始化
**When** 查看 `backend/.env.example`
**Then** 文件包含所有 9 个环境变量：`SERVER_PORT`、`OPENROUTER_API_KEY`、`UPLOAD_DIR`、`OUTPUT_DIR`、`MAX_UPLOAD_SIZE`、`FFMPEG_PATH`、`API_TIMEOUT_SECONDS`、`CLEANUP_INTERVAL_HOURS`、`FILE_RETENTION_HOURS`

**Given** 后端接收任意请求
**When** CORS 中间件生效
**Then** 开发环境下来自 `http://localhost:5173` 的请求包含正确的 CORS 响应头

### Story 1.3: 前后端基础集成验证

As a 开发者，
I want 验证前端可通过 Axios 成功调用后端 API，
So that 本地开发联调环境确认可用，后续功能开发可在此基础上安全推进。

**Acceptance Criteria:**

**Given** 后端服务运行于 `localhost:8080`，前端运行于 `localhost:5173`
**When** 前端通过 Axios 调用 `GET /health`
**Then** 返回成功响应，无 CORS 错误，浏览器控制台无跨域报错

**Given** 前端 Axios 拦截器已配置
**When** 后端返回 `{"error": {"code": "TEST_ERROR", "message": "测试错误", "retryable": false}}`
**Then** 拦截器将其转换为业务错误对象 `{code: "TEST_ERROR", message: "测试错误", retryable: false}` 并以 `Promise.reject` 返回

---

## Epic 2: MP3 上传与任务状态管理

用户可在上传页选择并上传单个 MP3 文件，查看 24h 数据保留提示，上传完成后系统自动创建任务并通过前端轮询（4s间隔）实时感知任务状态，单会话同一时刻只处理一个任务。

### Story 2.1: 后端 MP3 接收与任务创建

As a 系统，
I want 接收用户上传的 MP3 文件并创建持久化任务，
So that 任务生命周期管理有稳固的数据基础，后续转录流程可基于此启动。

**Acceptance Criteria:**

**Given** 用户发送 `POST /api/tasks`（multipart/form-data，含 MP3 文件）
**When** 文件格式为 MP3 且大小在限制范围内（MAX_UPLOAD_SIZE）
**Then** 返回 `201 Created`，响应体为 `{"data": {"taskId": "<uuid-v4>", "status": "processing"}}`
**And** 文件保存至 `data/uploads/{taskId}/audio.mp3`，`data/uploads/{taskId}/task.json` 创建完毕，status 为 `processing`
**And** 整个响应在用户操作后 1 秒内返回（NFR1）

**Given** 用户上传非 MP3 格式文件或超出大小限制
**When** `POST /api/tasks`
**Then** 返回 `400 Bad Request`，响应体为 `{"error": {"code": "UPLOAD_TOO_LARGE", "message": "...", "retryable": false}}`（或对应格式错误码）

**Given** handler 完成任务创建并返回 HTTP 响应
**When** goroutine 异步处理逻辑启动
**Then** HTTP handler 立即返回，不阻塞响应线程；task.json 中 taskId 为有效 UUID v4 格式

### Story 2.2: 后端任务状态查询端点

As a 前端，
I want 通过 REST API 查询任务当前状态，
So that 轮询机制可实时获取任务进展，驱动 UI 状态变更。

**Acceptance Criteria:**

**Given** 存在有效 taskId 对应的 task.json
**When** `GET /api/tasks/:taskId`
**Then** 返回 `200 OK`，响应体为 `{"data": {"taskId": "...", "status": "processing|transcribed|generating|completed|failed", "createdAt": "<ISO8601>"}}`

**Given** taskId 不存在
**When** `GET /api/tasks/:taskId`
**Then** 返回 `404 Not Found`，响应体为 `{"error": {"code": "TASK_NOT_FOUND", "message": "任务不存在", "retryable": false}}`

**Given** task.json 已在内存 sync.Map 中缓存
**When** `GET /api/tasks/:taskId` 被调用
**Then** 优先从 sync.Map 读取，无需每次读取磁盘文件

### Story 2.3: 前端上传页与任务状态轮询

As a 用户，
I want 在上传页选择 MP3 文件并上传，实时看到处理状态，
So that 我知道系统正在处理我的文件，无需手动刷新页面。

**Acceptance Criteria:**

**Given** 用户打开上传页（路由 `/`）
**When** 页面渲染完成
**Then** 展示文件选择控件、上传按钮，以及数据保留提示文案（"文件仅保留 24 小时"）（FR4）
**And** 首屏加载时间（FCP）在普通宽带下不超过 3 秒（NFR4）

**Given** 用户选择 MP3 文件并点击上传
**When** 上传请求发出
**Then** 显示上传进度/等待状态反馈（FR2），按钮置为不可点击状态

**Given** 上传成功，后端返回 taskId
**When** useTaskStore 收到 taskId
**Then** `startPolling(taskId)` 启动，`setInterval` 每 4000ms 调用 `GET /api/tasks/:taskId`（NFR3）
**And** 轮询逻辑仅在 `useTaskStore` 内管理，UploadView.vue 组件不直接持有定时器

**Given** 轮询检测到任务状态为 `transcribed` 或 `completed`
**When** useTaskStore 更新状态
**Then** 前端自动停止轮询（`clearInterval`），并跳转至对应页面

**Given** 用户当前会话已有进行中的任务
**When** 用户尝试再次上传
**Then** 系统阻止上传操作，提示当前已有任务在处理中（FR11）

---

## Epic 3: AI 转录与说话人识别

系统通过 OpenRouter 调用 Gemini API 对上传的 MP3 进行带时间戳转录，自动识别并区分多位说话人，将结果持久化到 task.json；前端轮询检测到 transcribed 状态后跳转校对页。

### Story 3.1: OpenRouter API 客户端封装

As a 系统，
I want 通过封装好的客户端安全调用 OpenRouter/Gemini API，
So that 转录服务有可靠的 API 集成层，超时、限流、网络错误均有明确处理，不影响主流程。

**Acceptance Criteria:**

**Given** 后端启动时读取环境变量
**When** `OPENROUTER_API_KEY` 已通过环境变量注入
**Then** `pkg/openrouter/client.go` 使用该 key 构建请求头，代码库中无任何硬编码 key（NFR5）

**Given** 客户端发起 API 调用
**When** 请求超时时间由 `API_TIMEOUT_SECONDS` 环境变量控制
**Then** 超过配置时限后请求自动中断，返回 `TRANSCRIPTION_TIMEOUT` 错误（NFR9）

**Given** Gemini API 返回 HTTP 5xx 或网络超时
**When** 客户端接收到错误响应
**Then** 返回结构化错误：`{code: "TRANSCRIPTION_FAILED" 或 "TRANSCRIPTION_TIMEOUT", retryable: true}`，不挂起调用方（NFR8）

**Given** Gemini API 返回限流（429）
**When** 客户端接收到响应
**Then** 返回 `{code: "TRANSCRIPTION_FAILED", retryable: true}`，调用方可据此决定重试策略

### Story 3.2: 转录服务异步处理与结果持久化

As a 系统，
I want 在后台异步调用 Gemini 转录 MP3，将带时间戳的转录结果与说话人标签持久化，
So that 转录完成后前端可通过轮询感知状态变更，并在校对页展示完整结果。

**Acceptance Criteria:**

**Given** `POST /api/tasks` 已创建任务（status: processing），goroutine 已启动
**When** `transcription_service.go` 调用 OpenRouter 客户端成功获得转录结果
**Then** task.json 更新为：`status: "transcribed"`，`speakers: [{"id": "S1", "name": "说话人1"}, ...]`，`subtitles: [{index, speakerId, text, startTime, endTime}, ...]`（FR6, FR7, FR8）
**And** 服务重启后扫描 `data/uploads/` 目录，已完成任务的 task.json 完整可读，不丢失数据（NFR12）

**Given** Gemini API 调用失败（超时或错误）
**When** transcription_service 捕获到错误
**Then** task.json 更新为：`status: "failed"`，`errorCode: "TRANSCRIPTION_FAILED"` 或 `"TRANSCRIPTION_TIMEOUT"`，`errorMessage: "<具体原因>"`

**Given** task.json 已更新为 transcribed
**When** 前端轮询（Story 2.3 实现）检测到 status 变为 `transcribed`
**Then** useTaskStore 停止轮询，页面跳转至 `/review/:taskId`

**Given** 字幕数据结构
**When** 查看 task.json subtitles 字段
**Then** 每条字幕含 `index`（整数）、`speakerId`（如 "S1"）、`text`（转录文字）、`startTime`（"HH:MM:SS,mmm"）、`endTime`（"HH:MM:SS,mmm"）

---

## Epic 4: 字幕校对工作台

用户在校对页可播放原始 MP3，查看完整台词列表，点击台词定位音频，修改说话人名称，选择跳过或确认校对后触发视频生成。

### Story 4.1: 后端字幕与说话人数据接口

As a 前端，
I want 通过 API 获取完整字幕列表与说话人数据，并能更新说话人名称，
So that 校对页有数据基础，用户修改说话人名称后可持久化保存。

**Acceptance Criteria:**

**Given** 任务 status 为 `transcribed`，task.json 含完整 subtitles 与 speakers
**When** `GET /api/tasks/:taskId/subtitles`
**Then** 返回 `200 OK`，响应体为 `{"data": {"speakers": [...], "subtitles": [...]}}`，2 秒内响应（NFR2）

**Given** 用户在前端修改说话人名称后提交
**When** `PUT /api/tasks/:taskId/speakers`，请求体为 `{"speakers": [{"id": "S1", "name": "张工"}, ...]}`
**Then** 返回 `200 OK`，task.json 中对应说话人 name 字段更新，sync.Map 缓存同步更新

**Given** taskId 不存在或任务尚未转录完成
**When** `GET /api/tasks/:taskId/subtitles`
**Then** 返回 `404` 或 `400`，含对应错误码

### Story 4.2: 校对页音频播放器与台词列表

As a 用户，
I want 在校对页同时看到音频播放器与完整台词列表，点击台词可跳转到对应时间点，
So that 我可以边听音频边核对字幕内容，快速定位需要修正的片段。

**Acceptance Criteria:**

**Given** 用户进入 `/review/:taskId`
**When** 页面加载完成
**Then** 左侧展示原生 `<audio>` 播放器（支持播放/暂停/进度拖拽），右侧展示完整台词列表（FR12）
**And** 台词列表每条显示：说话人名称、台词文字、时间戳（开始-结束）（FR13）
**And** 整个页面在 2 秒内渲染完毕，展示完整台词列表（NFR2）

**Given** 台词列表已渲染
**When** 用户点击某条台词条目
**Then** 音频播放器跳转至该台词的 `startTime` 对应时间点并自动播放（FR14）

**Given** useSubtitleStore 已加载字幕数据
**When** 说话人名称被更新（Story 4.3）
**Then** 台词列表中该说话人的所有台词条目名称同步更新，无需重新请求接口

### Story 4.3: 说话人命名编辑与生成触发

As a 用户，
I want 修改说话人的显示名称，并选择跳过校对或确认后触发视频生成，
So that 最终生成的视频字幕显示真实姓名，我也可以在没时间校对时直接生成。

**Acceptance Criteria:**

**Given** 校对页已加载说话人列表
**When** 用户点击某说话人名称并输入新名称后确认
**Then** `PUT /api/tasks/:taskId/speakers` 被调用，task.json 中说话人名称更新（FR15）
**And** 台词列表中该说话人所有台词的显示名称立即变更（无需刷新页面）

**Given** 用户完成（或部分完成）校对
**When** 用户点击"确认生成"按钮
**Then** 发起 `POST /api/tasks/:taskId/generate`，前端显示"生成中"状态，useTaskStore 重启轮询（FR17）

**Given** 用户不想校对
**When** 用户点击"跳过，直接生成"按钮
**Then** 直接发起 `POST /api/tasks/:taskId/generate`，以当前说话人名称（默认"说话人1/2..."）触发生成（FR16）

**Given** `POST /api/tasks/:taskId/generate` 请求已发出
**When** 后端返回 `200 OK`
**Then** task.json status 更新为 `generating`，前端轮询继续运行，等待 `completed` 或 `failed` 状态

---

## Epic 5: 视频合成与 MP4 下载

用户触发生成后，系统调用 ffmpeg 将 MP3 + 字幕（动态转 SRT）+ 默认背景图合成 MP4，字幕时间轴精确对齐、显示说话人名称；合成完成后提供下载链接与 24h 有效期提示，用户可下载 MP4。

### Story 5.1: 后端视频合成服务

As a 系统，
I want 接收视频生成请求后异步调用 ffmpeg 合成 MP4，
So that 用户触发生成后系统可在后台完成合成，前端通过轮询感知完成状态。

**Acceptance Criteria:**

**Given** `POST /api/tasks/:taskId/generate` 被调用，task.json status 为 `transcribed`
**When** handler 处理请求
**Then** 返回 `200 OK`，task.json status 更新为 `generating`，goroutine 异步启动视频合成，handler 不阻塞

**Given** video_service.go 执行合成
**When** 合成前准备阶段
**Then** 读取 task.json subtitles 字段，将 JSON 数组动态转换为临时 SRT 文件（`data/uploads/{taskId}/subtitles.srt`），SRT 中说话人名称使用 task.json speakers 的当前 name 字段（FR20）

**Given** SRT 文件已生成
**When** 调用 ffmpeg 执行合成
**Then** 使用 `FFMPEG_PATH` 环境变量指定的 ffmpeg 可执行文件（NFR10），输入为 `data/uploads/{taskId}/audio.mp3` + `backend/assets/background.jpg` + `subtitles.srt`，输出 `data/outputs/{taskId}/video.mp4`
**And** 合成视频字幕时间轴与音频内容准确对齐（FR18, FR19）

**Given** ffmpeg 合成成功
**When** video_service.go 收到 ffmpeg 退出码 0
**Then** task.json 更新为 `status: "completed"`，`outputFile: "data/outputs/{taskId}/video.mp4"`，`completedAt: "<ISO8601>"`

**Given** ffmpeg 执行失败（退出码非 0 或超时）
**When** video_service.go 捕获到错误
**Then** task.json 更新为 `status: "failed"`，`errorCode: "VIDEO_GENERATION_FAILED"`

### Story 5.2: 下载页 UI 与后端代理下载

As a 用户，
I want 在下载页看到 MP4 下载链接及有效期提示，并可直接下载文件，
So that 我可以获取生成的视频文件，了解文件何时失效。

**Acceptance Criteria:**

**Given** 前端轮询检测到 status 为 `completed`
**When** useTaskStore 更新状态
**Then** 页面跳转至 `/download/:taskId`，展示 MP4 下载链接与"文件将在 24 小时后删除"提示（FR22）

**Given** 用户点击下载链接
**When** 浏览器发起 `GET /api/tasks/:taskId/download`
**Then** 后端验证 task.json 中 outputFile 路径存在，以流式传输方式返回 MP4 文件（Content-Type: video/mp4），不暴露服务器文件系统路径（NFR7，FR21）

**Given** taskId 对应的 MP4 文件不存在（已被清理或生成失败）
**When** `GET /api/tasks/:taskId/download`
**Then** 返回 `404 Not Found`，含对应错误信息

---

## Epic 6: 错误处理、重试与系统运维

系统在转录或视频生成失败时展示明确错误提示，用户可一键重试；系统记录关键操作与错误日志供运维监控；定时清理任务安全删除超过 24h 的过期文件。

### Story 6.1: 前端错误状态展示

As a 用户，
I want 在任务失败时看到明确的错误提示，
So that 我知道哪个步骤失败了以及是否可以重试，不会对系统状态感到困惑。

**Acceptance Criteria:**

**Given** 前端轮询检测到 task status 为 `failed`
**When** useTaskStore 更新状态
**Then** 当前页面展示明确失败提示，包含错误原因文案（FR23）
**And** 若 `retryable: true`，展示"重试"按钮；若 `retryable: false`，展示"请刷新页面重新上传"提示

**Given** 错误提示已展示
**When** errorCode 为 `TRANSCRIPTION_FAILED` 或 `TRANSCRIPTION_TIMEOUT`
**Then** 提示文案为"转录失败，Gemini API 暂时不可用，请点击重试"

**Given** 错误提示已展示
**When** errorCode 为 `VIDEO_GENERATION_FAILED`
**Then** 提示文案为"视频生成失败，请点击重试"

### Story 6.2: 后端重试端点与前端重试交互

As a 用户，
I want 在任务失败后点击重试按钮重新发起处理，
So that 遇到临时性 API 故障时无需重新上传文件，任务状态可从失败恢复。

**Acceptance Criteria:**

**Given** task status 为 `failed`，用户点击"重试"按钮
**When** 前端发起 `POST /api/tasks/:taskId/retry`
**Then** 返回 `200 OK`，task.json status 重置为 `processing`，goroutine 重新异步启动转录流程（FR24）
**And** 前端 useTaskStore 重启轮询，页面显示"处理中"状态

**Given** `POST /api/tasks/:taskId/retry` 被调用
**When** 任务当前 status 不是 `failed`
**Then** 返回 `400 Bad Request`，`{"error": {"code": "INVALID_STATE", "message": "任务当前状态不允许重试", "retryable": false}}`

**Given** 重试后转录再次失败
**When** task.json status 更新为 `failed`
**Then** 前端再次展示错误提示与重试按钮，支持多次重试

### Story 6.3: 请求日志中间件与关键操作日志

As a 运维开发者，
I want 系统记录所有 HTTP 请求与关键业务操作的结构化日志，
So that 可通过日志监控服务运行状态，快速定位 API 故障或异常任务。

**Acceptance Criteria:**

**Given** 后端收到任意 HTTP 请求
**When** Logger 中间件处理
**Then** 使用 zap 记录：请求方法、路径、响应状态码、耗时（FR25）

**Given** 转录服务或视频合成服务执行过程中
**When** 关键节点发生（开始转录、转录成功、转录失败、ffmpeg 开始、ffmpeg 完成/失败）
**Then** 每个节点写入结构化日志，包含 taskId、事件名、时间戳；失败日志包含 errorCode 与 errorMessage

**Given** Panic 发生于任意 handler
**When** Recovery 中间件捕获
**Then** 记录 panic 详情日志，返回 `500 Internal Server Error`，服务不崩溃

### Story 6.4: 定时清理过期文件任务

As a 系统，
I want 定时扫描并删除超过 24 小时的任务文件，
So that 过期音频与视频自动清理，用户数据隐私得到保障，存储空间不无限增长。

**Acceptance Criteria:**

**Given** 后端服务启动
**When** scheduler/cleanup.go 初始化
**Then** 按 `CLEANUP_INTERVAL_HOURS` 环境变量配置的间隔定时执行清理（FR27）

**Given** 清理任务执行
**When** 扫描 `data/uploads/` 与 `data/outputs/` 目录下各任务目录
**Then** 读取 task.json 的 `createdAt` 与 `status` 字段：若 status 为 `processing` 或 `generating` 且创建时间未超过 2 小时，跳过不删除（NFR13）
**And** 若 status 为活跃状态但 `createdAt` 超过 2 小时，视为僵尸任务，强制删除整个任务目录
**And** 若 `createdAt` 超过 `FILE_RETENTION_HOURS`（默认 24h）且非活跃任务，删除该任务目录下所有文件（NFR6，FR5）

**Given** 清理任务删除文件
**When** 删除操作执行
**Then** 同时删除任务目录（含 audio.mp3、task.json、subtitles.srt）与输出目录（含 video.mp4），并从 sync.Map 中移除对应缓存条目
**And** 写入清理日志：记录被清理的 taskId 列表与删除文件数量
