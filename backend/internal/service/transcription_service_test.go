package service

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"echoscribe/backend/internal/model"
	"echoscribe/backend/internal/storage"
	"echoscribe/backend/pkg/openrouter"

	"go.uber.org/zap"
)

// mockTranscriber implements Transcriber with pre-configured result or error.
type mockTranscriber struct {
	result *openrouter.TranscribeResult
	err    error
}

func (m *mockTranscriber) Transcribe(_ string) (*openrouter.TranscribeResult, error) {
	return m.result, m.err
}

// mockSplitter implements Splitter by returning the input path as a single chunk.
type mockSplitter struct{}

func (m *mockSplitter) Split(inputPath, _ string, _, _ int) ([]string, error) {
	return []string{inputPath}, nil
}

// setupTranscriptionTest constructs a TranscriptionService backed by an in-memory/tmp TaskStore.
func setupTranscriptionTest(t *testing.T, client Transcriber) (*TranscriptionService, *TaskService, string) {
	t.Helper()
	dir := t.TempDir()
	uploadDir := filepath.Join(dir, "uploads")
	outputDir := filepath.Join(dir, "outputs")
	store, err := storage.New(uploadDir, outputDir)
	if err != nil {
		t.Fatalf("storage.New: %v", err)
	}
	logger := zap.NewNop()
	taskSvc := NewTaskService(store, logger)
	svc := NewTranscriptionService(client, &mockSplitter{}, taskSvc, uploadDir, logger)
	return svc, taskSvc, uploadDir
}

