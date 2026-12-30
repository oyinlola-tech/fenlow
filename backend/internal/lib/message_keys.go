package lib

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"
)

type MessageKeys struct {
	active string
	keys   map[string][]byte
	legacy []byte
}

var messageKeyID = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,32}$`)

func LoadMessageKeys(legacy []byte) (*MessageKeys, error) {
	raw, active := os.Getenv("FENLOW_MESSAGE_KEYS"), os.Getenv("FENLOW_MESSAGE_ACTIVE_KEY")
	if len(legacy) != 32 {
		return nil, fmt.Errorf("invalid legacy message key")
	}
	result := &MessageKeys{legacy: legacy, keys: make(map[string][]byte)}
	if raw == "" && active == "" {
		return result, nil
	}
	var encoded map[string]string
	if json.Unmarshal([]byte(raw), &encoded) != nil || (active != "" && !messageKeyID.MatchString(active)) {
		return nil, fmt.Errorf("invalid message key configuration")
	}
	for id, value := range encoded {
		key, err := base64.StdEncoding.DecodeString(value)
		if !messageKeyID.MatchString(id) || err != nil || len(key) != 32 {
			return nil, fmt.Errorf("invalid message key")
		}
		result.keys[id] = key
	}
	if active != "" && result.keys[active] == nil {
		return nil, fmt.Errorf("active message key is missing")
	}
	result.active = active
	return result, nil
}

func LegacyMessageKeys(key []byte) *MessageKeys {
	return &MessageKeys{legacy: key}
}

func (k *MessageKeys) Prefix() string {
	if k.active == "" {
		return ""
	}
	return "v1." + k.active + "."
}

func (k *MessageKeys) Seal(body string) (string, error) {
	key := k.legacy
	if k.active != "" {
		key = k.keys[k.active]
	}
	raw, err := Seal(key, []byte(body))
	if err != nil {
		return "", err
	}
	return k.Prefix() + base64.RawStdEncoding.EncodeToString(raw), nil
}

func (k *MessageKeys) Open(body string, encrypted bool) (string, error) {
	if !encrypted {
		return body, nil
	}
	key := k.legacy
	if strings.HasPrefix(body, "v1.") {
		parts := strings.SplitN(body, ".", 3)
		if len(parts) != 3 || k.keys[parts[1]] == nil {
			return "", fmt.Errorf("unknown message key")
		}
		key, body = k.keys[parts[1]], parts[2]
	}
	raw, err := base64.RawStdEncoding.DecodeString(body)
	if err != nil {
		return "", err
	}
	plain, err := Open(key, raw)
	return string(plain), err
}
