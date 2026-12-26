package constants

import "time"

const (
	MediaThumbnail               = "thumbnail"
	MediaVideoPreview            = "video_preview"
	MediaThumbnailSize           = "640x640>"
	MediaPreviewSeconds          = "8"
	MediaPreviewMaxBytes   int64 = 16 << 20
	MediaProcessingTimeout       = 2 * time.Hour
)