// seedTask persists a processing-status task so Process() can retrieve it.
func seedTask(t *testing.T, taskSvc *TaskService, taskID string) {
	t.Helper()
	task := &model.Task{
		TaskID:    taskID,
		Status:    model.StatusProcessing,
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
	if err := taskSvc.UpdateTask(task); err != nil {
		t.Fatalf("seedTask UpdateTask: %v", err)
	}
}

// seedAudio creates a minimal fake audio.mp3 under uploadDir/{taskID}/.
// store.Save() already created the directory, so only the file write is needed.
func seedAudio(t *testing.T, uploadDir, taskID string) {
	t.Helper()
	audioPath := filepath.Join(uploadDir, taskID, "audio.mp3")
	if err := os.WriteFile(audioPath, []byte("fake-mp3-data"), 0600); err != nil {
		t.Fatalf("seedAudio: %v", err)
	}
}

// ---------- AC1 + AC4: successful transcription ----------

func TestProcess_Success_UpdatesStatusTranscribed(t *testing.T) {
	mock := &mockTranscriber{
		result: &openrouter.TranscribeResult{
			Speakers: []openrouter.SpeakerResult{
				{ID: "S1", Name: "说话人1"},
				{ID: "S2", Name: "说话人2"},
			},
			Subtitles: []openrouter.SubtitleResult{
				{Index: 1, SpeakerID: "S1", Text: "大家好", StartTime: "00:00:01,000", EndTime: "00:00:03,000"},
				{Index: 2, SpeakerID: "S2", Text: "你好", StartTime: "00:00:04,000", EndTime: "00:00:06,000"},
			},
		},
	}

	svc, taskSvc, uploadDir := setupTranscriptionTest(t, mock)
	const taskID = "task-success-1"
	seedTask(t, taskSvc, taskID)
	seedAudio(t, uploadDir, taskID)

	svc.Process(taskID)

	task, err := taskSvc.GetTask(taskID)
	if err != nil {
		t.Fatalf("GetTask: %v", err)
	}

	// AC1: status updated to transcribed
	if task.Status != model.StatusTranscribed {
		t.Errorf("status = %q, want %q", task.Status, model.StatusTranscribed)
	}

	// AC1: speakers persisted
	if len(task.Speakers) != 2 {
		t.Fatalf("speakers count = %d, want 2", len(task.Speakers))
	}
	if task.Speakers[0].ID != "S1" || task.Speakers[0].Name != "说话人1" {
		t.Errorf("speakers[0] = %+v, want {ID:S1 Name:说话人1}", task.Speakers[0])
	}
	if task.Speakers[1].ID != "S2" {
		t.Errorf("speakers[1].ID = %q, want S2", task.Speakers[1].ID)
	}

	// AC1 + AC4: subtitles persisted with correct structure
	if len(task.Subtitles) != 2 {
		t.Fatalf("subtitles count = %d, want 2", len(task.Subtitles))
	}
	sub := task.Subtitles[0]
	if sub.Index != 1 {
		t.Errorf("subtitles[0].Index = %d, want 1", sub.Index)
	}
	if sub.SpeakerID != "S1" {
		t.Errorf("subtitles[0].SpeakerID = %q, want S1", sub.SpeakerID)
	}
	if sub.Text != "大家好" {
		t.Errorf("subtitles[0].Text = %q, want 大家好", sub.Text)
	}
	if sub.StartTime != "00:00:01,000" {
		t.Errorf("subtitles[0].StartTime = %q, want 00:00:01,000", sub.StartTime)
	}
	if sub.EndTime != "00:00:03,000" {
		t.Errorf("subtitles[0].EndTime = %q, want 00:00:03,000", sub.EndTime)
	}

	// AC1: no error fields set on success
	if task.ErrorCode != "" {
		t.Errorf("errorCode should be empty on success, got %q", task.ErrorCode)
	}
}

// ---------- AC2: TRANSCRIPTION_TIMEOUT ----------

func TestProcess_TranscriptionTimeout_UpdatesStatusFailed(t *testing.T) {
	mock := &mockTranscriber{
		err: fmt.Errorf("%w: context deadline exceeded", openrouter.ErrTranscriptionTimeout),
	}

	svc, taskSvc, uploadDir := setupTranscriptionTest(t, mock)
	const taskID = "task-timeout-1"
	seedTask(t, taskSvc, taskID)
	seedAudio(t, uploadDir, taskID)

	svc.Process(taskID)

	task, err := taskSvc.GetTask(taskID)
	if err != nil {
		t.Fatalf("GetTask: %v", err)
	}

	if task.Status != model.StatusFailed {
		t.Errorf("status = %q, want %q", task.Status, model.StatusFailed)
	}
	if task.ErrorCode != model.ErrTranscriptionTimeout {
		t.Errorf("errorCode = %q, want %q", task.ErrorCode, model.ErrTranscriptionTimeout)
	}
	if task.ErrorMessage == "" {
		t.Error("errorMessage should not be empty on failure")
	}
	if task.CompletedAt == "" {
		t.Error("completedAt should be set on failure")
	}
}

// ---------- AC2: TRANSCRIPTION_FAILED ----------

func TestProcess_TranscriptionFailed_UpdatesStatusFailed(t *testing.T) {
	mock := &mockTranscriber{
		err: fmt.Errorf("%w: HTTP 429 rate limited", openrouter.ErrTranscriptionFailed),
	}

	svc, taskSvc, uploadDir := setupTranscriptionTest(t, mock)
	const taskID = "task-failed-1"
	seedTask(t, taskSvc, taskID)
	seedAudio(t, uploadDir, taskID)

	svc.Process(taskID)

	task, err := taskSvc.GetTask(taskID)
	if err != nil {
		t.Fatalf("GetTask: %v", err)
	}

	if task.Status != model.StatusFailed {
		t.Errorf("status = %q, want %q", task.Status, model.StatusFailed)
	}
	if task.ErrorCode != model.ErrTranscriptionFailed {
		t.Errorf("errorCode = %q, want %q", task.ErrorCode, model.ErrTranscriptionFailed)
	}
	if task.ErrorMessage == "" {
		t.Error("errorMessage should not be empty on failure")
	}
}

// ---------- AC2: unknown error falls back to TRANSCRIPTION_FAILED ----------

func TestProcess_UnknownError_FallsBackToTranscriptionFailed(t *testing.T) {
	mock := &mockTranscriber{err: fmt.Errorf("unexpected network error")}

	svc, taskSvc, uploadDir := setupTranscriptionTest(t, mock)
	const taskID = "task-unknown-1"
	seedTask(t, taskSvc, taskID)
	seedAudio(t, uploadDir, taskID)

	svc.Process(taskID)

	task, _ := taskSvc.GetTask(taskID)
	if task.Status != model.StatusFailed {
		t.Errorf("status = %q, want failed", task.Status)
	}
	if task.ErrorCode != model.ErrTranscriptionFailed {
		t.Errorf("errorCode = %q, want TRANSCRIPTION_FAILED", task.ErrorCode)
	}
}
