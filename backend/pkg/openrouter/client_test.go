package openrouter

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

// newTestClient creates a Client with its base URL overridden to the given test server URL.
func newTestClient(apiKey, baseURL string, timeoutSeconds int) *Client {
	c := New(apiKey, timeoutSeconds, "", nil)
	c.httpClient.SetBaseURL(baseURL)
	return c
}

// writeTempAudio creates a temporary file containing minimal fake MP3 bytes for testing.
func writeTempAudio(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "audio.mp3")
	if err := os.WriteFile(path, []byte("fake-mp3-data"), 0600); err != nil {
		t.Fatalf("writeTempAudio: %v", err)
	}
	return path
}

// buildAPIResponse returns a marshalled OpenRouter-style chat completion response
// whose content field holds the given transcription JSON string.
func buildAPIResponse(t *testing.T, contentJSON string) []byte {
	t.Helper()
	resp := map[string]interface{}{
		"choices": []map[string]interface{}{
			{"message": map[string]string{"content": contentJSON}},
		},
	}
	b, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("buildAPIResponse: %v", err)
	}
	return b
}

// ---------- New() constructor ----------

func TestNew_SetsAuthorizationHeader(t *testing.T) {
	var gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"choices":[]}`))
	}))
	defer srv.Close()

	audioPath := writeTempAudio(t)
	c := newTestClient("test-key-abc", srv.URL, 5)
	c.Transcribe(audioPath) //nolint:errcheck — we only care about the header

	if gotAuth != "Bearer test-key-abc" {
		t.Errorf("Authorization header = %q, want %q", gotAuth, "Bearer test-key-abc")
	}
}

// ---------- Transcribe() — success path ----------

func TestTranscribe_Success(t *testing.T) {
	transcriptionJSON := `{
		"speakers":[{"id":"S1","name":"说话人1"},{"id":"S2","name":"说话人2"}],
		"subtitles":[
			{"index":1,"speakerId":"S1","text":"Hello","startTime":"00:00:01,000","endTime":"00:00:03,000"},
			{"index":2,"speakerId":"S2","text":"World","startTime":"00:00:04,000","endTime":"00:00:06,000"}
		]
	}`

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write(buildAPIResponse(t, transcriptionJSON))
	}))
	defer srv.Close()

	audioPath := writeTempAudio(t)
	c := newTestClient("key", srv.URL, 5)
	result, err := c.Transcribe(audioPath)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Speakers) != 2 {
		t.Errorf("speakers count = %d, want 2", len(result.Speakers))
	}
	if result.Speakers[0].ID != "S1" {
		t.Errorf("speakers[0].ID = %q, want S1", result.Speakers[0].ID)
	}
	if len(result.Subtitles) != 2 {
		t.Errorf("subtitles count = %d, want 2", len(result.Subtitles))
	}
	if result.Subtitles[0].StartTime != "00:00:01,000" {
		t.Errorf("subtitles[0].StartTime = %q, want 00:00:01,000", result.Subtitles[0].StartTime)
	}
}

func TestTranscribe_EndpointIsChCompletions(t *testing.T) {
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		transcriptionJSON := `{"speakers":[],"subtitles":[]}`
		w.Header().Set("Content-Type", "application/json")
		w.Write(buildAPIResponse(t, transcriptionJSON))
	}))
	defer srv.Close()

	audioPath := writeTempAudio(t)
	c := newTestClient("key", srv.URL, 5)
	c.Transcribe(audioPath) //nolint:errcheck

	if gotPath != "/chat/completions" {
		t.Errorf("request path = %q, want /chat/completions", gotPath)
	}
}

// ---------- Transcribe() — rate limit (AC4) ----------

func TestTranscribe_RateLimit_ReturnsTranscriptionFailed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv.Close()

	audioPath := writeTempAudio(t)
	c := newTestClient("key", srv.URL, 5)
	_, err := c.Transcribe(audioPath)

	if err == nil {
		t.Fatal("expected error for 429, got nil")
	}
	if !isErrTranscriptionFailed(err) {
		t.Errorf("expected ErrTranscriptionFailed, got: %v", err)
	}
}

// ---------- Transcribe() — server error (AC3) ----------

func TestTranscribe_ServerError_ReturnsTranscriptionFailed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	audioPath := writeTempAudio(t)
	c := newTestClient("key", srv.URL, 5)
	_, err := c.Transcribe(audioPath)

	if err == nil {
		t.Fatal("expected error for 500, got nil")
	}
	if !isErrTranscriptionFailed(err) {
		t.Errorf("expected ErrTranscriptionFailed, got: %v", err)
	}
}

func TestTranscribe_503_ReturnsTranscriptionFailed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	audioPath := writeTempAudio(t)
	c := newTestClient("key", srv.URL, 5)
	_, err := c.Transcribe(audioPath)

	if !isErrTranscriptionFailed(err) {
		t.Errorf("expected ErrTranscriptionFailed for 503, got: %v", err)
	}
}

// ---------- Transcribe() — client-side error ----------

func TestTranscribe_ClientError_ReturnsTranscriptionFailed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer srv.Close()

	audioPath := writeTempAudio(t)
	c := newTestClient("key", srv.URL, 5)
	_, err := c.Transcribe(audioPath)

	if err == nil {
		t.Fatal("expected error for 400, got nil")
	}
	if !isErrTranscriptionFailed(err) {
		t.Errorf("expected ErrTranscriptionFailed, got: %v", err)
	}
}

// ---------- Transcribe() — network failure (AC3: timeout/connection refused) ----------

func TestTranscribe_NetworkError_ReturnsTranscriptionTimeout(t *testing.T) {
	// Point client at a port with no server — connection refused triggers resty error.
	audioPath := writeTempAudio(t)
	c := newTestClient("key", "http://127.0.0.1:1", 1)
	_, err := c.Transcribe(audioPath)

	if err == nil {
		t.Fatal("expected error for unreachable server, got nil")
	}
	if !isErrTranscriptionTimeout(err) {
		t.Errorf("expected ErrTranscriptionTimeout, got: %v", err)
	}
}

// ---------- Transcribe() — empty choices ----------

func TestTranscribe_EmptyChoices_ReturnsTranscriptionFailed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"choices":[]}`))
	}))
	defer srv.Close()

	audioPath := writeTempAudio(t)
	c := newTestClient("key", srv.URL, 5)
	_, err := c.Transcribe(audioPath)

	if err == nil {
		t.Fatal("expected error for empty choices, got nil")
	}
	if !isErrTranscriptionFailed(err) {
		t.Errorf("expected ErrTranscriptionFailed for empty choices, got: %v", err)
	}
}

