package service

import (
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"time"

	"echoscribe/backend/internal/model"
	"echoscribe/backend/internal/storage"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

// TaskService handles task lifecycle business logic.
type TaskService struct {
	store            *storage.TaskStore
	logger           *zap.Logger
	transcriptionSvc *TranscriptionService // set after construction to avoid circular dep
	videoSvc         *VideoService         // set after construction to avoid circular dep
}

// NewTaskService creates a TaskService.
func NewTaskService(store *storage.TaskStore, logger *zap.Logger) *TaskService {
	return &TaskService{store: store, logger: logger}
}

// SetTranscriptionService wires the transcription service after construction.
func (s *TaskService) SetTranscriptionService(ts *TranscriptionService) {
	s.transcriptionSvc = ts
}

// SetVideoService wires the video service after construction.
func (s *TaskService) SetVideoService(vs *VideoService) {
	s.videoSvc = vs
}

// CreateTask saves the uploaded file, creates task.json, and starts async processing.
func (s *TaskService) CreateTask(file multipart.File, _ string) (*model.Task, error) {
	taskID := uuid.New().String()
	task := &model.Task{
		TaskID:       taskID,
		Status:       model.StatusProcessing,
		OriginalFile: filepath.Join(s.store.UploadDir(), taskID, "audio.mp3"),
		Speakers:     []model.Speaker{},
		Subtitles:    []model.Subtitle{},
		CreatedAt:    time.Now().UTC().Format(time.RFC3339),
	}

	// Persist task first so status is always queryable
	if err := s.store.Save(task); err != nil {
		return nil, fmt.Errorf("save task: %w", err)
	}

	// Save the uploaded audio file
	audioPath := filepath.Join(s.store.UploadDir(), taskID, "audio.mp3")
	out, err := os.Create(audioPath)
	if err != nil {
		return nil, fmt.Errorf("create audio file: %w", err)
	}
	defer out.Close()
	if _, err := io.Copy(out, file); err != nil {
		return nil, fmt.Errorf("write audio file: %w", err)
	}

	// Launch async transcription (stub — Story 3.2 will implement)
	go s.processAsync(taskID)

	return task, nil
}

// GetTask retrieves a task by ID.
func (s *TaskService) GetTask(taskID string) (*model.Task, error) {
	return s.store.GetByID(taskID)
}

// UpdateTask persists task changes.
func (s *TaskService) UpdateTask(task *model.Task) error {
	return s.store.Save(task)
}

// processAsync calls the transcription service asynchronously.
func (s *TaskService) processAsync(taskID string) {
	if s.transcriptionSvc != nil {
		s.transcriptionSvc.Process(taskID)
	} else {
		s.logger.Info("async processing started (stub — no transcription service configured)", zap.String("taskId", taskID))
	}
}

// StartGeneration sets task status to generating and starts async video synthesis.
func (s *TaskService) StartGeneration(taskID string, showSpeaker bool) error {
	task, err := s.store.GetByID(taskID)
	if err != nil {
		return fmt.Errorf("get task: %w", err)
	}
	task.Status = model.StatusGenerating
	if err := s.store.Save(task); err != nil {
		return fmt.Errorf("save task: %w", err)
	}
	go s.generateAsync(taskID, showSpeaker)
	return nil
}

// generateAsync calls the video service asynchronously.
func (s *TaskService) generateAsync(taskID string, showSpeaker bool) {
	if s.videoSvc != nil {
		s.videoSvc.Generate(taskID, showSpeaker)
	} else {
		s.logger.Info("video generation started (stub — no video service configured)", zap.String("taskId", taskID))
	}
}

// RetryTask resets a failed task to processing and restarts the transcription pipeline.
func (s *TaskService) RetryTask(taskID string) error {
	task, err := s.store.GetByID(taskID)
	if err != nil {
		return fmt.Errorf("get task: %w", err)
	}
	task.Status = model.StatusProcessing
	task.ErrorCode = ""
	task.ErrorMessage = ""
	if err := s.store.Save(task); err != nil {
		return fmt.Errorf("save task: %w", err)
	}
	go s.processAsync(taskID)
	return nil
}
