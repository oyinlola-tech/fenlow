package realtime

import (
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
)

type Event struct {
	ID             uuid.UUID `json:"id"`
	Type           string    `json:"type"`
	WorkspaceID    uuid.UUID `json:"workspaceId"`
	ConversationID uuid.UUID `json:"conversationId"`
	MessageID      uuid.UUID `json:"messageId,omitempty"`
	UserID         uuid.UUID `json:"userId,omitempty"`
	Sequence       int64     `json:"sequence,omitempty"`
	ReadSequence   int64     `json:"readSequence,omitempty"`
	ExpiresAt      int64     `json:"expiresAt,omitempty"`
}

func Channel(workspaceID, conversationID uuid.UUID) string {
	return fmt.Sprintf("fenlow:realtime:%s:%s", workspaceID, conversationID)
}

func Encode(event Event) ([]byte, error) { return json.Marshal(event) }
