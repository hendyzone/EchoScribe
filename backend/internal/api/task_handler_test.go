package api

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"echoscribe/backend/internal/model"
	"echoscribe/backend/internal/service"
	"echoscribe/backend/internal/storage"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func setupRouterWithService(t *testing.T) *gin.Engine {
	t.Helper()
	router, _, _ := setupRouterWithStore(t)
	return router
}

func setupRouterWithStore(t *testing.T) (*gin.Engine, *storage.TaskStore, *service.TaskService) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	logger, _ := zap.NewDevelopment()
	dir := t.TempDir()
	uploadDir := filepath.Join(dir, "uploads")
	store, _ := storage.New(uploadDir, filepath.Join(dir, "outputs"))
	taskSvc := service.NewTaskService(store, logger)
	return SetupRouter(logger, taskSvc, 0, uploadDir), store, taskSvc
}

func setupRouterWithMaxSize(t *testing.T, maxBytes int64) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	logger, _ := zap.NewDevelopment()
	dir := t.TempDir()
	uploadDir := filepath.Join(dir, "uploads")
	store, _ := storage.New(uploadDir, filepath.Join(dir, "outputs"))
	taskSvc := service.NewTaskService(store, logger)
	return SetupRouter(logger, taskSvc, maxBytes, uploadDir)
}

func multipartMP3(t *testing.T, content []byte, filename string) (*bytes.Buffer, string) {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	fw, _ := w.CreateFormFile("audio", filename)
	fw.Write(content)
	w.Close()
	return &buf, w.FormDataContentType()
}

func TestCreateTask_Success(t *testing.T) {
	router := setupRouterWithService(t)

	body, ct := multipartMP3(t, []byte("fake-mp3-data"), "test.mp3")
	req, _ := http.NewRequest(http.MethodPost, "/api/tasks", body)
	req.Header.Set("Content-Type", ct)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected 201, got %d: %s", w.Code, w.Body.String())
	}

	var resp map[string]map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	data := resp["data"]
	if data["taskId"] == "" {
		t.Error("expected taskId in response")
	}
	if data["status"] != "processing" {
		t.Errorf("expected status=processing, got %v", data["status"])
	}
}

func TestCreateTask_InvalidFormat(t *testing.T) {
	router := setupRouterWithService(t)

	body, ct := multipartMP3(t, []byte("fake-data"), "test.txt")
	req, _ := http.NewRequest(http.MethodPost, "/api/tasks", body)
	req.Header.Set("Content-Type", ct)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	var resp map[string]map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp["error"]["code"] != "INVALID_FORMAT" {
		t.Errorf("expected INVALID_FORMAT, got %v", resp["error"]["code"])
	}
}

func TestCreateTask_MissingFile(t *testing.T) {
	router := setupRouterWithService(t)
	req, _ := http.NewRequest(http.MethodPost, "/api/tasks", nil)
	req.Header.Set("Content-Type", "multipart/form-data")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestGetTask_NotFound(t *testing.T) {
	router := setupRouterWithService(t)
	req, _ := http.NewRequest(http.MethodGet, "/api/tasks/nonexistent", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

func TestGetTask_Success(t *testing.T) {
	router := setupRouterWithService(t)

	// First create a task
	body, ct := multipartMP3(t, []byte("fake-mp3"), "audio.mp3")
	req, _ := http.NewRequest(http.MethodPost, "/api/tasks", body)
	req.Header.Set("Content-Type", ct)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	var createResp map[string]map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &createResp)
	taskID := createResp["data"]["taskId"].(string)

	// Now get it
	req2, _ := http.NewRequest(http.MethodGet, "/api/tasks/"+taskID, nil)
	w2 := httptest.NewRecorder()
	router.ServeHTTP(w2, req2)

	if w2.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", w2.Code, w2.Body.String())
	}
	var getResp map[string]map[string]interface{}
	json.Unmarshal(w2.Body.Bytes(), &getResp)
	if getResp["data"]["taskId"] != taskID {
		t.Errorf("expected taskId %s, got %v", taskID, getResp["data"]["taskId"])
	}
}

func TestGetSubtitles_NotTranscribed(t *testing.T) {
	router := setupRouterWithService(t)

	// Create a task (status=processing)
	body, ct := multipartMP3(t, []byte("fake-mp3"), "audio.mp3")
	req, _ := http.NewRequest(http.MethodPost, "/api/tasks", body)
	req.Header.Set("Content-Type", ct)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	var createResp map[string]map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &createResp)
	taskID := createResp["data"]["taskId"].(string)

	// Request subtitles before transcription
	req2, _ := http.NewRequest(http.MethodGet, "/api/tasks/"+taskID+"/subtitles", nil)
	w2 := httptest.NewRecorder()
	router.ServeHTTP(w2, req2)

	if w2.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d: %s", w2.Code, w2.Body.String())
	}
	var resp map[string]map[string]interface{}
	json.Unmarshal(w2.Body.Bytes(), &resp)
	if resp["error"]["code"] != "NOT_TRANSCRIBED" {
		t.Errorf("expected NOT_TRANSCRIBED, got %v", resp["error"]["code"])
	}
}

