package service

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"mom_feature/internal/config"
)

// FFmpegService handles video to audio extraction
type FFmpegService struct {
	cfg *config.Config
}

// NewFFmpegService creates a new FFmpeg service
func NewFFmpegService(cfg *config.Config) *FFmpegService {
	return &FFmpegService{cfg: cfg}
}

// ExtractAudio extracts audio from video file and saves as MP3
func (s *FFmpegService) ExtractAudio(videoPath string) (string, error) {
	// Generate output audio path
	ext := filepath.Ext(videoPath)
	audioPath := strings.TrimSuffix(videoPath, ext) + ".mp3"

	// Build FFmpeg command
	// ffmpeg -i input.mp4 -vn -acodec libmp3lame -q:a 2 output.mp3
	cmd := exec.Command(
		s.cfg.FFmpegPath,
		"-i", videoPath,           // input file
		"-vn",                     // disable video
		"-acodec", "libmp3lame",   // audio codec
		"-q:a", "2",               // audio quality (0-9, 2 is high quality)
		"-y",                      // overwrite output file
		audioPath,
	)

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("ffmpeg extraction failed: %v, stderr: %s", err, stderr.String())
	}

	// Verify the output file exists
	if _, err := os.Stat(audioPath); os.IsNotExist(err) {
		return "", fmt.Errorf("audio file was not created: %s", audioPath)
	}

	return audioPath, nil
}

// IsInstalled checks if FFmpeg is available
func (s *FFmpegService) IsInstalled() bool {
	cmd := exec.Command(s.cfg.FFmpegPath, "-version")
	return cmd.Run() == nil
}
