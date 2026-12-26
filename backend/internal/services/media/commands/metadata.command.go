package commands

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

type mediaMetadata struct {
	Width      int32
	Height     int32
	DurationMS *int64
}

func inspectMedia(ctx context.Context, source, contentType string) (mediaMetadata, error) {
	if strings.HasPrefix(contentType, "image/") {
		width, err := imageDimension(ctx, source, "width")
		if err != nil {
			return mediaMetadata{}, err
		}
		height, err := imageDimension(ctx, source, "height")
		if err != nil {
			return mediaMetadata{}, err
		}
		return mediaMetadata{Width: width, Height: height}, nil
	}
	if contentType != "video/mp4" && contentType != "video/quicktime" {
		return mediaMetadata{}, fmt.Errorf("unsupported media type")
	}
	output, err := exec.CommandContext(ctx, "ffprobe", "-v", "error", "-protocol_whitelist", "file,pipe",
		"-f", "mov", "-select_streams", "v:0", "-show_entries", "stream=width,height,duration",
		"-of", "json", source).Output()
	if err != nil {
		return mediaMetadata{}, fmt.Errorf("video metadata: %w", err)
	}
	var result struct {
		Streams []struct {
			Width    int32  `json:"width"`
			Height   int32  `json:"height"`
			Duration string `json:"duration"`
		} `json:"streams"`
	}
	if err := json.Unmarshal(output, &result); err != nil {
		return mediaMetadata{}, err
	}
	if len(result.Streams) == 0 || result.Streams[0].Width <= 0 || result.Streams[0].Height <= 0 {
		return mediaMetadata{}, fmt.Errorf("invalid video dimensions")
	}
	stream := result.Streams[0]
	metadata := mediaMetadata{Width: stream.Width, Height: stream.Height}
	if seconds, err := strconv.ParseFloat(stream.Duration, 64); err == nil && seconds >= 0 && seconds < 1e9 {
		milliseconds := int64(seconds * 1000)
		metadata.DurationMS = &milliseconds
	}
	return metadata, nil
}

func imageDimension(ctx context.Context, source, field string) (int32, error) {
	output, err := exec.CommandContext(ctx, "vipsheader", "-f", field, source).Output()
	if err != nil {
		return 0, fmt.Errorf("image metadata: %w", err)
	}
	value, err := strconv.ParseInt(strings.TrimSpace(string(output)), 10, 32)
	if err != nil || value <= 0 {
		return 0, fmt.Errorf("invalid image dimension")
	}
	return int32(value), nil
}
