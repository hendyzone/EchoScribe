# Story 1.1: 前端工程脚手架搭建

Status: review

<!-- Note: Validation is optional. Run validate-create-story for quality check before dev-story. -->

## Story

As a 开发者，
I want 初始化 Vue3 前端工程并配置 Tailwind CSS 与 Axios，
so that 前端开发环境可立即投入使用，团队成员 `npm run dev` 即可看到运行中的应用。

## Acceptance Criteria

**AC1:**
Given 开发者在项目根目录下执行脚手架命令
When `npm create vue@latest frontend`（选择 Router=Yes, Pinia=Yes, Vitest=Yes, ESLint+Prettier=Yes, TypeScript=No）并安装 Tailwind CSS、Axios
Then `frontend/` 目录包含 `src/views/`、`src/stores/`、`src/api/`、`src/components/`、`src/utils/` 子目录
And `npm run dev` 启动成功，浏览器访问 `localhost:5173` 可看到 Vue 默认页面

**AC2:**
Given 前端工程已初始化
When 查看 `frontend/src/api/index.js`
Then 文件存在，包含 Axios 实例创建及响应拦截器（统一处理 `{"error": {...}}` 格式），拦截器将 HTTP 错误转换为业务错误对象 `{code, message, retryable}`

**AC3:**
Given 前端工程已初始化
When 查看 `frontend/.env.example`
Then 文件存在，包含 `VITE_API_BASE_URL=http://localhost:8080` 配置项

## Tasks / Subtasks

