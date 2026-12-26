package constants

import "time"

const (
	UploadPartBytes       int64 = 16 << 20
	UploadURLDuration           = 15 * time.Minute
	StorageRequestTimeout       = 30 * time.Second
)
