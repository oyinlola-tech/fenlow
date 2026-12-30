package constants

import "time"

const (
	MessageSocketReadLimit    = 24 << 10
	MessageSocketConnections  = 2000
	MessageSocketHeartbeat    = 15 * time.Second
	MessageSocketWriteTimeout = 10 * time.Second
	MessageSocketReadTimeout  = 45 * time.Second
	MessageSocketRate         = 30
	TypingLifetime            = 5 * time.Second
)
