package commands

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/databases/storagedbgen"
	"fenlow/backend/internal/enums"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/services/billing"
	"fenlow/backend/internal/storage/routing"
)

type MalwareScanner interface {
	Scan(context.Context, io.Reader) (bool, error)
}

type MediaProcessingQueue interface {
	EnqueueMedia(context.Context, pgx.Tx, uuid.UUID, uuid.UUID) error
}

func VerifyUpload(ctx context.Context, store *repositories.Store, router *routing.Router, workspaceID, id uuid.UUID, scanner MalwareScanner, mediaQueue MediaProcessingQueue) error {
	if scanner == nil || mediaQueue == nil {
		return appErrors.ErrUnavailable
	}
	if router == nil {
		return appErrors.ErrUnavailable
	}
	storage := storagedbgen.New(store.Pool)
	reservation, err := storage.GetStorageReservation(ctx, storagedbgen.GetStorageReservationParams{WorkspaceID: workspaceID, ID: id})
	if err != nil {
		return err
	}
	client, err := router.For(enums.StorageProvider(reservation.Provider), reservation.Bucket)
	if err != nil {
		return err
	}
	if reservation.Status == "failed" {
		return client.DeleteObject(ctx, reservation.ObjectKey)
	}
	if reservation.Status != "verifying" {
		return nil
	}
	session, err := storage.GetUploadSession(ctx, id)
	if err != nil {
		return err
	}
	body, length, err := client.Open(ctx, reservation.ObjectKey)
	if err != nil {
		return err
	}
	defer func() { _ = body.Close() }()
	reader := bufio.NewReader(body)
	header, err := reader.Peek(512)
	if err != nil && err != io.EOF {
		return err
	}
	detected := http.DetectContentType(header)
	hash := sha256.New()
	limited := &io.LimitedReader{R: io.TeeReader(reader, hash), N: reservation.SizeBytes + 1}
	infected, err := scanner.Scan(ctx, limited)
	if err != nil {
		return err
	}
	size := reservation.SizeBytes + 1 - limited.N
	valid := !infected && (length < 0 || length == reservation.SizeBytes) && size == reservation.SizeBytes &&
		detected == session.ContentType && hex.EncodeToString(hash.Sum(nil)) == reservation.Checksum
	err = store.Transaction(ctx, func(q *dbgen.Queries, tx pgx.Tx) error {
		workspace, err := q.LockWorkspace(ctx, workspaceID)
		if err != nil {
			return err
		}
		queries := storagedbgen.New(tx)
		current, err := queries.GetStorageReservation(ctx, storagedbgen.GetStorageReservationParams{WorkspaceID: workspaceID, ID: id})
		if err != nil {
			return err
		}
		if current.Status != "verifying" {
			return nil
		}
		params := storagedbgen.MarkStorageCompletedParams{WorkspaceID: workspaceID, ID: id}
		if valid {
			used, err := queries.CompletedStorageBytes(ctx, workspaceID)
			if err != nil {
				return err
			}
			err = billing.RecordUsage(ctx, tx, workspaceID, workspace.TrialEndsAt, used+reservation.SizeBytes)
			if errors.Is(err, appErrors.ErrLimitReached) {
				valid = false
			} else if err != nil {
				return err
			}
		}
		if !valid {
			if _, err := queries.MarkStorageFailed(ctx, storagedbgen.MarkStorageFailedParams{WorkspaceID: workspaceID, ID: id}); err != nil {
				return err
			}
			return q.AddAuditLog(ctx, dbgen.AddAuditLogParams{WorkspaceID: workspaceID, ActorID: reservation.ActorID, Action: "storage.verification_failed"})
		}
		if _, err := queries.MarkStorageCompleted(ctx, params); err != nil {
			return err
		}
		if err := queries.CreateMediaFile(ctx, storagedbgen.CreateMediaFileParams{
			ID: id, WorkspaceID: workspaceID, Filename: session.Filename, ContentType: session.ContentType, CreatedBy: reservation.ActorID, SizeBytes: reservation.SizeBytes,
		}); err != nil {
			return err
		}
		if err := mediaQueue.EnqueueMedia(ctx, tx, workspaceID, id); err != nil {
			return err
		}
		return q.AddAuditLog(ctx, dbgen.AddAuditLogParams{WorkspaceID: workspaceID, ActorID: reservation.ActorID, Action: "storage.verified"})
	})
	if err != nil {
		return err
	}
	if !valid {
		return client.DeleteObject(ctx, reservation.ObjectKey)
	}
	return nil
}
