package commands

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/databases/sharingdbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/services/workspaces"
	"fenlow/backend/internal/storage/routing"
)

func requestReservation(ctx context.Context, q *sharingdbgen.Queries, token string, id uuid.UUID) (sharingdbgen.UploadRequest, error) {
	request, err := activeRequest(ctx, q, token)
	if err != nil {
		return request, err
	}
	if _, err := q.GetRequestReservation(ctx, sharingdbgen.GetRequestReservationParams{RequestID: request.ID, ReservationID: id}); errors.Is(err, pgx.ErrNoRows) {
		return request, appErrors.ErrNotFound
	} else if err != nil {
		return request, err
	}
	return request, nil
}

func ResumeGuestUpload(ctx context.Context, store *repositories.Store, router *routing.Router, token string, id uuid.UUID) (UploadPlan, error) {
	request, err := requestReservation(ctx, sharingdbgen.New(store.Pool), token, id)
	if err != nil {
		return UploadPlan{}, err
	}
	return ResumeUpload(ctx, store, router, request.WorkspaceID, request.CreatedBy, id)
}

func CompleteGuestUpload(ctx context.Context, store *repositories.Store, router *routing.Router, queue VerificationQueue, token string, id uuid.UUID) error {
	request, err := requestReservation(ctx, sharingdbgen.New(store.Pool), token, id)
	if err != nil {
		return err
	}
	return completeUpload(ctx, store, router, queue, request.WorkspaceID, request.CreatedBy, id, func(tx pgx.Tx) error {
		current, err := requestReservation(ctx, sharingdbgen.New(tx), token, id)
		if err != nil {
			return err
		}
		if current.ID != request.ID {
			return appErrors.ErrForbidden
		}
		return workspaces.RequireMembership(ctx, dbgen.New(tx), current.WorkspaceID, current.CreatedBy, true)
	})
}
