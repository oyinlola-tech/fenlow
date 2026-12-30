package configs

import (
	"encoding/base64"
	"fmt"
	"net/mail"
	"os"
	"strings"
)

type StaffConfig struct {
	Key           []byte
	SecurityEmail string
	Origins       []string
}

func LoadStaff() (StaffConfig, error) {
	raw := os.Getenv("FENLOW_STAFF_KEY")
	if raw == "" {
		return StaffConfig{}, nil
	}
	key, err := base64.StdEncoding.DecodeString(raw)
	if err != nil || len(key) != 32 {
		return StaffConfig{}, fmt.Errorf("FENLOW_STAFF_KEY must contain a base64 encoded 32 byte key")
	}
	email := os.Getenv("FENLOW_SECURITY_EMAIL")
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email {
		return StaffConfig{}, fmt.Errorf("FENLOW_SECURITY_EMAIL must be a plain email address")
	}
	var origins []string
	for _, origin := range strings.Split(os.Getenv("FENLOW_ADMIN_ORIGINS"), ",") {
		if origin = strings.TrimSpace(origin); origin != "" {
			origins = append(origins, origin)
		}
	}
	return StaffConfig{Key: key, SecurityEmail: email, Origins: origins}, nil
}
