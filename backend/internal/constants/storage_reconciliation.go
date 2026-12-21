package constants

import "time"

const (
	StorageReconciliationInterval = 15 * time.Minute
	StorageRecheckInterval         = 24 * time.Hour
	StorageReconciliationTimeout = 30 * time.Minute
	StorageMatched                = "matched"
	StorageMissing                = "missing"
	StorageSizeMismatch           = "size_mismatch"
	StorageUnavailable            = "unavailable"
)
