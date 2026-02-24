package main

import (
	"fmt"
	"log"

	"echoscribe/backend/configs"
	"echoscribe/backend/internal/api"
	"echoscribe/backend/internal/service"
	"echoscribe/backend/internal/storage"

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
	router := api.SetupRouter(logger, taskSvc)

	addr := fmt.Sprintf(":%s", cfg.ServerPort)
	logger.Info("服务启动", zap.String("port", cfg.ServerPort))
	if err := router.Run(addr); err != nil {
		logger.Fatal("服务启动失败", zap.Error(err))
	}
}
