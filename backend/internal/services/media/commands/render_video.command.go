package commands

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"

	"fenlow/backend/internal/constants"
)

func renderVideo(ctx context.Context, dir, source, thumbnail string) ([]mediaOutput, error) {
	poster := exec.CommandContext(ctx, "ffmpeg", "-nostdin", "-v", "error", "-protocol_whitelist", "file,pipe",
		"-f", "mov", "-i", source, "-map", "0:v:0", "-frames:v", "1",
		"-vf", "scale=640:640:force_original_aspect_ratio=decrease", "-map_metadata", "-1", "-y", thumbnail)
	if err := poster.Run(); err != nil {
		return nil, fmt.Errorf("video thumbnail: %w", err)
	}
	preview := filepath.Join(dir, "preview.mp4")
	command := exec.CommandContext(ctx, "ffmpeg", "-nostdin", "-v", "error", "-protocol_whitelist", "file,pipe",
		"-f", "mov", "-i", source, "-map", "0:v:0", "-an", "-t", constants.MediaPreviewSeconds,
		"-vf", "scale=640:640:force_original_aspect_ratio=decrease:force_divisible_by=2",
		"-c:v", "libx264", "-pix_fmt", "yuv420p", "-crf", "28", "-maxrate", "1200k", "-bufsize", "2400k",
		"-map_metadata", "-1", "-movflags", "+faststart", "-y", preview)
	if err := command.Run(); err != nil {
		return nil, fmt.Errorf("video preview: %w", err)
	}
	return []mediaOutput{
		{constants.MediaThumbnail, thumbnail, "image/jpeg"},
		{constants.MediaVideoPreview, preview, "video/mp4"},
	}, nil
}
