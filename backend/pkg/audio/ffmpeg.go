package audio

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// VideoSynthesizer wraps ffmpeg for MP3 + background image + SRT → MP4 synthesis.
type VideoSynthesizer struct {
	ffmpegPath     string
	backgroundPath string
}

// New creates a VideoSynthesizer.
// ffmpegPath: path to ffmpeg binary (e.g. "/usr/bin/ffmpeg" or cfg.FFmpegPath).
// backgroundPath: path to background.jpg (hardcoded to ./assets/background.jpg per architecture).
func New(ffmpegPath, backgroundPath string) *VideoSynthesizer {
	return &VideoSynthesizer{
		ffmpegPath:     ffmpegPath,
		backgroundPath: backgroundPath,
	}
}

// Synthesize creates an MP4 from audio + background image + SRT subtitles.
// Runs: ffmpeg -loop 1 -i background.jpg -i audio.mp3 -vf subtitles=... -c:v libx264 -c:a aac -shortest -y output.mp4
func (v *VideoSynthesizer) Synthesize(audioPath, srtPath, outputPath string) error {
	if _, err := os.Stat(v.backgroundPath); os.IsNotExist(err) {
		return fmt.Errorf("background image not found: %s", v.backgroundPath)
	}

	cmd := exec.Command(
		v.ffmpegPath,
		"-loop", "1",
		"-i", v.backgroundPath,
		"-i", audioPath,
		"-vf", fmt.Sprintf("subtitles=%s", escapeSRTPath(srtPath)),
		"-c:v", "libx264",
		"-c:a", "aac",
		"-b:a", "192k",
		"-shortest",
		"-y",
		outputPath,
	)
	combined, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("ffmpeg exit error: %w\noutput: %s", err, string(combined))
	}
	return nil
}

// escapeSRTPath escapes a file path for the ffmpeg subtitles filter.
// On Windows, the drive-letter colon (C:) must be written as C\: inside filter values.
func escapeSRTPath(path string) string {
	// Normalise backslashes to forward slashes
	path = strings.ReplaceAll(path, "\\", "/")
	// Escape the drive-letter colon at position 1 (Windows only)
	if len(path) >= 2 && path[1] == ':' {
		path = path[:1] + "\\:" + path[2:]
	}
	return path
}
