package main

import (
	"fmt"
	"log"
	"path/filepath"

	"echoscribe/backend/configs"
	"echoscribe/backend/internal/api"
	"echoscribe/backend/internal/scheduler"
	"echoscribe/backend/internal/service"
	"echoscribe/backend/internal/storage"
	"echoscribe/backend/pkg/audio"
	"echoscribe/backend/pkg/openrouter"

	"go.uber.org/zap"
)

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

	// Wire transcription service (only if API key is configured)
	if cfg.OpenRouterAPIKey != "" {
		orClient := openrouter.New(cfg.OpenRouterAPIKey, cfg.APITimeoutSeconds)
		transcriptionSvc := service.NewTranscriptionService(orClient, taskSvc, cfg.UploadDir, logger)
		taskSvc.SetTranscriptionService(transcriptionSvc)
	} else {
		logger.Warn("OPENROUTER_API_KEY 未配置，转录功能不可用")
	}

	// Wire video synthesis service
	backgroundPath := filepath.Join(".", "assets", "background.jpg")
	synth := audio.New(cfg.FFmpegPath, backgroundPath)
	videoSvc := service.NewVideoService(taskSvc, synth, cfg.UploadDir, cfg.OutputDir, logger)
	taskSvc.SetVideoService(videoSvc)

	// Start scheduled cleanup
	cleaner := scheduler.New(store, cfg.UploadDir, cfg.OutputDir, cfg.CleanupIntervalHours, cfg.FileRetentionHours, logger)
	cleaner.Start()
	defer cleaner.Stop()

	router := api.SetupRouter(logger, taskSvc)

	addr := fmt.Sprintf(":%s", cfg.ServerPort)
	logger.Info("服务启动", zap.String("port", cfg.ServerPort))
	if err := router.Run(addr); err != nil {
		logger.Fatal("服务启动失败", zap.Error(err))
	}
}
