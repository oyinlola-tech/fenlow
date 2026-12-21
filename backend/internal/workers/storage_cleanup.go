package workers

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/constants"
	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/databases/storagedbgen"
	"fenlow/backend/internal/enums"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/storage/routing"
)

func RunStorageCleanup(ctx context.Context, store *repositories.Store, router *routing.Router) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		if err := cleanupBatch(ctx, store, router); err != nil && ctx.Err() == nil {
			slog.Error("storage cleanup failed", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func cleanupBatch(ctx context.Context, store *repositories.Store, router *routing.Router) error {
	candidates, err := storagedbgen.New(store.Pool).ListStorageCleanupCandidates(ctx)
	if err != nil {
		return err
	}
	for _, candidate := range candidates {
		request, cancel := context.WithTimeout(ctx, constants.StorageRequestTimeout)
		err := store.Transaction(request, func(q *dbgen.Queries, tx pgx.Tx) error {
			if _, err := q.LockWorkspace(request, candidate.WorkspaceID); err != nil {
				return err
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
		if err != nil && ctx.Err() == nil {
			slog.Error("storage cleanup item failed", "reservation", candidate.ID, "error", err)
		}
	}
	return nil
}
