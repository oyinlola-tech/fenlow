package commands

import (
	"archive/zip"
	"context"
	"fmt"
	"io"
	"path"
	"time"

	"fenlow/backend/internal/databases/storagedbgen"
	"fenlow/backend/internal/enums"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/storage/routing"

	"github.com/google/uuid"
)

func ProcessArchive(ctx context.Context, store *repositories.Store, router *routing.Router, workspaceID, archiveID uuid.UUID) error {
	queries := storagedbgen.New(store.Pool)
	archive, err := queries.GetMediaArchive(ctx, storagedbgen.GetMediaArchiveParams{WorkspaceID: workspaceID, ID: archiveID})
	if err != nil {
		return err
	}
	if archive.Status != "queued" || !archive.ExpiresAt.After(time.Now()) {
		return nil
	}
	client, err := router.For(enums.StorageProvider(archive.Provider), archive.Bucket)
	if err != nil {
		return err
	}
	files, err := queries.ListArchiveFiles(ctx, archiveID)
	if err != nil {
		return err
	}
	upload, err := client.StartMultipart(ctx, archive.ObjectKey)
	if err != nil {
		return err
	}
	complete := false
	defer func() {
		if !complete {
			cleanup, cancel := context.WithTimeout(context.Background(), time.Minute)
			defer cancel()
			_ = client.AbortMultipart(cleanup, archive.ObjectKey, upload)
		}
	}()
	writer := &archiveWriter{ctx: ctx, client: client, key: archive.ObjectKey, upload: upload}
	zipWriter := zip.NewWriter(writer)
	for _, id := range files {
		if err := appendArchiveFile(ctx, queries, router, zipWriter, workspaceID, id); err != nil {
			return err
		}
	}
	if err := zipWriter.Close(); err != nil {
		return err
	}
	size, err := writer.complete()
	if err != nil {
		return err
	}
	complete = true
	return queries.MarkArchiveReady(ctx, storagedbgen.MarkArchiveReadyParams{WorkspaceID: workspaceID, ID: archiveID, SizeBytes: size})
}

func appendArchiveFile(ctx context.Context, queries *storagedbgen.Queries, router *routing.Router, output *zip.Writer, workspaceID, id uuid.UUID) error {
	media, err := queries.GetMediaFile(ctx, storagedbgen.GetMediaFileParams{WorkspaceID: workspaceID, ID: id})
	if err != nil {
		return err
	}
	reservation, err := queries.GetStorageReservation(ctx, storagedbgen.GetStorageReservationParams{WorkspaceID: workspaceID, ID: id})
	if err != nil {
		return err
	}
	if reservation.Status != "completed" {
		return fmt.Errorf("media is not available")
	}
	client, err := router.For(enums.StorageProvider(reservation.Provider), reservation.Bucket)
	if err != nil {
		return err
	}
	body, length, err := client.Open(ctx, reservation.ObjectKey)
	if err != nil {
		return err
	}
	defer func() { _ = body.Close() }()
	if length >= 0 && length != media.SizeBytes {
		return fmt.Errorf("source size mismatch")
	}
	entry, err := output.CreateHeader(&zip.FileHeader{Name: id.String() + "/" + path.Base(media.Filename), Method: zip.Store})
	if err != nil {
		return err
	}
	size, err := io.Copy(entry, io.LimitReader(body, media.SizeBytes+1))
	if err != nil {
		return err
	}
	if size != media.SizeBytes {
		return fmt.Errorf("source size mismatch")
	}
	return nil
}
