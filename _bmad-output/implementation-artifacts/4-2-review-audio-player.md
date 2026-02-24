# Story 4.2: 校对页音频播放器与台词列表

Status: review

<!-- Note: Validation is optional. Run validate-create-story for quality check before dev-story. -->

## Story

As a 用户，
I want 在校对页同时看到音频播放器与完整台词列表，点击台词可跳转到对应时间点，
so that 我可以边听音频边核对字幕内容，快速定位需要修正的片段。

## Acceptance Criteria

**AC1:** 页面布局 — 音频播放器 + 台词列表同屏展示
Given 用户进入 `/review/:taskId`
When 页面加载完成
Then 左侧展示原生 `<audio>` 播放器（支持播放/暂停/进度拖拽），右侧展示完整台词列表（FR12）
And 台词列表每条显示：说话人名称、台词文字、时间戳（开始-结束）（FR13）
And 整个页面在 2 秒内渲染完毕（NFR2，`useSubtitleStore.loadSubtitles()` 调用 `GET /api/tasks/:taskId/subtitles`）

**AC2:** 点击台词 — 音频跳转至对应时间点
Given 台词列表已渲染
When 用户点击某条台词条目
Then 音频播放器跳转至该台词的 `startTime` 对应时间点并自动播放（FR14）
And 跳转逻辑：`srtTimeToSeconds("HH:MM:SS,mmm")` 将时间字符串转换为秒数，调用 `audioRef.currentTime = seconds` + `audioRef.play()`

**AC3:** 说话人名称实时同步
Given `useSubtitleStore` 已加载字幕数据
When 说话人名称被更新（通过 `updateSpeakersLocally()`，Story 4.3 触发）
Then 台词列表中该说话人的所有台词条目名称同步更新，无需重新请求接口

## Tasks / Subtasks

