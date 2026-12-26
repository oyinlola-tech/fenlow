package commands

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"fenlow/backend/internal/constants"
)

type mediaOutput struct {
	kind        string
	path        string
	contentType string
}

func renderMedia(ctx context.Context, dir, source, contentType string) ([]mediaOutput, error) {
	thumbnail := filepath.Join(dir, "thumbnail.jpg")
	switch {
	case strings.HasPrefix(contentType, "image/"):
		command := exec.CommandContext(ctx, "vipsthumbnail", source, "--size", constants.MediaThumbnailSize,
			"--path", thumbnail+"[Q=80,strip]")
		if err := command.Run(); err != nil {
			return nil, fmt.Errorf("image thumbnail: %w", err)
		}
		return []mediaOutput{{constants.MediaThumbnail, thumbnail, "image/jpeg"}}, nil
	case contentType == "video/mp4" || contentType == "video/quicktime":
		return renderVideo(ctx, dir, source, thumbnail)
	default:
		return nil, nil
	}
}

func readPreview(path string) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	data, err := io.ReadAll(io.LimitReader(file, constants.MediaPreviewMaxBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) == 0 || int64(len(data)) > constants.MediaPreviewMaxBytes {
		return nil, fmt.Errorf("invalid preview size")
	}
	return data, nil
}
