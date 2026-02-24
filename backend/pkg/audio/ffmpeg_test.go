package audio

import (
	"testing"
)

func TestEscapeSRTPath_WindowsDrive(t *testing.T) {
	input := `C:\Users\foo\subtitles.srt`
	got := escapeSRTPath(input)
	expected := `C\:/Users/foo/subtitles.srt`
	if got != expected {
		t.Errorf("expected %q, got %q", expected, got)
	}
}

func TestEscapeSRTPath_UnixPath(t *testing.T) {
	input := `/tmp/tasks/abc/subtitles.srt`
	got := escapeSRTPath(input)
	if got != input {
		t.Errorf("unix path should not be changed, got %q", got)
	}
}

func TestEscapeSRTPath_AlreadyForwardSlash(t *testing.T) {
	input := `C:/data/uploads/abc/subtitles.srt`
	got := escapeSRTPath(input)
	expected := `C\:/data/uploads/abc/subtitles.srt`
	if got != expected {
		t.Errorf("expected %q, got %q", expected, got)
	}
}
