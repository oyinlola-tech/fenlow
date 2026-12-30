package queries

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/lib"
	"fenlow/backend/internal/repositories"
)

func SessionUser(ctx context.Context, store *repositories.Store, token string) (uuid.UUID, error) {
	if token == "" {
		return uuid.Nil, appErrors.ErrUnauthenticated
	}
	user, err := store.Queries.GetSessionUser(ctx, lib.TokenHash(token))
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, appErrors.ErrUnauthenticated
	}
	return user.ID, err
}
