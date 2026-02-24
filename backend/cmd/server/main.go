package main

import (
	"fmt"
	"log"

	"echoscribe/backend/configs"
	"echoscribe/backend/internal/api"

	"go.uber.org/zap"
)

func main() {
	// Load configuration from .env / environment variables
	cfg, err := configs.Load()
	if err != nil {
		log.Fatalf("配置加载失败: %v", err)
	}

	// Initialize structured logger
	logger, err := zap.NewProduction()
	if err != nil {
		log.Fatalf("Logger 初始化失败: %v", err)
	}
	defer logger.Sync() //nolint:errcheck

	// Build router with all middleware and routes
	router := api.SetupRouter(logger)

	addr := fmt.Sprintf(":%s", cfg.ServerPort)
	logger.Info("服务启动", zap.String("port", cfg.ServerPort), zap.String("addr", addr))

	if err := router.Run(addr); err != nil {
		logger.Fatal("服务启动失败", zap.Error(err))
	}
}
