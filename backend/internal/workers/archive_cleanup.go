package workers

import (
	"context"
	"errors"

	"fenlow/backend/internal/constants"
	"fenlow/backend/internal/databases/storagedbgen"
	"fenlow/backend/internal/enums"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/storage/routing"
)

func cleanupArchives(ctx context.Context, store *repositories.Store, router *routing.Router) error {
	queries := storagedbgen.New(store.Pool)
	archives, err := queries.ListExpiredArchives(ctx)
	if err != nil {
		return err
	}
	var failures []error
	for _, archive := range archives {
		client, err := router.For(enums.StorageProvider(archive.Provider), archive.Bucket)
		if err != nil {
			failures = append(failures, err)
			continue
		}
		request, cancel := context.WithTimeout(ctx, constants.StorageRequestTimeout)
		err = client.DeleteObject(request, archive.ObjectKey)
		if err == nil {
			err = queries.MarkArchiveExpired(request, storagedbgen.MarkArchiveExpiredParams{WorkspaceID: archive.WorkspaceID, ID: archive.ID})
		}
		cancel()
		if err != nil {
			failures = append(failures, err)
		}
	}
	return errors.Join(failures...)
}