func TestUpdateSpeakers_Success(t *testing.T) {
	router := setupRouterWithService(t)

	// Create a task
	body, ct := multipartMP3(t, []byte("fake-mp3"), "audio.mp3")
	req, _ := http.NewRequest(http.MethodPost, "/api/tasks", body)
	req.Header.Set("Content-Type", ct)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	var createResp map[string]map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &createResp)
	taskID := createResp["data"]["taskId"].(string)

	// Update speakers
	payload := `{"speakers":[{"id":"sp1","name":"Alice"},{"id":"sp2","name":"Bob"}]}`
	req2, _ := http.NewRequest(http.MethodPut, "/api/tasks/"+taskID+"/speakers", bytes.NewBufferString(payload))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	router.ServeHTTP(w2, req2)

	if w2.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", w2.Code, w2.Body.String())
	}
	var resp map[string]map[string]interface{}
	json.Unmarshal(w2.Body.Bytes(), &resp)
	speakers, ok := resp["data"]["speakers"].([]interface{})
	if !ok || len(speakers) != 2 {
		t.Errorf("expected 2 speakers in response, got %v", resp["data"]["speakers"])
	}
}

func TestGenerateVideo_NotTranscribed(t *testing.T) {
	router := setupRouterWithService(t)

	// Create a task (status=processing)
	body, ct := multipartMP3(t, []byte("fake-mp3"), "audio.mp3")
	req, _ := http.NewRequest(http.MethodPost, "/api/tasks", body)
	req.Header.Set("Content-Type", ct)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	var createResp map[string]map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &createResp)
	taskID := createResp["data"]["taskId"].(string)

	// POST generate — should fail because status is 'processing'
	req2, _ := http.NewRequest(http.MethodPost, "/api/tasks/"+taskID+"/generate", nil)
	w2 := httptest.NewRecorder()
	router.ServeHTTP(w2, req2)

	if w2.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d: %s", w2.Code, w2.Body.String())
	}
	var resp map[string]map[string]interface{}
	json.Unmarshal(w2.Body.Bytes(), &resp)
	if resp["error"]["code"] != "INVALID_STATE" {
		t.Errorf("expected INVALID_STATE, got %v", resp["error"]["code"])
	}
}

