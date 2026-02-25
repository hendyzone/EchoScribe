package main

import (
	"fmt"
	"log"
	"strconv"
	"strings"

	"echoscribe/backend/configs"
	"echoscribe/backend/internal/api"
	"echoscribe/backend/internal/scheduler"
	"echoscribe/backend/internal/service"
	"echoscribe/backend/internal/storage"
	"echoscribe/backend/pkg/audio"
	"echoscribe/backend/pkg/openrouter"

	"go.uber.org/zap"
)

// parseSize converts a size string like "500MB" or "2GB" to bytes.
// Returns 0 (no limit) if the string cannot be parsed.
func parseSize(s string) int64 {
	s = strings.TrimSpace(strings.ToUpper(s))
	switch {
	case strings.HasSuffix(s, "GB"):
		n, _ := strconv.ParseInt(strings.TrimSuffix(s, "GB"), 10, 64)
		return n * 1024 * 1024 * 1024
	case strings.HasSuffix(s, "MB"):
		n, _ := strconv.ParseInt(strings.TrimSuffix(s, "MB"), 10, 64)
		return n * 1024 * 1024
	case strings.HasSuffix(s, "KB"):
		n, _ := strconv.ParseInt(strings.TrimSuffix(s, "KB"), 10, 64)
		return n * 1024
	default:
		n, _ := strconv.ParseInt(s, 10, 64)
		return n
	}
}

func main() {
	cfg, err := configs.Load()
	if err != nil {
		log.Fatalf("配置加载失败: %v", err)
	}

	logger, err := zap.NewProduction()
	if err != nil {
		log.Fatalf("Logger 初始化失败: %v", err)
	}
	defer logger.Sync() //nolint:errcheck

	store, err := storage.New(cfg.UploadDir, cfg.OutputDir)
	if err != nil {
		logger.Fatal("存储初始化失败", zap.Error(err))
	}

	taskSvc := service.NewTaskService(store, logger)

	// Wire ffmpeg synthesizer (used by both transcription splitter and video service)
	synth := audio.New(cfg.FFmpegPath)

	// Wire transcription service (only if API key is configured)
	if cfg.OpenRouterAPIKey != "" {
		orClient := openrouter.New(cfg.OpenRouterAPIKey, cfg.APITimeoutSeconds, cfg.OpenRouterProxy, logger)
		transcriptionSvc := service.NewTranscriptionService(orClient, synth, taskSvc, cfg.UploadDir, logger)
		taskSvc.SetTranscriptionService(transcriptionSvc)
	} else {
		logger.Warn("OPENROUTER_API_KEY 未配置，转录功能不可用")
	}

	// Wire video synthesis service
	videoSvc := service.NewVideoService(taskSvc, synth, cfg.UploadDir, cfg.OutputDir, logger)
	taskSvc.SetVideoService(videoSvc)

	// Start scheduled cleanup
	cleaner := scheduler.New(store, cfg.UploadDir, cfg.OutputDir, cfg.CleanupIntervalHours, cfg.FileRetentionHours, logger)
	cleaner.Start()
	defer cleaner.Stop()

	router := api.SetupRouter(logger, taskSvc, parseSize(cfg.MaxUploadSize), cfg.UploadDir)

	addr := fmt.Sprintf(":%s", cfg.ServerPort)
	logger.Info("服务启动", zap.String("port", cfg.ServerPort))
	if err := router.Run(addr); err != nil {
		logger.Fatal("服务启动失败", zap.Error(err))
	}
}
