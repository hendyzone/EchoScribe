package service

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"echoscribe/backend/internal/model"
	"echoscribe/backend/pkg/audio"

	"go.uber.org/zap"
)

// VideoService handles async video generation using ffmpeg.
type VideoService struct {
	taskSvc     *TaskService
	synthesizer *audio.VideoSynthesizer
	uploadDir   string
	outputDir   string
	logger      *zap.Logger
}

// NewVideoService creates a VideoService.
func NewVideoService(
	taskSvc *TaskService,
	synthesizer *audio.VideoSynthesizer,
	uploadDir, outputDir string,
	logger *zap.Logger,
) *VideoService {
	return &VideoService{
		taskSvc:     taskSvc,
		synthesizer: synthesizer,
		uploadDir:   uploadDir,
		outputDir:   outputDir,
		logger:      logger,
	}
}

// Generate synthesizes a video for the given task asynchronously.
// Reads subtitles from the task, writes a temporary SRT file, calls ffmpeg,
// and updates task.json to completed or failed.
func (s *VideoService) Generate(taskID string, showSpeaker bool) {
	s.logger.Info("video generation started", zap.String("taskId", taskID), zap.Bool("showSpeaker", showSpeaker))

	task, err := s.taskSvc.GetTask(taskID)
	if err != nil {
		s.logger.Error("video generation: task not found", zap.String("taskId", taskID), zap.Error(err))
		return
	}

	// Build speaker name map: id → display name
	speakersMap := make(map[string]string)
	for _, sp := range task.Speakers {
		speakersMap[sp.ID] = sp.Name
	}

	// Write SRT subtitle file
	srtPath := filepath.Join(s.uploadDir, taskID, "subtitles.srt")
	if err := os.WriteFile(srtPath, []byte(generateSRT(task.Subtitles, speakersMap, showSpeaker)), 0644); err != nil {
		s.logger.Error("video generation: SRT write failed", zap.String("taskId", taskID), zap.Error(err))
		s.updateFailed(taskID, string(model.ErrVideoGenerationFailed), "无法创建字幕文件: "+err.Error())
		return
	}

	// Ensure output directory exists
	outputDir := filepath.Join(s.outputDir, taskID)
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		s.updateFailed(taskID, string(model.ErrVideoGenerationFailed), "无法创建输出目录: "+err.Error())
		return
	}

	audioPath := filepath.Join(s.uploadDir, taskID, "audio.mp3")
	outputPath := filepath.Join(outputDir, "video.mp4")

	// Use task-specific background if uploaded, otherwise let ffmpeg fall back to lavfi.
	backgroundPath := ""
	for _, ext := range []string{"jpg", "jpeg", "png"} {
		p := filepath.Join(s.uploadDir, taskID, "background."+ext)
		if _, err := os.Stat(p); err == nil {
			backgroundPath = p
			break
		}
	}

	s.logger.Info("video generation: calling ffmpeg",
		zap.String("taskId", taskID),
		zap.String("output", outputPath),
		zap.String("background", backgroundPath),
	)

	if err := s.synthesizer.Synthesize(audioPath, srtPath, outputPath, backgroundPath); err != nil {
		s.logger.Error("video generation: ffmpeg failed", zap.String("taskId", taskID), zap.Error(err))
		s.updateFailed(taskID, string(model.ErrVideoGenerationFailed), "ffmpeg 执行失败: "+err.Error())
		return
	}

	// Mark task as completed
	task.Status = model.StatusCompleted
	task.OutputFile = outputPath
	task.CompletedAt = time.Now().UTC().Format(time.RFC3339)
	task.ErrorCode = ""
	task.ErrorMessage = ""
	if err := s.taskSvc.UpdateTask(task); err != nil {
		s.logger.Error("video generation: failed to save completed task", zap.String("taskId", taskID), zap.Error(err))
		return
	}

	s.logger.Info("video generation completed", zap.String("taskId", taskID), zap.String("output", outputPath))
}

func (s *VideoService) updateFailed(taskID, code, msg string) {
	s.logger.Error("视频生成失败",
		zap.String("taskId", taskID),
		zap.String("errorCode", code),
		zap.String("errorMessage", msg),
	)
	task, err := s.taskSvc.GetTask(taskID)
	if err != nil {
		s.logger.Error("updateFailed: task not found", zap.String("taskId", taskID))
		return
	}
	task.Status = model.StatusFailed
	task.ErrorCode = model.ErrorCode(code)
	task.ErrorMessage = msg
	if err := s.taskSvc.UpdateTask(task); err != nil {
		s.logger.Error("updateFailed: save failed", zap.String("taskId", taskID), zap.Error(err))
	}
}

// generateSRT converts subtitle data to SRT-format string.
// When showSpeaker is true each entry is prefixed with "[SpeakerName] ".
func generateSRT(subtitles []model.Subtitle, speakersMap map[string]string, showSpeaker bool) string {
	var sb strings.Builder
	for _, sub := range subtitles {
		var line string
		if showSpeaker {
			name := speakersMap[sub.SpeakerID]
			if name == "" {
				name = sub.SpeakerID
			}
			line = fmt.Sprintf("[%s] %s", name, sub.Text)
		} else {
			line = sub.Text
		}
		fmt.Fprintf(&sb, "%d\n%s --> %s\n%s\n\n",
			sub.Index, sub.StartTime, sub.EndTime, line,
		)
	}
	return sb.String()
}
