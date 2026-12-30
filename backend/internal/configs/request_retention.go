package configs

import (
	"fmt"
	"os"
	"time"
)

func RequestAuditRetention() (time.Duration, error) {
	value := os.Getenv("FENLOW_REQUEST_AUDIT_RETENTION")
	if value == "" {
		return 30 * 24 * time.Hour, nil
	}
	duration, err := time.ParseDuration(value)
	if err != nil || duration < 24*time.Hour {
		return 0, fmt.Errorf("invalid FENLOW_REQUEST_AUDIT_RETENTION")
	}
	return duration, nil
}
