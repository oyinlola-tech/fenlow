package dtos

import (
	"fenlow/backend/internal/databases/storagedbgen"
	"github.com/google/uuid"
	"time"
)

type MediaFile struct {
	ID uuid.UUID `json:"id"`
	Filename string `json:"filename"`
	ContentType string `json:"contentType"`
	SizeBytes int64 `json:"sizeBytes"`
	CreatedAt time.Time `json:"createdAt"`
}

func MediaFrom(row storagedbgen.MediaFile) MediaFile {
	return MediaFile{ID: row.ID, Filename: row.Filename, ContentType: row.ContentType, SizeBytes: row.SizeBytes, CreatedAt: row.CreatedAt}
}

type DownloadURL struct {
	URL string `json:"url"`
}
