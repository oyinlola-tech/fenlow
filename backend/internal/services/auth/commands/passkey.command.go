package commands

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/constants"
	"fenlow/backend/internal/databases/dbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/lib"
	"fenlow/backend/internal/requestmeta"
)

func (a *Auth) BeginPasskeyRegistration(ctx context.Context, id uuid.UUID, password, code string) (any, string, error) {
	rp, err := a.relyingParty()
	if err != nil {
		return nil, "", err
	}
	var options any
	var token string
	err = a.Store.Transaction(ctx, func(q *dbgen.Queries, tx pgx.Tx) error {
		if _, err := a.lockCustomer(ctx, q, tx, id, password); err != nil {
			return err
		}
		if err := a.verifyCustomerMFA(ctx, tx, id, code); err != nil {
			return err
		}
		u, err := loadPasskeyUser(ctx, tx, id)
		if err != nil {
			return err
		}
		if len(u.credentials) != 0 {
			return appErrors.ErrConflict
		}
		creation, session, err := rp.BeginRegistration(u, webauthn.WithResidentKeyRequirement(protocol.ResidentKeyRequirementRequired))
		if err != nil {
			return err
		}
		token, err = savePasskeyChallenge(ctx, tx, id, "register", session)
		options = creation
		return err
	})
	return options, token, err
}

func (a *Auth) BeginPasskeyLogin(ctx context.Context, email, password, code string) (any, string, error) {
	rp, err := a.relyingParty()
	if err != nil {
		return nil, "", err
	}
	var options any
	var token string
	err = a.Store.Transaction(ctx, func(q *dbgen.Queries, tx pgx.Tx) error {
		user, err := q.GetUserByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
		if err != nil || !user.VerifiedAt.Valid {
			return appErrors.ErrUnauthenticated
		}
		if _, err := a.lockCustomer(ctx, q, tx, user.ID, password); err != nil {
			return err
		}
		var totp bool
		if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM customer_totp WHERE user_id=$1 AND confirmed)", user.ID).Scan(&totp); err != nil {
			return err
		}
		if totp {
			if err := a.verifyCustomerMFA(ctx, tx, user.ID, code); err != nil {
				return err
			}
		}
		u, err := loadPasskeyUser(ctx, tx, user.ID)
		if err != nil || len(u.credentials) == 0 {
			return appErrors.ErrUnauthenticated
		}
		assertion, session, err := rp.BeginLogin(u, webauthn.WithUserVerification(protocol.VerificationRequired))
		if err != nil {
			return err
		}
		token, err = savePasskeyChallenge(ctx, tx, user.ID, "login", session)
		options = assertion
		return err
	})
	return options, token, err
}

func (a *Auth) FinishPasskeyRegistration(ctx context.Context, actor uuid.UUID, token string, request *http.Request) error {
	rp, err := a.relyingParty()
	if err != nil {
		return err
	}
	id, session, err := a.consumePasskeyChallenge(ctx, token, "register")
	if err != nil || id != actor {
		return appErrors.ErrInvalid
	}
	return a.Store.Transaction(ctx, func(_ *dbgen.Queries, tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT id FROM users WHERE id=$1 FOR UPDATE", id); err != nil {
			return err
		}
		u, err := loadPasskeyUser(ctx, tx, id)
		if err != nil {
			return err
		}
		if len(u.credentials) != 0 {
			return appErrors.ErrConflict
		}
		credential, err := rp.FinishRegistration(u, session, request)
		if err != nil {
			return appErrors.ErrInvalid
		}
		if !credential.Flags.UserVerified {
			return appErrors.ErrInvalid
		}
		if err := savePasskey(ctx, tx, id, credential); err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, "DELETE FROM sessions WHERE user_id=$1", id); err != nil {
			return err
		}
		return a.securityNotice(ctx, tx, id, "Fenlow passkey added", "A passkey was added to your account.")
	})
}

func (a *Auth) FinishPasskeyLogin(ctx context.Context, token string, request *http.Request) (string, string, error) {
	rp, err := a.relyingParty()
	if err != nil {
		return "", "", err
	}
	id, session, err := a.consumePasskeyChallenge(ctx, token, "login")
	if err != nil {
		return "", "", err
	}
	var result, device string
	err = a.Store.Transaction(ctx, func(q *dbgen.Queries, tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT id FROM users WHERE id=$1 FOR UPDATE", id); err != nil {
			return err
		}
		u, err := loadPasskeyUser(ctx, tx, id)
		if err != nil {
			return err
		}
		credential, err := rp.FinishLogin(u, session, request)
		if err != nil || !credential.Flags.UserVerified {
			return appErrors.ErrUnauthenticated
		}
		raw, err := json.Marshal(credential)
		if err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, "UPDATE customer_passkeys SET credential=$3,flags=$4 WHERE user_id=$1 AND credential_id=$2", id, credential.ID, raw, int(credential.Flags.ProtocolValue()))
		if err != nil || tag.RowsAffected() != 1 {
			return appErrors.ErrUnauthenticated
		}
		value, hash, err := lib.NewToken()
		if err != nil {
			return err
		}
		if err := q.CreateSession(ctx, dbgen.CreateSessionParams{TokenHash: hash, UserID: id, ExpiresAt: time.Now().Add(constants.SessionDuration)}); err != nil {
			return err
		}
		device, err = issueTrustedDevice(ctx, tx, id)
		if err != nil {
			return err
		}
		result = value
		return nil
	})
	if err == nil {
		requestmeta.Authenticated(ctx, id)
	}
	return result, device, err
}
