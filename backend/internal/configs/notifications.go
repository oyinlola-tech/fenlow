package configs

import (
	"encoding/base64"
	"fmt"
	"os"
	"strings"
	"time"
)

type NotificationConfig struct {
	PublicKey  string
	PrivateKey string
	Subscriber string
	EmailDelay time.Duration
}

func LoadNotifications() (NotificationConfig, error) {
	c := NotificationConfig{
		PublicKey:  os.Getenv("FENLOW_VAPID_PUBLIC_KEY"),
		PrivateKey: os.Getenv("FENLOW_VAPID_PRIVATE_KEY"),
		Subscriber: os.Getenv("FENLOW_VAPID_SUBSCRIBER"),
		EmailDelay: 3 * time.Hour,
	}
	if value := os.Getenv("NOTIFICATION_EMAIL_DELAY"); value != "" {
		delay, err := time.ParseDuration(value)
		if err != nil || delay < time.Minute {
			return c, fmt.Errorf("invalid NOTIFICATION_EMAIL_DELAY")
		}
		c.EmailDelay = delay
	}
	if c.PublicKey == "" && c.PrivateKey == "" && c.Subscriber == "" {
		return c, nil
	}
	public, e1 := base64.RawURLEncoding.DecodeString(c.PublicKey)
	private, e2 := base64.RawURLEncoding.DecodeString(c.PrivateKey)
	if e1 != nil || e2 != nil || len(public) != 65 || len(private) != 32 || !strings.HasPrefix(c.Subscriber, "mailto:") {
		return c, fmt.Errorf("invalid Fenlow VAPID configuration")
	}
	return c, nil
}
