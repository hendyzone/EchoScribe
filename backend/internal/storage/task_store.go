package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"echoscribe/backend/internal/model"
)

// TaskStore manages task persistence via JSON files and an in-memory sync.Map cache.
// The JSON file is the single source of truth; sync.Map is a read-through cache.
type TaskStore struct {
	cache     sync.Map
	uploadDir string
	outputDir string
}

// New creates a TaskStore and rebuilds the in-memory cache by scanning existing task directories.
func New(uploadDir, outputDir string) (*TaskStore, error) {
	s := &TaskStore{uploadDir: uploadDir, outputDir: outputDir}
	// Ensure base directories exist
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		return nil, fmt.Errorf("create upload dir: %w", err)
	}
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return nil, fmt.Errorf("create output dir: %w", err)
	}
	// Rebuild cache from disk
	entries, _ := os.ReadDir(uploadDir)
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		taskID := e.Name()
		jsonPath := filepath.Join(uploadDir, taskID, "task.json")
		data, err := os.ReadFile(jsonPath)
		if err != nil {
			continue
		}
		var t model.Task
		if err := json.Unmarshal(data, &t); err == nil {
			s.cache.Store(taskID, &t)
		}
	}
	return s, nil
}

// Save writes the task to disk and updates the cache.
func (s *TaskStore) Save(task *model.Task) error {
	dir := filepath.Join(s.uploadDir, task.TaskID)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create task dir: %w", err)
	}
	data, err := json.MarshalIndent(task, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal task: %w", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "task.json"), data, 0644); err != nil {
		return fmt.Errorf("write task.json: %w", err)
	}
	s.cache.Store(task.TaskID, task)
	return nil
}

// GetByID retrieves a task — from cache first, then from disk.
func (s *TaskStore) GetByID(taskID string) (*model.Task, error) {
	if v, ok := s.cache.Load(taskID); ok {
		return v.(*model.Task), nil
	}
	jsonPath := filepath.Join(s.uploadDir, taskID, "task.json")
	data, err := os.ReadFile(jsonPath)
	if err != nil {
		return nil, fmt.Errorf("task not found: %s", taskID)
	}
	var t model.Task
	if err := json.Unmarshal(data, &t); err != nil {
		return nil, fmt.Errorf("unmarshal task: %w", err)
	}
	s.cache.Store(taskID, &t)
	return &t, nil
}

// Delete removes a task directory from disk and cache.
func (s *TaskStore) Delete(taskID string) error {
	s.cache.Delete(taskID)
	return os.RemoveAll(filepath.Join(s.uploadDir, taskID))
}

// UploadDir returns the configured upload directory path.
func (s *TaskStore) UploadDir() string { return s.uploadDir }

// OutputDir returns the configured output directory path.
func (s *TaskStore) OutputDir() string { return s.outputDir }
