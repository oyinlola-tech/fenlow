package commands

import (
	"context"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/constants"
	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/databases/storagedbgen"
	"fenlow/backend/internal/enums"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/services/billing"
	"fenlow/backend/internal/services/storage/queries"
)

type Placement struct {
	Provider enums.StorageProvider
	Bucket   string
}

func ReserveStorage(ctx context.Context, store *repositories.Store, workspaceID, actorID uuid.UUID, placement Placement, size int64, checksum string) (storagedbgen.StorageReservation, error) {
	var result storagedbgen.StorageReservation
	digest, err := hex.DecodeString(checksum)
	if err != nil || len(digest) != 32 || checksum != strings.ToLower(checksum) || size <= 0 ||
		!placement.Provider.Valid() || strings.TrimSpace(placement.Bucket) != placement.Bucket || placement.Bucket == "" {
		return result, appErrors.ErrInvalid
	}
	err = store.Transaction(ctx, func(q *dbgen.Queries, tx pgx.Tx) error {
		workspace, err := q.LockWorkspace(ctx, workspaceID)
		if errors.Is(err, pgx.ErrNoRows) {
			return appErrors.ErrForbidden
		}
		if err != nil {
			return err
		}
		member, err := q.GetMembership(ctx, dbgen.GetMembershipParams{WorkspaceID: workspaceID, UserID: actorID})
		if errors.Is(err, pgx.ErrNoRows) {
			return appErrors.ErrForbidden
		}
		if err != nil {
			return err
		}
		if !enums.Role(member.Role).CanUpload() {
			return appErrors.ErrForbidden
		}
		now := time.Now().UTC()
		storage := storagedbgen.New(tx)
		if err := storage.ExpireStorageReservations(ctx, workspaceID); err != nil {
			return err
		}
		usage, err := queries.ReadUsage(ctx, storage, workspaceID)
		if err != nil {
			return err
		}
		if _, err := billing.Capacity(ctx, tx, workspaceID, workspace.TrialEndsAt, usage.UsedBytes, usage.ReservedBytes, size); err != nil {
			return err
		}
		if err := billing.CheckUploadLimits(ctx, tx, workspaceID, size); err != nil {
			return err
		}
		id := uuid.New()
		result, err = storage.CreateStorageReservation(ctx, storagedbgen.CreateStorageReservationParams{
			ID: id, WorkspaceID: workspaceID, ActorID: actorID, Provider: string(placement.Provider),
			Bucket: placement.Bucket, ObjectKey: workspaceID.String() + "/staging/" + id.String(),
			SizeBytes: size, Checksum: checksum, ExpiresAt: now.Add(constants.StorageReservationDuration),
		})
		if err != nil {
			return err
		}
		return q.AddAuditLog(ctx, dbgen.AddAuditLogParams{WorkspaceID: workspaceID, ActorID: actorID, Action: "storage.reserved"})
	})
	return result, err
}
