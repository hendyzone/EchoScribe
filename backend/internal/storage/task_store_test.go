package storage

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"echoscribe/backend/internal/model"
)

func TestSaveAndGetByID(t *testing.T) {
	dir := t.TempDir()
	store, err := New(filepath.Join(dir, "uploads"), filepath.Join(dir, "outputs"))
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	task := &model.Task{
		TaskID:    "test-uuid-1",
		Status:    model.StatusProcessing,
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}

	if err := store.Save(task); err != nil {
		t.Fatalf("Save: %v", err)
	}

	// Verify task.json written to disk
	jsonPath := filepath.Join(dir, "uploads", "test-uuid-1", "task.json")
	if _, err := os.Stat(jsonPath); os.IsNotExist(err) {
		t.Error("task.json not created on disk")
	}

	// Retrieve from cache
	got, err := store.GetByID("test-uuid-1")
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.TaskID != "test-uuid-1" {
		t.Errorf("expected taskId test-uuid-1, got %s", got.TaskID)
	}
	if got.Status != model.StatusProcessing {
		t.Errorf("expected status processing, got %s", got.Status)
	}
}

func TestGetByIDFromDisk(t *testing.T) {
	dir := t.TempDir()
	store, err := New(filepath.Join(dir, "uploads"), filepath.Join(dir, "outputs"))
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	task := &model.Task{
		TaskID:    "test-uuid-2",
		Status:    model.StatusProcessing,
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
	store.Save(task)

	// Create a new store to simulate restart — clears in-memory cache
	store2, _ := New(filepath.Join(dir, "uploads"), filepath.Join(dir, "outputs"))
	got, err := store2.GetByID("test-uuid-2")
	if err != nil {
		t.Fatalf("GetByID after restart: %v", err)
	}
	if got.TaskID != "test-uuid-2" {
		t.Errorf("expected test-uuid-2, got %s", got.TaskID)
	}
}

func TestGetByIDNotFound(t *testing.T) {
	dir := t.TempDir()
	store, _ := New(filepath.Join(dir, "uploads"), filepath.Join(dir, "outputs"))
	_, err := store.GetByID("nonexistent")
	if err == nil {
		t.Error("expected error for nonexistent task")
	}
}