func TestGenerateVideo_Success(t *testing.T) {
	router, store, _ := setupRouterWithStore(t)

	// Directly insert a task with transcribed status
	task := &model.Task{
		TaskID:    "test-generate-task",
		Status:    model.StatusTranscribed,
		Speakers:  []model.Speaker{},
		Subtitles: []model.Subtitle{},
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
	if err := store.Save(task); err != nil {
		t.Fatalf("failed to save task: %v", err)
	}

	req, _ := http.NewRequest(http.MethodPost, "/api/tasks/test-generate-task/generate", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var resp map[string]map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp["data"]["status"] != "generating" {
		t.Errorf("expected status=generating, got %v", resp["data"]["status"])
	}
}

func TestGetTask_FailedWithDetails(t *testing.T) {
	router, store, _ := setupRouterWithStore(t)

	task := &model.Task{
		TaskID:       "failed-task-id",
		Status:       model.StatusFailed,
		ErrorCode:    model.ErrTranscriptionFailed,
		ErrorMessage: "Gemini API 暂时不可用",
		Speakers:     []model.Speaker{},
		Subtitles:    []model.Subtitle{},
		CreatedAt:    time.Now().UTC().Format(time.RFC3339),
	}
	store.Save(task)

	req, _ := http.NewRequest(http.MethodGet, "/api/tasks/failed-task-id", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var resp map[string]map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp["data"]["errorCode"] != string(model.ErrTranscriptionFailed) {
		t.Errorf("expected errorCode=%s, got %v", model.ErrTranscriptionFailed, resp["data"]["errorCode"])
	}
	if resp["data"]["errorMessage"] != "Gemini API 暂时不可用" {
		t.Errorf("expected errorMessage, got %v", resp["data"]["errorMessage"])
	}
}

func TestRetryTask_Success(t *testing.T) {
	router, store, _ := setupRouterWithStore(t)

	// Insert a failed task
	task := &model.Task{
		TaskID:       "retry-task-id",
		Status:       model.StatusFailed,
		ErrorCode:    model.ErrTranscriptionFailed,
		ErrorMessage: "Gemini API 暂时不可用",
		Speakers:     []model.Speaker{},
		Subtitles:    []model.Subtitle{},
		CreatedAt:    time.Now().UTC().Format(time.RFC3339),
	}
	store.Save(task)

	req, _ := http.NewRequest(http.MethodPost, "/api/tasks/retry-task-id/retry", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var resp map[string]map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp["data"]["status"] != "processing" {
		t.Errorf("expected status=processing, got %v", resp["data"]["status"])
	}
}

func TestRetryTask_NotFailed(t *testing.T) {
	router := setupRouterWithService(t)

	// Create a task (status=processing) — retry should fail
	body, ct := multipartMP3(t, []byte("fake-mp3"), "audio.mp3")
	req, _ := http.NewRequest(http.MethodPost, "/api/tasks", body)
	req.Header.Set("Content-Type", ct)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	var createResp map[string]map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &createResp)
	taskID := createResp["data"]["taskId"].(string)

	req2, _ := http.NewRequest(http.MethodPost, "/api/tasks/"+taskID+"/retry", nil)
	w2 := httptest.NewRecorder()
	router.ServeHTTP(w2, req2)

	if w2.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d: %s", w2.Code, w2.Body.String())
	}
	var resp map[string]map[string]interface{}
	json.Unmarshal(w2.Body.Bytes(), &resp)
	if resp["error"]["code"] != "INVALID_STATE" {
		t.Errorf("expected INVALID_STATE, got %v", resp["error"]["code"])
	}
}

func TestCreateTask_TooLarge(t *testing.T) {
	// Allow only 10 bytes — our fake MP3 content will exceed this
	router := setupRouterWithMaxSize(t, 10)

	body, ct := multipartMP3(t, []byte("fake-mp3-data-exceeds-limit"), "test.mp3")
	req, _ := http.NewRequest(http.MethodPost, "/api/tasks", body)
	req.Header.Set("Content-Type", ct)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
	var resp map[string]map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp["error"]["code"] != "UPLOAD_TOO_LARGE" {
		t.Errorf("expected UPLOAD_TOO_LARGE, got %v", resp["error"]["code"])
	}
}

func TestGetSubtitles_Success(t *testing.T) {
	router, store, _ := setupRouterWithStore(t)

	// Insert a transcribed task with actual speakers and subtitles data
	task := &model.Task{
		TaskID: "test-subtitles-task",
		Status: model.StatusTranscribed,
		Speakers: []model.Speaker{
			{ID: "S1", Name: "说话人1"},
			{ID: "S2", Name: "说话人2"},
		},
		Subtitles: []model.Subtitle{
			{Index: 1, SpeakerID: "S1", Text: "大家好", StartTime: "00:00:01,000", EndTime: "00:00:03,000"},
			{Index: 2, SpeakerID: "S2", Text: "你好", StartTime: "00:00:04,000", EndTime: "00:00:06,000"},
		},
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
	if err := store.Save(task); err != nil {
		t.Fatalf("store.Save: %v", err)
	}

	req, _ := http.NewRequest(http.MethodGet, "/api/tasks/test-subtitles-task/subtitles", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	var resp struct {
		Data struct {
			Speakers  []map[string]interface{} `json:"speakers"`
			Subtitles []map[string]interface{} `json:"subtitles"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if len(resp.Data.Speakers) != 2 {
		t.Errorf("speakers count = %d, want 2", len(resp.Data.Speakers))
	}
	if resp.Data.Speakers[0]["id"] != "S1" {
		t.Errorf("speakers[0].id = %v, want S1", resp.Data.Speakers[0]["id"])
	}
	if len(resp.Data.Subtitles) != 2 {
		t.Errorf("subtitles count = %d, want 2", len(resp.Data.Subtitles))
	}
	sub := resp.Data.Subtitles[0]
	if sub["speakerId"] != "S1" {
		t.Errorf("subtitles[0].speakerId = %v, want S1", sub["speakerId"])
	}
	if sub["text"] != "大家好" {
		t.Errorf("subtitles[0].text = %v, want 大家好", sub["text"])
	}
	if sub["startTime"] != "00:00:01,000" {
		t.Errorf("subtitles[0].startTime = %v, want 00:00:01,000", sub["startTime"])
	}
}

func TestGetSubtitles_NotFound(t *testing.T) {
	router := setupRouterWithService(t)

	req, _ := http.NewRequest(http.MethodGet, "/api/tasks/nonexistent-task/subtitles", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d: %s", w.Code, w.Body.String())
	}
	var resp map[string]map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp["error"]["code"] != "TASK_NOT_FOUND" {
		t.Errorf("expected TASK_NOT_FOUND, got %v", resp["error"]["code"])
	}
}

func TestDownloadVideo_TaskNotFound(t *testing.T) {
	router := setupRouterWithService(t)

	req, _ := http.NewRequest(http.MethodGet, "/api/tasks/nonexistent-task/download", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d: %s", w.Code, w.Body.String())
	}
	var resp map[string]map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp["error"]["code"] != "TASK_NOT_FOUND" {
		t.Errorf("expected TASK_NOT_FOUND, got %v", resp["error"]["code"])
	}
}

func TestDownloadVideo_NotCompleted(t *testing.T) {
	router, store, _ := setupRouterWithStore(t)

	// Insert a task with status=processing (not completed)
	task := &model.Task{
		TaskID:    "download-processing-task",
		Status:    model.StatusProcessing,
		Speakers:  []model.Speaker{},
		Subtitles: []model.Subtitle{},
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
	if err := store.Save(task); err != nil {
		t.Fatalf("failed to save task: %v", err)
	}

	req, _ := http.NewRequest(http.MethodGet, "/api/tasks/download-processing-task/download", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d: %s", w.Code, w.Body.String())
	}
	var resp map[string]map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp["error"]["code"] != "NOT_COMPLETED" {
		t.Errorf("expected NOT_COMPLETED, got %v", resp["error"]["code"])
	}
}

func TestDownloadVideo_Success(t *testing.T) {
	router, store, _ := setupRouterWithStore(t)

	// Create a real temporary MP4 file for Gin's FileAttachment to serve
	tmpFile, err := os.CreateTemp(t.TempDir(), "echoscribe-*.mp4")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	tmpFile.WriteString("fake-mp4-content")
	tmpFile.Close()
	defer os.Remove(tmpFile.Name())

	// Insert a completed task pointing to the temp file
	task := &model.Task{
		TaskID:      "download-completed-task",
		Status:      model.StatusCompleted,
		OutputFile:  tmpFile.Name(),
		Speakers:    []model.Speaker{},
		Subtitles:   []model.Subtitle{},
		CreatedAt:   time.Now().UTC().Format(time.RFC3339),
		CompletedAt: time.Now().UTC().Format(time.RFC3339),
	}
	if err := store.Save(task); err != nil {
		t.Fatalf("failed to save task: %v", err)
	}

	req, _ := http.NewRequest(http.MethodGet, "/api/tasks/download-completed-task/download", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	cd := w.Header().Get("Content-Disposition")
	if !strings.Contains(cd, "echoscribe-video.mp4") {
		t.Errorf("expected Content-Disposition to contain echoscribe-video.mp4, got: %s", cd)
	}
}
