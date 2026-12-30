package repositories

import (
	"context"
	"crypto/sha256"
	"strings"
	"unicode"

	"github.com/google/uuid"

	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/lib"
)

func nativeTokenHash(token string) ([]byte, error) {
	if len(token) < 32 || len(token) > 4096 || strings.IndexFunc(token, unicode.IsSpace) >= 0 {
		return nil, appErrors.ErrInvalid
	}
	hash := sha256.Sum256([]byte(token))
	return hash[:], nil
}

func SaveNativePush(ctx context.Context, store *Store, user uuid.UUID, platform, token string) error {
	if (platform != "android" && platform != "ios") || len(store.MessageKey) != 32 {
		return appErrors.ErrInvalid
	}
	hash, err := nativeTokenHash(token)
	if err != nil {
		return err
	}
	sealed, err := lib.Seal(lib.CustomerAuthenticatorKey(store.MessageKey), []byte(token))
	if err != nil {
		return err
	}
	_, err = store.Pool.Exec(ctx, `INSERT INTO native_push_registrations(user_id,token_hash,token_ciphertext,platform)
		VALUES ($1,$2,$3,$4) ON CONFLICT(token_hash) DO UPDATE SET user_id=EXCLUDED.user_id,
		token_ciphertext=EXCLUDED.token_ciphertext,platform=EXCLUDED.platform,updated_at=now()`, user, hash, sealed, platform)
	return err
}

func DeleteNativePush(ctx context.Context, store *Store, user uuid.UUID, token string) error {
	hash, err := nativeTokenHash(token)
	if err != nil {
		return err
	}
	_, err = store.Pool.Exec(ctx, "DELETE FROM native_push_registrations WHERE user_id=$1 AND token_hash=$2", user, hash)
	return err
}
