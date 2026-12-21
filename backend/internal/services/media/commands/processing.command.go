package commands

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"fenlow/backend/internal/databases/storagedbgen"
	"fenlow/backend/internal/enums"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/storage/routing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

func ProcessMedia(ctx context.Context, store *repositories.Store, router *routing.Router, workspaceID, mediaID uuid.UUID) error {
	queries := storagedbgen.New(store.Pool)
	media, err := queries.GetMediaFile(ctx, storagedbgen.GetMediaFileParams{WorkspaceID: workspaceID, ID: mediaID})
	if err != nil {
		return err
	}
	reservation, err := queries.GetStorageReservation(ctx, storagedbgen.GetStorageReservationParams{WorkspaceID: workspaceID, ID: mediaID})
	if err != nil {
		return err
	}
	if reservation.Status != "completed" {
		return nil
	}
	client, err := router.For(enums.StorageProvider(reservation.Provider), reservation.Bucket)
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "fenlow-media-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	source := filepath.Join(dir, "source")
	body, length, err := client.Open(ctx, reservation.ObjectKey)
	if err != nil {
		return err
	}
	defer func() { _ = body.Close() }()
	if length >= 0 && length != media.SizeBytes {
		return fmt.Errorf("source size mismatch")
	}
	file, err := os.Create(source)
	if err != nil {
		return err
	}
	size, copyErr := io.Copy(file, io.LimitReader(body, media.SizeBytes+1))
	closeErr := file.Close()
	if copyErr != nil {
		return copyErr
	}
	if closeErr != nil {
		return closeErr
	}
	if size != media.SizeBytes {
		return fmt.Errorf("source size mismatch")
	}
	metadata, err := inspectMedia(ctx, source, media.ContentType)
	if err != nil {
		return err
	}
	outputs, err := renderMedia(ctx, dir, source, media.ContentType)
	if err != nil {
		return err
	}
	for _, output := range outputs {
		data, err := readPreview(output.path)
		if err != nil {
			return err
		}
		key := fmt.Sprintf("derived/%s/%s/%s", workspaceID, mediaID, output.kind)
		if err := client.PutDerivative(ctx, key, output.contentType, data); err != nil {
			return err
		}
		if err := queries.UpsertMediaDerivative(ctx, storagedbgen.UpsertMediaDerivativeParams{
			WorkspaceID: workspaceID, MediaFileID: mediaID, Kind: output.kind,
			ObjectKey: key, ContentType: output.contentType, SizeBytes: int64(len(data)),
		}); err != nil {
			return err
		}
	}
	var duration pgtype.Int8
	if metadata.DurationMS != nil {
		duration = pgtype.Int8{Int64: *metadata.DurationMS, Valid: true}
	}
	return queries.UpsertMediaMetadata(ctx, storagedbgen.UpsertMediaMetadataParams{
		WorkspaceID: workspaceID, MediaFileID: mediaID, Width: metadata.Width, Height: metadata.Height,
		DurationMs: duration,
	})
}
