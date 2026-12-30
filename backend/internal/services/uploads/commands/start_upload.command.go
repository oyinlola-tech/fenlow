package commands

import (
	"context"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/constants"
	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/databases/storagedbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/repositories"
	storage "fenlow/backend/internal/services/storage/commands"
	objectstorage "fenlow/backend/internal/storage"
	"fenlow/backend/internal/storage/routing"
)

type UploadInput struct {
	Filename    string `json:"filename"`
	ContentType string `json:"contentType"`
	SizeBytes   int64  `json:"sizeBytes"`
	Checksum    string `json:"checksum"`
}

func validUpload(input UploadInput) bool {
	if !utf8.ValidString(input.Filename) || len(input.Filename) > 255 || input.Filename == "" ||
		strings.ContainsAny(input.Filename, "/\\") || strings.TrimSpace(input.Filename) != input.Filename ||
		input.SizeBytes <= 0 || input.SizeBytes > constants.UploadPartBytes*10000 {
		return false
	}
	for _, r := range input.Filename {
		if unicode.IsControl(r) {
			return false
		}
	}
	switch input.ContentType {
	case "image/jpeg", "image/png", "image/gif", "image/webp", "image/heic", "video/mp4", "video/quicktime":
		return true
	default:
		return false
	}
}

func StartUpload(ctx context.Context, store *repositories.Store, router *routing.Router, workspaceID, actorID uuid.UUID, input UploadInput) (UploadPlan, error) {
	if router == nil {
		return UploadPlan{}, appErrors.ErrUnavailable
	}
	if !validUpload(input) {
		return UploadPlan{}, appErrors.ErrInvalid
	}
	provider, client := router.Primary()
	reservation, err := storage.ReserveStorage(ctx, store, workspaceID, actorID, storage.Placement{Provider: provider, Bucket: client.Bucket()}, input.SizeBytes, input.Checksum)
	if err != nil {
		return UploadPlan{}, err
	}
	return initializeUpload(ctx, store, client, workspaceID, actorID, reservation, input)
}

func initializeUpload(ctx context.Context, store *repositories.Store, client objectstorage.Provider, workspaceID, actorID uuid.UUID, reservation storagedbgen.StorageReservation, input UploadInput) (UploadPlan, error) {
	request, cancel := context.WithTimeout(ctx, constants.StorageRequestTimeout)
	uploadID, err := client.StartMultipart(request, reservation.ObjectKey)
	cancel()
	if err == nil {
		err = store.Transaction(ctx, func(q *dbgen.Queries, tx pgx.Tx) error {
			return storagedbgen.New(tx).CreateUploadSession(ctx, storagedbgen.CreateUploadSessionParams{
				ReservationID: reservation.ID, ProviderUploadID: uploadID, Filename: input.Filename, ContentType: input.ContentType,
			})
		})
	}
	if err != nil {
		cleanup, stop := context.WithTimeout(context.Background(), constants.StorageRequestTimeout)
		defer stop()
		if uploadID != "" {
			_ = client.AbortMultipart(cleanup, reservation.ObjectKey, uploadID)
		}
		_ = storage.AbortStorage(cleanup, store, workspaceID, actorID, reservation.ID)
		return UploadPlan{}, err
	}
	return makePlan(reservation, uploadID, client, nil)
}
