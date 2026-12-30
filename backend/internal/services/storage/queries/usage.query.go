package queries

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/constants"
	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/databases/storagedbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/services/billing"
	"fenlow/backend/internal/services/workspaces"
)

type Usage struct {
	LimitBytes    int64 `json:"limitBytes"`
	ReservedBytes int64 `json:"reservedBytes"`
	UsedBytes     int64 `json:"usedBytes"`
}

func ReadUsage(ctx context.Context, q *storagedbgen.Queries, workspaceID uuid.UUID) (Usage, error) {
	reserved, err := q.ReservedStorageBytes(ctx, workspaceID)
	if err != nil {
		return Usage{}, err
	}
	used, err := q.CompletedStorageBytes(ctx, workspaceID)
	if err != nil {
		return Usage{}, err
	}
	return Usage{LimitBytes: constants.TrialBytes, ReservedBytes: reserved, UsedBytes: used}, nil
}

func WorkspaceUsage(ctx context.Context, store *repositories.Store, workspaceID, actorID uuid.UUID) (Usage, error) {
	var usage Usage
	err := store.Transaction(ctx, func(q *dbgen.Queries, tx pgx.Tx) error {
		workspace, err := q.LockWorkspace(ctx, workspaceID)
		if errors.Is(err, pgx.ErrNoRows) {
			return appErrors.ErrForbidden
		} else if err != nil {
			return err
		}
		if err := workspaces.RequireMembership(ctx, q, workspaceID, actorID, false); err != nil {
			return err
		}
		usage, err = ReadUsage(ctx, storagedbgen.New(tx), workspaceID)
		if err != nil {
			return err
		}
		limit, err := billing.Capacity(ctx, tx, workspaceID, workspace.TrialEndsAt, usage.UsedBytes, usage.ReservedBytes, 0)
		usage.LimitBytes = limit
		if errors.Is(err, appErrors.ErrLimitReached) {
			return nil
		}
		return err
	})
	return usage, err
}
