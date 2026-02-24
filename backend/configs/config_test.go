package configs

import (
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	cfg, err := Load()
	if err != nil {
		t.Fatalf("config load failed: %v", err)
	}

	if cfg.ServerPort != "8080" {
		t.Errorf("expected default ServerPort=8080, got %q", cfg.ServerPort)
	}
	if cfg.UploadDir != "./data/uploads" {
		t.Errorf("expected default UploadDir=./data/uploads, got %q", cfg.UploadDir)
	}
	if cfg.OutputDir != "./data/outputs" {
		t.Errorf("expected default OutputDir=./data/outputs, got %q", cfg.OutputDir)
	}
	if cfg.APITimeoutSeconds != 300 {
		t.Errorf("expected default APITimeoutSeconds=300, got %d", cfg.APITimeoutSeconds)
	}
	if cfg.CleanupIntervalHours != 1 {
		t.Errorf("expected default CleanupIntervalHours=1, got %d", cfg.CleanupIntervalHours)
	}
	if cfg.FileRetentionHours != 24 {
		t.Errorf("expected default FileRetentionHours=24, got %d", cfg.FileRetentionHours)
	}
}
