package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"fenlow/backend/internal/configs"
	"fenlow/backend/internal/constants"
	"fenlow/backend/internal/databases/admindbgen"
	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/enums"
	"fenlow/backend/internal/jobs"
	"fenlow/backend/internal/lib"
	"fenlow/backend/internal/loaders"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/validators"
)

func main() {
	if err := bootstrap(); err != nil {
		log.Fatal(err)
	}
	log.Print("Initial Super Admin created")
}

func bootstrap() error {
	if os.Getenv("FENLOW_BOOTSTRAP_CONFIRM") != constants.StaffBootstrapConfirm {
		return fmt.Errorf("explicit bootstrap confirmation required")
	}
	config, err := configs.Load()
	if err != nil {
		return err
	}
	staff, err := configs.LoadStaff()
	if err != nil || len(staff.Key) == 0 {
		return fmt.Errorf("staff configuration required")
	}
	email, err := validators.Email(os.Getenv("FENLOW_BOOTSTRAP_EMAIL"))
	if err != nil {
		return err
	}
	secret, err := lib.DecodeMFASecret(os.Getenv("FENLOW_BOOTSTRAP_TOTP_SECRET"))
	if err != nil {
		return err
	}
	counter, valid := lib.VerifyMFA(secret, os.Getenv("FENLOW_BOOTSTRAP_TOTP_CODE"), -1, time.Now())
	if !valid {
		return fmt.Errorf("valid MFA code required")
	}
	ciphertext, err := lib.Seal(staff.Key, secret)
	if err != nil {
		return err
	}
	ctx := context.Background()
	pool, err := loaders.Database(ctx, config.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	queue, err := river.NewClient(riverpgxv5.New(pool), &river.Config{})
	if err != nil {
		return err
	}
	emails := &jobs.EmailQueue{Client: queue, Key: config.JobKey}
	return repositories.NewStaffStore(pool).Transaction(ctx, func(q *admindbgen.Queries, users *dbgen.Queries, tx pgx.Tx) error {
		if err := q.LockStaffAdministration(ctx); err != nil {
			return err
		}
		count, err := q.CountActiveSuperAdmins(ctx)
		if err != nil || count != 0 {
			return fmt.Errorf("bootstrap requires no active Super Admin")
		}
		user, err := users.GetUserByEmail(ctx, email)
		if err != nil || !user.VerifiedAt.Valid {
			return fmt.Errorf("verified user required")
		}
		if err := q.CreateStaffAccount(ctx, admindbgen.CreateStaffAccountParams{
			UserID: user.ID, Role: string(enums.SuperAdmin), SecretCiphertext: ciphertext, LastCounter: counter,
		}); err != nil {
			return err
		}
		if err := q.AddStaffAudit(ctx, admindbgen.AddStaffAuditParams{
			ActorID: user.ID, Action: "staff.bootstrap", Target: user.ID.String(), Reason: "Offline initial Super Admin bootstrap",
		}); err != nil {
			return err
		}
		return emails.Enqueue(ctx, tx, jobs.EmailMessage{
			To: staff.SecurityEmail, Subject: "Fenlow initial Super Admin created",
			Body: fmt.Sprintf("Initial Super Admin user ID: %s", user.ID),
		})
	})
}
