package dtos

import (
	"time"

	"github.com/google/uuid"

	"fenlow/backend/internal/databases/messagingdbgen"
)

type MessageRequest struct {
	ClientID uuid.UUID `json:"clientId"`
	Body     string    `json:"body"`
}

type Attachment struct {
	ID          uuid.UUID `json:"id"`
	Filename    string    `json:"filename"`
	ContentType string    `json:"contentType"`
	SizeBytes   int64     `json:"sizeBytes"`
}

type Reaction struct {
	UserID uuid.UUID `json:"userId"`
	Kind   string    `json:"kind"`
}

type Message struct {
	Attachments    []Attachment `json:"attachments,omitempty"`
	Reactions      []Reaction   `json:"reactions,omitempty"`
	ReplyTo        string       `json:"replyTo,omitempty"`
	ID             uuid.UUID    `json:"id"`
	ConversationID uuid.UUID    `json:"conversationId"`
	Sequence       int64        `json:"sequence"`
	SenderID       uuid.UUID    `json:"senderId"`
	Body           string       `json:"body"`
	CreatedAt      time.Time    `json:"createdAt"`
}

func MessageFrom(row messagingdbgen.WorkspaceMessage) Message {
	reply := ""
	if row.ReplyTo.Valid {
		reply = uuid.UUID(row.ReplyTo.Bytes).String()
	}
	return Message{ReplyTo: reply, ConversationID: row.ConversationID, Sequence: row.Sequence, ID: row.ID, SenderID: row.SenderID, Body: row.Body, CreatedAt: row.CreatedAt}
}
