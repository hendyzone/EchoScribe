package api

import (
	"net/http"

	"echoscribe/backend/internal/middleware"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// SetupRouter creates and configures the Gin engine with middleware and routes.
// Middleware registration order: Recovery → Logger → CORS (Recovery must be outermost).
func SetupRouter(logger *zap.Logger) *gin.Engine {
	r := gin.New() // Use gin.New() to manually control middleware, not gin.Default()

	r.Use(middleware.Recovery(logger))
	r.Use(middleware.Logger(logger))
	r.Use(middleware.CORS())

	// Health check endpoint — returns bare {"status":"ok"} (not wrapped in {"data":...})
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// API route group — handlers populated by subsequent stories
	api := r.Group("/api")
	{
		_ = api.Group("/tasks") // Story 2.1+ will register task handlers here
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
