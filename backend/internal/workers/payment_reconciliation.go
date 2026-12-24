package workers

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/riverqueue/river"

	"fenlow/backend/internal/databases/billingdbgen"
	"fenlow/backend/internal/jobs"
	"fenlow/backend/internal/payments"
	"fenlow/backend/internal/services/billing"
	"fenlow/backend/internal/services/billing/commands"
)

type PaymentReconciliation struct {
	river.WorkerDefaults[jobs.PaymentReconciliationArgs]
	Service *billing.Service
	Reader  payments.CheckoutReader
}

func PaymentReconciliationSchedule() *river.PeriodicJob {
	return river.NewPeriodicJob(river.PeriodicInterval(5*time.Minute), func() (river.JobArgs, *river.InsertOpts) {
		return jobs.PaymentReconciliationArgs{}, nil
	}, &river.PeriodicJobOpts{ID: "payment_reconciliation", RunOnStart: true})
}

func (w *PaymentReconciliation) Work(ctx context.Context, _ *river.Job[jobs.PaymentReconciliationArgs]) error {
	b := billingdbgen.New(w.Service.Store.Pool)
	rows, err := b.ListDuePaymentChecks(ctx)
	if err != nil {
		return err
	}
	var failures error
	for _, row := range rows {
		status, lookupErr := w.Reader.ReadCheckout(ctx, row.ProviderCheckoutID)
		if lookupErr == nil && status.Paid != nil {
			lookupErr = commands.ApplyPaidEvent(ctx, w.Service, *status.Paid)
		}
		if lookupErr != nil {
			slog.Warn("payment reconciliation deferred", "intent", row.ID)
			failures = errors.Join(failures, lookupErr)
		}
		var scheduleErr error
		if lookupErr == nil && (status.Paid != nil || status.Ended) {
			scheduleErr = b.StopPaymentCheck(ctx, row.ID)
		} else {
			delay := int64(300)
			if row.CheckAttempts >= 12 {
				delay = 3600
			}
			scheduleErr = b.SchedulePaymentCheck(ctx, billingdbgen.SchedulePaymentCheckParams{ID: row.ID, DelaySeconds: delay})
		}
		failures = errors.Join(failures, scheduleErr)
	}
	return failures
}