- [x] Task 1: 验证 `ReviewView.vue` 实现 (AC: #1, #2, #3)
  - [x] 1.1 确认 `onMounted` 调用 `subtitleStore.loadSubtitles(taskId)`
  - [x] 1.2 确认 `handleSeek(seconds)` 通过 `audioPlayerRef.value?.seek(seconds)` 转发跳转事件
  - [x] 1.3 确认 `SubtitleList` 绑定 `speakersMap`（computed），说话人名称变更时自动刷新
  - [x] 1.4 确认 `isLoading` / `error` / 主内容三态切换逻辑正确

- [x] Task 2: 验证 `AudioPlayer.vue` 实现 (AC: #2)
  - [x] 2.1 确认 `audioSrc` computed 使用 `VITE_API_BASE_URL + /api/tasks/:taskId/audio`
  - [x] 2.2 确认 `seek(seconds)` 暴露为公开方法（`defineExpose`），设置 `audioRef.value.currentTime` 并调用 `play()`
  - [x] 2.3 确认 `<audio controls>` 原生控件渲染（播放/暂停/进度拖拽均由浏览器原生支持）

- [x] Task 3: 验证 `SubtitleList.vue` + `SubtitleItem.vue` 实现 (AC: #1, #2, #3)
  - [x] 3.1 确认 `SubtitleList` 用 `v-for` 渲染 `SubtitleItem`，传递 `speakerName = speakersMap[sub.speakerId] || sub.speakerId`
  - [x] 3.2 确认 `SubtitleItem` 的 `handleClick()` 调用 `srtTimeToSeconds(subtitle.startTime)` 并 `emit('seek', seconds)`
  - [x] 3.3 确认 `SubtitleItem` 模板显示：说话人名称、台词文字、startTime → endTime

- [x] Task 4: 验证 `useSubtitleStore` 实现 (AC: #1, #3)
  - [x] 4.1 确认 `loadSubtitles(id)` 调用 `getSubtitles(id)` 并将结果赋值给 `speakers`/`subtitles`
  - [x] 4.2 确认 `speakersMap` computed 将 `{id, name}[]` 转换为 `{id: name}` 映射对象
  - [x] 4.3 确认 `updateSpeakersLocally(newSpeakers)` 更新 `speakers.value` 但不发起网络请求
  - [x] 4.4 确认 `isLoading`/`error` 状态在加载成功/失败时正确更新

- [x] Task 5: 补充缺失的组件级测试 (AC: #2)
  - [x] 5.1 新增 `SubtitleItem.spec.js`：使用 `@vue/test-utils` mount SubtitleItem，点击触发 `seek` 事件，断言 emit 值为 `srtTimeToSeconds("00:00:01,000") = 1`
  - [x] 5.2 运行 `npm run test:unit` 全部通过（验证新测试不破坏现有 27 个测试）

## Dev Notes

### ⚠️ 重要：代码已预先存在

根据 git 提交 `513af2d feat(review): audio player, subtitle list, subtitle store (Story 4.2)`，本 Story 的全部实现代码**已存在**。dev-story 执行时应：
1. 逐条 AC 验证现有实现是否符合要求
2. **关键缺口**：`SubtitleItem.vue` 的点击跳转行为（AC2 核心）无组件级测试，**必须新增**
3. 若实现完整且所有测试通过 → 直接标记 Tasks 为已完成

### 已实现的文件清单（commit 513af2d）

```
frontend/src/
├── views/ReviewView.vue          # 校对页主视图（全面重写）
├── components/AudioPlayer.vue    # 音频播放器组件（新增）
├── components/SubtitleList.vue   # 台词列表容器（新增）
├── components/SubtitleItem.vue   # 单条台词组件（新增）
├── stores/subtitle.js            # useSubtitleStore（新增）
├── stores/subtitle.spec.js       # store 测试（5个，已通过）
├── utils/time.js                 # srtTimeToSeconds + secondsToDisplay（新增）
└── utils/time.spec.js            # 时间工具测试（8个，已通过）
backend/internal/api/
├── task_handler.go               # ServeAudio handler（新增）
└── router.go                     # GET /api/tasks/:taskId/audio（注册）
```

### 现有测试覆盖状态

| 文件 | 测试数 | 覆盖内容 |
|------|--------|---------|
| `utils/time.spec.js` | 8 | `srtTimeToSeconds`（4）+ `secondsToDisplay`（4）|
| `stores/subtitle.spec.js` | 5 | load成功、load失败、speakersMap、updateSpeakersLocally、reset |
| `api/tasks.spec.js` | 5 | 含 `getSubtitles`、`updateSpeakers` API 调用 |
| **总计** | **27**（含 Epic 1-3 遗留测试） | 全部通过 |

**缺失**：`SubtitleItem.vue` 组件级点击测试（AC2 直接验证）

### ReviewView.vue 架构详解

```javascript
// onMounted: 加载字幕数据
subtitleStore.loadSubtitles(taskId)  // GET /api/tasks/:taskId/subtitles

// 跳转链路（AC2）：
// SubtitleItem.click
//   → emit('seek', srtTimeToSeconds(startTime))    [SubtitleItem]
//   → emit('seek', seconds)                         [SubtitleList pass-through]
//   → handleSeek(seconds)                           [ReviewView]
//   → audioPlayerRef.value?.seek(seconds)           [AudioPlayer.seek()]
//   → audioRef.value.currentTime = seconds          [原生 audio]
//   → audioRef.value.play()

// 说话人名称同步（AC3）：
// updateSpeakersLocally(newSpeakers)  [Story 4.3 触发]
//   → speakers.value = newSpeakers   [useSubtitleStore]
//   → speakersMap computed 重算      [{id: name} map]
//   → SubtitleList :speakersMap 响应式更新
//   → SubtitleItem :speakerName 重新渲染
```

### AudioPlayer.vue 实现详解

```javascript
// audioSrc computed：
const base = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080'
return `${base}/api/tasks/${props.taskId}/audio`

// seek() 公开方法（ReviewView 通过 ref 调用）：
function seek(seconds) {
  if (audioRef.value) {
    audioRef.value.currentTime = seconds  // 跳转
    audioRef.value.play()                  // 自动播放
  }
}
defineExpose({ seek })
```

### SubtitleItem.vue 实现详解

```javascript
// handleClick 是 AC2 的核心行为：
function handleClick() {
  const seconds = srtTimeToSeconds(props.subtitle.startTime)
  emit('seek', seconds)  // 上传给 SubtitleList → ReviewView → AudioPlayer
}
```

### srtTimeToSeconds 函数（time.js）

```javascript
// 将 "HH:MM:SS,mmm" 格式转换为秒数（浮点）
srtTimeToSeconds('00:00:01,000')  // → 1
srtTimeToSeconds('00:01:30,500')  // → 90.5
srtTimeToSeconds('01:00:00,000')  // → 3600
```

### SubtitleItem.spec.js 实现思路（Task 5.1）

```javascript
// frontend/src/components/SubtitleItem.spec.js
import { mount } from '@vue/test-utils'
import { describe, it, expect } from 'vitest'
import SubtitleItem from './SubtitleItem.vue'

describe('SubtitleItem', () => {
  it('emits seek with correct seconds when clicked', async () => {
    const subtitle = {
      index: 1,
      speakerId: 'S1',
      text: '大家好',
      startTime: '00:00:01,000',
      endTime: '00:00:03,000',
    }
    const wrapper = mount(SubtitleItem, {
      props: { subtitle, speakerName: 'Alice' },
    })
    await wrapper.trigger('click')
    expect(wrapper.emitted('seek')).toBeTruthy()
    expect(wrapper.emitted('seek')[0]).toEqual([1])  // srtTimeToSeconds('00:00:01,000') = 1
  })

  it('displays speakerName, text, and timestamps', () => {
    const subtitle = {
      index: 1, speakerId: 'S1', text: '你好世界',
      startTime: '00:00:01,000', endTime: '00:00:03,000',
    }
    const wrapper = mount(SubtitleItem, {
      props: { subtitle, speakerName: 'Bob' },
    })
    expect(wrapper.text()).toContain('Bob')
    expect(wrapper.text()).toContain('你好世界')
    expect(wrapper.text()).toContain('00:00:01,000')
    expect(wrapper.text()).toContain('00:00:03,000')
  })
})
```

**注意**：`mount()` 不需要额外的 `global.plugins` 配置，因为 `SubtitleItem.vue` 不依赖 Pinia/Router。

### useSubtitleStore 关键 API（AC3 核心）

```javascript
// updateSpeakersLocally — 由 Story 4.3 的 SpeakerEditor 调用
function updateSpeakersLocally(newSpeakers) {
  speakers.value = newSpeakers  // 响应式更新，不发 API 请求
}

// speakersMap computed — SubtitleList 的 speakersMap prop 数据源
const speakersMap = computed(() => {
  const map = {}
  speakers.value.forEach((sp) => { map[sp.id] = sp.name })
  return map
})
// 当 speakers.value 变化时，speakersMap 自动重算 → SubtitleItem 重新渲染
```

### 架构约束（必须遵守）

- **轮询逻辑只在 `useTaskStore` 中管理**，`ReviewView.vue` 不直接持有定时器
- **前端 API 错误处理**：Axios 拦截器（`api/index.js`）集中转换 HTTP 错误 → `{code, message, retryable}` 业务错误对象；`useSubtitleStore.loadSubtitles()` 直接 catch 业务错误存入 `error.value`
- `AudioPlayer.vue` 音频 src 格式：`${VITE_API_BASE_URL}/api/tasks/${taskId}/audio`（**绝对 URL，不依赖 Axios**）
- `speakersMap` 是 computed，依赖 `speakers.value` 响应式更新，不是 getter 函数
- `defineExpose({ seek })` 使 `audioPlayerRef.value?.seek(seconds)` 可调用（Vue3 `<script setup>` 封闭性）

### 后端 ServeAudio 端点（在 Story 4.1 commit 中提前实现）

```go
// GET /api/tasks/:taskId/audio
func (h *TaskHandler) ServeAudio(c *gin.Context) {
    taskID := c.Param("taskId")
    task, err := h.taskSvc.GetTask(taskID)
    if err != nil {
        respondError(c, 404, "TASK_NOT_FOUND", "任务不存在", false)
        return
    }
    c.File(task.OriginalFile)  // 直接流式传输 audio.mp3
}
```

### 前端测试运行命令

```bash
cd frontend
npm run test:unit          # 运行所有 Vitest 测试（当前 27 个）
npm run test:unit -- --run # CI 模式（非 watch）
```

### 与相邻 Story 的接口关系

- **上游 Story 4.1**：`GET /api/tasks/:taskId/subtitles` 提供数据，`GET /api/tasks/:taskId/audio` 提供音频流
- **下游 Story 4.3**（说话人命名）：
  - `SpeakerEditor.vue` 调用 `PUT /api/tasks/:taskId/speakers` 后，调用 `subtitleStore.updateSpeakersLocally(newSpeakers)` 更新本地 speakers 状态
  - `ReviewView.vue` 调用 `subtitleStore.updateSpeakersLocally()` 后台词列表说话人名称立即变更（AC3）
- **下游 Story 4.3**（生成触发）：
  - `ReviewView.vue` 中"确认生成"和"跳过"按钮均调用 `triggerGenerate()` → `generateVideo(taskId)` → `POST /api/tasks/:taskId/generate`

### Project Structure Notes

- `SubtitleItem.spec.js` 应放在 `frontend/src/components/SubtitleItem.spec.js`（与源文件并置，Vitest 默认配置）
- `@vue/test-utils@^2.4.6` 已安装（package.json 已确认）
- `SubtitleItem.vue` 无 Pinia/Router 依赖，`mount()` 无需 global plugins
- 测试文件命名遵循已有约定：`*.spec.js`

### References

- [Source: _bmad-output/planning-artifacts/epics.md#Story 4.2]
- [Source: _bmad-output/planning-artifacts/epics.md#Epic 4: 字幕校对工作台]
- [Source: _bmad-output/planning-artifacts/architecture.md#前端架构]
- [Source: _bmad-output/planning-artifacts/architecture.md#通信模式]
- [Source: _bmad-output/planning-artifacts/architecture.md#所有 AI 代理必须遵守]
- [Source: frontend/src/views/ReviewView.vue]
- [Source: frontend/src/components/AudioPlayer.vue]
- [Source: frontend/src/components/SubtitleList.vue]
- [Source: frontend/src/components/SubtitleItem.vue]
- [Source: frontend/src/stores/subtitle.js]
- [Source: frontend/src/stores/subtitle.spec.js]
- [Source: frontend/src/utils/time.js]
- [Source: frontend/src/utils/time.spec.js]
- [Source: backend/internal/api/task_handler.go#ServeAudio]

## Dev Agent Record

### Agent Model Used

claude-sonnet-4-6 (dev-story workflow, 2026-02-24)

### Debug Log References

（无）

### Completion Notes List

- **验证模式执行**：全部实现由 git commit `513af2d` 预先完成。逐条 AC 验证全部通过。
- **AC1 ✅**：ReviewView 三态切换（isLoading / error / 主内容）✓；onMounted 调用 loadSubtitles ✓；SubtitleItem 展示 speakerName/text/时间戳 ✓。
- **AC2 ✅**：click → srtTimeToSeconds → emit('seek') → handleSeek → audioPlayerRef.seek() → audio.currentTime + play() 完整链路已验证。`SubtitleItem.spec.js` 新增 2 个点击测试：emit seek = 1 (00:00:01,000) 和 emit seek = 90.5 (00:01:30,500)，均通过。
- **AC3 ✅**：`updateSpeakersLocally` 更新 speakers.value → speakersMap computed 重算 → SubtitleItem speakerName prop 响应式更新。subtitle.spec.js 中已有测试验证。
- **额外测试**：除 click 测试外，新增 4 个组件展示测试（speakerName/speakerId fallback/text/timestamps），共 6 个新测试。
- **全量结果**：33 个前端测试通过（27 原有 + 6 新增），无回归。

### File List

- `frontend/src/components/SubtitleItem.spec.js`（新建：6 个组件级测试，覆盖 AC2 click-to-seek 和 AC1 内容展示）

## Change Log

- 2026-02-24：Story 4.2 文件由 create-story workflow 创建。全部实现已由 git commit `513af2d` 预先完成，dev-story 应以验证模式执行，重点补充 `SubtitleItem.spec.js` 组件级测试（AC2 点击跳转）。
- 2026-02-24：dev-story workflow 验证模式执行完毕。全 AC 通过；新增 `SubtitleItem.spec.js`（6 个测试，含 click-to-seek AC2 和展示 AC1）；总测试数 33 个，全部通过。Story 状态更新为 review。
