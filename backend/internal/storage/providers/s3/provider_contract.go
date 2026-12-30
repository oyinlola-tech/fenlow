package s3

import "fenlow/backend/internal/storage"

var _ storage.Provider = (*Client)(nil)