- [x] Task 1: 初始化 Vue3 脚手架 (AC: #1)
  - [x] 1.1 在项目根目录运行 `npm create vue@latest frontend`，交互选项：TypeScript=No, JSX=No, Router=Yes, Pinia=Yes, Vitest=Yes, ESLint+Prettier=Yes
  - [x] 1.2 运行 `npm install` 安装依赖
  - [x] 1.3 运行 `npm run dev` 验证服务启动成功，确认 localhost:5173 可访问

- [x] Task 2: 创建项目目录结构 (AC: #1)
  - [x] 2.1 在 `frontend/src/` 下确保存在以下目录：`views/`, `components/`, `stores/`, `api/`, `utils/`
  - [x] 2.2 删除脚手架生成的 `src/components/HelloWorld.vue`、`src/components/TheWelcome.vue`、`src/components/WelcomeItem.vue`、`src/views/AboutView.vue` 等示例文件，保持目录整洁
  - [x] 2.3 清理 `src/views/HomeView.vue` 为空页面占位（保留路由能正常解析）
  - [x] 2.4 清理 `src/router/index.js`，只保留 `/` 路由指向 `HomeView.vue`

- [x] Task 3: 安装并配置 Tailwind CSS (AC: #1)
  - [x] 3.1 安装 `@tailwindcss/vite`（v4 集成方式），因 Tailwind v4 已废弃 `tailwind.config.js`
  - [x] 3.2 在 `vite.config.js` 中添加 `tailwindcss()` 插件（`@tailwindcss/vite`）
  - [x] 3.3 在 `frontend/src/assets/main.css` 替换内容为 `@import "tailwindcss";`（v4 语法）
  - [x] 3.4 确认 `frontend/src/main.js` 已导入 `./assets/main.css`

- [x] Task 4: 安装 Axios 并创建 API 层 (AC: #2)
  - [x] 4.1 在 `frontend/` 目录运行 `npm install axios`
  - [x] 4.2 创建 `frontend/src/api/index.js`，包含 Axios 实例及响应拦截器

- [x] Task 5: 创建环境配置文件 (AC: #3)
  - [x] 5.1 创建 `frontend/.env.example`，内容：`VITE_API_BASE_URL=http://localhost:8080`
  - [x] 5.2 创建 `frontend/.env`（本地开发用），内容同上（不提交 git）
  - [x] 5.3 补充 `frontend/.gitignore` 添加 `.env`、`.env.local`、`.env.*.local` 规则

- [x] Task 6: 编写 Axios 拦截器单元测试 (AC: #2)
  - [x] 6.1 安装 `axios-mock-adapter` 开发依赖
  - [x] 6.2 创建 `frontend/src/api/index.spec.js`，4 个测试覆盖成功/失败/retryable/网络错误场景
  - [x] 6.3 运行 `npm run test:unit` — 4/4 通过 ✅
  - [x] 6.4 运行 `npm run lint` — 0 错误 ✅
  - [x] 运行 `npm run build` — 构建成功，27 模块 ✅

## Dev Notes

### 技术栈版本与约束

- **Node.js**: ≥ 18（create-vue v3.10.2 要求）
- **Vue3**: Composition API（`<script setup>` 语法，不使用 Options API）
- **Vite**: create-vue 内置，无需单独指定版本
- **Pinia**: 官方推荐 Vue3 状态管理，替代 Vuex
- **Vue Router**: 4.x，SPA 路由
- **Vitest**: 与 Vite 同生态，无需 Jest
- **ESLint + Prettier**: 脚手架内置配置，不额外修改规则
- **TypeScript**: ❌ 明确禁止（PRD 约束，保持 JS 项目）

### Axios API 层实现规范

**`frontend/src/api/index.js` 必须实现以下精确逻辑：**

```javascript
import axios from 'axios'

const apiClient = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL,
  headers: {
    'Content-Type': 'application/json',
  },
})

apiClient.interceptors.response.use(
  (res) => res.data.data,           // 成功：解包 data 层
  (err) => {
    const errorData = err.response?.data?.error ?? {}
    const { code, message, retryable } = errorData
    return Promise.reject({ code, message, retryable })
  }
)

export default apiClient
```

**关键设计原则（来源：架构文档）：**
- 拦截器集中处理所有 HTTP 错误，组件和 store 只接收业务错误对象 `{code, message, retryable}`
- 禁止在每个请求函数中单独 try/catch HTTP 错误
- `res.data.data` 解包：后端统一用 `{"data": ...}` 包装成功响应

### 目录结构要求

脚手架完成后，`frontend/src/` 目录结构必须为：

```
frontend/src/
├── main.js                 # 应用入口（导入 main.css）
├── App.vue                 # 根组件（保持简洁，仅 RouterView）
├── router/
│   └── index.js           # 路由：仅 / → HomeView
├── views/
│   └── HomeView.vue       # 空占位页（后续 Story 2.3 实现）
├── components/            # 空目录，等待后续 story 填充
├── stores/                # 空目录，等待后续 story 填充
├── api/
│   └── index.js           # Axios 实例 + 拦截器（本 story 创建）
├── utils/                 # 空目录，等待后续 story 填充
└── assets/
    └── main.css           # Tailwind CSS 入口
```

**禁止提交的文件（已由脚手架添加至 .gitignore）：**
- `frontend/.env`（含敏感配置）
- `frontend/node_modules/`
- `frontend/dist/`

### Tailwind CSS v4 配置说明（重要：与故事初始规范有偏差）

> ⚠️ **实际安装为 Tailwind CSS v4**（v3 已不再是最新版）。v4 不再使用 `tailwind.config.js` 和 `@tailwind` 指令。

**实际采用的 v4 配置方式：**
- 安装 `@tailwindcss/vite` 插件（非 `tailwindcss postcss autoprefixer`）
- `vite.config.js` 添加 `tailwindcss()` 插件
- `main.css` 使用 `@import "tailwindcss";`（单行替代三条 @tailwind 指令）

### 测试规范（Vitest）

- 测试文件与源文件并置：`src/api/index.spec.js`（Vitest 默认 glob 包含 `**/*.spec.js`）
- 运行命令：`npm run test:unit`（脚手架默认配置）
- 测试框架：Vitest（非 Jest，尽管 API 相似）
- 使用 `axios-mock-adapter` 模拟 HTTP 响应测试拦截器

### 与后续 Stories 的接口契约

本 Story 建立的 `api/index.js` 是所有后续 API 调用的基础。后续 Stories 将：
- 在 `api/tasks.js` 中导入本 Story 创建的 `apiClient`
- 所有请求函数通过 `apiClient.get/post/put` 发起请求
- 错误处理均依赖本 Story 建立的拦截器模式

**禁止**后续 Story 绕过 `apiClient` 直接使用原始 `axios`。

### 架构约束（来源：architecture.md）

[Source: _bmad-output/planning-artifacts/architecture.md#前端架构]
- 轮询逻辑：**只能**在 `useTaskStore` 中管理（本 Story 不涉及，但目录结构要留好 stores/ 位置）
- 组件命名：PascalCase 文件名（`AudioPlayer.vue`，非 `audio-player.vue`）
- 状态命名：使用语义化状态名（`isUploading`、`isProcessing`），禁止 `loading`、`isLoading`
- API 端点：复数命名（`/api/tasks`，非 `/api/task`）

### Project Structure Notes

**单仓库双子目录结构（Monorepo-light）：**
```
EchoScribe/
├── frontend/     ← 本 Story 在此创建
├── backend/      ← Story 1.2 创建
└── docs/
```

本 Story 仅操作 `frontend/` 目录，不涉及 `backend/`，不新增根目录文件。

**create-vue 版本说明：**
`npm create vue@latest` 将使用当前最新的 create-vue（已知 v3.10.2）。无需指定版本，`@latest` 获取的版本已过架构评审。

### References

- [Source: _bmad-output/planning-artifacts/architecture.md#前端初始化：create-vue（官方脚手架）]
- [Source: _bmad-output/planning-artifacts/architecture.md#前端架构] — Pinia Store 规划、路由结构
- [Source: _bmad-output/planning-artifacts/architecture.md#过程模式 — 前端错误处理（Axios 拦截器集中处理）]
- [Source: _bmad-output/planning-artifacts/architecture.md#完整项目目录结构]
- [Source: _bmad-output/planning-artifacts/architecture.md#所有 AI 代理必须遵守]
- [Source: _bmad-output/planning-artifacts/epics.md#Story 1.1: 前端工程脚手架搭建]
- [Source: _bmad-output/planning-artifacts/prd.md#Web App Requirements]
- [Source: _bmad-output/planning-artifacts/prd.md#FR26] — 环境变量配置

## Dev Agent Record

### Agent Model Used

claude-sonnet-4-6 (dev-story workflow, 2026-02-24)

### Debug Log References

- Tailwind CSS v4 安装后 `npx tailwindcss init -p` 命令不存在 → 改用 `@tailwindcss/vite` 插件方案
- ESLint 报告 `vi` 未使用 → 从测试 import 中移除

### Completion Notes List

- 使用 create-vue v3.21.1（非 v3.10.2，最新版）成功创建脚手架
- Tailwind CSS v4.2.1 安装，采用 v4 的 Vite 插件集成方式（`@tailwindcss/vite`），非 v3 的 PostCSS 方式
- Axios 1.x 安装，`api/index.js` 实现架构文档规定的拦截器逻辑
- 所有脚手架样板文件已清理，目录结构符合架构规范
- 4 个单元测试覆盖拦截器的成功/错误/retryable/网络错误场景
- Lint 和 Build 均通过，无报错

### File List

- `frontend/` (整个目录，create-vue 初始化)
- `frontend/vite.config.js` (添加 @tailwindcss/vite 插件)
- `frontend/src/App.vue` (清理为仅含 RouterView)
- `frontend/src/router/index.js` (清理为仅 / 路由)
- `frontend/src/views/HomeView.vue` (清理为空占位页)
- `frontend/src/assets/main.css` (替换为 @import "tailwindcss")
- `frontend/src/api/index.js` (新建：Axios 实例 + 拦截器)
- `frontend/src/api/index.spec.js` (新建：4 个拦截器单元测试)
- `frontend/.env.example` (新建：VITE_API_BASE_URL 配置模板)
- `frontend/.env` (新建：本地开发配置，已 gitignore)
- `frontend/.gitignore` (补充 .env 忽略规则)
- 删除：`frontend/src/components/HelloWorld.vue` 等脚手架样板文件
- 删除：`frontend/src/stores/counter.js`
- 删除：`frontend/src/assets/base.css`, `logo.svg`

### Change Log

| 日期 | 变更描述 |
|------|---------|
| 2026-02-24 | 故事文件创建（create-story workflow）|
| 2026-02-24 | 实现完成：Vue3 脚手架 + Tailwind CSS v4 + Axios 拦截器 + 单元测试（dev-story workflow）|
