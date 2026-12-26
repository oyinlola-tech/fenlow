package commands

import (
	"context"
	"errors"
	"fmt"
	"time"

	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"fenlow/backend/internal/constants"
	"fenlow/backend/internal/databases/dbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/jobs"
	"fenlow/backend/internal/lib"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/requestmeta"
	"fenlow/backend/internal/validators"
)

type Auth struct {
	Store     *repositories.Store
	Emails    jobs.EmailSender
	WebURL    string
	DummyHash string
}

func (a *Auth) Register(ctx context.Context, email, name, password string) error {
	email, err := validators.Email(email)
	if err != nil {
		return err
	}
	name, err = validators.Name(name)
	if err != nil {
		return err
	}
	if err := validators.Password(password); err != nil {
		return err
	}
	hash, err := lib.HashPassword(password)
	if err != nil {
		return err
	}
	token, tokenHash, err := lib.NewToken()
	if err != nil {
		return err
	}
	return a.Store.Transaction(ctx, func(q *dbgen.Queries, tx pgx.Tx) error {
		if err := repositories.LockSignupAddress(ctx, tx, email); err != nil {
			return err
		}
		user, err := q.CreateUser(ctx, dbgen.CreateUserParams{Email: email, DisplayName: name, PasswordHash: hash})
		if err != nil {
			return mapConflict(err)
		}
		if err := repositories.RecordSimilarSignup(ctx, tx, user.ID, email); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "UPDATE users SET signup_security_passed = true WHERE id = $1", user.ID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "INSERT INTO signup_security_events(outcome,user_id,correlation_id) VALUES ('account_created',$1,$2)", user.ID, chimiddleware.GetReqID(ctx)); err != nil {
			return err
		}
		if err := q.CreateVerificationToken(ctx, dbgen.CreateVerificationTokenParams{
			TokenHash: tokenHash, UserID: user.ID, ExpiresAt: time.Now().Add(constants.VerificationDuration),
		}); err != nil {
			return err
		}
		code, err := a.addEmailCode(ctx, tx, user.ID, tokenHash)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "INSERT INTO signup_security_events(outcome,user_id,correlation_id) VALUES ('verification_email_queued',$1,$2)", user.ID, chimiddleware.GetReqID(ctx)); err != nil {
			return err
		}
		return a.Emails.Enqueue(ctx, tx, jobs.EmailMessage{
			VerificationUserID: user.ID.String(), CorrelationID: chimiddleware.GetReqID(ctx),
			To: email, Subject: "Verify your Fenlow email",
			Body: fmt.Sprintf("Verification code: %s\nVerify your email: %s/verify-email?token=%s", code, a.WebURL, token),
		})
	})
}

func (a *Auth) Verify(ctx context.Context, token string) error {
	return a.Store.Transaction(ctx, func(q *dbgen.Queries, tx pgx.Tx) error {
		id, err := q.ConsumeVerificationToken(ctx, lib.TokenHash(token))
		if errors.Is(err, pgx.ErrNoRows) {
			return appErrors.ErrInvalid
		}
		if err != nil {
			return err
		}
		if err := q.VerifyUser(ctx, id); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, "INSERT INTO signup_security_events(outcome,user_id,correlation_id) VALUES ('email_verified',$1,$2)", id, chimiddleware.GetReqID(ctx))
		return err
	})
}

func (a *Auth) Login(ctx context.Context, email, password string, codes ...string) (string, error) {
	code := ""
	if len(codes) > 0 {
		code = codes[0]
	}
	return a.LoginFromDevice(ctx, email, password, code, "")
}

func (a *Auth) LoginFromDevice(ctx context.Context, email, password, code, device string) (string, error) {
	email, err := validators.Email(email)
	if err != nil || len(password) > 128 {
		return "", appErrors.ErrUnauthenticated
	}
	user, err := a.Store.Queries.GetUserByEmail(ctx, email)
	if errors.Is(err, pgx.ErrNoRows) {
		lib.CheckPassword(password, a.DummyHash)
		return "", appErrors.ErrUnauthenticated
	}
	if err != nil {
		return "", err
	}
	if !lib.CheckPassword(password, user.PasswordHash) || !user.VerifiedAt.Valid {
		return "", appErrors.ErrUnauthenticated
	}
	var token string
	err = a.Store.Transaction(ctx, func(q *dbgen.Queries, tx pgx.Tx) error {
		current, err := a.lockCustomer(ctx, q, tx, user.ID, password)
		if err != nil || !current.VerifiedAt.Valid {
			return appErrors.ErrUnauthenticated
		}
		if err := a.verifyLoginDevice(ctx, tx, user.ID, code, device); err != nil {
			return err
		}
		value, hash, err := lib.NewToken()
		if err != nil {
			return err
		}
		if err := q.CreateSession(ctx, dbgen.CreateSessionParams{
			TokenHash: hash, UserID: user.ID, ExpiresAt: time.Now().Add(constants.SessionDuration),
		}); err != nil {
			return err
		}
		token = value
		return nil
	})
	if err == nil {
		requestmeta.Authenticated(ctx, user.ID)
	}
	return token, err
}

func (a *Auth) Logout(ctx context.Context, token string) error {
	return a.Store.Queries.DeleteSession(ctx, lib.TokenHash(token))
}

func mapConflict(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return appErrors.ErrConflict
	}
	return err
}
