package commands

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/constants"
	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/databases/storagedbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/services/workspaces"
	"fenlow/backend/internal/storage/routing"
)

type VerificationQueue interface {
	EnqueueVerification(context.Context, pgx.Tx, uuid.UUID, uuid.UUID) error
}

func CompleteUpload(ctx context.Context, store *repositories.Store, router *routing.Router, queue VerificationQueue, workspaceID, actorID, id uuid.UUID) error {
	return completeUpload(ctx, store, router, queue, workspaceID, actorID, id, nil)
}

func completeUpload(ctx context.Context, store *repositories.Store, router *routing.Router, queue VerificationQueue, workspaceID, actorID, id uuid.UUID, authorize func(pgx.Tx) error) error {
	if queue == nil {
		return appErrors.ErrUnavailable
	}
	reservation, session, client, err := loadUpload(ctx, store, router, workspaceID, actorID, id)
	if err != nil {
		return err
	}
	return store.Transaction(ctx, func(q *dbgen.Queries, tx pgx.Tx) error {
		if _, err := q.LockWorkspace(ctx, workspaceID); err != nil {
			return err
		}
		if err := workspaces.RequireMembership(ctx, q, workspaceID, actorID, false); err != nil {
			return err
		}
		if authorize != nil {
			if err := authorize(tx); err != nil {
				return err
			}
		}
		storage := storagedbgen.New(tx)
		current, err := storage.GetStorageReservation(ctx, storagedbgen.GetStorageReservationParams{WorkspaceID: workspaceID, ID: id})
		if err != nil {
			return err
		}
		if current.Status == "verifying" || current.Status == "completed" {
			return nil
		}
		if current.Status != "reserved" || !current.ExpiresAt.After(time.Now()) {
			return appErrors.ErrConflict
		}
		request, cancel := context.WithTimeout(ctx, constants.StorageRequestTimeout)
		defer cancel()
		parts, listErr := client.ListParts(request, reservation.ObjectKey, session.ProviderUploadID)
		if listErr != nil {
			if !client.ObjectExists(request, reservation.ObjectKey, reservation.SizeBytes) {
				return listErr
			}
		} else {
			expected := int((reservation.SizeBytes + constants.UploadPartBytes - 1) / constants.UploadPartBytes)
			if len(parts) != expected {
				return appErrors.ErrConflict
			}
			for i, part := range parts {
				if part.Number != i+1 || part.Size != partSize(reservation.SizeBytes, i+1) {
					return appErrors.ErrConflict
				}
			}
			if err := client.CompleteMultipart(request, reservation.ObjectKey, session.ProviderUploadID, parts); err != nil {
				return err
			}
		}
		count, err := storage.MarkStorageVerifying(ctx, storagedbgen.MarkStorageVerifyingParams{WorkspaceID: workspaceID, ID: id})
		if err != nil {
			return err
		}
		if count != 1 {
			return appErrors.ErrConflict
		}
		return queue.EnqueueVerification(ctx, tx, workspaceID, id)
	})
}
