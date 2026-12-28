package billing

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var usageWarningThresholds = [...]int64{80, 95, 100}

type UsageWarning struct {
	ThresholdPercent int64     `json:"thresholdPercent"`
	UsedBytes        int64     `json:"usedBytes"`
	LimitBytes       int64     `json:"limitBytes"`
	PeriodStart      time.Time `json:"periodStart"`
}

func crossedUsageThresholds(used, limit int64) []int64 {
	if used < 0 || limit <= 0 {
		return nil
	}
	var crossed []int64
	for _, percent := range usageWarningThresholds {
		boundary := (limit / 100) * percent + ((limit%100)*percent+99)/100
		if used >= boundary {
			crossed = append(crossed, percent)
		}
	}
	return crossed
}

func recordUsageWarnings(ctx context.Context, tx pgx.Tx, workspace uuid.UUID, used, limit int64) error {
	period := PeriodStart(time.Now())
	for _, percent := range crossedUsageThresholds(used, limit) {
		if _, err := tx.Exec(ctx, "INSERT INTO storage_usage_warnings (workspace_id,period_start,threshold_percent,used_bytes,limit_bytes) VALUES ($1,$2,$3,$4,$5) ON CONFLICT DO NOTHING", workspace, period, percent, used, limit); err != nil {
			return err
		}
	}
	return nil
}

func ListUsageWarnings(ctx context.Context, tx pgx.Tx, workspace uuid.UUID) ([]UsageWarning, error) {
	rows, err := tx.Query(ctx, "SELECT threshold_percent,used_bytes,limit_bytes,period_start FROM storage_usage_warnings WHERE workspace_id=$1 AND period_start=$2 ORDER BY threshold_percent DESC", workspace, PeriodStart(time.Now()))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	warnings := []UsageWarning{}
	for rows.Next() {
		var warning UsageWarning
		if err := rows.Scan(&warning.ThresholdPercent, &warning.UsedBytes, &warning.LimitBytes, &warning.PeriodStart); err != nil {
			return nil, err
		}
		warnings = append(warnings, warning)
	}
	return warnings, rows.Err()
}
