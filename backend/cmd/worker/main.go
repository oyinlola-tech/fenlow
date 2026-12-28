package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"fenlow/backend/internal/configs"
	"fenlow/backend/internal/jobs"
	"fenlow/backend/internal/lib"
	"fenlow/backend/internal/loaders"
	"fenlow/backend/internal/observability"
	"fenlow/backend/internal/payments"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/scanning"
	"fenlow/backend/internal/services/billing"
	"fenlow/backend/internal/workers"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	config, err := configs.Load()
	if err != nil {
		return err
	}
	notifications, err := configs.LoadNotifications()
	if err != nil {
		return err
	}
	nativePush, err := workers.NewNativePush(ctx, notifications.FCMProject)
	if err != nil {
		return err
	}
	if config.SMTPAddress == "" || config.MailFrom == "" {
		return fmt.Errorf("SMTP_ADDRESS and MAIL_FROM are required")
	}
	pool, err := loaders.Database(ctx, config.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	cache, err := loaders.Redis(ctx, config.RedisURL)
	if err != nil {
		return err
	}
	defer func() { _ = cache.Close() }()
	retention, err := configs.RequestAuditRetention()
	if err != nil {
		return err
	}
	go workers.RunMessageOutbox(ctx, repositories.New(pool), cache)
	storage, err := configs.LoadStorage()
	if err != nil {
		return err
	}
	workersList := river.NewWorkers()
	river.AddWorker(workersList, &jobs.EmailWorker{Config: config, Pool: pool})
	river.AddWorker(workersList, &workers.BillingMaintenance{Store: repositories.New(pool)})
	mediaQueue := &jobs.MediaQueue{}
	river.AddWorker(workersList, &workers.Maintenance{Store: repositories.New(pool), Storage: storage, Retention: retention})
	periodicJobs := append([]*river.PeriodicJob{workers.BillingSchedule()}, workers.MaintenanceSchedules(storage != nil)...)
	billingSettings, paymentProvider, err := configs.LoadBilling()
	if err != nil {
		return err
	}
	if paymentProvider != nil {
		reader, ok := paymentProvider.(payments.CheckoutReader)
		if !ok {
			return fmt.Errorf("payment provider does not support checkout reconciliation")
		}
		service := &billing.Service{Store: repositories.New(pool), Provider: paymentProvider, Settings: billingSettings}
		river.AddWorker(workersList, &workers.PaymentReconciliation{Service: service, Reader: reader})
		periodicJobs = append(periodicJobs, workers.PaymentReconciliationSchedule())
	}
	if storage != nil {
		periodicJobs = append(periodicJobs, workers.ReconciliationSchedule())
		river.AddWorker(workersList, &workers.StorageReconciliation{Store: repositories.New(pool), Storage: storage})
		socket := os.Getenv("FENLOW_CLAMD_SOCKET")
		if socket == "" {
			return fmt.Errorf("FENLOW_CLAMD_SOCKET is required when storage is enabled")
		}
		river.AddWorker(workersList, &workers.VerifyUpload{Store: repositories.New(pool), Storage: storage, MediaQueue: mediaQueue, Scanner: scanning.ClamAV{Socket: socket}})
		river.AddWorker(workersList, &workers.ProcessMedia{Store: repositories.New(pool), Storage: storage})
		river.AddWorker(workersList, &workers.CreateArchive{Store: repositories.New(pool), Storage: storage})
	}
	client, err := river.NewClient(riverpgxv5.New(pool), &river.Config{
		Queues: map[string]river.QueueConfig{river.QueueDefault: {MaxWorkers: 4}}, Workers: workersList, PeriodicJobs: periodicJobs,
	})
	if err != nil {
		return err
	}
	mediaQueue.Client = client
	metrics, err := observability.StartMetrics(os.Getenv("FENLOW_WORKER_METRICS_ADDRESS"), os.Getenv("FENLOW_WORKER_METRICS_TOKEN"))
	if err != nil {
		return err
	}
	defer observability.StopMetrics(metrics)
	events, unsubscribe := client.Subscribe(river.EventKindJobCompleted, river.EventKindJobFailed,
		river.EventKindJobCancelled, river.EventKindJobSnoozed)
	defer unsubscribe()
	go observability.ObserveRiverEvents(ctx, events)
	if err := client.Start(ctx); err != nil {
		return err
	}
	go observability.RunWorkerHeartbeat(ctx, cache)
	notificationStore := repositories.New(pool)
	notificationStore.MessageKey = lib.MessageEncryptionKey(config.JobKey)
	notificationStore.MessageKeys, err = lib.LoadMessageKeys(notificationStore.MessageKey)
	if err != nil {
		return err
	}
	go workers.RunNotificationDelivery(ctx, notificationStore, &jobs.EmailQueue{Client: client, Key: config.JobKey}, notifications, nativePush, config.WebURL)
	go workers.EncryptLegacyMessages(ctx, notificationStore)
	if os.Getenv("FENLOW_MESSAGE_ROTATE") == "true" {
		go workers.RotateMessageKeys(ctx, notificationStore)
	}
	<-ctx.Done()
	return client.Stop(context.Background())
}
