package scheduler

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"echoscribe/backend/internal/model"
	"echoscribe/backend/internal/storage"

	"go.uber.org/zap"
)

// CleanupScheduler periodically removes expired task directories.
type CleanupScheduler struct {
	store                *storage.TaskStore
	uploadDir            string
	outputDir            string
	cleanupIntervalHours int
	fileRetentionHours   int
	zombieThresholdHours int // tasks stuck in active state longer than this are force-cleaned
	logger               *zap.Logger
	stopCh               chan struct{}
}

// New creates a CleanupScheduler.
func New(
	store *storage.TaskStore,
	uploadDir, outputDir string,
	cleanupIntervalHours, fileRetentionHours int,
	logger *zap.Logger,
) *CleanupScheduler {
	return &CleanupScheduler{
		store:                store,
		uploadDir:            uploadDir,
		outputDir:            outputDir,
		cleanupIntervalHours: cleanupIntervalHours,
		fileRetentionHours:   fileRetentionHours,
		zombieThresholdHours: 2,
		logger:               logger,
		stopCh:               make(chan struct{}),
	}
}

// Start begins the cleanup loop in a background goroutine.
func (s *CleanupScheduler) Start() {
	s.logger.Info("cleanup scheduler started",
		zap.Int("intervalHours", s.cleanupIntervalHours),
		zap.Int("retentionHours", s.fileRetentionHours),
	)
	go func() {
		ticker := time.NewTicker(time.Duration(s.cleanupIntervalHours) * time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				s.runCleanup()
			case <-s.stopCh:
				s.logger.Info("cleanup scheduler stopped")
				return
			}
		}
	}()
}

// Stop signals the cleanup goroutine to exit.
func (s *CleanupScheduler) Stop() {
	close(s.stopCh)
}

// runCleanup scans upload directories, removes expired task data, and purges cache.
func (s *CleanupScheduler) runCleanup() {
	s.logger.Info("cleanup run started")
	now := time.Now().UTC()

	entries, err := os.ReadDir(s.uploadDir)
	if err != nil {
		s.logger.Error("cleanup: failed to read upload dir", zap.Error(err))
		return
	}

	cleaned := 0
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		taskID := entry.Name()
		taskJSONPath := filepath.Join(s.uploadDir, taskID, "task.json")

		task, err := readTaskJSON(taskJSONPath)
		if err != nil {
			// Cannot parse task.json — safe to delete orphaned directory
			s.logger.Warn("cleanup: removing unparseable task dir", zap.String("taskId", taskID), zap.Error(err))
			s.removeTask(taskID)
			cleaned++
			continue
		}

		createdAt, err := time.Parse(time.RFC3339, task.CreatedAt)
		if err != nil {
			s.logger.Warn("cleanup: invalid createdAt, skipping", zap.String("taskId", taskID))
			continue
		}
		age := now.Sub(createdAt)

		// Active tasks: skip unless zombie (stuck > zombieThreshold)
		if task.Status == model.StatusProcessing || task.Status == model.StatusGenerating {
			if age < time.Duration(s.zombieThresholdHours)*time.Hour {
				continue // healthy active task — skip
			}
			s.logger.Warn("cleanup: zombie task detected, force removing",
				zap.String("taskId", taskID),
				zap.String("status", string(task.Status)),
				zap.Duration("age", age),
			)
		} else if age < time.Duration(s.fileRetentionHours)*time.Hour {
			continue // not yet expired
		}

		s.removeTask(taskID)
		cleaned++
	}

	s.logger.Info("cleanup run finished", zap.Int("removed", cleaned))
}

// removeTask deletes upload and output directories for a task and purges the store cache.
func (s *CleanupScheduler) removeTask(taskID string) {
	uploadPath := filepath.Join(s.uploadDir, taskID)
	outputPath := filepath.Join(s.outputDir, taskID)

	if err := os.RemoveAll(uploadPath); err != nil {
		s.logger.Error("cleanup: failed to remove upload dir", zap.String("taskId", taskID), zap.Error(err))
	}
	if err := os.RemoveAll(outputPath); err != nil && !os.IsNotExist(err) {
		s.logger.Error("cleanup: failed to remove output dir", zap.String("taskId", taskID), zap.Error(err))
	}

	s.store.Delete(taskID)
	s.logger.Info("cleanup: task removed", zap.String("taskId", taskID))
}

// readTaskJSON reads and parses a task.json file.
func readTaskJSON(path string) (*model.Task, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var task model.Task
	if err := json.Unmarshal(data, &task); err != nil {
		return nil, err
	}
	return &task, nil
}
