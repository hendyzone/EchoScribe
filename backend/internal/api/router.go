package api

import (
	"net/http"

	"echoscribe/backend/internal/middleware"
	"echoscribe/backend/internal/service"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// SetupRouter creates and configures the Gin engine with middleware and routes.
// Middleware registration order: Recovery → Logger → CORS (Recovery must be outermost).
// maxUploadSize is the maximum allowed file size in bytes (0 = no limit).
func SetupRouter(logger *zap.Logger, taskSvc *service.TaskService, maxUploadSize int64, uploadDir string) *gin.Engine {
	r := gin.New()
	r.MaxMultipartMemory = 8 << 20 // 8 MB in memory; remainder spills to disk

	r.Use(middleware.Recovery(logger))
	r.Use(middleware.Logger(logger))
	r.Use(middleware.CORS())

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// API route group
	taskHandler := NewTaskHandler(taskSvc, maxUploadSize, uploadDir)
	api := r.Group("/api")
	{
		tasks := api.Group("/tasks")
		tasks.POST("", taskHandler.CreateTask)
		tasks.GET("/:taskId", taskHandler.GetTask)
		tasks.GET("/:taskId/subtitles", taskHandler.GetSubtitles)
		tasks.PUT("/:taskId/speakers", taskHandler.UpdateSpeakers)
		tasks.GET("/:taskId/audio", taskHandler.ServeAudio)
		tasks.POST("/:taskId/generate", taskHandler.GenerateVideo)
		tasks.POST("/:taskId/retry", taskHandler.RetryTask)
		tasks.GET("/:taskId/download", taskHandler.DownloadVideo)
		tasks.POST("/:taskId/background", taskHandler.UploadBackground)
	}

	return r
}

// respondError sends a structured error response conforming to the API contract:
// {"error": {"code": "...", "message": "...", "retryable": true/false}}
// All handlers MUST use this function — never hand-write error response bodies.
func respondError(c *gin.Context, status int, code, message string, retryable bool) {
	c.JSON(status, gin.H{
		"error": gin.H{
			"code":      code,
			"message":   message,
			"retryable": retryable,
		},
	})
}
