package requestmeta

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
)

func Fingerprint(key []byte, kind, value string) string {
	if len(key) != 32 || value == "" {
		return ""
	}
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write([]byte("request-audit:" + kind + ":" + value))
	return hex.EncodeToString(mac.Sum(nil))
}
