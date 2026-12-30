package commands

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/databases/activitydbgen"
	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/lib"
	"fenlow/backend/internal/repositories"
)

type AccessInput struct {
	Token          string
	SessionID      uuid.UUID
	FileID         uuid.UUID
	Action         string
	Outcome        string
	Device         string
	RequestedBytes int64
}

func RecordAccess(ctx context.Context, store *repositories.Store, input AccessInput) (uuid.UUID, error) {
	if len(input.Token) != 43 {
		return uuid.Nil, nil
	}
	var session uuid.UUID
	err := store.Transaction(ctx, func(_ *dbgen.Queries, tx pgx.Tx) error {
		q := activitydbgen.New(tx)
		share, err := q.FindShareForAccess(ctx, lib.TokenHash(input.Token))
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		if input.SessionID != uuid.Nil {
			existing, err := q.GetAccessSession(ctx, activitydbgen.GetAccessSessionParams{ID: input.SessionID, ShareID: share.ID})
			if err == nil {
				session = existing.ID
			} else if !errors.Is(err, pgx.ErrNoRows) {
				return err
			}
		}
		if session == uuid.Nil {
			existing, err := q.CreateAccessSession(ctx, activitydbgen.CreateAccessSessionParams{
				WorkspaceID: share.WorkspaceID, ShareID: share.ID, DeviceType: input.Device,
				ExpiresAt: time.Now().UTC().Add(24 * time.Hour),
			})
			if err != nil {
				return err
			}
			session = existing.ID
		}
		file := ""
		if input.FileID != uuid.Nil {
			file = input.FileID.String()
		}
		return q.AddClientAccessEvent(ctx, activitydbgen.AddClientAccessEventParams{
			WorkspaceID: share.WorkspaceID, ShareID: share.ID, SessionID: session, FileID: file,
			Action: input.Action, Outcome: input.Outcome, DeviceType: input.Device,
			RequestedBytes: input.RequestedBytes, CorrelationID: uuid.NewString(),
		})
	})
	return session, err
}

func DeviceType(agent string) string {
	agent = strings.ToLower(agent)
	if strings.Contains(agent, "ipad") || strings.Contains(agent, "tablet") {
		return "tablet"
	}
	if strings.Contains(agent, "mobile") || strings.Contains(agent, "android") || strings.Contains(agent, "iphone") {
		return "mobile"
	}
	if strings.Contains(agent, "mozilla") {
		return "desktop"
	}
	return "unknown"
}
