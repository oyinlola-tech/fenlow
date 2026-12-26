package dtos

import (
	"time"

	"github.com/google/uuid"

	"fenlow/backend/internal/databases/storagedbgen"
)

type MediaFile struct {
	ID          uuid.UUID `json:"id"`
	Filename    string    `json:"filename"`
	ContentType string    `json:"contentType"`
	SizeBytes   int64     `json:"sizeBytes"`
	CreatedAt   time.Time `json:"createdAt"`
}

func MediaFrom(row storagedbgen.MediaFile) MediaFile {
	return MediaFile{ID: row.ID, Filename: row.Filename, ContentType: row.ContentType, SizeBytes: row.SizeBytes, CreatedAt: row.CreatedAt}
}

type DownloadURL struct {
	URL string `json:"url"`
}
