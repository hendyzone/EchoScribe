package audio

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// ChunkSeconds is the default max duration per transcription chunk.
const ChunkSeconds = 300 // 5 minutes

// VideoSynthesizer wraps ffmpeg for MP3 + background image + SRT → MP4 synthesis.
type VideoSynthesizer struct {
	ffmpegPath string
}

// New creates a VideoSynthesizer.
func New(ffmpegPath string) *VideoSynthesizer {
	return &VideoSynthesizer{ffmpegPath: ffmpegPath}
}

// Synthesize creates an MP4 from audio + background image + SRT subtitles.
// If backgroundPath is empty or the file does not exist, a solid black 1280x720
// background is generated via lavfi.
func (v *VideoSynthesizer) Synthesize(audioPath, srtPath, outputPath, backgroundPath string) error {
	var args []string
	if backgroundPath != "" {
		if _, err := os.Stat(backgroundPath); err == nil {
			args = []string{"-loop", "1", "-i", backgroundPath}
		}
	}
	if args == nil {
		// Fallback: generate solid black background
		args = []string{"-f", "lavfi", "-i", "color=c=black:s=1280x720:r=25"}
	}

	args = append(args,
		"-i", audioPath,
		"-vf", fmt.Sprintf("subtitles=%s", escapeSRTPath(srtPath)),
		"-c:v", "libx264",
		"-c:a", "aac",
		"-b:a", "192k",
		"-shortest",
		"-y",
		outputPath,
	)

	cmd := exec.Command(v.ffmpegPath, args...)
	combined, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("ffmpeg exit error: %w\noutput: %s", err, string(combined))
	}
	return nil
}

// Split divides inputPath into sequential chunks of at most chunkSeconds each.
// Chunks are written to chunksDir as chunk_000.mp3, chunk_001.mp3, etc.
// Returns ordered list of chunk file paths.
func (v *VideoSynthesizer) Split(inputPath, chunksDir string, chunkSeconds int) ([]string, error) {
	if err := os.MkdirAll(chunksDir, 0755); err != nil {
		return nil, fmt.Errorf("create chunks dir: %w", err)
	}
	pattern := filepath.Join(chunksDir, "chunk_%03d.mp3")
	cmd := exec.Command(v.ffmpegPath,
		"-i", inputPath,
		"-f", "segment",
		"-segment_time", strconv.Itoa(chunkSeconds),
		"-c", "copy",
		"-y",
		pattern,
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("ffmpeg split: %w\noutput: %s", err, string(out))
	}
	matches, err := filepath.Glob(filepath.Join(chunksDir, "chunk_*.mp3"))
	if err != nil {
		return nil, fmt.Errorf("glob chunks: %w", err)
	}
	sort.Strings(matches)
	return matches, nil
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
