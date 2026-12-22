package integrity

import (
	"context"
	"crypto/ecdsa"
	"crypto/sha256"
	"crypto/x509"
	_ "embed"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"regexp"
	"time"

	attest "github.com/takimoto3/app-attest"
	"github.com/redis/go-redis/v9"

	"fenlow/backend/internal/lib"
)

//go:embed apple_app_attestation_root.pem
var appleRoot []byte

type IOSKeyStore interface {
	SaveIOSKey(context.Context, []byte, []byte, []byte) (bool, error)
	IOSKey(context.Context, []byte) ([]byte, uint32, error)
	AdvanceIOSCounter(context.Context, []byte, uint32, uint32) (bool, error)
}

type IOS struct {
	appID string
	roots *x509.CertPool
	keys IOSKeyStore
	cache *redis.Client
}

var iosAppID = regexp.MustCompile(`^[A-Z0-9]{10}\.[a-zA-Z0-9.-]+$`)

func NewIOS(appID string, keys IOSKeyStore, cache *redis.Client) (*IOS, error) {
	roots := x509.NewCertPool()
	if !iosAppID.MatchString(appID) || keys == nil || cache == nil || !roots.AppendCertsFromPEM(appleRoot) {
		return nil, ErrIntegrity
	}
	return &IOS{appID: appID, roots: roots, keys: keys, cache: cache}, nil
}

func (i *IOS) Issue(ctx context.Context, purpose string) (string, error) {
	if i == nil || (purpose != "enroll" && purpose != "assert") {
		return "", ErrIntegrity
	}
	challenge, _, err := lib.NewToken()
	if err != nil {
		return "", err
	}
	ok, err := i.cache.SetNX(ctx, "fenlow:ios:challenge:"+challenge, purpose, 2*time.Minute).Result()
	if err != nil || !ok {
		return "", ErrIntegrity
	}
	return challenge, nil
}

func (i *IOS) consume(ctx context.Context, challenge, purpose string) error {
	if len(challenge) != 43 {
		return ErrIntegrity
	}
	if _, err := base64.RawURLEncoding.DecodeString(challenge); err != nil {
		return ErrIntegrity
	}
	value, err := i.cache.GetDel(ctx, "fenlow:ios:challenge:"+challenge).Result()
	if err != nil || value != purpose {
		return ErrIntegrity
	}
	return nil
}

func decodeIOS(value string, limit int) ([]byte, error) {
	if len(value) == 0 || len(value) > limit {
		return nil, ErrIntegrity
	}
	raw, err := base64.StdEncoding.DecodeString(value)
	if err != nil {
		return nil, ErrIntegrity
	}
	return raw, nil
}

func (i *IOS) Enroll(ctx context.Context, challenge, keyID, object string) error {
	if i == nil {
		return ErrIntegrity
	}
	id, err := decodeIOS(keyID, 64)
	if err != nil || len(id) != 32 {
		return ErrIntegrity
	}
	raw, err := decodeIOS(object, 16000)
	if err != nil {
		return err
	}
	if err := i.consume(ctx, challenge, "enroll"); err != nil {
		return err
	}
	var attestation attest.AttestationObject
	if err := attestation.UnmarshalCBOR(raw); err != nil {
		return ErrIntegrity
	}
	hash := sha256.Sum256([]byte(challenge))
	service := attest.AttestationService{RootCertPool: i.roots}
	result, err := service.VerifyForiOS(&attestation, i.appID, hash[:], id)
	if err != nil || result.Environment != attest.Production || result.PublicKey == nil || len(result.Receipt) == 0 {
		return ErrIntegrity
	}
	key, err := x509.MarshalPKIXPublicKey(result.PublicKey)
	if err != nil {
		return ErrIntegrity
	}
	saved, err := i.keys.SaveIOSKey(ctx, id, key, result.Receipt)
	if err != nil || !saved {
		return ErrIntegrity
	}
	return nil
}

func IOSClientData(challenge, method, path string, body []byte) []byte {
	hash := sha256.Sum256(body)
	return []byte(challenge + "\n" + method + "\n" + path + "\n" + hex.EncodeToString(hash[:]))
}

func (i *IOS) Verify(ctx context.Context, challenge, keyID, assertion, method, path string, body []byte) error {
	if i == nil {
		return ErrIntegrity
	}
	id, err := decodeIOS(keyID, 64)
	if err != nil || len(id) != 32 {
		return ErrIntegrity
	}
	raw, err := decodeIOS(assertion, 16000)
	if err != nil {
		return err
	}
	if err := i.consume(ctx, challenge, "assert"); err != nil {
		return err
	}
	keyBytes, counter, err := i.keys.IOSKey(ctx, id)
	if err != nil {
		return ErrIntegrity
	}
	key, err := x509.ParsePKIXPublicKey(keyBytes)
	if err != nil {
		return ErrIntegrity
	}
	publicKey, ok := key.(*ecdsa.PublicKey)
	if !ok {
		return ErrIntegrity
	}
	var object attest.AssertionObject
	if err := object.UnmarshalCBOR(raw); err != nil {
		return ErrIntegrity
	}
	service := attest.AssertionService{}
	result, err := service.VerifyWithState(&object, challenge, IOSClientData(challenge, method, path, body),
		attest.AssertionState{AppID: i.appID, PublicKey: publicKey, OriginalChallenge: challenge, Counter: counter})
	if err != nil {
		return ErrIntegrity
	}
	advanced, err := i.keys.AdvanceIOSCounter(ctx, id, counter, result.Counter)
	if err != nil || !advanced {
		return ErrIntegrity
	}
	return nil
}
