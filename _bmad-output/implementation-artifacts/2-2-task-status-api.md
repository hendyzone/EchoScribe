# Story 2.2: 后端任务状态查询端点

Status: review

## Story

As a 前端，
I want 通过 REST API 查询任务当前状态，
so that 轮询机制可实时获取任务进展，驱动 UI 状态变更。

## Acceptance Criteria

**AC1:** GET /api/tasks/:taskId 存在时返回 200 + {taskId, status, createdAt}
**AC2:** taskId 不存在时返回 404 + TASK_NOT_FOUND 错误码
**AC3:** sync.Map 缓存命中时不读磁盘文件

## Dev Agent Record

### Agent Model Used

claude-sonnet-4-6 (dev-story workflow, 2026-02-24)

### Completion Notes List

- GET /api/tasks/:taskId 已在 Story 2.1 实现（task_handler.go:GetTask）
- 优先读 sync.Map 缓存，缺失时从 task.json 读取（task_store.go:GetByID）
- 测试：TestGetTask_Success、TestGetTask_NotFound（task_handler_test.go）

### File List

- `backend/internal/api/task_handler.go` (GetTask handler 已实现)
- `backend/internal/storage/task_store.go` (GetByID 缓存优先)
