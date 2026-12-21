package commands

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/constants"
	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/databases/sharingdbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/lib"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/services/workspaces"
	"fenlow/backend/internal/validators"
)

type ShareInput struct {
	FileIDs   []uuid.UUID `json:"fileIds"`
	Password  string      `json:"password"`
	ExpiresAt time.Time   `json:"expiresAt"`
}

type CreatedShare struct {
	ID        uuid.UUID `json:"id"`
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expiresAt"`
}

func CreateShare(ctx context.Context, store *repositories.Store, workspaceID, actorID uuid.UUID, input ShareInput) (CreatedShare, error) {
	now := time.Now().UTC()
	if len(input.FileIDs) == 0 || len(input.FileIDs) > constants.MaxShareFiles ||
		!input.ExpiresAt.After(now) || input.ExpiresAt.After(now.Add(constants.MaxShareDuration)) {
		return CreatedShare{}, appErrors.ErrInvalid
	}
	seen := make(map[uuid.UUID]bool, len(input.FileIDs))
	for _, id := range input.FileIDs {
		if id == uuid.Nil || seen[id] {
			return CreatedShare{}, appErrors.ErrInvalid
		}
		seen[id] = true
	}
	passwordHash := ""
	if input.Password != "" {
		if err := validators.Password(input.Password); err != nil {
			return CreatedShare{}, err
		}
		var err error
		passwordHash, err = lib.HashPassword(input.Password)
		if err != nil {
			return CreatedShare{}, err
		}
	}
	token, hash, err := lib.NewToken()
	if err != nil {
		return CreatedShare{}, err
	}
	result := CreatedShare{ID: uuid.New(), Token: token, ExpiresAt: input.ExpiresAt}
	err = store.Transaction(ctx, func(q *dbgen.Queries, tx pgx.Tx) error {
		if err := workspaces.LockForManagement(ctx, q, workspaceID, actorID); err != nil {
			return err
		}
		shares := sharingdbgen.New(tx)
		if err := shares.CreateShareLink(ctx, sharingdbgen.CreateShareLinkParams{
			ID: result.ID, WorkspaceID: workspaceID, CreatedBy: actorID, TokenHash: hash, PasswordHash: passwordHash, ExpiresAt: input.ExpiresAt,
		}); err != nil {
			return err
		}
		for _, fileID := range input.FileIDs {
			count, err := shares.AddShareFile(ctx, sharingdbgen.AddShareFileParams{ShareID: result.ID, WorkspaceID: workspaceID, FileID: fileID})
			if err != nil {
				return err
			}
			if count != 1 {
				return appErrors.ErrNotFound
			}
		}
		return q.AddAuditLog(ctx, dbgen.AddAuditLogParams{WorkspaceID: workspaceID, ActorID: actorID, Action: "share.created"})
	})
	return result, err
}
