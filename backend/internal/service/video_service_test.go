package service

import (
	"strings"
	"testing"

	"echoscribe/backend/internal/model"
)

func TestGenerateSRT_Basic(t *testing.T) {
	subtitles := []model.Subtitle{
		{Index: 1, SpeakerID: "S1", Text: "Hello world", StartTime: "00:00:01,000", EndTime: "00:00:03,000"},
		{Index: 2, SpeakerID: "S2", Text: "How are you", StartTime: "00:00:04,000", EndTime: "00:00:06,000"},
	}
	speakersMap := map[string]string{"S1": "Alice", "S2": "Bob"}

	srt := generateSRT(subtitles, speakersMap, true)

	if !strings.Contains(srt, "1\n00:00:01,000 --> 00:00:03,000\n[Alice] Hello world") {
		t.Errorf("unexpected SRT output:\n%s", srt)
	}
	if !strings.Contains(srt, "2\n00:00:04,000 --> 00:00:06,000\n[Bob] How are you") {
		t.Errorf("unexpected SRT output:\n%s", srt)
	}
}

func TestGenerateSRT_FallbackToSpeakerID(t *testing.T) {
	subtitles := []model.Subtitle{
		{Index: 1, SpeakerID: "S1", Text: "Test", StartTime: "00:00:00,000", EndTime: "00:00:01,000"},
	}
	speakersMap := map[string]string{} // empty — no name override

	srt := generateSRT(subtitles, speakersMap, true)
	if !strings.Contains(srt, "[S1] Test") {
		t.Errorf("expected [S1] prefix, got:\n%s", srt)
	}
}

func TestGenerateSRT_Empty(t *testing.T) {
	srt := generateSRT([]model.Subtitle{}, map[string]string{}, false)
	if srt != "" {
		t.Errorf("expected empty SRT for empty subtitles, got: %s", srt)
	}
}
