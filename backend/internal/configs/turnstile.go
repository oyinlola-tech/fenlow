package configs

import (
	"fmt"
	"os"
	"strings"
)

type Turnstile struct {
	Secret   string
	Hostname string
}

func LoadTurnstile() (Turnstile, error) {
	c := Turnstile{Secret: os.Getenv("TURNSTILE_SECRET"), Hostname: strings.ToLower(os.Getenv("TURNSTILE_HOSTNAME"))}
	if c.Secret == "" || c.Hostname == "" {
		return c, fmt.Errorf("TURNSTILE_SECRET and TURNSTILE_HOSTNAME are required")
	}
	return c, nil
}
