package lib

import (
	"crypto/hmac"
	"crypto/sha256"
)

func CustomerAuthenticatorKey(root []byte) []byte {
	mac := hmac.New(sha256.New, root)
	_, _ = mac.Write([]byte("fenlow:customer-authenticator:v1"))
	return mac.Sum(nil)
}
