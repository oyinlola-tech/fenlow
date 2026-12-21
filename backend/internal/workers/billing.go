package workers

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"

	"fenlow/backend/internal/databases/billingdbgen"
	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/databases/storagedbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/jobs"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/services/billing"
)

type BillingMaintenance struct {
	river.WorkerDefaults[jobs.BillingMaintenanceArgs]
	Store *repositories.Store
}

func (w *BillingMaintenance) Work(ctx context.Context, _ *river.Job[jobs.BillingMaintenanceArgs]) error {
	if err := w.recordCurrentUsage(ctx); err != nil {
		return err
	}
	b := billingdbgen.New(w.Store.Pool)
	periods, err := b.ListBillingPeriodsToInvoice(ctx)
	if err != nil {
		return err
	}
	for _, period := range periods {
		if err := b.CreateBillingInvoice(ctx, billingdbgen.CreateBillingInvoiceParams{
			WorkspaceID: period.WorkspaceID, PeriodStart: period.PeriodStart,
			AmountMinor: period.ChargedMinor, Currency: period.Currency,
		}); err != nil {
			return err
		}
	}
	return nil
}

func (w *BillingMaintenance) recordCurrentUsage(ctx context.Context) error {
	b := billingdbgen.New(w.Store.Pool)
	cursor := uuid.Nil
	for {
		ids, err := b.ListPaygAccountsAfter(ctx, cursor)
		if err != nil {
			return err
		}
		if len(ids) == 0 {
			return nil
		}
		for _, id := range ids {
			err := w.Store.Transaction(ctx, func(q *dbgen.Queries, tx pgx.Tx) error {
				workspace, err := q.LockWorkspace(ctx, id)
				if err != nil {
					return err
				}
				used, err := storagedbgen.New(tx).CompletedStorageBytes(ctx, id)
				if err != nil {
					return err
				}
				return billing.RecordUsage(ctx, tx, id, workspace.TrialEndsAt, used)
			})
			if errors.Is(err, appErrors.ErrLimitReached) {
				slog.Warn("billing usage exceeds available balance or cap", "workspace", id)
			} else if err != nil {
				return err
			}
			cursor = id
		}
	}
}

func BillingSchedule() *river.PeriodicJob {
	return river.NewPeriodicJob(river.PeriodicInterval(time.Hour), func() (river.JobArgs, *river.InsertOpts) {
		return jobs.BillingMaintenanceArgs{}, nil
	}, &river.PeriodicJobOpts{RunOnStart: true})
}
