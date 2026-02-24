package scheduler

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"echoscribe/backend/internal/model"
	"echoscribe/backend/internal/storage"

	"go.uber.org/zap"
)

func setupCleanupTest(t *testing.T) (*CleanupScheduler, string, string) {
	t.Helper()
	dir := t.TempDir()
	uploadDir := filepath.Join(dir, "uploads")
	outputDir := filepath.Join(dir, "outputs")
	store, _ := storage.New(uploadDir, outputDir)
	logger, _ := zap.NewDevelopment()
	sched := New(store, uploadDir, outputDir, 1, 24, logger)
	return sched, uploadDir, outputDir
}

func writeTaskJSON(t *testing.T, uploadDir string, task *model.Task) {
	t.Helper()
	taskDir := filepath.Join(uploadDir, task.TaskID)
	os.MkdirAll(taskDir, 0755)
	data, _ := json.MarshalIndent(task, "", "  ")
	os.WriteFile(filepath.Join(taskDir, "task.json"), data, 0644)
}

func TestCleanup_RemovesExpiredTask(t *testing.T) {
	sched, uploadDir, _ := setupCleanupTest(t)

	// Create a completed task that is 25 hours old
	task := &model.Task{
		TaskID:    "old-task",
		Status:    model.StatusCompleted,
		CreatedAt: time.Now().UTC().Add(-25 * time.Hour).Format(time.RFC3339),
	}
	writeTaskJSON(t, uploadDir, task)

	sched.runCleanup()

	// Task directory should be removed
	if _, err := os.Stat(filepath.Join(uploadDir, "old-task")); !os.IsNotExist(err) {
		t.Error("expected old-task directory to be removed after cleanup")
	}
}

func TestCleanup_SkipsActiveTask(t *testing.T) {
	sched, uploadDir, _ := setupCleanupTest(t)

	// Create a processing task that is only 1 hour old
	task := &model.Task{
		TaskID:    "active-task",
		Status:    model.StatusProcessing,
		CreatedAt: time.Now().UTC().Add(-1 * time.Hour).Format(time.RFC3339),
	}
	writeTaskJSON(t, uploadDir, task)

	sched.runCleanup()

	// Task directory should still exist
	if _, err := os.Stat(filepath.Join(uploadDir, "active-task")); os.IsNotExist(err) {
		t.Error("expected active-task directory to survive cleanup")
	}
}

func TestCleanup_RemovesZombieTask(t *testing.T) {
	sched, uploadDir, _ := setupCleanupTest(t)

	// Create a processing task that is 3 hours old (zombie)
	task := &model.Task{
		TaskID:    "zombie-task",
		Status:    model.StatusProcessing,
		CreatedAt: time.Now().UTC().Add(-3 * time.Hour).Format(time.RFC3339),
	}
	writeTaskJSON(t, uploadDir, task)

	sched.runCleanup()

	// Zombie task directory should be removed
	if _, err := os.Stat(filepath.Join(uploadDir, "zombie-task")); !os.IsNotExist(err) {
		t.Error("expected zombie-task directory to be removed after cleanup")
	}
}
