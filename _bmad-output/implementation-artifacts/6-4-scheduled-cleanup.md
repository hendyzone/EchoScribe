# Story 6.4: 定时清理过期文件任务

Status: review

<!-- Note: Validation is optional. Run validate-create-story for quality check before dev-story. -->

## Story

As a 系统，
I want 定时扫描并删除超过 24 小时的任务文件，
so that 过期音频与视频自动清理，用户数据隐私得到保障，存储空间不无限增长。

## Acceptance Criteria

**AC1:** 调度器按配置间隔运行
Given 后端服务启动
When scheduler/cleanup.go 初始化
Then 按 `CLEANUP_INTERVAL_HOURS` 环境变量配置的间隔定时执行清理（FR27）

**AC2:** 安全跳过活跃任务，强制清理僵尸任务
Given 清理任务执行
When 扫描 `data/uploads/` 与 `data/outputs/` 目录下各任务目录
Then 读取 task.json 的 `createdAt` 与 `status` 字段：若 status 为 `processing` 或 `generating` 且创建时间未超过 2 小时，跳过不删除（NFR13）
And 若 status 为活跃状态但 `createdAt` 超过 2 小时，视为僵尸任务，强制删除整个任务目录
And 若 `createdAt` 超过 `FILE_RETENTION_HOURS`（默认 24h）且非活跃任务，删除该任务目录下所有文件（NFR6，FR5）

**AC3:** 完整清理任务目录、输出目录与缓存
Given 清理任务删除文件
When 删除操作执行
Then 同时删除任务目录（含 audio.mp3、task.json、subtitles.srt）与输出目录（含 video.mp4），并从 sync.Map 中移除对应缓存条目（FR5）
And 写入清理日志：记录被清理的 taskId 与删除任务总数

## Tasks / Subtasks

