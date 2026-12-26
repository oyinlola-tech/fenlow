package lib

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"strconv"
	"time"

	"fenlow/backend/internal/constants"
)

func NewMFASecret() ([]byte, error) {
	secret := make([]byte, constants.StaffMFASecretBytes)
	_, err := rand.Read(secret)
	return secret, err
}

func EncodeMFASecret(secret []byte) string {
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(secret)
}

func DecodeMFASecret(value string) ([]byte, error) {
	secret, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(value)
	if err != nil || len(secret) != constants.StaffMFASecretBytes {
		return nil, fmt.Errorf("invalid MFA secret")
	}
	return secret, nil
}

func VerifyMFA(secret []byte, code string, lastCounter int64, now time.Time) (int64, bool) {
	if len(secret) != constants.StaffMFASecretBytes || len(code) != 6 {
		return 0, false
	}
	if _, err := strconv.Atoi(code); err != nil {
		return 0, false
	}
	current := now.Unix() / int64(constants.StaffMFAPeriod.Seconds())
	for _, counter := range []int64{current, current - 1, current + 1} {
		if counter > lastCounter && subtle.ConstantTimeCompare([]byte(mfaCode(secret, counter)), []byte(code)) == 1 {
			return counter, true
		}
	}
	return 0, false
}

func mfaCode(secret []byte, counter int64) string {
	var message [8]byte
	binary.BigEndian.PutUint64(message[:], uint64(counter))
	mac := hmac.New(sha1.New, secret)
	_, _ = mac.Write(message[:])
	digest := mac.Sum(nil)
	offset := digest[len(digest)-1] & 15
	value := binary.BigEndian.Uint32(digest[offset:offset+4]) & 0x7fffffff
	return fmt.Sprintf("%06d", value%1000000)
}