// ---------- Transcribe() — file not found ----------

func TestTranscribe_MissingAudioFile_ReturnsError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c := newTestClient("key", srv.URL, 5)
	_, err := c.Transcribe("/nonexistent/audio.mp3")

	if err == nil {
		t.Fatal("expected error for missing audio file, got nil")
	}
}

// ---------- Transcribe() — malformed content JSON ----------

func TestTranscribe_MalformedContentJSON_ReturnsError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		// content field contains invalid JSON (not valid TranscribeResult)
		w.Write(buildAPIResponse(t, "this is not json"))
	}))
	defer srv.Close()

	audioPath := writeTempAudio(t)
	c := newTestClient("key", srv.URL, 5)
	_, err := c.Transcribe(audioPath)

	if err == nil {
		t.Fatal("expected error for malformed transcription JSON, got nil")
	}
}

// ---------- Sentinel error helpers ----------

// isErrTranscriptionFailed checks if err wraps ErrTranscriptionFailed using errors.Is semantics.
func isErrTranscriptionFailed(err error) bool {
	// ErrTranscriptionFailed is a fmt.Errorf value, check via string matching since it's used as a wrapped error
	if err == nil {
		return false
	}
	return containsError(err, ErrTranscriptionFailed)
}

func isErrTranscriptionTimeout(err error) bool {
	if err == nil {
		return false
	}
	return containsError(err, ErrTranscriptionTimeout)
}

func containsError(err, target error) bool {
	if err == target {
		return true
	}
	// Check via Unwrap chain
	type unwrapper interface{ Unwrap() error }
	if u, ok := err.(unwrapper); ok {
		return containsError(u.Unwrap(), target)
	}
	// Fall back to string contains check for fmt.Errorf("%w") wrapping
	if target != nil && err != nil {
		return contains(err.Error(), target.Error())
	}
	return false
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && searchString(s, substr))
}

func searchString(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
