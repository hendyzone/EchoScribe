package api

import (
	"net/http"
	"path/filepath"
	"strings"

	"echoscribe/backend/internal/model"
	"echoscribe/backend/internal/service"

	"github.com/gin-gonic/gin"
)

// TaskHandler handles all /api/tasks/* HTTP endpoints.
type TaskHandler struct {
	taskSvc       *service.TaskService
	maxUploadSize int64 // bytes; 0 means no limit
}

// NewTaskHandler creates a TaskHandler.
func NewTaskHandler(taskSvc *service.TaskService, maxUploadSize int64) *TaskHandler {
	return &TaskHandler{taskSvc: taskSvc, maxUploadSize: maxUploadSize}
}

// CreateTask handles POST /api/tasks (multipart/form-data with audio file).
func (h *TaskHandler) CreateTask(c *gin.Context) {
	fileHeader, err := c.FormFile("audio")
	if err != nil {
		respondError(c, http.StatusBadRequest, "INVALID_REQUEST", "请上传音频文件（字段名：audio）", false)
		return
	}

	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	ct := fileHeader.Header.Get("Content-Type")
	if ext != ".mp3" && ct != "audio/mpeg" {
		respondError(c, http.StatusBadRequest, "INVALID_FORMAT", "仅支持 MP3 格式文件", false)
		return
	}

	if h.maxUploadSize > 0 && fileHeader.Size > h.maxUploadSize {
		respondError(c, http.StatusBadRequest, "UPLOAD_TOO_LARGE", "文件大小超出限制", false)
		return
	}

	file, err := fileHeader.Open()
	if err != nil {
		respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "无法读取上传文件", false)
		return
	}
	defer file.Close()

	task, err := h.taskSvc.CreateTask(file, fileHeader.Filename)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "任务创建失败: "+err.Error(), false)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"data": gin.H{
			"taskId": task.TaskID,
			"status": task.Status,
		},
	})
}

// GetTask handles GET /api/tasks/:taskId.
func (h *TaskHandler) GetTask(c *gin.Context) {
	taskID := c.Param("taskId")
	task, err := h.taskSvc.GetTask(taskID)
	if err != nil {
		respondError(c, http.StatusNotFound, "TASK_NOT_FOUND", "任务不存在", false)
		return
	}
	data := gin.H{
		"taskId":    task.TaskID,
		"status":    task.Status,
		"createdAt": task.CreatedAt,
	}
	// Include error details when task has failed so the frontend can display them
	if task.Status == model.StatusFailed {
		data["errorCode"] = task.ErrorCode
		data["errorMessage"] = task.ErrorMessage
	}
	c.JSON(http.StatusOK, gin.H{"data": data})
}

// GetSubtitles handles GET /api/tasks/:taskId/subtitles.
func (h *TaskHandler) GetSubtitles(c *gin.Context) {
	taskID := c.Param("taskId")
	task, err := h.taskSvc.GetTask(taskID)
	if err != nil {
		respondError(c, http.StatusNotFound, "TASK_NOT_FOUND", "任务不存在", false)
		return
	}
	if task.Status != model.StatusTranscribed && task.Status != model.StatusGenerating &&
		task.Status != model.StatusCompleted {
		respondError(c, http.StatusBadRequest, "NOT_TRANSCRIBED", "任务尚未转录完成", false)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"data": gin.H{
			"speakers":  task.Speakers,
			"subtitles": task.Subtitles,
		},
	})
}

// UpdateSpeakers handles PUT /api/tasks/:taskId/speakers.
func (h *TaskHandler) UpdateSpeakers(c *gin.Context) {
	taskID := c.Param("taskId")
	task, err := h.taskSvc.GetTask(taskID)
	if err != nil {
		respondError(c, http.StatusNotFound, "TASK_NOT_FOUND", "任务不存在", false)
		return
	}
	var body struct {
		Speakers []model.Speaker `json:"speakers"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		respondError(c, http.StatusBadRequest, "INVALID_REQUEST", "请求格式错误", false)
		return
	}
	task.Speakers = body.Speakers
	if err := h.taskSvc.UpdateTask(task); err != nil {
		respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "更新失败", false)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"speakers": task.Speakers}})
}

// ServeAudio handles GET /api/tasks/:taskId/audio.
// Streams the original MP3 audio file back to the client.
func (h *TaskHandler) ServeAudio(c *gin.Context) {
	taskID := c.Param("taskId")
	task, err := h.taskSvc.GetTask(taskID)
	if err != nil {
		respondError(c, http.StatusNotFound, "TASK_NOT_FOUND", "任务不存在", false)
		return
	}
	c.File(task.OriginalFile)
}

// GenerateVideo handles POST /api/tasks/:taskId/generate.
// Sets task status to generating and starts async video synthesis.
func (h *TaskHandler) GenerateVideo(c *gin.Context) {
	taskID := c.Param("taskId")
	task, err := h.taskSvc.GetTask(taskID)
	if err != nil {
		respondError(c, http.StatusNotFound, "TASK_NOT_FOUND", "任务不存在", false)
		return
	}
	if task.Status != model.StatusTranscribed {
		respondError(c, http.StatusBadRequest, "INVALID_STATE", "任务尚未转录完成，无法生成视频", false)
		return
	}
	if err := h.taskSvc.StartGeneration(taskID); err != nil {
		respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "启动视频生成失败: "+err.Error(), false)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"status": model.StatusGenerating}})
}

// RetryTask handles POST /api/tasks/:taskId/retry.
// Resets a failed task to processing and re-launches the transcription pipeline.
func (h *TaskHandler) RetryTask(c *gin.Context) {
	taskID := c.Param("taskId")
	task, err := h.taskSvc.GetTask(taskID)
	if err != nil {
		respondError(c, http.StatusNotFound, "TASK_NOT_FOUND", "任务不存在", false)
		return
	}
	if task.Status != model.StatusFailed {
		respondError(c, http.StatusBadRequest, "INVALID_STATE", "任务当前状态不允许重试", false)
		return
	}
	if err := h.taskSvc.RetryTask(taskID); err != nil {
		respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "重试失败: "+err.Error(), false)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"status": model.StatusProcessing}})
}

// DownloadVideo handles GET /api/tasks/:taskId/download.
// Validates the output file path from task.json and streams the MP4 to the client.
func (h *TaskHandler) DownloadVideo(c *gin.Context) {
	taskID := c.Param("taskId")
	task, err := h.taskSvc.GetTask(taskID)
	if err != nil {
		respondError(c, http.StatusNotFound, "TASK_NOT_FOUND", "任务不存在", false)
		return
	}
	if task.Status != model.StatusCompleted || task.OutputFile == "" {
		respondError(c, http.StatusNotFound, "NOT_COMPLETED", "视频尚未生成完成", false)
		return
	}
	c.FileAttachment(task.OutputFile, "echoscribe-video.mp4")
}
