package api

import (
	"net/http"
	"path/filepath"
	"strings"

	"echoscribe/backend/internal/service"

	"github.com/gin-gonic/gin"
)

// TaskHandler handles all /api/tasks/* HTTP endpoints.
type TaskHandler struct {
	taskSvc *service.TaskService
}

// NewTaskHandler creates a TaskHandler.
func NewTaskHandler(taskSvc *service.TaskService) *TaskHandler {
	return &TaskHandler{taskSvc: taskSvc}
}

// CreateTask handles POST /api/tasks (multipart/form-data with audio file).
func (h *TaskHandler) CreateTask(c *gin.Context) {
	fileHeader, err := c.FormFile("audio")
	if err != nil {
		respondError(c, http.StatusBadRequest, "INVALID_REQUEST", "请上传音频文件（字段名：audio）", false)
		return
	}

	// Validate file type — accept .mp3 extension or audio/mpeg content-type
	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	ct := fileHeader.Header.Get("Content-Type")
	if ext != ".mp3" && ct != "audio/mpeg" {
		respondError(c, http.StatusBadRequest, "INVALID_FORMAT", "仅支持 MP3 格式文件", false)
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
	c.JSON(http.StatusOK, gin.H{
		"data": gin.H{
			"taskId":    task.TaskID,
			"status":    task.Status,
			"createdAt": task.CreatedAt,
		},
	})
}
