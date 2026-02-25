package model

// TaskStatus represents the lifecycle state of a task.
// Only the 6 defined values are valid — no other values may be used.
type TaskStatus string

const (
	StatusUploading   TaskStatus = "uploading"
	StatusProcessing  TaskStatus = "processing"
	StatusTranscribed TaskStatus = "transcribed"
	StatusGenerating  TaskStatus = "generating"
	StatusCompleted   TaskStatus = "completed"
	StatusFailed      TaskStatus = "failed"
)

// ErrorCode represents structured error identifiers returned in API error responses.
type ErrorCode string

const (
	ErrUploadTooLarge          ErrorCode = "UPLOAD_TOO_LARGE"
	ErrTranscriptionFailed     ErrorCode = "TRANSCRIPTION_FAILED"
	ErrTranscriptionTimeout    ErrorCode = "TRANSCRIPTION_TIMEOUT"
	ErrTranscriptionNoCredits  ErrorCode = "TRANSCRIPTION_NO_CREDITS"
	ErrVideoGenerationFailed   ErrorCode = "VIDEO_GENERATION_FAILED"
)

// Task is the central data structure persisted as task.json.
// All JSON field names use camelCase to match frontend conventions.
type Task struct {
	TaskID       string     `json:"taskId"`
	Status       TaskStatus `json:"status"`
	OriginalFile string     `json:"originalFile,omitempty"`
	OutputFile   string     `json:"outputFile,omitempty"`
	Speakers     []Speaker  `json:"speakers,omitempty"`
	Subtitles    []Subtitle `json:"subtitles,omitempty"`
	ErrorCode    ErrorCode  `json:"errorCode,omitempty"`
	ErrorMessage string     `json:"errorMessage,omitempty"`
	CreatedAt    string     `json:"createdAt"`            // ISO 8601 UTC, e.g. "2026-02-24T10:30:00Z"
	CompletedAt  string     `json:"completedAt,omitempty"` // ISO 8601 UTC
}

// Speaker represents a participant identified in the audio transcript.
type Speaker struct {
	ID   string `json:"id"`   // System-assigned, e.g. "S1", "S2"
	Name string `json:"name"` // User-editable display name
}

// Subtitle is a single captioned segment in the transcript.
// Time format: "HH:MM:SS,mmm" (SRT-compatible).
type Subtitle struct {
	Index     int    `json:"index"`
	SpeakerID string `json:"speakerId"`
	Text      string `json:"text"`
	StartTime string `json:"startTime"` // e.g. "00:00:01,000"
	EndTime   string `json:"endTime"`   // e.g. "00:00:03,500"
}
