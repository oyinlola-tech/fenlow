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
	"fenlow/backend/internal/databases/sharingdbgen"
	"fenlow/backend/internal/databases/storagedbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/lib"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/services/billing"
	storageQueries "fenlow/backend/internal/services/storage/queries"
	"fenlow/backend/internal/services/workspaces"
	"fenlow/backend/internal/storage/routing"
)

func activeRequest(ctx context.Context, q *sharingdbgen.Queries, token string) (sharingdbgen.UploadRequest, error) {
	var empty sharingdbgen.UploadRequest
	if len(token) != 43 {
		return empty, appErrors.ErrNotFound
	}
	request, err := q.GetActiveUploadRequest(ctx, lib.TokenHash(token))
	if errors.Is(err, pgx.ErrNoRows) {
		return empty, appErrors.ErrNotFound
	}
	return request, err
}

func StartGuestUpload(ctx context.Context, store *repositories.Store, router *routing.Router, token string, input UploadInput) (UploadPlan, error) {
	if router == nil {
		return UploadPlan{}, appErrors.ErrUnavailable
	}
	digest, err := hex.DecodeString(input.Checksum)
	if !validUpload(input) || err != nil || len(digest) != 32 || input.Checksum != strings.ToLower(input.Checksum) {
		return UploadPlan{}, appErrors.ErrInvalid
	}
	request, err := activeRequest(ctx, sharingdbgen.New(store.Pool), token)
	if err != nil {
		return UploadPlan{}, err
	}
	provider, client := router.Primary()
	var reservation storagedbgen.StorageReservation
	err = store.Transaction(ctx, func(q *dbgen.Queries, tx pgx.Tx) error {
		workspace, err := q.LockWorkspace(ctx, request.WorkspaceID)
		if err != nil {
			return err
		}
		shares := sharingdbgen.New(tx)
		current, err := activeRequest(ctx, shares, token)
		if err != nil {
			return err
		}
		if err := workspaces.RequireMembership(ctx, q, current.WorkspaceID, current.CreatedBy, true); err != nil {
			return err
		}
		now := time.Now().UTC()
		count, err := shares.RequestFileCount(ctx, current.ID)
		if err != nil {
			return err
		}
		bytes, err := shares.RequestBytes(ctx, current.ID)
		if err != nil {
			return err
		}
		if count >= int64(current.MaxFiles) || bytes > current.MaxBytes || input.SizeBytes > current.MaxBytes-bytes {
			return appErrors.ErrLimitReached
		}
		storage := storagedbgen.New(tx)
		usage, err := storageQueries.ReadUsage(ctx, storage, current.WorkspaceID)
		if err != nil {
			return err
		}
		if _, err := billing.Capacity(ctx, tx, current.WorkspaceID, workspace.TrialEndsAt, usage.UsedBytes, usage.ReservedBytes, input.SizeBytes); err != nil {
			return err
		}
		if err := billing.CheckUploadLimits(ctx, tx, current.WorkspaceID, input.SizeBytes); err != nil {
			return err
		}
		id := uuid.New()
		expires := now.Add(constants.StorageReservationDuration)
		if current.ExpiresAt.Before(expires) {
			expires = current.ExpiresAt
		}
		reservation, err = storage.CreateStorageReservation(ctx, storagedbgen.CreateStorageReservationParams{
			ID: id, WorkspaceID: current.WorkspaceID, ActorID: current.CreatedBy, Provider: string(provider),
			Bucket: client.Bucket(), ObjectKey: current.WorkspaceID.String() + "/staging/" + id.String(),
			SizeBytes: input.SizeBytes, Checksum: input.Checksum, ExpiresAt: expires,
		})
		if err != nil {
			return err
		}
		if err := shares.LinkRequestReservation(ctx, sharingdbgen.LinkRequestReservationParams{RequestID: current.ID, ReservationID: id}); err != nil {
			return err
		}
		return q.AddAuditLog(ctx, dbgen.AddAuditLogParams{WorkspaceID: current.WorkspaceID, ActorID: current.CreatedBy, Action: "guest_upload.reserved"})
	})
	if err != nil {
		return UploadPlan{}, err
	}
	return initializeUpload(ctx, store, client, request.WorkspaceID, request.CreatedBy, reservation, input)
}
