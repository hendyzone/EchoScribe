package audio

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// VideoSynthesizer wraps ffmpeg for MP3 + background image + SRT → MP4 synthesis.
type VideoSynthesizer struct {
	ffmpegPath string
}

// New creates a VideoSynthesizer.
func New(ffmpegPath string) *VideoSynthesizer {
	return &VideoSynthesizer{ffmpegPath: ffmpegPath}
}

// getDuration returns the total duration of the audio file in seconds via ffprobe.
func (v *VideoSynthesizer) getDuration(inputPath string) (float64, error) {
	// Derive ffprobe path from ffmpegPath by replacing only the executable filename,
	// not any parent directory names that may also contain "ffmpeg".
	dir := filepath.Dir(v.ffmpegPath)
	base := strings.Replace(filepath.Base(v.ffmpegPath), "ffmpeg", "ffprobe", 1)
	ffprobePath := filepath.Join(dir, base)
	out, err := exec.Command(ffprobePath,
		"-v", "error",
		"-show_entries", "format=duration",
		"-of", "default=noprint_wrappers=1:nokey=1",
		inputPath,
	).Output()
	if err != nil {
		return 0, fmt.Errorf("ffprobe duration: %w", err)
	}
	d, err := strconv.ParseFloat(strings.TrimSpace(string(out)), 64)
	if err != nil {
		return 0, fmt.Errorf("parse duration %q: %w", strings.TrimSpace(string(out)), err)
	}
	return d, nil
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

// Split divides inputPath into overlapping chunks of at most chunkSeconds each.
// Each chunk (except the first) starts overlapSeconds before the chunk boundary,
// giving the model context for sentences that cross chunk boundaries.
// Chunks are written to chunksDir as chunk_000.mp3, chunk_001.mp3, etc.
// Returns ordered list of chunk file paths.
func (v *VideoSynthesizer) Split(inputPath, chunksDir string, chunkSeconds, overlapSeconds int) ([]string, error) {
	if err := os.MkdirAll(chunksDir, 0755); err != nil {
		return nil, fmt.Errorf("create chunks dir: %w", err)
	}
	totalDuration, err := v.getDuration(inputPath)
	if err != nil {
		return nil, err
	}
	var paths []string
	for i := 0; ; i++ {
		chunkStart := float64(i * chunkSeconds)
		if chunkStart >= totalDuration {
			break
		}
		// Include overlap from previous chunk (except first chunk)
		actualStart := chunkStart
		if i > 0 {
			actualStart = chunkStart - float64(overlapSeconds)
			if actualStart < 0 {
				actualStart = 0
			}
		}
		chunkEnd := chunkStart + float64(chunkSeconds)
		if chunkEnd > totalDuration {
			chunkEnd = totalDuration
		}
		length := chunkEnd - actualStart
		outPath := filepath.Join(chunksDir, fmt.Sprintf("chunk_%03d.mp3", i))
		cmd := exec.Command(v.ffmpegPath,
			"-ss", fmt.Sprintf("%.3f", actualStart),
			"-i", inputPath,
			"-t", fmt.Sprintf("%.3f", length),
			"-c", "copy",
			"-y",
			outPath,
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			return nil, fmt.Errorf("ffmpeg extract chunk %d: %w\noutput: %s", i, err, string(out))
		}
		paths = append(paths, outPath)
	}
	return paths, nil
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