- [x] Task 1: 验证调度器初始化与生命周期 (AC: #1)
  - [x] 1.1 确认 `backend/internal/scheduler/cleanup.go:New()` 接收 `cleanupIntervalHours`，`Start()` 用 `time.NewTicker(duration * time.Hour)` 启动后台 goroutine
  - [x] 1.2 确认 `backend/cmd/server/main.go` 中 `scheduler.New(store, cfg.UploadDir, cfg.OutputDir, cfg.CleanupIntervalHours, cfg.FileRetentionHours, logger)` 调用及 `cleaner.Start()` + `defer cleaner.Stop()`
  - [x] 1.3 确认 `backend/configs/config.go` 包含 `CleanupIntervalHours`（默认 1）与 `FileRetentionHours`（默认 24）两个配置字段

- [x] Task 2: 验证清理逻辑——跳过活跃任务 (AC: #2)
  - [x] 2.1 确认 `runCleanup()` 读取 task.json 的 `status` 字段，当 status 为 `processing` 或 `generating` 且 age < 2h 时 `continue`（跳过）
  - [x] 2.2 确认当活跃任务 age ≥ 2h（zombieThresholdHours=2）时，调用 `removeTask(taskID)` 并写入 Warn 日志
  - [x] 2.3 确认当非活跃任务 age < fileRetentionHours 时 `continue`（跳过，未到期）

- [x] Task 3: 验证清理逻辑——完整删除与缓存清理 (AC: #3)
  - [x] 3.1 确认 `removeTask(taskID)` 调用 `os.RemoveAll(uploadPath)` 删除上传目录（含 task.json/audio.mp3/subtitles.srt）
  - [x] 3.2 确认 `removeTask(taskID)` 调用 `os.RemoveAll(outputPath)` 删除输出目录（含 video.mp4），非存在时不报错（`!os.IsNotExist(err)` 守卫）
  - [x] 3.3 确认 `removeTask(taskID)` 调用 `s.store.Delete(taskID)` 清除 sync.Map 缓存条目
  - [x] 3.4 确认清理日志：`runCleanup()` 结束时写入 `zap.Int("removed", cleaned)`，`removeTask()` 写入 `zap.String("taskId", taskID)`

- [x] Task 4: 验证现有测试覆盖 (AC: #1, #2, #3)
  - [x] 4.1 确认 `TestCleanup_RemovesExpiredTask`：25h 已完成任务 → 清理后 uploadDir 目录不存在
  - [x] 4.2 确认 `TestCleanup_SkipsActiveTask`：1h processing 任务 → 清理后 uploadDir 目录仍存在
  - [x] 4.3 确认 `TestCleanup_RemovesZombieTask`：3h processing 任务 → 清理后 uploadDir 目录不存在
  - [x] 4.4 运行 `cd backend && go test ./internal/scheduler/... -v` 全部通过

- [x] Task 5: 补充缺失测试——输出目录删除验证 (AC: #3) ⚠️ 关键缺口1
  - [x] 5.1 在 `cleanup_test.go` 新增 `TestCleanup_RemovesOutputDir`：
    - 创建 25h 已完成任务（uploadDir 与 outputDir 均建目录）
    - 运行 `runCleanup()`
    - 验证 `outputDir/{taskId}` 目录也被删除

- [x] Task 6: 补充缺失测试——sync.Map 缓存清除验证 (AC: #3) ⚠️ 关键缺口2
  - [x] 6.1 在 `cleanup_test.go` 新增 `TestCleanup_PurgesCacheEntry`：
    - 通过 `store.Save(task)` 将任务写入 sync.Map 缓存（25h 已完成任务）
    - 运行 `runCleanup()`
    - 调用 `store.GetByID(taskID)` 验证返回 error（缓存与文件均已清除）
  - [x] 6.2 运行 `cd backend && go test ./internal/scheduler/... -v` 全部通过（含新增测试）
  - [x] 6.3 运行 `cd backend && go test ./...` 无回归

## Dev Notes

### ⚠️ 重要：核心实现代码已预先存在

根据 git 提交 `52dbd10 feat(ops): retry endpoint, structured logs, scheduled cleanup (Stories 6.2-6.4)`，本 Story 的全部实现代码**已存在**。dev-story 执行时应：
1. 逐条 AC 验证现有实现是否符合要求
2. **关键缺口1**：缺少输出目录删除的测试（现有测试只验证 uploadDir）
3. **关键缺口2**：缺少 sync.Map 缓存清除的测试
4. 补充以上两个测试后，标记所有 Tasks 完成

### 已实现的文件清单（commit 52dbd10）

```
backend/internal/scheduler/
├── cleanup.go        # CleanupScheduler（Start/Stop/runCleanup/removeTask）
└── cleanup_test.go   # 3 个测试（过期/活跃/僵尸），缺 output 目录与 cache 验证

backend/cmd/server/main.go  # cleaner.New + Start/Stop 接线（line 76-78）
backend/configs/config.go   # CleanupIntervalHours + FileRetentionHours（defaults 1/24）
```

### CleanupScheduler 完整实现

```go
// backend/internal/scheduler/cleanup.go

type CleanupScheduler struct {
    store                *storage.TaskStore
    uploadDir            string
    outputDir            string
    cleanupIntervalHours int
    fileRetentionHours   int
    zombieThresholdHours int // = 2（硬编码）
    logger               *zap.Logger
    stopCh               chan struct{}
}

func (s *CleanupScheduler) Start() {
    // zap log: "cleanup scheduler started" with intervalHours, retentionHours
    go func() {
        ticker := time.NewTicker(time.Duration(s.cleanupIntervalHours) * time.Hour)
        defer ticker.Stop()
        for {
            select {
            case <-ticker.C:
                s.runCleanup()
            case <-s.stopCh:
                // zap log: "cleanup scheduler stopped"
                return
            }
        }
    }()
}

func (s *CleanupScheduler) runCleanup() {
    // 遍历 uploadDir，读取每个 task.json
    // age := now.Sub(createdAt)
    // if status == processing || generating:
    //     if age < 2h → continue (skip healthy active)
    //     else → log Warn + removeTask (zombie)
    // else if age < fileRetentionHours*h → continue (not expired)
    // else → removeTask
    // log Info: "cleanup run finished", zap.Int("removed", cleaned)
}

func (s *CleanupScheduler) removeTask(taskID string) {
    os.RemoveAll(uploadPath)       // 删除上传目录
    os.RemoveAll(outputPath)       // 删除输出目录（IsNotExist 不报错）
    s.store.Delete(taskID)         // 清除 sync.Map 缓存
    // log Info: "cleanup: task removed", zap.String("taskId", taskID)
}
```

### main.go 接线（已实现）

```go
// backend/cmd/server/main.go — line 76-78
cleaner := scheduler.New(store, cfg.UploadDir, cfg.OutputDir, cfg.CleanupIntervalHours, cfg.FileRetentionHours, logger)
cleaner.Start()
defer cleaner.Stop()
```

### 补充测试1：输出目录删除验证（Task 5）

```go
func TestCleanup_RemovesOutputDir(t *testing.T) {
    sched, uploadDir, outputDir := setupCleanupTest(t)

    // Create expired task in both upload and output directories
    task := &model.Task{
        TaskID:    "expired-with-output",
        Status:    model.StatusCompleted,
        CreatedAt: time.Now().UTC().Add(-25 * time.Hour).Format(time.RFC3339),
    }
    writeTaskJSON(t, uploadDir, task)

    // Also create output directory (simulating video.mp4 presence)
    outDir := filepath.Join(outputDir, "expired-with-output")
    os.MkdirAll(outDir, 0755)
    os.WriteFile(filepath.Join(outDir, "video.mp4"), []byte("fake"), 0644)

    sched.runCleanup()

    // Both upload AND output directories should be removed
    if _, err := os.Stat(filepath.Join(uploadDir, "expired-with-output")); !os.IsNotExist(err) {
        t.Error("expected upload dir to be removed")
    }
    if _, err := os.Stat(outDir); !os.IsNotExist(err) {
        t.Error("expected output dir to be removed")
    }
}
```

### 补充测试2：sync.Map 缓存清除验证（Task 6）

```go
func TestCleanup_PurgesCacheEntry(t *testing.T) {
    dir := t.TempDir()
    uploadDir := filepath.Join(dir, "uploads")
    outputDir := filepath.Join(dir, "outputs")
    store, _ := storage.New(uploadDir, outputDir)
    logger, _ := zap.NewDevelopment()
    sched := New(store, uploadDir, outputDir, 1, 24, logger)

    // Create task, write to disk (writeTaskJSON) AND load into cache via store.Save
    task := &model.Task{
        TaskID:    "cached-task",
        Status:    model.StatusCompleted,
        CreatedAt: time.Now().UTC().Add(-25 * time.Hour).Format(time.RFC3339),
    }
    writeTaskJSON(t, uploadDir, task)
    // Load into sync.Map cache via store.Save
    store.Save(task)

    sched.runCleanup()

    // After cleanup, GetByID should return error (cache cleared AND file deleted)
    if _, err := store.GetByID("cached-task"); err == nil {
        t.Error("expected GetByID to return error after cleanup (cache + file should be cleared)")
    }
}
```

**注意**：
- 需要 import `"echoscribe/backend/internal/storage"` — 已在 `cleanup_test.go` 中存在
- `store.Save(task)` 将任务写入 sync.Map 缓存和 task.json 文件
- `store.GetByID(taskID)` 先检查缓存，再读文件；两者均被删除后应返回 error

### 双重删除说明（代码行为，非 Bug）

`removeTask(taskID)` 中存在冗余的上传目录删除：
1. `os.RemoveAll(uploadPath)` — 直接删除
2. `s.store.Delete(taskID)` — 内部再次调用 `os.RemoveAll(uploadDir/taskID)`

第二次删除对已不存在的目录调用，`os.RemoveAll` 返回 `nil`（幂等操作）。这是可接受的行为，无需修改。

### 清理策略决策树

```
遍历 uploadDir 每个子目录
    └─ 读取 task.json → 解析 status + createdAt
            ├─ 解析失败 → 孤立目录 → removeTask (warn log)
            ├─ status == processing || generating
            │       ├─ age < 2h → SKIP（健康活跃任务）
            │       └─ age ≥ 2h → removeTask（僵尸任务，force）
            └─ 其他状态（completed/transcribed/failed/etc）
                    ├─ age < FILE_RETENTION_HOURS → SKIP（未到期）
                    └─ age ≥ FILE_RETENTION_HOURS → removeTask（过期）
```

### 环境变量配置

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `CLEANUP_INTERVAL_HOURS` | 1 | 清理任务执行间隔（小时），最小建议 1 |
| `FILE_RETENTION_HOURS` | 24 | 文件保留时长（小时），架构要求 24 |

### 架构约束（必须遵守）

- **不中断活跃任务**：`processing`/`generating` 状态且 age < 2h 的任务绝对不能删除（NFR13）
- **僵尸任务阈值**：2 小时（`zombieThresholdHours = 2`），硬编码，不通过环境变量配置
- **store.Delete 负责缓存清理**：cleanup 代码不直接操作 sync.Map，通过 storage 层接口
- **output 目录与 upload 目录分离**：两者可能都有文件，必须独立 RemoveAll
- **cleanup 不中断服务**：通过 goroutine + channel + ticker 实现，服务正常运行时可随时 Stop()

### 与相邻 Story 的接口关系

- **上游 Story 6.3**（本次同 commit 实现）：cleanup.go 也使用 `*zap.Logger`，与 6.3 的日志中间件协作
- **上游 Story 2.1**（任务创建）：`task.json` 的 `createdAt` 字段在 CreateTask 时写入，是清理计时的起点
- **上游 Story 5.1**（视频合成）：`outputDir/{taskId}/video.mp4` 由 video_service 生成，cleanup 负责清理
- **上游 Story 6.1/6.2**（错误状态）：`failed` 状态任务不是活跃任务，在保留期后正常清理
- **全局**：`storage.TaskStore.Delete()` 是 sync.Map 缓存清理的唯一入口

### Project Structure Notes

- 测试文件位置：`backend/internal/scheduler/cleanup_test.go`（追加到现有文件）
- 新增测试函数：`TestCleanup_RemovesOutputDir`、`TestCleanup_PurgesCacheEntry`
- 测试 helper `writeTaskJSON` 和 `setupCleanupTest` 已在 cleanup_test.go 中定义，可直接复用
- `TestCleanup_PurgesCacheEntry` 需要直接使用 `storage.New` 而非 `setupCleanupTest`（需要 store 引用）
- 所有后端测试必须在 `cd backend && go test ./...` 中全部通过

### References

- [Source: _bmad-output/planning-artifacts/epics.md#Story 6.4: 定时清理过期文件任务]
- [Source: _bmad-output/planning-artifacts/epics.md#Epic 6: 错误处理、重试与系统运维]
- [Source: _bmad-output/planning-artifacts/architecture.md#NFR13 清理安全策略（缺口分析与补充规则）]
- [Source: _bmad-output/planning-artifacts/architecture.md#架构边界（storage/cleanup）]
- [Source: backend/internal/scheduler/cleanup.go（CleanupScheduler 完整实现）]
- [Source: backend/internal/scheduler/cleanup_test.go（3 个现有测试）]
- [Source: backend/cmd/server/main.go（scheduler.New + Start/Stop 接线，line 76-78）]
- [Source: backend/configs/config.go（CleanupIntervalHours + FileRetentionHours）]
- [Source: backend/internal/storage/task_store.go（Delete() 方法，line 87-90）]
- [Source: _bmad-output/implementation-artifacts/6-3-logging-middleware.md（上游：同 commit 实现，logger 共享）]
- [Source: _bmad-output/planning-artifacts/architecture.md#数据架构（task.json + sync.Map 缓存）]

## Dev Agent Record

### Agent Model Used

claude-sonnet-4-6

### Debug Log References

### Completion Notes List

1. **Task 1（调度器生命周期验证）**：`cleanup.go:New()` 接收 cleanupIntervalHours/fileRetentionHours，`Start()` 使用 `time.NewTicker` + goroutine + select/channel 实现可停止的定时循环。`main.go:76-78` 已完整接线 scheduler.New + cleaner.Start + defer cleaner.Stop。`configs/config.go` 含 CleanupIntervalHours（默认 1）和 FileRetentionHours（默认 24）。
2. **Task 2（跳过活跃/僵尸逻辑验证）**：`runCleanup()` 正确区分 processing/generating 状态的健康任务（age < 2h → skip）和僵尸任务（age ≥ 2h → force remove + Warn 日志）。非活跃任务按 FILE_RETENTION_HOURS 判断是否过期。
3. **Task 3（完整删除验证）**：`removeTask()` 依次调用 `os.RemoveAll(uploadPath)`、`os.RemoveAll(outputPath)`（IsNotExist 守卫）、`s.store.Delete(taskID)`（清除 sync.Map 缓存）。清理日志含 taskId 和 removed 计数。
4. **Task 4（现有测试）**：`TestCleanup_RemovesExpiredTask`、`TestCleanup_SkipsActiveTask`、`TestCleanup_RemovesZombieTask` 全部通过。
5. **Task 5（新增 TestCleanup_RemovesOutputDir）**：验证 25h 完成任务清理后，outputDir/{taskId}/video.mp4 目录也被删除（AC3 完整性）。测试通过（PASS）。
6. **Task 6（新增 TestCleanup_PurgesCacheEntry）**：通过 `store.Save()` 将任务写入 sync.Map 缓存，清理后验证 `store.GetByID()` 返回 error，证明缓存条目已清除（AC3 sync.Map 要求）。测试通过（PASS）。
7. **全套测试结果**：后端全部包测试通过，零回归。scheduler 包从 3 个测试增至 5 个，所有测试 PASS。

### File List

- `backend/internal/scheduler/cleanup_test.go` — 新增 `TestCleanup_RemovesOutputDir`（验证 outputDir 删除）和 `TestCleanup_PurgesCacheEntry`（验证 sync.Map 缓存清除）

## Change Log

- 2026-02-24: 实现 Story 6.4。验证现有 CleanupScheduler 实现（cleanup.go、main.go 接线、configs 配置）均符合 AC。补充两个缺失测试：TestCleanup_RemovesOutputDir 验证输出目录被同步清理，TestCleanup_PurgesCacheEntry 验证 sync.Map 缓存条目被清除。后端全部测试通过，scheduler 包测试从 3 个增至 5 个，零回归。
