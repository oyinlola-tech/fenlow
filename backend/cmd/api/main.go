package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"fenlow/backend/internal/configs"
	"fenlow/backend/internal/controllers"
	"fenlow/backend/internal/integrity"
	"fenlow/backend/internal/jobs"
	"fenlow/backend/internal/lib"
	"fenlow/backend/internal/loaders"
	"fenlow/backend/internal/observability"
	"fenlow/backend/internal/realtime"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/routes"
	"fenlow/backend/internal/services/administration"
	"fenlow/backend/internal/services/auth/commands"
	"fenlow/backend/internal/services/billing"
	"fenlow/backend/internal/services/signup"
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
	queue, err := river.NewClient(riverpgxv5.New(pool), &river.Config{})
	if err != nil {
		return err
	}
	store := repositories.New(pool)
	store.MessageKey = lib.MessageEncryptionKey(config.JobKey)
	store.MessageKeys, err = lib.LoadMessageKeys(store.MessageKey)
	if err != nil {
		return err
	}
	emails := &jobs.EmailQueue{Client: queue, Key: config.JobKey}
	dummy, err := lib.HashPassword("unused-dummy-password")
	if err != nil {
		return err
	}
	turnstile, err := configs.LoadTurnstile()
	if err != nil {
		return err
	}
	signupPolicy, err := configs.LoadSignupPolicy()
	if err != nil {
		return err
	}
	notifications, err := configs.LoadNotifications()
	if err != nil {
		return err
	}
	auth := &controllers.AuthController{Notifications: notifications, Signup: &signup.Verifier{Config: turnstile, Policy: signupPolicy, Store: store, Cache: cache}, Auth: &commands.Auth{Store: store, Emails: emails, WebURL: config.WebURL, DummyHash: dummy}, SecureCookies: config.SecureCookies}
	storage, err := configs.LoadStorage()
	if err != nil {
		return err
	}
	billingSettings, paymentProvider, err := configs.LoadBilling()
	if err != nil {
		return err
	}
	billingController := &controllers.BillingController{Service: &billing.Service{
		Store: store, Provider: paymentProvider, Settings: billingSettings, SubscriptionProductUSD: os.Getenv("BACHS_FIXED_USD_PRODUCT"), SuccessURL: strings.TrimRight(config.WebURL, "/") + "/console",
	}}
	workspace := &controllers.WorkspaceController{Archives: &jobs.ArchiveQueue{Client: queue}, SecureCookies: config.SecureCookies, Gateway: realtime.New(store, cache, config.WebURL), Store: store, Emails: emails, WebURL: config.WebURL, Storage: storage, Realtime: cache, Verifications: &jobs.UploadQueue{Client: queue}}
	staffConfig, err := configs.LoadStaff()
	if err != nil {
		return err
	}
	var staff *controllers.StaffController
	if len(staffConfig.Key) != 0 {
		staff = &controllers.StaffController{Service: &administration.Service{
			RequestFingerprintKey: store.MessageKey, Store: repositories.NewStaffStore(pool), Config: staffConfig, Emails: emails, Cache: cache, DummyHash: dummy,
		}}
	}
	proxies, err := configs.LoadTrustedProxies()
	if err != nil {
		return err
	}
	security, err := configs.LoadRequestSecurity()
	if err != nil {
		return err
	}
	if appID := os.Getenv("FENLOW_IOS_APP_ID"); appID != "" {
		security.IOS, err = integrity.NewIOS(appID, store, cache)
		if err != nil {
			return err
		}
	}
	metrics, err := observability.StartMetrics(os.Getenv("FENLOW_METRICS_ADDRESS"), os.Getenv("FENLOW_METRICS_TOKEN"))
	if err != nil {
		return err
	}
	defer observability.StopMetrics(metrics)
	server := &http.Server{Addr: config.Address, Handler: routes.New(auth, workspace, store, cache, config.WebURL, staff, staffConfig.Origins, billingController, proxies, security), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second}
	done := make(chan error, 1)
	go func() { done <- server.ListenAndServe() }()
	select {
	case err := <-done:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return server.Shutdown(shutdown)
	}
}
