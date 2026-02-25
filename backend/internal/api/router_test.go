package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

func setupTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	logger, _ := zap.NewDevelopment()
	return SetupRouter(logger, nil, 0, "")
}

func TestHealthEndpoint(t *testing.T) {
	router := setupTestRouter()
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/health", nil)
	router.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
	var body map[string]string
	json.Unmarshal(w.Body.Bytes(), &body)
	if body["status"] != "ok" {
		t.Errorf("expected {status:ok}, got %v", body)
	}
}

func TestCORSHeaders(t *testing.T) {
	router := setupTestRouter()
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/health", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	router.ServeHTTP(w, req)
	if w.Header().Get("Access-Control-Allow-Origin") != "http://localhost:5173" {
		t.Errorf("expected CORS header, got %q", w.Header().Get("Access-Control-Allow-Origin"))
	}
}

func TestCORSPreflightRequest(t *testing.T) {
	router := setupTestRouter()
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodOptions, "/health", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	router.ServeHTTP(w, req)
	if w.Code != http.StatusNoContent {
		t.Errorf("expected 204, got %d", w.Code)
	}
}

func TestRecoveryMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	logger, _ := zap.NewDevelopment()
	r := SetupRouter(logger, nil, 0, "")
	r.GET("/test-panic", func(c *gin.Context) { panic("test panic") })
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/test-panic", nil)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
	var body map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &body)
	if _, ok := body["error"]; !ok {
		t.Errorf("expected error field, got %v", body)
	}
}

func TestLoggerMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	// Use zaptest/observer to capture structured log output
	core, logs := observer.New(zapcore.InfoLevel)
	logger := zap.New(core)

	r := SetupRouter(logger, nil, 0, "")
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/health", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	// Find "http request" log entry written by Logger middleware
	entries := logs.FilterMessage("http request").All()
	if len(entries) == 0 {
		t.Fatal("expected at least one 'http request' log entry from Logger middleware")
	}

	fields := entries[0].ContextMap()

	if method, ok := fields["method"]; !ok || method != "GET" {
		t.Errorf("expected method=GET in log, got %v (present=%v)", method, ok)
	}
	if path, ok := fields["path"]; !ok || path != "/health" {
		t.Errorf("expected path=/health in log, got %v (present=%v)", path, ok)
	}
	if _, ok := fields["status"]; !ok {
		t.Error("expected status field in log")
	}
	if _, ok := fields["latency"]; !ok {
		t.Error("expected latency field in log")
	}
}
