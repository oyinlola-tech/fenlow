package dtos

import (
	"time"

	"github.com/google/uuid"

	"fenlow/backend/internal/databases/librarydbgen"
)

type ContainerRequest struct {
	Name string `json:"name"`
}

type LibraryContainer struct {
	ID        uuid.UUID `json:"id"`
	Kind      string    `json:"kind"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func ContainerFrom(row librarydbgen.LibraryContainer) LibraryContainer {
	return LibraryContainer{ID: row.ID, Kind: row.Kind, Name: row.Name, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt}
}
