package service

import (
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"echoscribe/backend/internal/model"
	"echoscribe/backend/pkg/openrouter"

	"go.uber.org/zap"
)

// Transcriber is the interface implemented by *openrouter.Client.
type Transcriber interface {
	Transcribe(audioPath string) (*openrouter.TranscribeResult, error)
}

// Splitter can split an audio file into sequential chunks.
type Splitter interface {
	Split(inputPath, chunksDir string, chunkSeconds int) ([]string, error)
}

// TranscriptionService handles async audio transcription via OpenRouter/Gemini.
type TranscriptionService struct {
	client    Transcriber
	splitter  Splitter
	taskSvc   *TaskService
	uploadDir string
	logger    *zap.Logger
}

// NewTranscriptionService creates a TranscriptionService.
func NewTranscriptionService(client Transcriber, splitter Splitter, taskSvc *TaskService, uploadDir string, logger *zap.Logger) *TranscriptionService {
	return &TranscriptionService{
		client:    client,
		splitter:  splitter,
		taskSvc:   taskSvc,
		uploadDir: uploadDir,
		logger:    logger,
	}
}

// Process splits the audio into chunks, transcribes each, merges the results,
// and updates task.json to transcribed or failed.
func (s *TranscriptionService) Process(taskID string) {
	s.logger.Info("转录开始", zap.String("taskId", taskID))

	audioPath := filepath.Join(s.uploadDir, taskID, "audio.mp3")
	chunksDir := filepath.Join(s.uploadDir, taskID, "chunks")

	chunks, err := s.splitter.Split(audioPath, chunksDir, chunkSeconds)
	if err != nil {
		s.logger.Error("音频分片失败", zap.String("taskId", taskID), zap.Error(err))
		s.updateFailed(taskID, model.ErrTranscriptionFailed, err.Error())
		return
	}
	s.logger.Info("音频分片完成", zap.String("taskId", taskID), zap.Int("chunks", len(chunks)))

	results := make([]*openrouter.TranscribeResult, 0, len(chunks))
	for i, chunkPath := range chunks {
		s.logger.Info("转录分片", zap.String("taskId", taskID),
			zap.Int("chunk", i+1), zap.Int("total", len(chunks)))
		result, err := s.client.Transcribe(chunkPath)
		if err != nil {
			errCode := model.ErrTranscriptionFailed
			if errors.Is(err, openrouter.ErrTranscriptionTimeout) {
				errCode = model.ErrTranscriptionTimeout
			}
			s.logger.Error("分片转录失败", zap.String("taskId", taskID),
				zap.Int("chunk", i+1), zap.String("errorCode", string(errCode)), zap.Error(err))
			s.updateFailed(taskID, errCode, err.Error())
			return
		}
		results = append(results, result)
	}

	merged := mergeChunkResults(results, chunkSeconds)

	task, err := s.taskSvc.GetTask(taskID)
	if err != nil {
		s.logger.Error("获取任务失败", zap.String("taskId", taskID), zap.Error(err))
		return
	}

	speakers := make([]model.Speaker, len(merged.Speakers))
	for i, sp := range merged.Speakers {
		speakers[i] = model.Speaker{ID: sp.ID, Name: sp.Name}
	}
	subtitles := make([]model.Subtitle, len(merged.Subtitles))
	for i, sub := range merged.Subtitles {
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

// chunkSeconds is the max duration per chunk sent to the transcription API.
const chunkSeconds = 300 // 5 minutes

// mergeChunkResults merges transcription results from multiple chunks into one.
// Timestamps are offset by chunkIdx * chunkSeconds.
// Speakers with the same name across chunks are unified under one ID.
func mergeChunkResults(results []*openrouter.TranscribeResult, chunkSecs int) *openrouter.TranscribeResult {
	speakerNameToID := make(map[string]string)
	var globalSpeakers []openrouter.SpeakerResult

	for _, r := range results {
		for _, sp := range r.Speakers {
			if _, exists := speakerNameToID[sp.Name]; !exists {
				globalID := fmt.Sprintf("S%d", len(globalSpeakers)+1)
				speakerNameToID[sp.Name] = globalID
				globalSpeakers = append(globalSpeakers, openrouter.SpeakerResult{ID: globalID, Name: sp.Name})
			}
		}
	}

	var globalSubtitles []openrouter.SubtitleResult
	subtitleIdx := 1

	for chunkIdx, r := range results {
		offsetSecs := chunkIdx * chunkSecs

		localToGlobal := make(map[string]string)
		for _, sp := range r.Speakers {
			localToGlobal[sp.ID] = speakerNameToID[sp.Name]
		}

		for _, sub := range r.Subtitles {
			globalSpeakerID := localToGlobal[sub.SpeakerID]
			if globalSpeakerID == "" {
				globalSpeakerID = sub.SpeakerID
			}
			globalSubtitles = append(globalSubtitles, openrouter.SubtitleResult{
				Index:     subtitleIdx,
				SpeakerID: globalSpeakerID,
				Text:      sub.Text,
				StartTime: addOffset(sub.StartTime, offsetSecs),
				EndTime:   addOffset(sub.EndTime, offsetSecs),
			})
			subtitleIdx++
		}
	}

	return &openrouter.TranscribeResult{
		Speakers:  globalSpeakers,
		Subtitles: globalSubtitles,
	}
}

// addOffset adds offsetSecs to a timestamp in "HH:MM:SS,mmm" format.
func addOffset(ts string, offsetSecs int) string {
	if offsetSecs == 0 {
		return ts
	}
	var h, m, s, ms int
	if n, _ := fmt.Sscanf(ts, "%d:%d:%d,%d", &h, &m, &s, &ms); n != 4 {
		return ts
	}
	totalMs := (h*3600+m*60+s)*1000 + ms + offsetSecs*1000
	ms = totalMs % 1000
	totalMs /= 1000
	s = totalMs % 60
	totalMs /= 60
	m = totalMs % 60
	h = totalMs / 60
	return fmt.Sprintf("%02d:%02d:%02d,%03d", h, m, s, ms)
}
