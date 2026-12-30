package commands

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/constants"
	"fenlow/backend/internal/databases/storagedbgen"
	"fenlow/backend/internal/enums"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/services/workspaces"
	"fenlow/backend/internal/storage"
	"fenlow/backend/internal/storage/routing"
)

type UploadPart struct {
	Number    int    `json:"number"`
	SizeBytes int64  `json:"sizeBytes"`
	URL       string `json:"url"`
	Uploaded  bool   `json:"uploaded"`
}

type UploadPlan struct {
	ID        uuid.UUID    `json:"id"`
	PartBytes int64        `json:"partBytes"`
	Parts     []UploadPart `json:"parts"`
}

func partSize(total int64, number int) int64 {
	remaining := total - int64(number-1)*constants.UploadPartBytes
	if remaining > constants.UploadPartBytes {
		return constants.UploadPartBytes
	}
	return remaining
}

func makePlan(reservation storagedbgen.StorageReservation, uploadID string, client storage.Provider, existing []storage.Part) (UploadPlan, error) {
	now := time.Now().UTC()
	duration := time.Until(reservation.ExpiresAt)
	if duration > constants.UploadURLDuration {
		duration = constants.UploadURLDuration
	}
	if duration < time.Second {
		return UploadPlan{}, appErrors.ErrConflict
	}
	uploaded := make(map[int]int64, len(existing))
	for _, part := range existing {
		uploaded[part.Number] = part.Size
	}
	plan := UploadPlan{ID: reservation.ID, PartBytes: constants.UploadPartBytes}
	count := int((reservation.SizeBytes + constants.UploadPartBytes - 1) / constants.UploadPartBytes)
	for number := 1; number <= count; number++ {
		size := partSize(reservation.SizeBytes, number)
		part := UploadPart{Number: number, SizeBytes: size, Uploaded: uploaded[number] == size}
		if !part.Uploaded {
			url, err := client.SignPart(reservation.ObjectKey, uploadID, number, size, duration, now)
			if err != nil {
				return UploadPlan{}, err
			}
			part.URL = url
		}
		plan.Parts = append(plan.Parts, part)
	}
	return plan, nil
}

func loadUpload(ctx context.Context, store *repositories.Store, router *routing.Router, workspaceID, actorID, id uuid.UUID) (storagedbgen.StorageReservation, storagedbgen.UploadSession, storage.Provider, error) {
	var reservation storagedbgen.StorageReservation
	var session storagedbgen.UploadSession
	if router == nil {
		return reservation, session, nil, appErrors.ErrUnavailable
	}
	if err := workspaces.RequireMembership(ctx, store.Queries, workspaceID, actorID, false); err != nil {
		return reservation, session, nil, err
	}
	reservation, err := storagedbgen.New(store.Pool).GetStorageReservation(ctx, storagedbgen.GetStorageReservationParams{WorkspaceID: workspaceID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return reservation, session, nil, appErrors.ErrNotFound
	}
	if err != nil {
		return reservation, session, nil, err
	}
	if reservation.ActorID != actorID {
		return reservation, session, nil, appErrors.ErrForbidden
	}
	session, err = storagedbgen.New(store.Pool).GetUploadSession(ctx, id)
	if err != nil {
		return reservation, session, nil, err
	}
	client, err := router.For(enums.StorageProvider(reservation.Provider), reservation.Bucket)
	return reservation, session, client, err
}

func ResumeUpload(ctx context.Context, store *repositories.Store, router *routing.Router, workspaceID, actorID, id uuid.UUID) (UploadPlan, error) {
	reservation, session, client, err := loadUpload(ctx, store, router, workspaceID, actorID, id)
	if err != nil {
		return UploadPlan{}, err
	}
	if reservation.Status != "reserved" || !reservation.ExpiresAt.After(time.Now()) {
		return UploadPlan{}, appErrors.ErrConflict
	}
	request, cancel := context.WithTimeout(ctx, constants.StorageRequestTimeout)
	defer cancel()
	parts, err := client.ListParts(request, reservation.ObjectKey, session.ProviderUploadID)
	if err != nil {
		return UploadPlan{}, err
	}
	return makePlan(reservation, session.ProviderUploadID, client, parts)
}
