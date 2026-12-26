package commands

import (
	"context"
	"image"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestMediaRenderingIntegration(t *testing.T) {
	if os.Getenv("FENLOW_MEDIA_INTEGRATION") != "1" {
		t.Skip("media tools are not configured")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	dir := t.TempDir()
	source := filepath.Join(dir, "source.png")
	file, err := os.Create(source)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(file, image.NewRGBA(image.Rect(0, 0, 32, 24))); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	metadata, err := inspectMedia(ctx, source, "image/png")
	if err != nil || metadata.Width != 32 || metadata.Height != 24 {
		t.Fatalf("image metadata: %+v %v", metadata, err)
	}
	outputs, err := renderMedia(ctx, dir, source, "image/png")
	if err != nil || len(outputs) != 1 {
		t.Fatalf("image render: %v", err)
	}
	video := filepath.Join(dir, "source.mp4")
	if err := exec.CommandContext(ctx, "ffmpeg", "-nostdin", "-v", "error", "-f", "lavfi",
		"-i", "color=c=blue:s=64x48:d=1", "-c:v", "libx264", "-pix_fmt", "yuv420p", video).Run(); err != nil {
		t.Fatal(err)
	}
	metadata, err = inspectMedia(ctx, video, "video/mp4")
	if err != nil || metadata.Width != 64 || metadata.Height != 48 {
		t.Fatalf("video metadata: %+v %v", metadata, err)
	}
	outputs, err = renderMedia(ctx, dir, video, "video/mp4")
	if err != nil || len(outputs) != 2 {
		t.Fatalf("video render: %v", err)
	}
	for _, output := range outputs {
		if _, err := readPreview(output.path); err != nil {
			t.Fatal(err)
		}
	}
	quicktime := filepath.Join(dir, "source.mov")
	if err := exec.CommandContext(ctx, "ffmpeg", "-nostdin", "-v", "error", "-i", video,
		"-c", "copy", "-f", "mov", quicktime).Run(); err != nil {
		t.Fatal(err)
	}
	metadata, err = inspectMedia(ctx, quicktime, "video/quicktime")
	if err != nil || metadata.Width != 64 || metadata.Height != 48 {
		t.Fatalf("QuickTime metadata: %+v %v", metadata, err)
	}
	outputs, err = renderMedia(ctx, dir, quicktime, "video/quicktime")
	if err != nil || len(outputs) != 2 {
		t.Fatalf("QuickTime render: %v", err)
	}

}
