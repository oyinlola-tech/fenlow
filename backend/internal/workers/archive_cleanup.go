package workers

import (
	"context"
	"log/slog"
	"time"

	"fenlow/backend/internal/databases/storagedbgen"
	"fenlow/backend/internal/enums"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/storage/routing"
)

func RunArchiveCleanup(ctx context.Context, store *repositories.Store, router *routing.Router) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		queries := storagedbgen.New(store.Pool)
		archives, err := queries.ListExpiredArchives(ctx)
		if err != nil && ctx.Err() == nil {
			slog.Error("list expired archives", "error", err)
		}
		for _, archive := range archives {
			client, err := router.For(enums.StorageProvider(archive.Provider), archive.Bucket)
			if err != nil {
				continue
			}
			request, cancel := context.WithTimeout(ctx, 30*time.Second)
			err = client.DeleteObject(request, archive.ObjectKey)
			if err == nil {
				err = queries.MarkArchiveExpired(request, storagedbgen.MarkArchiveExpiredParams{WorkspaceID: archive.WorkspaceID, ID: archive.ID})
			}
			cancel()
			if err != nil && ctx.Err() == nil {
				slog.Error("archive cleanup failed", "archive", archive.ID, "error", err)
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
