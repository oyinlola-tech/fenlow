package constants

import "time"

const (
	MaxArchiveFiles         = 100
	MaxActiveArchives       = 5
	MaxArchiveBytes   int64 = 10_000_000_000
	ArchiveLifetime         = 24 * time.Hour
)
