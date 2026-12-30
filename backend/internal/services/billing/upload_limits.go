package billing

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	appErrors "fenlow/backend/internal/errors"
)

type UploadLimits struct {
	MonthlyMaxFiles *int64 `json:"monthlyMaxFiles"`
	MonthlyMaxBytes *int64 `json:"monthlyMaxBytes"`
}

func CheckUploadLimits(ctx context.Context, tx pgx.Tx, workspace uuid.UUID, size int64) error {
	var exceeded bool
	err := tx.QueryRow(ctx, `SELECT COALESCE((
		SELECT (l.monthly_max_files IS NOT NULL AND count(r.id) >= l.monthly_max_files)
		OR (l.monthly_max_bytes IS NOT NULL AND COALESCE(sum(r.size_bytes),0) + $2::numeric > l.monthly_max_bytes)
		FROM workspace_upload_limits l
		LEFT JOIN storage_reservations r ON r.workspace_id=l.workspace_id
		AND r.created_at >= date_trunc('month',now() AT TIME ZONE 'UTC') AT TIME ZONE 'UTC'
		WHERE l.workspace_id=$1
		GROUP BY l.monthly_max_files,l.monthly_max_bytes
	),false)`, workspace, size).Scan(&exceeded)
	if err != nil {
		return err
	}
	if exceeded {
		return appErrors.ErrLimitReached
	}
	return nil
}

func ReadUploadLimits(ctx context.Context, tx pgx.Tx, workspace uuid.UUID) (UploadLimits, error) {
	var limits UploadLimits
	err := tx.QueryRow(ctx, `SELECT monthly_max_files,monthly_max_bytes
		FROM workspace_upload_limits WHERE workspace_id=$1`, workspace).Scan(&limits.MonthlyMaxFiles, &limits.MonthlyMaxBytes)
	if errors.Is(err, pgx.ErrNoRows) {
		return limits, nil
	}
	return limits, err
}

func ValidateUploadLimits(limits UploadLimits) error {
	if (limits.MonthlyMaxFiles != nil && *limits.MonthlyMaxFiles <= 0) ||
		(limits.MonthlyMaxBytes != nil && *limits.MonthlyMaxBytes <= 0) {
		return appErrors.ErrInvalid
	}
	return nil
}
