package billing

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"fenlow/backend/internal/databases/billingdbgen"
	appErrors "fenlow/backend/internal/errors"
)

type UploadLimits struct {
	MonthlyMaxFiles *int64 `json:"monthlyMaxFiles"`
	MonthlyMaxBytes *int64 `json:"monthlyMaxBytes"`
}

func CheckUploadLimits(ctx context.Context, tx pgx.Tx, workspace uuid.UUID, size int64) error {
	exceeded, err := billingdbgen.New(tx).WorkspaceUploadLimitExceeded(ctx, billingdbgen.WorkspaceUploadLimitExceededParams{
		RequestedBytes: size, WorkspaceID: workspace,
	})
	if err != nil {
		return err
	}
	if exceeded {
		return appErrors.ErrLimitReached
	}
	return nil
}

func ReadUploadLimits(ctx context.Context, tx pgx.Tx, workspace uuid.UUID) (UploadLimits, error) {
	row, err := billingdbgen.New(tx).ReadWorkspaceUploadLimits(ctx, workspace)
	if errors.Is(err, pgx.ErrNoRows) {
		return UploadLimits{}, nil
	}
	if err != nil {
		return UploadLimits{}, err
	}
	return UploadLimits{MonthlyMaxFiles: limitPointer(row.MonthlyMaxFiles), MonthlyMaxBytes: limitPointer(row.MonthlyMaxBytes)}, nil
}

func limitPointer(value pgtype.Int8) *int64 {
	if !value.Valid {
		return nil
	}
	return &value.Int64
}

func NullableLimit(value *int64) pgtype.Int8 {
	if value == nil {
		return pgtype.Int8{}
	}
	return pgtype.Int8{Int64: *value, Valid: true}
}

func ValidateUploadLimits(limits UploadLimits) error {
	if (limits.MonthlyMaxFiles != nil && *limits.MonthlyMaxFiles <= 0) ||
		(limits.MonthlyMaxBytes != nil && *limits.MonthlyMaxBytes <= 0) {
		return appErrors.ErrInvalid
	}
	return nil
}
