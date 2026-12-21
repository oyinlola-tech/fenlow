package commands

import (
	"encoding/base64"

	"fenlow/backend/internal/lib"
)

func OpenMessage(key []byte, body string, encrypted bool) (string, error) {
	if !encrypted {
		return body, nil
	}
	raw, err := base64.RawStdEncoding.DecodeString(body)
	if err != nil {
		return "", err
	}
	plain, err := lib.Open(key, raw)
	return string(plain), err
}
