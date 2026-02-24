package service

import (
	"errors"
	"path/filepath"
	"time"

	"echoscribe/backend/internal/model"
	"echoscribe/backend/pkg/openrouter"

	"go.uber.org/zap"
)

// Transcriber is the interface implemented by *openrouter.Client.
// Declaring it here allows TranscriptionService to be tested with a mock.
type Transcriber interface {
	Transcribe(audioPath string) (*openrouter.TranscribeResult, error)
}

// TranscriptionService handles async audio transcription via OpenRouter/Gemini.
type TranscriptionService struct {
	client    Transcriber
	taskSvc   *TaskService
	uploadDir string
	logger    *zap.Logger
}

// NewTranscriptionService creates a TranscriptionService.
func NewTranscriptionService(client Transcriber, taskSvc *TaskService, uploadDir string, logger *zap.Logger) *TranscriptionService {
	return &TranscriptionService{
		client:    client,
		taskSvc:   taskSvc,
		uploadDir: uploadDir,
		logger:    logger,
	}
}

// Process performs transcription for a task and updates task.json with the result.
func (s *TranscriptionService) Process(taskID string) {
	s.logger.Info("转录开始", zap.String("taskId", taskID))

	audioPath := filepath.Join(s.uploadDir, taskID, "audio.mp3")
	result, err := s.client.Transcribe(audioPath)
	if err != nil {
		errCode := model.ErrTranscriptionFailed
		if errors.Is(err, openrouter.ErrTranscriptionTimeout) {
			errCode = model.ErrTranscriptionTimeout
		}
		s.logger.Error("转录失败",
			zap.String("taskId", taskID),
			zap.String("errorCode", string(errCode)),
			zap.Error(err),
		)
		s.updateFailed(taskID, errCode, err.Error())
		return
	}

	task, err := s.taskSvc.GetTask(taskID)
	if err != nil {
		s.logger.Error("获取任务失败", zap.String("taskId", taskID), zap.Error(err))
		return
	}

	// Map transcription result to model types
	speakers := make([]model.Speaker, len(result.Speakers))
	for i, sp := range result.Speakers {
		speakers[i] = model.Speaker{ID: sp.ID, Name: sp.Name}
	}
	subtitles := make([]model.Subtitle, len(result.Subtitles))
	for i, sub := range result.Subtitles {
		subtitles[i] = model.Subtitle{
			Index:     sub.Index,
			SpeakerID: sub.SpeakerID,
			Text:      sub.Text,
			StartTime: sub.StartTime,
			EndTime:   sub.EndTime,
		}
	}

	task.Status = model.StatusTranscribed
	task.Speakers = speakers
	task.Subtitles = subtitles

	if err := s.taskSvc.UpdateTask(task); err != nil {
		s.logger.Error("保存转录结果失败", zap.String("taskId", taskID), zap.Error(err))
		return
	}
	s.logger.Info("转录完成", zap.String("taskId", taskID),
		zap.Int("speakers", len(speakers)), zap.Int("subtitles", len(subtitles)))
}

func (s *TranscriptionService) updateFailed(taskID string, code model.ErrorCode, msg string) {
	task, err := s.taskSvc.GetTask(taskID)
	if err != nil {
		return
	}
	task.Status = model.StatusFailed
	task.ErrorCode = code
	task.ErrorMessage = msg
	task.CompletedAt = time.Now().UTC().Format(time.RFC3339)
	s.taskSvc.UpdateTask(task) //nolint:errcheck
}
