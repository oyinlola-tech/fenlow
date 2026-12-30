package dtos

import (
	"time"

	"github.com/google/uuid"
)

type MessageNotification struct {
	ID               uuid.UUID `json:"id"`
	ConversationID   uuid.UUID `json:"conversationId"`
	ConversationName string    `json:"conversationName"`
	MessageID        uuid.UUID `json:"messageId"`
	CreatedAt        time.Time `json:"createdAt"`
	Read             bool      `json:"read"`
}
