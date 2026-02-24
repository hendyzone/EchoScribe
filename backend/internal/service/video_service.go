package service

import (
	"go.uber.org/zap"

	"echoscribe/backend/internal/storage"
)

// VideoService handles async video generation.
// Full implementation in Story 5.1 (ffmpeg synthesis).
type VideoService struct {
	store     *storage.TaskStore
	taskSvc   *TaskService
	uploadDir string
	outputDir string
	logger    *zap.Logger
}

// NewVideoService creates a VideoService.
func NewVideoService(store *storage.TaskStore, taskSvc *TaskService, uploadDir, outputDir string, logger *zap.Logger) *VideoService {
	return &VideoService{
		store:     store,
		taskSvc:   taskSvc,
		uploadDir: uploadDir,
		outputDir: outputDir,
		logger:    logger,
	}
}

// Generate runs video synthesis for a task asynchronously.
// Full implementation added in Story 5.1.
func (s *VideoService) Generate(taskID string) {
	s.logger.Info("video generation stub — Story 5.1 will implement ffmpeg synthesis",
		zap.String("taskId", taskID))
}
