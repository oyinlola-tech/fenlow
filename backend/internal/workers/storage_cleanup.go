package workers

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/constants"
	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/databases/storagedbgen"
	"fenlow/backend/internal/enums"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/storage/routing"
)

func cleanupBatch(ctx context.Context, store *repositories.Store, router *routing.Router) error {
	candidates, err := storagedbgen.New(store.Pool).ListStorageCleanupCandidates(ctx)
	if err != nil {
		return err
	}
	var failures []error
	for _, candidate := range candidates {
		request, cancel := context.WithTimeout(ctx, constants.StorageRequestTimeout)
		err := store.Transaction(request, func(q *dbgen.Queries, tx pgx.Tx) error {
			if _, err := q.LockWorkspace(request, candidate.WorkspaceID); err != nil {
				return err
			}
			var cleaned bool
			if err := tx.QueryRow(request, "SELECT cleaned_at IS NOT NULL FROM storage_reservations WHERE id=$1", candidate.ID).Scan(&cleaned); err != nil {
				return err
			}
			if cleaned {
				return nil
			}
			storage := storagedbgen.New(tx)
			current, err := storage.GetStorageReservation(request, storagedbgen.GetStorageReservationParams{WorkspaceID: candidate.WorkspaceID, ID: candidate.ID})
			if err != nil {
				return err
			}
			if current.Status == "completed" || current.Status == "verifying" {
				return nil
			}
			client, err := router.For(enums.StorageProvider(current.Provider), current.Bucket)
			if err != nil {
				return err
			}
			session, err := storage.GetUploadSession(request, current.ID)
			if err != nil && err != pgx.ErrNoRows {
				return err
			}
			if err == nil {
				if err := client.AbortMultipart(request, current.ObjectKey, session.ProviderUploadID); err != nil {
					return err
				}
				if err := client.DeleteObject(request, current.ObjectKey); err != nil {
					return err
				}
			}
			return storage.MarkStorageCleaned(request, storagedbgen.MarkStorageCleanedParams{WorkspaceID: current.WorkspaceID, ID: current.ID})
		})
		cancel()
		if err != nil {
			failures = append(failures, err)
		}
	}
	return errors.Join(failures...)
}
