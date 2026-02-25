package configs

import (
	"github.com/spf13/viper"
)

// Config holds all backend configuration loaded from environment variables or .env file.
type Config struct {
	ServerPort           string `mapstructure:"SERVER_PORT"`
	OpenRouterAPIKey     string `mapstructure:"OPENROUTER_API_KEY"`
	UploadDir            string `mapstructure:"UPLOAD_DIR"`
	OutputDir            string `mapstructure:"OUTPUT_DIR"`
	MaxUploadSize        string `mapstructure:"MAX_UPLOAD_SIZE"`
	FFmpegPath           string `mapstructure:"FFMPEG_PATH"`
	OpenRouterProxy      string `mapstructure:"OPENROUTER_PROXY"`
	APITimeoutSeconds    int    `mapstructure:"API_TIMEOUT_SECONDS"`
	CleanupIntervalHours int    `mapstructure:"CLEANUP_INTERVAL_HOURS"`
	FileRetentionHours   int    `mapstructure:"FILE_RETENTION_HOURS"`
}

// Load reads configuration from .env file and environment variables.
// Environment variables take precedence over .env file values.
func Load() (*Config, error) {
	viper.SetConfigFile(".env")
	viper.AutomaticEnv()

	// Default values
	viper.SetDefault("SERVER_PORT", "8080")
	viper.SetDefault("UPLOAD_DIR", "./data/uploads")
	viper.SetDefault("OUTPUT_DIR", "./data/outputs")
	viper.SetDefault("MAX_UPLOAD_SIZE", "500MB")
	viper.SetDefault("FFMPEG_PATH", "ffmpeg")
	viper.SetDefault("API_TIMEOUT_SECONDS", 600)
	viper.SetDefault("CLEANUP_INTERVAL_HOURS", 1)
	viper.SetDefault("FILE_RETENTION_HOURS", 24)

	// .env file is optional — prefer environment variables when file absent
	_ = viper.ReadInConfig()

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
