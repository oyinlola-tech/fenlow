package commands

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/databases/dbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/lib"
	"fenlow/backend/internal/validators"
)

func (a *Auth) lockCustomer(ctx context.Context, q *dbgen.Queries, tx pgx.Tx, id uuid.UUID, password string) (dbgen.User, error) {
	if len(password) > 128 {
		return dbgen.User{}, appErrors.ErrUnauthenticated
	}
	if _, err := tx.Exec(ctx, "SELECT id FROM users WHERE id=$1 FOR UPDATE", id); err != nil {
		return dbgen.User{}, err
	}
	user, err := q.GetUserByID(ctx, id)
	if err != nil {
		return dbgen.User{}, err
	}
	if !lib.CheckPassword(password, user.PasswordHash) {
		return dbgen.User{}, appErrors.ErrUnauthenticated
	}
	return user, nil
}

func (a *Auth) BeginCustomerMFA(ctx context.Context, id uuid.UUID, password string, proofs ...string) (string, error) {
	if len(a.Store.MessageKey) != 32 {
		return "", appErrors.ErrUnavailable
	}
	var uri string
	err := a.Store.Transaction(ctx, func(q *dbgen.Queries, tx pgx.Tx) error {
		user, err := a.lockCustomer(ctx, q, tx, id, password)
		if err != nil {
			return err
		}
		var passkey bool
		if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM customer_passkeys WHERE user_id=$1)", id).Scan(&passkey); err != nil {
			return err
		}
		if passkey {
			if len(proofs) == 0 {
				return appErrors.ErrPasskeyRequired
			}
			if err := consumeCustomerProof(ctx, tx, id, proofs[0]); err != nil {
				return err
			}
		}
		var enabled bool
		err = tx.QueryRow(ctx, "SELECT confirmed FROM customer_totp WHERE user_id=$1", id).Scan(&enabled)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if enabled {
			return appErrors.ErrConflict
		}
		secret, err := lib.NewMFASecret()
		if err != nil {
			return err
		}
		ciphertext, err := lib.Seal(lib.CustomerAuthenticatorKey(a.Store.MessageKey), secret)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO customer_totp(user_id,secret_ciphertext,enrollment_expires_at)
			VALUES ($1,$2,now()+interval '10 minutes') ON CONFLICT (user_id) DO UPDATE
			SET secret_ciphertext=EXCLUDED.secret_ciphertext, confirmed=false, last_counter=-1,
			enrollment_expires_at=EXCLUDED.enrollment_expires_at WHERE NOT customer_totp.confirmed`, id, ciphertext)
		if err != nil {
			return err
		}
		label := url.PathEscape("Fenlow:" + user.Email)
		query := url.Values{"secret": {lib.EncodeMFASecret(secret)}, "issuer": {"Fenlow"}}
		uri = fmt.Sprintf("otpauth://totp/%s?%s", label, query.Encode())
		return nil
	})
	return uri, err
}

func (a *Auth) ConfirmCustomerMFA(ctx context.Context, id uuid.UUID, code string) error {
	if len(a.Store.MessageKey) != 32 {
		return appErrors.ErrUnavailable
	}
	return a.Store.Transaction(ctx, func(_ *dbgen.Queries, tx pgx.Tx) error {
		var ciphertext []byte
		err := tx.QueryRow(ctx, `SELECT secret_ciphertext FROM customer_totp
			WHERE user_id=$1 AND NOT confirmed AND enrollment_expires_at>now() FOR UPDATE`, id).Scan(&ciphertext)
		if errors.Is(err, pgx.ErrNoRows) {
			return appErrors.ErrInvalid
		}
		if err != nil {
			return err
		}
		secret, err := lib.Open(lib.CustomerAuthenticatorKey(a.Store.MessageKey), ciphertext)
		if err != nil {
			return err
		}
		counter, valid := lib.VerifyMFA(secret, code, -1, time.Now())
		if !valid {
			return appErrors.ErrInvalid
		}
		if _, err := tx.Exec(ctx, "UPDATE customer_totp SET confirmed=true,last_counter=$2 WHERE user_id=$1", id, counter); err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, "DELETE FROM sessions WHERE user_id=$1", id); err != nil {
			return err
		}
		return a.securityNotice(ctx, tx, id, "Fenlow authenticator enabled", "An authenticator app was added to your account.")
	})
}

func (a *Auth) verifyCustomerMFA(ctx context.Context, tx pgx.Tx, id uuid.UUID, code string) error {
	var ciphertext []byte
	var last int64
	err := tx.QueryRow(ctx, "SELECT secret_ciphertext,last_counter FROM customer_totp WHERE user_id=$1 AND confirmed FOR UPDATE", id).Scan(&ciphertext, &last)
	if errors.Is(err, pgx.ErrNoRows) {
		var hasPasskey bool
		if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM customer_passkeys WHERE user_id=$1)", id).Scan(&hasPasskey); err != nil {
			return err
		}
		if hasPasskey {
			return appErrors.ErrMFARequired
		}
		return nil
	}
	if err != nil {
		return err
	}
	if len(a.Store.MessageKey) != 32 {
		return appErrors.ErrUnavailable
	}
	if code == "" {
		return appErrors.ErrMFARequired
	}
	secret, err := lib.Open(lib.CustomerAuthenticatorKey(a.Store.MessageKey), ciphertext)
	if err != nil {
		return err
	}
	counter, valid := lib.VerifyMFA(secret, code, last, time.Now())
	if !valid {
		return appErrors.ErrUnauthenticated
	}
	_, err = tx.Exec(ctx, "UPDATE customer_totp SET last_counter=$2 WHERE user_id=$1", id, counter)
	return err
}

func (a *Auth) DisableCustomerMFA(ctx context.Context, id uuid.UUID, password, code, proof string) error {
	return a.Store.Transaction(ctx, func(q *dbgen.Queries, tx pgx.Tx) error {
		if _, err := a.lockCustomer(ctx, q, tx, id, password); err != nil {
			return err
		}
		var enabled bool
		if err := tx.QueryRow(ctx, "SELECT confirmed FROM customer_totp WHERE user_id=$1 FOR UPDATE", id).Scan(&enabled); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return appErrors.ErrInvalid
			}
			return err
		}
		if !enabled {
			return appErrors.ErrInvalid
		}
		var passkey bool
		if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM customer_passkeys WHERE user_id=$1)", id).Scan(&passkey); err != nil {
			return err
		}
		if passkey {
			if err := consumeCustomerProof(ctx, tx, id, proof); err != nil {
				return err
			}
		} else if err := a.verifyCustomerMFA(ctx, tx, id, code); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "DELETE FROM customer_totp WHERE user_id=$1", id); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "DELETE FROM sessions WHERE user_id=$1", id); err != nil {
			return err
		}
		return a.securityNotice(ctx, tx, id, "Fenlow authenticator disabled", "Your authenticator app was removed.")
	})
}

func (a *Auth) ChangeCustomerPassword(ctx context.Context, id uuid.UUID, password, next, code, proof string) error {
	if err := validators.Password(next); err != nil {
		return err
	}
	hash, err := lib.HashPassword(next)
	if err != nil {
		return err
	}
	return a.Store.Transaction(ctx, func(q *dbgen.Queries, tx pgx.Tx) error {
		if _, err := a.lockCustomer(ctx, q, tx, id, password); err != nil {
			return err
		}
		var passkey bool
		if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM customer_passkeys WHERE user_id=$1)", id).Scan(&passkey); err != nil {
			return err
		}
		if passkey && proof == "" {
			return appErrors.ErrPasskeyRequired
		}
		if proof != "" {
			if err := consumeCustomerProof(ctx, tx, id, proof); err != nil {
				return err
			}
		} else if err := a.verifyCustomerMFA(ctx, tx, id, code); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "UPDATE users SET password_hash=$2 WHERE id=$1", id, hash); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "DELETE FROM password_reset_tokens WHERE user_id=$1", id); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "UPDATE staff_sessions SET revoked_at=now() WHERE user_id=$1 AND revoked_at IS NULL", id); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "DELETE FROM sessions WHERE user_id=$1", id); err != nil {
			return err
		}
		return a.securityNotice(ctx, tx, id, "Fenlow password changed", "Your account password was changed.")
	})
}

func (a *Auth) CustomerSecurity(ctx context.Context, id uuid.UUID) (bool, error) {
	var enabled bool
	err := a.Store.Pool.QueryRow(ctx, "SELECT confirmed FROM customer_totp WHERE user_id=$1", id).Scan(&enabled)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return enabled, err
}
